#!/bin/bash

# MAAGI Test Token Generator
# Usage: ./scripts/generate-token.sh

echo "Generating test JWT token for MAAGI..."

# Run the token generator
cd "$(dirname "$0")/.." || exit 1
go run cmd/generate-token/main.go

echo ""
echo "You can also save the token to a variable for easier testing:"
echo "export TOKEN=\$(go run cmd/generate-token/main.go | grep 'eyJ' | head -1)"
echo ""
echo "Then use it like:"
echo "curl -X POST \"http://localhost:8080/api/v1/search/properties\" \\"
echo "  -H \"Authorization: Bearer \$TOKEN\" \\"
echo "  -H \"Content-Type: application/json\" \\"
echo "  -d '{\"city\": \"Dakar\", \"limit\": 5}'"