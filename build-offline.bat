@echo off
setlocal
cd /d "%~dp0"

set GOPROXY=off
set GOSUMDB=off
set GOTOOLCHAIN=local
set CGO_ENABLED=0

echo == Go ==
go version
if errorlevel 1 goto :error

echo == modules ==
go list -m all
if errorlevel 1 goto :error

echo == test ==
go test ./...
if errorlevel 1 goto :error

echo == build ==
if not exist dist mkdir dist
go build -trimpath -ldflags="-s -w" -o dist\docgen.exe ./cmd/docgen
if errorlevel 1 goto :error

echo == version ==
dist\docgen.exe version --json
if errorlevel 1 goto :error

echo OK: dist\docgen.exe
exit /b 0

:error
echo FAILED
exit /b 1
