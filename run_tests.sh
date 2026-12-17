#!/bin/bash
set -e

if [ ! -f go.mod ]; then
  echo 'Belum ada go.mod di akar repo: belum ada kode backend yang diuji'
  exit 0
fi

# Setup Go cache directories within repo
# Use pwd directly since script should be run from repo root
WORKDIR="${PWD}"
GO_CACHE_DIR="$WORKDIR/.go-cache"
mkdir -p "$GO_CACHE_DIR/pkg/mod" "$GO_CACHE_DIR/cache" "$GO_CACHE_DIR/home"

# Set Go environment variables
export GOMODCACHE="$GO_CACHE_DIR/pkg/mod"
export GOCACHE="$GO_CACHE_DIR/cache"
export HOME="$GO_CACHE_DIR/home"
export GOPATH="$GO_CACHE_DIR"

# Ensure write permissions
chmod -R 777 "$GO_CACHE_DIR" 2>/dev/null || true

# Run tests
cd "$WORKDIR"
go mod download
go vet ./...
go test ./...
