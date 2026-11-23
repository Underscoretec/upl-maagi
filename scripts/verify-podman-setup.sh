#!/bin/bash

# Verify Podman setup for integration testing
# This script checks if Podman is properly configured

set -e

echo "Verifying Podman setup for integration tests..."

# Check if podman is installed
if ! command -v podman &> /dev/null; then
    echo "❌ Error: podman is not installed"
    echo "   Install it with: brew install podman"
    exit 1
fi
echo "✅ Podman is installed"

# Check podman version
PODMAN_VERSION=$(podman version --format "{{.Client.Version}}")
echo "✅ Podman version: $PODMAN_VERSION"

# Check if podman machine exists
if ! podman machine list | grep -q "podman-machine-default"; then
    echo "⚠️  Warning: No default Podman machine found"
    echo "   Initialize it with: podman machine init"
    echo "   Then start it with: podman machine start"
else
    echo "✅ Podman machine exists"
fi

# Check if podman machine is running
if ! podman machine list | grep -q "Currently running"; then
    echo "⚠️  Warning: Podman machine is not running"
    echo "   Start it with: podman machine start"
else
    echo "✅ Podman machine is running"
fi

# Test basic podman functionality
if podman ps >/dev/null 2>&1; then
    echo "✅ Podman connection works"
else
    echo "❌ Error: Cannot connect to Podman"
    echo "   Try: podman machine start"
    exit 1
fi

# Show connection info
PODMAN_URI=$(podman system connection list --format "{{.URI}}" | head -1)
echo "✅ Podman connection URI: $PODMAN_URI"

# Check testcontainers configuration
if [ -f ".testcontainers.properties" ]; then
    echo "✅ Found .testcontainers.properties"
    echo "   Configuration:"
    cat .testcontainers.properties | sed 's/^/   /'
else
    echo "⚠️  Warning: No .testcontainers.properties found"
fi

# Test container pull
echo ""
echo "Testing container pull..."
if podman pull postgres:15-alpine >/dev/null 2>&1; then
    echo "✅ Can pull container images"
else
    echo "⚠️  Warning: Cannot pull container images"
    echo "   This may cause test failures"
fi

echo ""
echo "Podman setup verification complete!"
echo ""
echo "To run integration tests with Podman:"
echo "  ./scripts/test-integration-podman.sh"
echo ""
echo "Note: testcontainers with Podman is experimental."
echo "See docs/testing-with-podman.md for more details."