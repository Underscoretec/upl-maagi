#!/bin/bash
set -e

echo "🚀 Quick Development Setup"
echo "========================="

# Start only infrastructure services
echo "📦 Starting infrastructure services..."
podman-compose up -d postgres nats redis

# Wait for PostgreSQL
echo "⏳ Waiting for PostgreSQL..."
while ! podman-compose exec postgres pg_isready -U maagi_user &>/dev/null; do
    sleep 2
done

echo "✅ Infrastructure ready!"
echo ""
echo "🔧 To run the API locally:"
echo "DB_HOST=localhost DB_USER=maagi_user DB_PASSWORD=maagi_password DB_NAME=maagi_db NATS_URL=nats://localhost:4222 go run ./cmd/api"
echo ""
echo "📊 Services available:"
echo "  - PostgreSQL: localhost:5432"
echo "  - NATS: localhost:4222"
echo "  - Redis: localhost:6379"