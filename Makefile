.PHONY: dev web-install web-dev test check build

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
