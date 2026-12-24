#!/usr/bin/env bash
set -euo pipefail
export GOOS=windows GOARCH=amd64 CGO_ENABLED=1
: "${CC:=gcc}"
export CC
mkdir -p dist
syso=cmd/unstuck-gui/icon_windows_amd64.syso
trap 'rm -f "$syso"' EXIT
echo '1 ICON "assets/icons/unstuck.ico"' | "${WINDRES:-windres}" --preprocessor="$CC" --preprocessor-arg=-E --preprocessor-arg=-xc -J rc -O coff -o "$syso"
go build -trimpath -ldflags="-s -w" -o dist/unstuck.exe ./cmd/unstuck
go build -trimpath -ldflags="-s -w -H=windowsgui -extldflags=-static" -o dist/unstuck-gui.exe ./cmd/unstuck-gui
