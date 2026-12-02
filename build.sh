#!/bin/sh
set -e
cd "$(dirname "$0")"
mkdir -p dist

# Embed the app icon and version info into a windows/amd64 COFF .syso so the
# resulting PE carries RT_GROUP_ICON / RT_ICON (Explorer, taskbar, title bar).
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.7.0 \
	-64 -o rsrc_windows_amd64.syso versioninfo.json

go test ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o dist/ShunTie.exe .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/ShunTieSelfTest.exe ./cmd/shuntie-selftest
cp -f README.md dist/README.md
file dist/ShunTie.exe dist/ShunTieSelfTest.exe
sha256sum dist/ShunTie.exe | tee dist/ShunTie.exe.sha256
sha256sum dist/ShunTieSelfTest.exe | tee dist/ShunTieSelfTest.exe.sha256
wc -c dist/ShunTie.exe dist/ShunTieSelfTest.exe
