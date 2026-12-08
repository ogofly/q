package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"q/internal/api"
	"q/internal/store"
)

// The tracked placeholder and dist/.gitkeep keep the Go-only scaffold buildable.
// A production build embeds the actual Vite output instead of the placeholder.
//
//go:embed web/placeholder.html all:web/dist
var assets embed.FS

func newHandler(st *store.Store, secureCookie bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	// Business APIs live behind their own router; unknown APIs still 404.
	business := api.New(st, secureCookie)
	mux.Handle("/api/", business)
	mux.Handle("/api", business)

	if _, err := fs.Stat(assets, "web/dist/index.html"); err == nil {
		dist, err := fs.Sub(assets, "web/dist")
		if err != nil {
			panic(err)
		}
		fileServer := http.FileServer(http.FS(dist))
		mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
			if name == "." || name == "" {
				serveIndex(w, dist)
				return
			}
			if info, err := fs.Stat(dist, name); err == nil && !info.IsDir() {
				if strings.HasPrefix(name, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
			// Client-side routes fall back to the app shell.
			serveIndex(w, dist)
		}))
	} else {
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			page, err := assets.ReadFile("web/placeholder.html")
			if err != nil {
				http.Error(w, "frontend unavailable", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		})
	}
	return mux
}

func serveIndex(w http.ResponseWriter, dist fs.FS) {
	page, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		http.Error(w, "frontend unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(page)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("q", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "serve":
			return serve(args[1:])
		case "user":
			return userCmd(args[1:])
		case "seed-demo":
			return seedDemo(args[1:])
		default:
			return fmt.Errorf("未知命令 %q（可用：serve、user、seed-demo）", args[0])
		}
	}
	return serve(args)
}

func serve(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := flags.String("data", "./data", "data directory")
	cert := flags.String("tls-cert", "", "TLS certificate file (optional)")
	key := flags.String("tls-key", "", "TLS key file (optional)")
	secureCookie := flags.Bool("secure-cookie", false, "mark the session cookie Secure (set when TLS terminates upstream)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if (*cert == "") != (*key == "") {
		return errors.New("-tls-cert 和 -tls-key 需要同时提供")
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	secure := *secureCookie || *cert != ""
	server := &http.Server{
		Addr:              *addr,
		Handler:           newHandler(st, secure),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("Q listening", "addr", *addr, "data", *data, "tls", *cert != "")
	if *cert != "" {
		err = server.ListenAndServeTLS(*cert, *key)
	} else {
		err = server.ListenAndServe()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
