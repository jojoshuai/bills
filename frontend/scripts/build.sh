#!/bin/bash
set -e

echo "=== Building Bills Frontend ==="

cd "$(dirname "$0")/.."

echo "Installing dependencies..."
npm install

echo "Building production bundle..."
npm run build

echo "=== Build completed: dist/ ==="
