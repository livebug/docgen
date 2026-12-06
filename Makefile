VERSION := $(shell sed -n 's/.*"\([0-9][0-9.]*\)".*/\1/p' internal/version/version.go | head -1)

.PHONY: build test vet run release clean

build:
	mkdir -p dist
	go build -trimpath -ldflags="-s -w" -o dist/docgen ./cmd/docgen

test:
	go test ./...

vet:
	go vet ./...

run:
	go run ./cmd/docgen serve --port 8787

release:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/docgen-$(VERSION)-linux-x64 ./cmd/docgen
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/docgen-$(VERSION)-windows-x64.exe ./cmd/docgen
	python3 scripts/package_release.py $(VERSION)
	@echo "built dist/docgen-$(VERSION)-linux-x64"
	@echo "built dist/docgen-$(VERSION)-windows-x64.exe"
	@echo "built dist/docgen-$(VERSION)-linux-x64.tar.gz"
	@echo "built dist/docgen-$(VERSION)-windows-x64.zip"
	@echo "built dist/USAGE.zh-CN.md"
	@echo "built dist/docgen-$(VERSION)-dev-offline.tar.gz"
	@echo "built dist/docgen-$(VERSION)-dev-offline.zip"

clean:
	rm -rf dist
