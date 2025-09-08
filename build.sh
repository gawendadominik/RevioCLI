#!/bin/bash

# Build script for revio CLI tool
# Builds for multiple platforms and architectures

set -e

VERSION="v0.1-alpha"
APP_NAME="revio"
DIST_DIR="dist"

# Clean dist directory
echo "Cleaning dist directory..."
rm -rf $DIST_DIR/*
mkdir -p $DIST_DIR

# Define platforms and architectures
PLATFORMS=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
    "windows/arm64"
)

echo "Building revio $VERSION for multiple platforms..."

# Build for each platform
for platform in "${PLATFORMS[@]}"; do
    IFS='/' read -r os arch <<< "$platform"
    
    echo "Building for $os/$arch..."
    
    # Set output filename
    if [ "$os" = "windows" ]; then
        output_name="${APP_NAME}-${VERSION}-${os}-${arch}.exe"
    else
        output_name="${APP_NAME}-${VERSION}-${os}-${arch}"
    fi
    
    # Build the binary
    GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build \
        -ldflags="-s -w" \
        -o "$DIST_DIR/$output_name" \
        ./cmd/main.go
    
    echo "✓ Built: $output_name"
done

echo ""
echo "Build completed! Binaries are available in the $DIST_DIR directory:"
ls -la $DIST_DIR/

echo ""
echo "To run on your current platform:"
if [[ "$OSTYPE" == "darwin"* ]]; then
    if [[ $(uname -m) == "arm64" ]]; then
        echo "./$DIST_DIR/${APP_NAME}-${VERSION}-darwin-arm64"
    else
        echo "./$DIST_DIR/${APP_NAME}-${VERSION}-darwin-amd64"
    fi
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    if [[ $(uname -m) == "aarch64" ]]; then
        echo "./$DIST_DIR/${APP_NAME}-${VERSION}-linux-arm64"
    else
        echo "./$DIST_DIR/${APP_NAME}-${VERSION}-linux-amd64"
    fi
elif [[ "$OSTYPE" == "msys" ]] || [[ "$OSTYPE" == "cygwin" ]]; then
    echo "./$DIST_DIR/${APP_NAME}-${VERSION}-windows-amd64.exe"
fi
