#!/bin/bash

# Script to start all services using Podman
# This script will work with both Docker and Podman

set -e

echo "🚀 Starting MAAGI Real Estate Management System services..."

# Check if Podman is available, otherwise use Docker
if command -v podman &> /dev/null; then
    CONTAINER_CMD="podman-compose"
    echo "📦 Using Podman..."
elif command -v docker &> /dev/null; then
    CONTAINER_CMD="docker-compose"
    echo "🐳 Using Docker..."
else
    echo "❌ Neither Podman nor Docker is available. Please install one of them."
    exit 1
fi

# Create necessary directories
mkdir -p ./data/postgres
mkdir -p ./data/nats
mkdir -p ./data/redis

# Start services
echo "🔄 Starting services with $CONTAINER_CMD..."
$CONTAINER_CMD up -d

echo "⏳ Waiting for services to be ready..."

# Wait for PostgreSQL to be ready
echo "📊 Waiting for PostgreSQL..."
until $CONTAINER_CMD exec postgres pg_isready -U maagi_user -d maagi_db; do
  sleep 2
done

# Wait for NATS to be ready
echo "📨 Waiting for NATS..."
sleep 5

# Wait for Redis to be ready
echo "🔄 Waiting for Redis..."
until $CONTAINER_CMD exec redis redis-cli ping; do
  sleep 2
done

echo "✅ All services are ready!"
echo ""
echo "🔗 Service URLs:"
echo "   PostgreSQL: localhost:5432"
echo "   NATS:       localhost:4222"
echo "   Redis:      localhost:6379"
echo ""
echo "📊 Connection details:"
echo "   Database: maagi_db"
echo "   Username: maagi_user"
echo "   Password: maagi_password"
echo ""
echo "🎯 Next steps:"
echo "   1. Run 'go run cmd/api/main.go' to start the API server"
echo "   2. Run tests with 'go test ./...'"
echo "   3. Check service logs with '$CONTAINER_CMD logs <service>'"
echo ""