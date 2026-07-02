#!/bin/bash
set -e

echo "🔨 Building RemoteShell..."

# Build frontend
echo "📦 Building frontend..."
cd web
npm install
npm run build
cd ..

# Generate embed
echo "📦 Generating embed..."
go generate ./...

# Build binary
echo "🔨 Building Go binary..."
go build -ldflags="-s -w" -o remoteshell ./cmd/remoteshell

echo "✅ Build complete: remoteshell"
ls -lh remoteshell