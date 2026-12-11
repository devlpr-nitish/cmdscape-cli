#!/usr/bin/env bash
set -euo pipefail

# Build cross-platform release binaries into ./dist with the current source.
rm -rf dist && mkdir -p dist

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}
  arch=${target#*/}
  out="dist/cmdscape_${os}_${arch}"
  [[ "$os" == "windows" ]] && out="${out}.exe"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "$out" .
done

ls -lh dist
