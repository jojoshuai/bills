#!/bin/bash
set -e

echo "=== Building Bills Application ==="

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

echo "Building frontend..."
cd frontend
npm install
npm run build
cd ..

echo "Building backend..."
cd backend
go mod tidy
CGO_ENABLED=0 go build -ldflags="-s -w" -o bills main.go
cd ..

echo "=== Build completed ==="
echo "Backend binary: backend/bills"
echo "Frontend static: frontend/dist/"
