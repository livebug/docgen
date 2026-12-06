#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

export GOPROXY=off
export GOSUMDB=off
export GOTOOLCHAIN=local
export CGO_ENABLED=0

echo "== Go =="
go version
echo "== modules =="
go list -m all
echo "== test =="
go test ./...
echo "== build =="
mkdir -p dist
go build -trimpath -ldflags="-s -w" -o dist/docgen ./cmd/docgen
echo "== version =="
./dist/docgen version --json
echo "OK: dist/docgen"
