#!/bin/bash
# Сборка прокси под телек (linux/arm64, статический бинарь) -> dist/ytproxy-arm64
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/_env.sh"
mkdir -p "$ROOT/dist"
cd "$ROOT/proxy"
gofmt -l . ; go vet ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$ROOT/dist/ytproxy-arm64" .
echo "built: $ROOT/dist/ytproxy-arm64"
