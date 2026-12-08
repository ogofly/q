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
		mux.Handle("/", http.FileServer(http.FS(dist)))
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
		default:
			return fmt.Errorf("未知命令 %q（可用：serve、user）", args[0])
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
