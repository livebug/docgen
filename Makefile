VERSION := $(shell sed -n 's/.*"\([0-9][0-9.]*\)".*/\1/p' internal/version/version.go | head -1)

.PHONY: web build test vet dev release clean

web:
	npm run build:web

build: web
	mkdir -p dist
	go build -trimpath -ldflags="-s -w" -o dist/docgen ./cmd/docgen

test:
	go test ./...

vet:
	go vet ./...

dev:
	go run ./cmd/docgen serve --port 8787

release: web
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/docgen-$(VERSION)-linux-x64 ./cmd/docgen
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/docgen-$(VERSION)-windows-x64.exe ./cmd/docgen
	cd dist && sha256sum docgen-$(VERSION)-linux-x64 docgen-$(VERSION)-windows-x64.exe > SHA256SUMS.txt
	@echo "built dist/docgen-$(VERSION)-linux-x64"
	@echo "built dist/docgen-$(VERSION)-windows-x64.exe"

clean:
	rm -rf dist
