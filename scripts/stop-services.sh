#!/bin/bash

# Script to stop all services

set -e

echo "🛑 Stopping MAAGI services..."

# Check if Podman is available, otherwise use Docker
if command -v podman-compose &> /dev/null; then
    CONTAINER_CMD="podman-compose"
    echo "📦 Using Podman..."
elif command -v docker-compose &> /dev/null; then
    CONTAINER_CMD="docker-compose"
    echo "🐳 Using Docker..."
else
    echo "❌ Neither Podman nor Docker compose is available."
    exit 1
fi

# Stop services
$CONTAINER_CMD down

echo "✅ All services stopped!"
echo ""
echo "💡 To also remove volumes, run:"
echo "   $CONTAINER_CMD down -v"
echo ""