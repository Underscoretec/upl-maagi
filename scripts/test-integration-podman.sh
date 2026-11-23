#!/bin/bash

# Run integration tests with Podman
# This script sets up the environment and runs integration tests using Podman as the container runtime

set -e

echo "Setting up Podman for integration tests..."

# Check if podman is installed
if ! command -v podman &> /dev/null; then
    echo "Error: podman is not installed"
    echo "Install it with: brew install podman"
    exit 1
fi

# Check if podman machine is running
if ! podman machine list | grep -q "Currently running"; then
    echo "Starting Podman machine..."
    podman machine start
    echo "Waiting for Podman machine to be ready..."
    sleep 5
fi

# Get the current Podman connection URI
PODMAN_URI=$(podman system connection list --format "{{.URI}}" | head -1)
echo "Using Podman connection: $PODMAN_URI"

# Set environment variables for testcontainers to use Podman
export DOCKER_HOST="$PODMAN_URI"
export TESTCONTAINERS_RYUK_DISABLED=true
export TESTCONTAINERS_CHECKS_DISABLE=true

echo "Environment variables set:"
echo "  DOCKER_HOST=$DOCKER_HOST"
echo "  TESTCONTAINERS_RYUK_DISABLED=$TESTCONTAINERS_RYUK_DISABLED"
echo "  TESTCONTAINERS_CHECKS_DISABLE=$TESTCONTAINERS_CHECKS_DISABLE"

echo ""
echo "Running integration tests..."

# Run the integration tests
go test ./internal/modules/property/infrastructure/repositories -v -run "Integration" -timeout 10m

echo "Integration tests completed!"