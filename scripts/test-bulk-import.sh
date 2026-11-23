#!/bin/bash

# MAAGI Bulk Import Quick Test Script
# This script provides a complete testing workflow for the bulk import API

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Configuration - Update these values
API_BASE="${API_BASE:-http://localhost:8080/api/v1}"
JWT_TOKEN="${JWT_TOKEN:-}"

echo -e "${PURPLE}🚀 MAAGI Bulk Import API Quick Test${NC}"
echo -e "${CYAN}API Base: $API_BASE${NC}"

# Check if JWT token is provided
if [[ -z "$JWT_TOKEN" ]]; then
    echo -e "${YELLOW}⚠️ No JWT token provided. Some tests may fail.${NC}"
    echo -e "${CYAN}Set JWT_TOKEN environment variable or export it before running:${NC}"
    echo -e "${BLUE}export JWT_TOKEN=your-actual-jwt-token${NC}"
    echo ""
    read -p "Continue anyway? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
else
    echo -e "${CYAN}Token: ${JWT_TOKEN:0:20}...${NC}"
fi
echo ""

# Check if required tools are installed
check_dependencies() {
    echo -e "${BLUE}📋 Checking dependencies...${NC}"
    
    if ! command -v curl &> /dev/null; then
        echo -e "${RED}❌ cURL is required but not installed${NC}"
        exit 1
    fi
    
    if ! command -v jq &> /dev/null; then
        echo -e "${YELLOW}⚠️ jq is recommended for JSON parsing. Install with: brew install jq${NC}"
        JQ_AVAILABLE=false
    else
        JQ_AVAILABLE=true
    fi
    
    echo -e "${GREEN}✅ Dependencies check complete${NC}"
    echo ""
}

# Function to check API health
check_api_health() {
    echo -e "${BLUE}🏥 Checking API health...${NC}"
    
    if curl -s "$API_BASE/../health" > /dev/null; then
        echo -e "${GREEN}✅ API is healthy${NC}"
    else
        echo -e "${RED}❌ API is not responding at $API_BASE${NC}"
        echo "Please ensure the MAAGI API server is running"
        exit 1
    fi
    echo ""
}

# Function to download templates
download_templates() {
    echo -e "${BLUE}📥 Downloading CSV templates...${NC}"
    
    for template in owners properties renters; do
        echo "Downloading $template template..."
        
        response=$(curl -s -w "%{http_code}" \
            -H "Authorization: Bearer $JWT_TOKEN" \
            "$API_BASE/imports/templates/$template" \
            -o "${template}_template.csv")
        
        if [[ "$response" -eq 200 ]]; then
            echo -e "${GREEN}✅ $template template downloaded${NC}"
        else
            echo -e "${RED}❌ Failed to download $template template (HTTP $response)${NC}"
            if [[ "$response" -eq 401 ]]; then
                echo "Check your JWT token"
            fi
        fi
    done
    echo ""
}

# Function to create test data
create_test_data() {
    echo -e "${BLUE}📝 Creating test data files...${NC}"
    
    # Create owners test data
    cat > owners_test.csv << 'EOF'
first_name,last_name,email,phone,date_of_birth,gender,id_number,nationality,address_street,address_city,address_region,address_country,postal_code,bank_name,bank_account_number,bank_routing_number,bank_account_type,tax_id,notes
John,Doe,john.doe@example.com,+221771234567,1980-01-15,male,1234567890123,Senegal,123 Main St,Dakar,Dakar,Senegal,12000,UBA Senegal,1234567890,001,current,TAX001,Test owner 1
Jane,Smith,jane.smith@example.com,+221771234568,1985-05-20,female,1234567890124,Senegal,456 Oak Ave,Dakar,Dakar,Senegal,12001,SGBS,0987654321,002,savings,TAX002,Test owner 2
Bob,Johnson,bob.johnson@example.com,+221771234569,1975-12-10,male,1234567890125,Senegal,789 Pine Rd,Thiès,Thiès,Senegal,21000,BHS,1122334455,003,current,TAX003,Test owner 3
EOF

    # Create properties test data
    cat > properties_test.csv << 'EOF'
title,description,property_type,property_status,owner_email,address_street,address_city,address_region,address_country,neighborhood,postal_code,latitude,longitude,total_area,living_area,land_area,bedrooms,bathrooms,floors,parking_spaces,year_built,condition,furnishing,purchase_price,purchase_currency,current_value,current_currency
Apartment Dakar 1,Modern 2-bedroom apartment,apartment,available,john.doe@example.com,123 Main St Apt 1,Dakar,Dakar,Senegal,Plateau,12000,14.7167,-17.4677,80.5,75.0,0,2,1,1,1,2020,good,unfurnished,15000000,XOF,16000000,XOF
Villa Thiès,Spacious family villa,house,available,jane.smith@example.com,456 Oak Ave,Thiès,Thiès,Senegal,Centre Ville,21000,14.7886,-16.9269,200.0,180.0,300.0,4,3,2,2,2018,excellent,semi_furnished,45000000,XOF,50000000,XOF
Studio Plateau,Cozy studio in Plateau,apartment,available,bob.johnson@example.com,789 Pine Rd Unit 5,Dakar,Dakar,Senegal,Plateau,12001,14.7167,-17.4677,35.0,32.0,0,1,1,1,0,2019,good,furnished,8000000,XOF,8500000,XOF
EOF

    # Create renters test data
    cat > renters_test.csv << 'EOF'
first_name,last_name,email,phone,date_of_birth,gender,id_number,nationality,address_street,address_city,address_region,address_country,postal_code,emergency_contact_name,emergency_contact_phone,emergency_contact_relationship,employer_name,job_title,monthly_income,monthly_income_currency,credit_score,notes
Alice,Brown,alice.brown@example.com,+221771234570,1990-03-15,female,1234567890126,Senegal,123 Main St Apt 1,Dakar,Dakar,Senegal,12000,Bob Brown,+221771234571,spouse,Tech Corp,Developer,500000,XOF,750,Prospective renter 1
Charlie,Wilson,charlie.wilson@example.com,+221771234572,1988-07-22,male,1234567890127,Senegal,456 Oak Ave,Thiès,Thiès,Senegal,21000,Diana Wilson,+221771234573,spouse,Finance Ltd,Analyst,600000,XOF,800,Prospective renter 2
Eva,Davis,eva.davis@example.com,+221771234574,1992-11-05,female,1234567890128,Senegal,789 Pine Rd Unit 5,Dakar,Dakar,Senegal,12001,Frank Davis,+221771234575,brother,Marketing Inc,Manager,700000,XOF,820,Prospective renter 3
EOF

    echo -e "${GREEN}✅ Test data files created${NC}"
    echo ""
}

# Function to upload and process a file
test_import() {
    local file=$1
    local job_type=$2
    local description=$3
    
    echo -e "${BLUE}📤 Testing $description import...${NC}"
    
    # Upload file and create job
    echo "Creating import job for $file..."
    response=$(curl -s -X POST "$API_BASE/imports/jobs" \
        -H "Authorization: Bearer $JWT_TOKEN" \
        -F "file=@$file" \
        -F "job_type=$job_type" \
        -F "skip_duplicates=true" \
        -F "update_existing=false" \
        -F "validate_only=false" \
        -F "batch_size=10" \
        -F "continue_on_error=true")
    
    if [[ $JQ_AVAILABLE == true ]]; then
        job_id=$(echo "$response" | jq -r '.job.id // .id // empty')
        status=$(echo "$response" | jq -r '.job.status // .status // empty')
        error_msg=$(echo "$response" | jq -r '.error // .message // empty')
    else
        # Fallback without jq
        job_id=$(echo "$response" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
        status="pending"
        error_msg=""
    fi
    
    if [[ "$job_id" != "null" && "$job_id" != "" && "$job_id" != "empty" ]]; then
        echo -e "${GREEN}✅ Job created: $job_id${NC}"
        echo "Status: $status"
        
        # Start processing the job
        echo "Starting job processing..."
        process_response=$(curl -s -X POST "$API_BASE/imports/jobs/$job_id/process" \
            -H "Authorization: Bearer $JWT_TOKEN")
        
        if [[ $JQ_AVAILABLE == true ]]; then
            process_status=$(echo "$process_response" | jq -r '.status // empty')
            process_error=$(echo "$process_response" | jq -r '.error // .message // empty')
        fi
        
        echo -e "${GREEN}✅ Processing started${NC}"
        
        # Monitor progress for a few iterations
        echo "Monitoring progress..."
        for i in {1..10}; do
            sleep 2
            
            progress_response=$(curl -s "$API_BASE/imports/jobs/$job_id" \
                -H "Authorization: Bearer $JWT_TOKEN")
            
            if [[ $JQ_AVAILABLE == true ]]; then
                current_status=$(echo "$progress_response" | jq -r '.job.status // .status // empty')
                processed=$(echo "$progress_response" | jq -r '.job.processed_count // .processed_count // 0')
                total=$(echo "$progress_response" | jq -r '.job.total_records // .total_records // 0')
                success=$(echo "$progress_response" | jq -r '.job.success_count // .success_count // 0')
                errors=$(echo "$progress_response" | jq -r '.job.error_count // .error_count // 0')
                
                echo "Iteration $i: Status=$current_status, Progress=$processed/$total, Success=$success, Errors=$errors"
                
                if [[ "$current_status" == "completed" || "$current_status" == "failed" ]]; then
                    break
                fi
            else
                echo "Iteration $i: Checking progress..."
            fi
        done
        
        # Show final results
        echo -e "${BLUE}📊 Final Results for $description:${NC}"
        if [[ $JQ_AVAILABLE == true ]]; then
            echo "$progress_response" | jq '.'
        else
            echo "$progress_response"
        fi
        
    else
        echo -e "${RED}❌ Failed to create job${NC}"
        if [[ "$error_msg" != "" && "$error_msg" != "null" && "$error_msg" != "empty" ]]; then
            echo "Error: $error_msg"
        fi
        echo "Response: $response"
    fi
    echo ""
}

# Function to list all jobs
list_jobs() {
    echo -e "${BLUE}📋 Listing all import jobs...${NC}"
    
    response=$(curl -s "$API_BASE/imports/jobs" \
        -H "Authorization: Bearer $JWT_TOKEN")
    
    if [[ $JQ_AVAILABLE == true ]]; then
        echo "$response" | jq '.'
    else
        echo "$response"
    fi
    echo ""
}

# Function to validate CSV files only
validate_files() {
    echo -e "${BLUE}🔍 Validating CSV files...${NC}"
    
    for file in owners_test.csv properties_test.csv renters_test.csv; do
        if [[ -f "$file" ]]; then
            job_type=""
            case "$file" in
                owners_*) job_type="owners" ;;
                properties_*) job_type="properties" ;;
                renters_*) job_type="renters" ;;
            esac
            
            echo "Validating $file ($job_type)..."
            
            response=$(curl -s -X POST "$API_BASE/imports/jobs" \
                -H "Authorization: Bearer $JWT_TOKEN" \
                -F "file=@$file" \
                -F "job_type=$job_type" \
                -F "validate_only=true")
            
            if [[ $JQ_AVAILABLE == true ]]; then
                job_id=$(echo "$response" | jq -r '.job.id // .id // empty')
                if [[ "$job_id" != "null" && "$job_id" != "" && "$job_id" != "empty" ]]; then
                    # Start validation
                    curl -s -X POST "$API_BASE/imports/jobs/$job_id/validate" \
                        -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
                    
                    # Wait a moment and get results
                    sleep 2
                    validation_response=$(curl -s "$API_BASE/imports/jobs/$job_id" \
                        -H "Authorization: Bearer $JWT_TOKEN")
                    
                    echo "$validation_response" | jq '.job.summary // .summary // .'
                else
                    echo -e "${RED}❌ Validation failed for $file${NC}"
                    echo "$response"
                fi
            else
                echo "$response"
            fi
        fi
    done
    echo ""
}
        echo "Monitoring progress..."
        for i in {1..30}; do
            sleep 2
            
            status_response=$(curl -s "$API_BASE/imports/jobs/$job_id" \
                -H "Authorization: Bearer $JWT_TOKEN")
            
            if [[ $JQ_AVAILABLE == true ]]; then
                current_status=$(echo "$status_response" | jq -r '.status')
                progress=$(echo "$status_response" | jq -r '.progress // 0')
                processed=$(echo "$status_response" | jq -r '.processed_count // 0')
                success=$(echo "$status_response" | jq -r '.success_count // 0')
                errors=$(echo "$status_response" | jq -r '.error_count // 0')
                
                echo "Status: $current_status | Progress: $progress% | Processed: $processed | Success: $success | Errors: $errors"
            else
                # Fallback without jq
                current_status=$(echo "$status_response" | grep -o '"status":"[^"]*"' | cut -d'"' -f4)
                echo "Status: $current_status"
            fi
            
            if [[ "$current_status" == "completed" ]]; then
                echo -e "${GREEN}✅ $description import completed successfully!${NC}"
                
                if [[ $JQ_AVAILABLE == true ]]; then
                    echo "Final stats: $success successful, $errors errors"
                fi
                break
            elif [[ "$current_status" == "failed" ]]; then
                echo -e "${RED}❌ $description import failed${NC}"
                
                if [[ $JQ_AVAILABLE == true ]]; then
                    echo "$status_response" | jq '.error_summary'
                fi
                break
            fi
        done
        
        # Store job ID for later reference
        eval "${job_type}_JOB_ID=$job_id"
        
    else
        echo -e "${RED}❌ Failed to create $description job${NC}"
        echo "Response: $response"
    fi
    
    echo ""
}

# Function to list all jobs
list_jobs() {
    echo -e "${BLUE}📊 Listing recent import jobs...${NC}"
    
    response=$(curl -s "$API_BASE/imports/jobs?limit=10" \
        -H "Authorization: Bearer $JWT_TOKEN")
    
    if [[ $JQ_AVAILABLE == true ]]; then
        echo "$response" | jq '{
            total: .total,
            jobs: [.jobs[] | {
                job_type: .job_type,
                status: .status,
                file_name: .file_name,
                success_count: .success_count,
                error_count: .error_count,
                created_at: .created_at
            }]
        }'
    else
        echo "Raw response (install jq for better formatting):"
        echo "$response"
    fi
    
    echo ""
}

# Function to test WebSocket (basic check)
test_websocket() {
    echo -e "${BLUE}🔌 Testing WebSocket connectivity...${NC}"
    
    if command -v wscat &> /dev/null; then
        echo "WebSocket testing tool (wscat) available"
        echo "To test WebSocket progress updates, run:"
        echo "wscat -c \"ws://localhost:8080/v1/imports/progress/JOB_ID\" -H \"Authorization: Bearer $JWT_TOKEN\""
    else
        echo -e "${YELLOW}⚠️ wscat not installed. Install with: npm install -g wscat${NC}"
        echo "WebSocket endpoint: ws://localhost:8080/v1/imports/progress/{job_id}"
    fi
    
    echo ""
}

# Function to cleanup test files
cleanup() {
    echo -e "${BLUE}🧹 Cleaning up test files...${NC}"
    
    rm -f owners_test.csv properties_test.csv renters_test.csv
    rm -f owners_template.csv properties_template.csv renters_template.csv
    
    echo -e "${GREEN}✅ Cleanup complete${NC}"
}

# Function to display usage instructions
show_usage() {
    echo -e "${YELLOW}📖 Usage Instructions:${NC}"
    echo ""
    echo "Environment Variables:"
    echo "  API_BASE    - API base URL (default: http://localhost:8080/v1)"
    echo "  JWT_TOKEN   - Your JWT authentication token"
    echo ""
    echo "Examples:"
    echo "  export API_BASE=\"https://staging-api.maagi.sn/v1\""
    echo "  export JWT_TOKEN=\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...\""
    echo "  ./quick-test.sh"
    echo ""
    echo "Manual cURL Examples:"
    echo "  # Download template"
    echo "  curl -H \"Authorization: Bearer \$JWT_TOKEN\" \\"
    echo "       \"\$API_BASE/imports/templates/owners\" -o owners_template.csv"
    echo ""
    echo "  # Create import job"
    echo "  curl -X POST \"\$API_BASE/imports/jobs\" \\"
    echo "       -H \"Authorization: Bearer \$JWT_TOKEN\" \\"
    echo "       -F \"file=@owners_test.csv\" \\"
    echo "       -F \"job_type=owners\" \\"
    echo "       -F \"skip_duplicates=true\""
    echo ""
}

# Main execution
main() {
    # Check for help flag
    if [[ "$1" == "--help" || "$1" == "-h" ]]; then
        show_usage
        exit 0
    fi
    
    # Validate token
    if [[ "$JWT_TOKEN" == "your-jwt-token-here" ]]; then
        echo -e "${RED}❌ Please set your JWT_TOKEN environment variable${NC}"
        echo "Example: export JWT_TOKEN=\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...\""
        exit 1
    fi
    
    check_dependencies
    check_api_health
    download_templates
    create_test_data
    
    # Test imports in order (owners first, then properties, then renters)
    test_import "owners_test.csv" "owners" "Owners"
    test_import "properties_test.csv" "properties" "Properties"
    test_import "renters_test.csv" "renters" "Renters"
    
    list_jobs
    test_websocket
    
    echo -e "${GREEN}🎉 Quick test completed successfully!${NC}"
    echo ""
    echo -e "${BLUE}Next Steps:${NC}"
    echo "1. Check the WebSocket progress monitoring"
    echo "2. Import the Postman collection for detailed testing"
    echo "3. Test with larger CSV files"
    echo "4. Test error scenarios with invalid data"
    echo ""
    
    # Ask if user wants to cleanup
    read -p "Clean up test files? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        cleanup
    fi
}

# Handle script interruption
trap 'echo -e "\n${YELLOW}⚠️ Script interrupted${NC}"; cleanup; exit 1' INT

# Run main function
main "$@"