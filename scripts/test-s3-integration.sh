#!/bin/bash

# S3 Integration Test Script
# Tests the complete S3 implementation with Garage

set -e

echo "========================================="
echo "S3 Integration Test Suite"
echo "========================================="
echo ""

# Check if S3 credentials are set
if [ -z "$S3_ACCESS_KEY_ID" ] || [ -z "$S3_SECRET_ACCESS_KEY" ]; then
    echo "❌ Error: S3 credentials not set"
    echo ""
    echo "Please set the following environment variables:"
    echo "  export S3_ACCESS_KEY_ID=..."
    echo "  export S3_SECRET_ACCESS_KEY=..."
    echo "  export S3_ENDPOINT=http://localhost:3902"
    echo "  export S3_REGION=garage"
    echo ""
    exit 1
fi

# Set defaults
export S3_ENDPOINT=${S3_ENDPOINT:-http://localhost:3902}
export S3_REGION=${S3_REGION:-garage}
export S3_USE_SSL=${S3_USE_SSL:-false}
export S3_BUCKET_DOCUMENTS=${S3_BUCKET_DOCUMENTS:-maagi-documents}

echo "Configuration:"
echo "  Endpoint: $S3_ENDPOINT"
echo "  Region: $S3_REGION"
echo "  Bucket: $S3_BUCKET_DOCUMENTS"
echo ""

# Check if Garage is running
echo "Checking Garage connectivity..."
if curl -s -o /dev/null -w "%{http_code}" "$S3_ENDPOINT" | grep -q "200\|403\|404"; then
    echo "✅ Garage is accessible at $S3_ENDPOINT"
else
    echo "❌ Cannot connect to Garage at $S3_ENDPOINT"
    echo "   Make sure Garage is running: podman ps | grep garage"
    exit 1
fi
echo ""

# Run S3 storage integration tests
echo "Running S3 Storage Integration Tests..."
echo "----------------------------------------"
go test -v -timeout=5m \
    -run=TestS3Integration \
    ./internal/modules/files/infrastructure/storage

TEST_EXIT_CODE=$?
echo ""

if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo "✅ S3 Storage tests passed"
else
    echo "❌ S3 Storage tests failed"
fi
echo ""

# Run document generation integration tests
echo "Running Document Generation with S3 Tests..."
echo "---------------------------------------------"
go test -v -timeout=5m \
    -run=TestDocumentGenerationWithS3 \
    ./internal/modules/documents/infrastructure

DOC_TEST_EXIT_CODE=$?
echo ""

if [ $DOC_TEST_EXIT_CODE -eq 0 ]; then
    echo "✅ Document generation tests passed"
else
    echo "❌ Document generation tests failed"
fi
echo ""

# Run migration tool tests (if they exist)
echo "Checking Migration Tool..."
echo "--------------------------"
if [ -f "./bin/file-migrate" ]; then
    echo "✅ Migration tool binary exists"

    # Test dry run
    echo "Testing migration dry run..."
    if ./bin/file-migrate \
        -source-path=./test-data \
        -dest-bucket=$S3_BUCKET_DOCUMENTS \
        -dest-endpoint=$S3_ENDPOINT \
        -dest-region=$S3_REGION \
        -dest-use-ssl=false \
        -dry-run 2>&1 | grep -q "DRY RUN MODE"; then
        echo "✅ Migration dry run works"
    else
        echo "⚠️  Migration dry run had issues (may be normal if no test data)"
    fi
else
    echo "⚠️  Migration tool not built (run: go build -o bin/file-migrate ./cmd/file-migrate)"
fi
echo ""

# Summary
echo "========================================="
echo "Test Summary"
echo "========================================="
echo ""

TOTAL_EXIT_CODE=0

if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo "✅ S3 Storage Integration: PASSED"
else
    echo "❌ S3 Storage Integration: FAILED"
    TOTAL_EXIT_CODE=1
fi

if [ $DOC_TEST_EXIT_CODE -eq 0 ]; then
    echo "✅ Document Generation: PASSED"
else
    echo "❌ Document Generation: FAILED"
    TOTAL_EXIT_CODE=1
fi

echo ""

if [ $TOTAL_EXIT_CODE -eq 0 ]; then
    echo "🎉 All tests passed!"
else
    echo "⚠️  Some tests failed. Check output above for details."
fi

exit $TOTAL_EXIT_CODE
