#!/bin/bash
set -e

VERSION=${1:-"v0.01"}
BUILD_DIR="build"
BINARY_NAME="remoteshell"

echo "📦 Building release ${VERSION}..."

# Clean
rm -rf ${BUILD_DIR}
mkdir -p ${BUILD_DIR}

# Build frontend
echo "📦 Building frontend..."
cd web
npm install
npm run build
cd ..

# Generate embed
go generate ./...

# Build for multiple platforms
echo "🔨 Building binaries..."

# Linux AMD64
echo "  Building linux/amd64..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X remoteshell/remoteshell/internal/cli.Version=${VERSION}" -o ${BUILD_DIR}/${BINARY_NAME}-linux-amd64 ./cmd/remoteshell

# Linux ARM64
echo "  Building linux/arm64..."
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w -X remoteshell/remoteshell/internal/cli.Version=${VERSION}" -o ${BUILD_DIR}/${BINARY_NAME}-linux-arm64 ./cmd/remoteshell

# Linux ARMv7
echo "  Building linux/armv7..."
GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w -X remoteshell/remoteshell/internal/cli.Version=${VERSION}" -o ${BUILD_DIR}/${BINARY_NAME}-linux-armv7 ./cmd/remoteshell

# Create tarballs
echo "📦 Creating tarballs..."
cd ${BUILD_DIR}

for file in ${BINARY_NAME}-linux-*; do
    if [ -f "$file" ]; then
        tar -czf "${file}.tar.gz" "$file"
        rm "$file"
        echo "  Created ${file}.tar.gz"
    fi
done

# Generate checksums
echo "📦 Generating checksums..."
sha256sum *.tar.gz > checksums.txt

cd ..

echo "✅ Release artifacts created in ${BUILD_DIR}/"
echo ""
echo "Files:"
ls -lh ${BUILD_DIR}/