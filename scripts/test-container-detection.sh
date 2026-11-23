#!/bin/bash

# Test script for container runtime detection logic
# This script tests the same logic as make test-integration-ci

echo "Testing container runtime detection logic..."

detect_container_runtime() {
    local FORCE_DOCKER=${1:-false}

    if [ "$FORCE_DOCKER" = "true" ]; then
        echo "Forcing Docker mode for testing..."
        PODMAN_CMD=""
    else
        PODMAN_CMD=$(command -v podman)
    fi

    if [ -n "$PODMAN_CMD" ] && command -v podman >/dev/null 2>&1; then
        echo "✓ Podman detected at: $PODMAN_CMD"

        # Search for Podman socket
        PODMAN_SOCKET=""
        for socket_path in \
            "/var/folders/r9/z0fvp1nx3wz0sjwx1mmtt4gr0000gn/T/podman/podman-machine-default-api.sock" \
            "/tmp/podman/podman-machine-default-api.sock" \
            "/run/user/$(id -u)/podman/podman.sock" \
            "/run/podman/podman.sock" \
            $(find /tmp /var/folders -name "podman-machine-*-api.sock" 2>/dev/null) \
            $(find /run/user -name "podman.sock" 2>/dev/null)
        do
            if [ -S "$socket_path" ]; then
                PODMAN_SOCKET="$socket_path"
                break
            fi
        done

        if [ -n "$PODMAN_SOCKET" ]; then
            echo "✓ Found Podman socket at: $PODMAN_SOCKET"
            echo "  Would use: DOCKER_HOST=unix://$PODMAN_SOCKET"
            return 0
        else
            echo "⚠ Podman found but no socket detected"
            if podman version >/dev/null 2>&1; then
                echo "✓ Podman is accessible, would use default configuration"
                return 0
            else
                echo "✗ Podman not accessible"
                return 1
            fi
        fi
    elif command -v docker >/dev/null 2>&1; then
        echo "✓ Docker detected"
        if docker version >/dev/null 2>&1; then
            echo "✓ Docker is accessible"
            echo "  Would use: DOCKER_HOST=unix:///var/run/docker.sock"
            return 0
        else
            echo "✗ Docker found but not accessible"
            return 1
        fi
    else
        echo "✗ Neither Podman nor Docker found"
        return 1
    fi
}

echo ""
echo "=== Testing normal detection ==="
detect_container_runtime

echo ""
echo "=== Testing Docker fallback ==="
detect_container_runtime true

echo ""
echo "=== Summary ==="
if detect_container_runtime >/dev/null 2>&1; then
    echo "✓ Container runtime detection: PASS"
else
    echo "✗ Container runtime detection: FAIL"
fi