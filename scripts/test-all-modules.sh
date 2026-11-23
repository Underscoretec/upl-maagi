#!/bin/bash

# MAAGI Module Test Runner
# Runs tests for all modules and generates comprehensive report

set -e

# Configuration
MODULES=("rental" "auth" "property" "financial" "user" "maintenance" "notifications" "tax" "tenant" "search" "reporting" "owner" "files" "audit")
RESULTS_FILE="test-results-$(date +%Y%m%d-%H%M%S).log"
SUMMARY_FILE="test-summary-$(date +%Y%m%d-%H%M%S).txt"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Initialize counters
TOTAL_MODULES=0
PASSED_MODULES=0
FAILED_MODULES=0
BUILD_FAILED_MODULES=0

echo "MAAGI Module Test Results - $(date)" | tee $RESULTS_FILE
echo "========================================" | tee -a $RESULTS_FILE
echo "" | tee -a $RESULTS_FILE

# Function to test a single module
test_module() {
    local module=$1
    echo -e "${YELLOW}Testing module: $module${NC}"
    echo "Testing module: $module" >> $RESULTS_FILE
    echo "------------------------" >> $RESULTS_FILE

    TOTAL_MODULES=$((TOTAL_MODULES + 1))

    # Run tests and capture output
    if timeout 300 go test -v ./internal/modules/$module/... >> $RESULTS_FILE 2>&1; then
        echo -e "✅ ${GREEN}$module: PASSED${NC}"
        echo "✅ PASSED" >> $RESULTS_FILE
        PASSED_MODULES=$((PASSED_MODULES + 1))
        return 0
    else
        local exit_code=$?
        if [ $exit_code -eq 124 ]; then
            echo -e "⏰ ${YELLOW}$module: TIMEOUT (>5min)${NC}"
            echo "⏰ TIMEOUT" >> $RESULTS_FILE
        else
            # Check if it's a build failure or test failure
            if grep -q "build failed" $RESULTS_FILE; then
                echo -e "❌ ${RED}$module: BUILD FAILED${NC}"
                echo "❌ BUILD FAILED" >> $RESULTS_FILE
                BUILD_FAILED_MODULES=$((BUILD_FAILED_MODULES + 1))
            else
                echo -e "❌ ${RED}$module: TESTS FAILED${NC}"
                echo "❌ TESTS FAILED" >> $RESULTS_FILE
                FAILED_MODULES=$((FAILED_MODULES + 1))
            fi
        fi
        return 1
    fi
    echo "" >> $RESULTS_FILE
}

# Function to check module structure
check_module_structure() {
    local module=$1
    local has_integration_setup=false
    local has_tests=false

    # Check for integration test setup
    if [ -f "internal/modules/$module/infrastructure/repositories/integration_test_setup.go" ]; then
        has_integration_setup=true
    fi

    # Check for any test files
    if find "internal/modules/$module" -name "*_test.go" -type f | grep -q .; then
        has_tests=true
    fi

    echo "  Structure: Integration=$has_integration_setup, Tests=$has_tests" >> $RESULTS_FILE
}

# Main execution
echo -e "${YELLOW}Starting comprehensive module testing...${NC}"
echo ""

for module in "${MODULES[@]}"; do
    echo ""

    # Check if module exists
    if [ ! -d "internal/modules/$module" ]; then
        echo -e "⚠️  ${YELLOW}$module: MODULE NOT FOUND${NC}"
        echo "⚠️  MODULE NOT FOUND" >> $RESULTS_FILE
        echo "" >> $RESULTS_FILE
        continue
    fi

    # Check module structure
    check_module_structure $module

    # Test the module
    test_module $module

    echo ""
done

# Generate summary
echo "" | tee -a $RESULTS_FILE
echo "========================================" | tee -a $RESULTS_FILE
echo "SUMMARY" | tee -a $RESULTS_FILE
echo "========================================" | tee -a $RESULTS_FILE
echo "Total Modules Tested: $TOTAL_MODULES" | tee -a $RESULTS_FILE
echo "Passed: $PASSED_MODULES" | tee -a $RESULTS_FILE
echo "Failed Tests: $FAILED_MODULES" | tee -a $RESULTS_FILE
echo "Build Failures: $BUILD_FAILED_MODULES" | tee -a $RESULTS_FILE

# Calculate percentages
if [ $TOTAL_MODULES -gt 0 ]; then
    PASS_RATE=$((PASSED_MODULES * 100 / TOTAL_MODULES))
    echo "Pass Rate: $PASS_RATE%" | tee -a $RESULTS_FILE
fi

echo "" | tee -a $RESULTS_FILE

# Color-coded summary
if [ $PASSED_MODULES -eq $TOTAL_MODULES ]; then
    echo -e "${GREEN}🎉 All modules passed!${NC}"
elif [ $PASSED_MODULES -gt 0 ]; then
    echo -e "${YELLOW}⚠️  Some modules have issues. Check details above.${NC}"
else
    echo -e "${RED}❌ All modules failed. Major issues detected.${NC}"
fi

echo ""
echo "Detailed results saved to: $RESULTS_FILE"

# Create quick summary file
{
    echo "MAAGI Test Summary - $(date)"
    echo "=============================="
    echo "Total: $TOTAL_MODULES | Passed: $PASSED_MODULES | Failed: $FAILED_MODULES | Build Failed: $BUILD_FAILED_MODULES"
    if [ $TOTAL_MODULES -gt 0 ]; then
        echo "Pass Rate: $((PASSED_MODULES * 100 / TOTAL_MODULES))%"
    fi
    echo ""
    echo "Status by Module:"
    for module in "${MODULES[@]}"; do
        if [ ! -d "internal/modules/$module" ]; then
            echo "  $module: NOT FOUND"
        elif grep -A1 "Testing module: $module" $RESULTS_FILE | grep -q "✅ PASSED"; then
            echo "  $module: ✅ PASSED"
        elif grep -A1 "Testing module: $module" $RESULTS_FILE | grep -q "❌ BUILD FAILED"; then
            echo "  $module: ❌ BUILD FAILED"
        elif grep -A1 "Testing module: $module" $RESULTS_FILE | grep -q "❌ TESTS FAILED"; then
            echo "  $module: ❌ TESTS FAILED"
        elif grep -A1 "Testing module: $module" $RESULTS_FILE | grep -q "⏰ TIMEOUT"; then
            echo "  $module: ⏰ TIMEOUT"
        else
            echo "  $module: ❓ UNKNOWN"
        fi
    done
} > $SUMMARY_FILE

echo "Quick summary saved to: $SUMMARY_FILE"

# Exit with appropriate code
if [ $PASSED_MODULES -eq $TOTAL_MODULES ]; then
    exit 0
else
    exit 1
fi