#!/bin/bash
set -e

APP_NAME="portfolio"
VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo "dev")}"
OUTPUT_DIR="dist"
PLATFORMS=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
)

mkdir -p "$OUTPUT_DIR"

for platform in "${PLATFORMS[@]}"; do
    IFS='/' read -r GOOS GOARCH <<< "$platform"
    EXTENSION=""
    if [ "$GOOS" = "windows" ]; then
        EXTENSION=".exe"
    fi
    OUTPUT="${OUTPUT_DIR}/${APP_NAME}-cli-${VERSION}-${GOOS}-${GOARCH}${EXTENSION}"

    echo "Building for $GOOS/$GOARCH..."
    GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=0 go build \
        -ldflags="-s -w -X main.version=${VERSION}" \
        -o "$OUTPUT" ./cmd/portfolio
done

echo "Done. Binaries in $OUTPUT_DIR/"
