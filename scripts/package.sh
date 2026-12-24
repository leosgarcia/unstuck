#!/usr/bin/env bash
set -euo pipefail
os=$1
arch=$2
ext=
if [[ $os == windows ]]; then ext=.exe; fi
name="unstuck-1.0.0-$os-$arch"
cp TESTING.md LICENSE THIRD_PARTY.txt assets/fonts/OFL.txt dist/
cd dist
files=("unstuck$ext" "unstuck-gui$ext" TESTING.md LICENSE THIRD_PARTY.txt OFL.txt)
if [[ $os == windows ]]; then
  archive="$name.zip"
  "${PYTHON:-python3}" -m zipfile -c "$archive" "${files[@]}"
else
  archive="$name.tar.gz"
  tar -czf "$archive" "${files[@]}"
fi
if command -v sha256sum >/dev/null; then
  sha256sum "$archive" > "$archive.sha256"
else
  shasum -a 256 "$archive" > "$archive.sha256"
fi
