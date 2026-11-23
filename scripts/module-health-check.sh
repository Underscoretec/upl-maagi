#!/bin/bash

# MAAGI Module Health Check
# Analyzes each module for TestContainer readiness and integration patterns

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

MODULES=("rental" "auth" "property" "financial" "user" "maintenance" "notifications" "tax" "tenant" "search" "reporting" "owner" "files" "audit")

echo -e "${BLUE}MAAGI Module Health Check - $(date)${NC}"
echo "=============================================="
echo ""

# Function to check module integration readiness
check_module_integration() {
    local module=$1
    local score=0
    local max_score=10

    echo -e "${YELLOW}Analyzing module: $module${NC}"

    # Check if module directory exists
    if [ ! -d "internal/modules/$module" ]; then
        echo -e "  ❌ ${RED}Module directory not found${NC}"
        return
    fi

    # 1. Check for integration test setup file
    local setup_file="internal/modules/$module/infrastructure/repositories/integration_test_setup.go"
    if [ -f "$setup_file" ]; then
        echo -e "  ✅ Integration test setup: ${GREEN}Found${NC}"
        score=$((score + 2))

        # Check for schema creation
        if grep -q "CREATE SCHEMA" "$setup_file"; then
            echo -e "     ✅ Schema creation: ${GREEN}Implemented${NC}"
            score=$((score + 1))
        else
            echo -e "     ❌ Schema creation: ${RED}Missing${NC}"
        fi

        # Check for AutoMigrate
        if grep -q "AutoMigrate" "$setup_file"; then
            echo -e "     ✅ AutoMigrate: ${GREEN}Implemented${NC}"
            score=$((score + 1))
        else
            echo -e "     ❌ AutoMigrate: ${RED}Missing${NC}"
        fi

        # Check for TestContainer imports
        if grep -q "testcontainers-go" "$setup_file"; then
            echo -e "     ✅ TestContainers: ${GREEN}Imported${NC}"
            score=$((score + 1))
        else
            echo -e "     ❌ TestContainers: ${RED}Not imported${NC}"
        fi

        # Check for cleanup methods
        if grep -q "CleanupTestDatabase\|TeardownTestDatabase" "$setup_file"; then
            echo -e "     ✅ Cleanup methods: ${GREEN}Found${NC}"
            score=$((score + 1))
        else
            echo -e "     ❌ Cleanup methods: ${RED}Missing${NC}"
        fi
    else
        echo -e "  ❌ Integration test setup: ${RED}Not found${NC}"
    fi

    # 2. Check for repository integration tests
    local repo_tests=$(find "internal/modules/$module" -name "*repository*integration*test.go" -type f 2>/dev/null | wc -l)
    if [ $repo_tests -gt 0 ]; then
        echo -e "  ✅ Repository integration tests: ${GREEN}$repo_tests found${NC}"
        score=$((score + 1))
    else
        echo -e "  ❌ Repository integration tests: ${RED}None found${NC}"
    fi

    # 3. Check for any test files
    local test_files=$(find "internal/modules/$module" -name "*_test.go" -type f 2>/dev/null | wc -l)
    if [ $test_files -gt 0 ]; then
        echo -e "  ✅ Test files: ${GREEN}$test_files found${NC}"
        score=$((score + 1))
    else
        echo -e "  ❌ Test files: ${RED}None found${NC}"
    fi

    # 4. Check for domain models
    local domain_files=$(find "internal/modules/$module/domain" -name "*.go" -type f 2>/dev/null | wc -l)
    if [ $domain_files -gt 0 ]; then
        echo -e "  ✅ Domain models: ${GREEN}$domain_files found${NC}"
        score=$((score + 1))
    else
        echo -e "  ❌ Domain models: ${RED}None found${NC}"
    fi

    # 5. Check for integration test directory
    if [ -d "internal/modules/$module/integration_tests" ]; then
        echo -e "  ✅ Integration test directory: ${GREEN}Exists${NC}"
        score=$((score + 1))

        # Count integration test files
        local integration_tests=$(find "internal/modules/$module/integration_tests" -name "*_test.go" -type f 2>/dev/null | wc -l)
        if [ $integration_tests -gt 0 ]; then
            echo -e "     ✅ Integration test files: ${GREEN}$integration_tests found${NC}"
        else
            echo -e "     ❌ Integration test files: ${RED}None found${NC}"
        fi
    else
        echo -e "  ❌ Integration test directory: ${RED}Missing${NC}"
    fi

    # Calculate health score
    local health_percentage=$((score * 100 / max_score))
    local health_status=""

    if [ $health_percentage -ge 80 ]; then
        health_status="${GREEN}EXCELLENT${NC}"
    elif [ $health_percentage -ge 60 ]; then
        health_status="${YELLOW}GOOD${NC}"
    elif [ $health_percentage -ge 40 ]; then
        health_status="${YELLOW}NEEDS WORK${NC}"
    else
        health_status="${RED}CRITICAL${NC}"
    fi

    echo -e "  📊 Health Score: $score/$max_score ($health_percentage%) - $health_status"
    echo ""

    return $score
}

# Function to analyze build issues
check_build_issues() {
    local module=$1
    echo -e "${BLUE}Build Analysis: $module${NC}"

    # Try to compile the module
    if go build ./internal/modules/$module/... >/dev/null 2>build_errors.tmp; then
        echo -e "  ✅ ${GREEN}Compiles successfully${NC}"
        rm -f build_errors.tmp
        return 0
    else
        echo -e "  ❌ ${RED}Build failures detected:${NC}"
        # Show first few build errors
        head -10 build_errors.tmp | sed 's/^/     /'
        rm -f build_errors.tmp
        return 1
    fi
}

# Function to suggest fixes based on rental module template
suggest_fixes() {
    local module=$1
    local health_score=$2

    if [ $health_score -lt 6 ]; then
        echo -e "${BLUE}💡 Suggested fixes for $module:${NC}"

        if [ ! -f "internal/modules/$module/infrastructure/repositories/integration_test_setup.go" ]; then
            echo "  1. Copy integration test setup from rental module:"
            echo "     cp internal/modules/rental/infrastructure/repositories/integration_test_setup.go \\"
            echo "        internal/modules/$module/infrastructure/repositories/"
            echo "     - Update schema name from 'rental' to '$module'"
            echo "     - Update domain model imports"
            echo "     - Update AutoMigrate call with $module entities"
        fi

        if [ ! -d "internal/modules/$module/integration_tests" ]; then
            echo "  2. Create integration tests directory:"
            echo "     mkdir -p internal/modules/$module/integration_tests"
        fi

        echo "  3. Follow rental module pattern:"
        echo "     - Create BaseIntegrationTestSuite embedding"
        echo "     - Implement schema creation"
        echo "     - Add proper cleanup methods"
        echo "     - Use TestContainers for real database testing"
        echo ""
    fi
}

# Main execution
total_score=0
module_count=0
excellent_modules=0
good_modules=0
needs_work_modules=0
critical_modules=0

for module in "${MODULES[@]}"; do
    module_count=$((module_count + 1))
    score=$(check_module_integration $module)
    total_score=$((total_score + score))

    # Check build issues
    check_build_issues $module
    echo ""

    # Suggest fixes if needed
    suggest_fixes $module $score

    # Categorize modules
    local health_percentage=$((score * 100 / 10))
    if [ $health_percentage -ge 80 ]; then
        excellent_modules=$((excellent_modules + 1))
    elif [ $health_percentage -ge 60 ]; then
        good_modules=$((good_modules + 1))
    elif [ $health_percentage -ge 40 ]; then
        needs_work_modules=$((needs_work_modules + 1))
    else
        critical_modules=$((critical_modules + 1))
    fi

    echo "=============================================="
    echo ""
done

# Overall summary
echo -e "${BLUE}OVERALL HEALTH SUMMARY${NC}"
echo "=============================================="
echo "Total modules analyzed: $module_count"
echo ""
echo "Health Distribution:"
echo -e "  🌟 Excellent (80-100%): ${GREEN}$excellent_modules modules${NC}"
echo -e "  👍 Good (60-79%):      ${YELLOW}$good_modules modules${NC}"
echo -e "  ⚠️  Needs Work (40-59%): ${YELLOW}$needs_work_modules modules${NC}"
echo -e "  🚨 Critical (0-39%):   ${RED}$critical_modules modules${NC}"
echo ""

if [ $module_count -gt 0 ]; then
    overall_health=$((total_score * 100 / (module_count * 10)))
    echo "Overall System Health: $overall_health%"

    if [ $overall_health -ge 70 ]; then
        echo -e "${GREEN}✅ System is in good health${NC}"
    elif [ $overall_health -ge 50 ]; then
        echo -e "${YELLOW}⚠️  System needs attention${NC}"
    else
        echo -e "${RED}🚨 System requires immediate attention${NC}"
    fi
fi

echo ""
echo -e "${BLUE}RECOMMENDED ACTIONS:${NC}"
echo "1. Use rental module as template for TestContainer setup"
echo "2. Focus on critical modules first"
echo "3. Run './scripts/test-all-modules.sh' after fixes"
echo "4. Implement shared BaseIntegrationTestSuite"

# Generate health report file
HEALTH_REPORT="module-health-report-$(date +%Y%m%d-%H%M%S).txt"
{
    echo "MAAGI Module Health Report - $(date)"
    echo "===================================="
    echo "Overall Health: $overall_health%"
    echo ""
    echo "Module Breakdown:"
    for module in "${MODULES[@]}"; do
        # Re-run health check quietly and extract score
        if [ -d "internal/modules/$module" ]; then
            score=$(check_module_integration $module 2>/dev/null | grep "Health Score:" | sed 's/.*Health Score: \([0-9]*\)\/10.*/\1/' || echo "0")
            health_percent=$((score * 10))
            echo "  $module: $health_percent% ($score/10)"
        else
            echo "  $module: NOT FOUND"
        fi
    done
} > $HEALTH_REPORT

echo ""
echo "Detailed health report saved to: $HEALTH_REPORT"