#!/bin/bash
set -e

echo "⚡ Fast Build Script for MAAGI"
echo "============================="

# Check if this is Apple Silicon Mac
if [[ $(uname -m) == "arm64" && $(uname -s) == "Darwin" ]]; then
    echo "🍎 Detected Apple Silicon Mac - using native arm64 build"
    GOARCH=arm64
else
    echo "🐧 Detected other platform - using amd64 build"
    GOARCH=amd64
fi

# Build with optimal settings for development
echo "🔨 Building Go binary..."
CGO_ENABLED=0 GOOS=linux GOARCH=$GOARCH go build \
    -trimpath \
    -ldflags="-s -w" \
    -o bin/main \
    ./cmd/api

echo "✅ Build complete: bin/main"

# Optional: Create minimal container without Docker build
if command -v podman &> /dev/null; then
    echo "📦 Creating minimal container with podman..."
    
    # Create a simple container from binary
    cat > Dockerfile.minimal <<EOF
FROM alpine:3.22
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY bin/main .
EXPOSE 8080
CMD ["./main"]
EOF
    
    podman build -f Dockerfile.minimal -t maagi-app:fast .
    rm Dockerfile.minimal
    
    echo "🚀 Container ready: maagi-app:fast"
    echo "Run with: podman run --rm -p 8080:8080 --env-file .env maagi-app:fast"
fi