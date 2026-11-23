#!/bin/bash
# TestContainer Integration Validation Script
# This script validates all TestContainer implementations across MAAGI modules

set -e  # Exit on any error

echo "🧪 MAAGI TestContainer Integration Validation"
echo "=============================================="
echo "Testing all modules with TestContainer integration..."
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Track results
TOTAL_MODULES=0
PASSED_MODULES=0
FAILED_MODULES=()

# Function to run module tests
test_module() {
    local module_name=$1
    local test_path=$2
    local test_pattern=$3

    echo -e "${YELLOW}Testing ${module_name} module...${NC}"
    TOTAL_MODULES=$((TOTAL_MODULES + 1))

    if go test -v "$test_path" -run "$test_pattern" 2>/dev/null | grep -q "PASS"; then
        echo -e "${GREEN}✅ ${module_name}: TestContainer integration PASSED${NC}"
        PASSED_MODULES=$((PASSED_MODULES + 1))
    else
        echo -e "${RED}❌ ${module_name}: TestContainer integration FAILED${NC}"
        FAILED_MODULES+=("$module_name")
    fi
    echo ""
}

echo "Starting TestContainer validation..."
echo ""

# Test each module with TestContainer integration
test_module "Rental" "./internal/modules/rental/infrastructure/repositories/" "TestRentalRepositoryIntegrationTestSuite"
test_module "Auth" "./internal/modules/auth/infrastructure/repositories/" "TestAuthRepositoryIntegrationTestSuite"
test_module "Property" "./internal/modules/property/infrastructure/repositories/" "TestPropertyRepositoryIntegrationTestSuite"
test_module "User" "./internal/modules/user/infrastructure/repositories/" "TestUserRepositoryIntegrationTestSuite"

# Print summary
echo "=============================================="
echo "🔍 VALIDATION SUMMARY"
echo "=============================================="
echo -e "Total Modules Tested: ${TOTAL_MODULES}"
echo -e "Modules Passed: ${GREEN}${PASSED_MODULES}${NC}"
echo -e "Modules Failed: ${RED}$((TOTAL_MODULES - PASSED_MODULES))${NC}"

if [ ${#FAILED_MODULES[@]} -gt 0 ]; then
    echo ""
    echo -e "${RED}Failed Modules:${NC}"
    for module in "${FAILED_MODULES[@]}"; do
        echo -e "  - ${RED}${module}${NC}"
    done
fi

echo ""

# Final result
if [ $PASSED_MODULES -eq $TOTAL_MODULES ]; then
    echo -e "${GREEN}🎉 ALL TESTCONTAINER INTEGRATIONS VALIDATED SUCCESSFULLY!${NC}"
    echo -e "${GREEN}✅ 100% Success Rate (${PASSED_MODULES}/${TOTAL_MODULES})${NC}"
    exit 0
else
    echo -e "${RED}⚠️ Some TestContainer integrations failed validation${NC}"
    echo -e "${RED}Success Rate: $((PASSED_MODULES * 100 / TOTAL_MODULES))% (${PASSED_MODULES}/${TOTAL_MODULES})${NC}"
    exit 1
fi