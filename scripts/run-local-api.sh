#!/bin/bash

# Script to run the API locally with Podman services
# This loads environment variables from .env.local for local development

echo "🚀 Starting MAAGI API with local Podman services..."

# Check if .env.local exists
if [ ! -f ".env.local" ]; then
    echo "❌ .env.local file not found. Please create it or copy from .env.local.example"
    exit 1
fi

# Load environment variables from .env.local
echo "📋 Loading environment variables from .env.local..."
set -a  # Automatically export all variables
source .env.local
set +a  # Turn off automatic export

# Check if Podman containers are running
if ! podman ps | grep -q maagi-postgres-dev; then
    echo "❌ PostgreSQL container is not running. Starting services..."
    echo "   Running: podman-compose -f docker-compose.dev.yml up -d"
    podman-compose -f docker-compose.dev.yml up -d postgres nats redis
    sleep 5
    echo "✅ Services started!"
fi

echo "📋 Configuration loaded from .env.local:"
echo "   Database: $DB_HOST:$DB_PORT/$DB_NAME"
echo "   Redis: $REDIS_HOST:$REDIS_PORT"
echo "   NATS: $NATS_URL"
echo "   Server: $SERVER_HOST:$SERVER_PORT"
echo "   gRPC: $GRPC_SERVER_ENABLED (Port: $GRPC_SERVER_PORT)"
echo ""

# Run the API
echo "🔧 Starting API server..."
go run ./cmd/api