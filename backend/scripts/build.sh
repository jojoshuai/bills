#!/bin/bash
set -e

echo "=== Building Bills Backend ==="

cd "$(dirname "$0")/.."

echo "Downloading dependencies..."
go mod tidy

echo "Building binary..."
go build -ldflags="-s -w" -o bills main.go

echo "=== Build completed: bills ==="
echo "Run with: ./bills"
