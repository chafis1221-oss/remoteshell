#!/bin/bash
set -e

echo "🔄 Starting development mode..."

# Start frontend dev server in background
echo "📦 Starting Vite dev server..."
cd web
npm run dev &
VITE_PID=$!
cd ..

# Wait for Vite to start
sleep 3

# Run Go with dev flag
echo "🚀 Starting Go server with dev mode..."
go run ./cmd/remoteshell start --dev

# Cleanup on exit
trap "kill $VITE_PID 2>/dev/null" EXIT