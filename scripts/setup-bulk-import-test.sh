#!/bin/bash

# Quick setup script for testing bulk import API
# This script helps you get started with testing the bulk import functionality

echo "🔧 MAAGI Bulk Import Test Setup"
echo ""

# Check if the main script exists
if [ ! -f "./test-bulk-import.sh" ]; then
    echo "❌ test-bulk-import.sh not found in current directory"
    echo "Please run this from the scripts directory"
    exit 1
fi

# Make the main script executable
chmod +x ./test-bulk-import.sh

echo "📋 Available test options:"
echo ""
echo "1. Full test suite:           ./test-bulk-import.sh"
echo "2. Check health only:         ./test-bulk-import.sh --check-only"
echo "3. Download templates:        ./test-bulk-import.sh --templates"
echo "4. Validate CSV only:         ./test-bulk-import.sh --validate"
echo "5. Create test data only:     ./test-bulk-import.sh --data-only"
echo "6. List existing jobs:        ./test-bulk-import.sh --list"
echo "7. Cleanup test files:        ./test-bulk-import.sh --cleanup"
echo "8. Show help:                 ./test-bulk-import.sh --help"
echo ""

echo "🚨 Important Notes:"
echo ""
echo "1. Set your JWT token before running tests:"
echo "   export JWT_TOKEN=\"your-actual-jwt-token-here\""
echo ""
echo "2. If using a different API URL:"
echo "   export API_BASE=\"https://your-api.com/api/v1\""
echo ""
echo "3. Make sure the MAAGI API server is running on port 8080 (default)"
echo ""

echo "🧪 Quick start example:"
echo ""
echo "# Set your JWT token (replace with real token)"
echo "export JWT_TOKEN=\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...\""
echo ""
echo "# Run health check first"
echo "./test-bulk-import.sh --check-only"
echo ""
echo "# Create and validate test data"
echo "./test-bulk-import.sh --validate"
echo ""
echo "# Run full test suite"
echo "./test-bulk-import.sh"
echo ""

echo "✅ Setup complete! You can now run the bulk import tests."