#!/bin/bash

# Script to generate API traffic for gRPC metrics testing
# This will make various API calls to trigger the gRPC bridge

echo "🚀 Generating API traffic to populate gRPC metrics..."

BASE_URL="http://localhost:8080"

# Function to make API calls with error handling
make_request() {
    local method=$1
    local endpoint=$2
    local data=${3:-""}
    
    echo "  → $method $endpoint"
    if [ -n "$data" ]; then
        curl -s -X "$method" "$BASE_URL$endpoint" \
             -H "Content-Type: application/json" \
             -d "$data" > /dev/null
    else
        curl -s -X "$method" "$BASE_URL$endpoint" > /dev/null
    fi
}

echo "📋 Making property API calls (will trigger gRPC bridge)..."

# Generate some property-related traffic
for i in {1..3}; do
    echo "  Round $i:"
    
    # List properties (should go through bridge)
    make_request "GET" "/api/v1/properties"
    
    # Try to get a specific property (will fail but generate metrics)
    make_request "GET" "/api/v1/properties/123e4567-e89b-12d3-a456-426614174000"
    
    # Try to create property (will fail but generate metrics) 
    make_request "POST" "/api/v1/properties" '{"name":"Test Property","type":"residential"}'
    
    sleep 1
done

echo "🔍 Making auth API calls..."

# Generate some auth-related traffic  
for i in {1..2}; do
    echo "  Auth round $i:"
    
    # Login attempts (will fail but generate metrics)
    make_request "POST" "/api/v1/auth/login" '{"email":"test@example.com","password":"testpass"}'
    
    sleep 1
done

echo "📊 Checking generated metrics..."
sleep 2

# Check if metrics were generated
echo ""
echo "=== Current gRPC Metrics ==="
curl -s http://localhost:8080/metrics | grep -E "grpc_|bridge_" | head -10

echo ""
echo "✅ Traffic generation complete!"
echo "📈 Check the Grafana dashboard at: http://localhost:3001"
echo "🔍 Direct metrics at: http://localhost:8080/metrics"