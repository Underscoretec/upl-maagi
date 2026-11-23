#!/bin/bash

# Run Swagger UI with the OpenAPI YAML file
# This allows you to test the API endpoints directly

set -e

echo "🚀 Starting Swagger UI with OpenAPI spec..."
echo "============================================"

# Check if the OpenAPI file exists
OPENAPI_FILE="docs/api/openapi.yaml"
if [ ! -f "$OPENAPI_FILE" ]; then
    echo "❌ Error: $OPENAPI_FILE not found"
    exit 1
fi

echo "📄 Using OpenAPI file: $OPENAPI_FILE"
echo ""

# Option 1: Using Docker (recommended)
if command -v docker &> /dev/null; then
    echo "🐳 Running Swagger UI with Docker..."
    echo ""
    echo "📚 Swagger UI will be available at: http://localhost:8081"
    echo "📝 Press Ctrl+C to stop"
    echo ""
    
    docker run -d \
        --name swagger-ui \
        -p 8081:8080 \
        -e SWAGGER_JSON=/openapi.yaml \
        -v "$(pwd)/$OPENAPI_FILE:/openapi.yaml:ro" \
        swaggerapi/swagger-ui
    
    echo "✅ Swagger UI started!"
    echo "🌐 Open http://localhost:8081 in your browser"
    echo ""
    echo "To stop: docker stop swagger-ui && docker rm swagger-ui"
    
# Option 2: Using npx (if Docker not available)
elif command -v npx &> /dev/null; then
    echo "📦 Running Swagger UI with npx..."
    echo ""
    echo "📚 Swagger UI will be available at: http://localhost:8081"
    echo "📝 Press Ctrl+C to stop"
    echo ""
    
    npx -y swagger-ui-watcher "$OPENAPI_FILE" --port 8081
    
else
    echo "❌ Error: Neither Docker nor npx is available"
    echo ""
    echo "Please install one of:"
    echo "  - Docker: https://docs.docker.com/get-docker/"
    echo "  - Node.js (for npx): https://nodejs.org/"
    exit 1
fi


