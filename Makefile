.PHONY: dev web-install web-dev test check build demo cert e2e

dev:
	go run .

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

test:
	go test ./...

check:
	go vet ./...
	go test ./...
	cd web && npm run typecheck

build:
	cd web && npm run build
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -o bin/q .

demo:
	go run . seed-demo

cert:
	mkdir -p data
	mkcert -cert-file data/dev-cert.pem -key-file data/dev-key.pem localhost 127.0.0.1 $(HOST)

e2e:
	cd web && npx playwright test
