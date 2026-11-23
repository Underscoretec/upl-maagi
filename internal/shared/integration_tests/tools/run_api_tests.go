package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// APIEndpoint represents an API endpoint to test
type APIEndpoint struct {
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	Description string            `json:"description"`
	Module      string            `json:"module"`
	RequiresAuth bool             `json:"requires_auth"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// TestResult represents the result of testing an API endpoint
type TestResult struct {
	Endpoint    APIEndpoint `json:"endpoint"`
	StatusCode  int         `json:"status_code"`
	Success     bool        `json:"success"`
	Error       string      `json:"error,omitempty"`
	ResponseTime time.Duration `json:"response_time"`
}

// APITestRunner runs comprehensive API tests
type APITestRunner struct {
	BaseURL string
	Client  *http.Client
	Token   string
}

// NewAPITestRunner creates a new API test runner
func NewAPITestRunner(baseURL string) *APITestRunner {
	return &APITestRunner{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetAllAPIEndpoints returns all API endpoints to test
func (runner *APITestRunner) GetAllAPIEndpoints() []APIEndpoint {
	return []APIEndpoint{
		// Health endpoints
		{"GET", "/health", "Main health check", "system", false, nil},
		{"GET", "/health/db", "Database health check", "system", false, nil},

		// Auth endpoints
		{"POST", "/api/v1/auth/login", "User authentication", "auth", false, nil},
		{"POST", "/api/v1/auth/refresh", "Refresh JWT token", "auth", false, nil},
		{"POST", "/api/v1/auth/logout", "User logout", "auth", true, nil},
		{"GET", "/api/v1/users/profile", "Get user profile", "auth", true, nil},
		{"PUT", "/api/v1/users/profile", "Update user profile", "auth", true, nil},

		// Property endpoints
		{"GET", "/api/v1/properties", "List properties", "property", true, nil},
		{"POST", "/api/v1/properties", "Create property", "property", true, nil},
		{"GET", "/api/v1/properties/test-id", "Get property details", "property", true, nil},
		{"PUT", "/api/v1/properties/test-id", "Update property", "property", true, nil},
		{"DELETE", "/api/v1/properties/test-id", "Delete property", "property", true, nil},
		{"POST", "/api/v1/properties/search", "Search properties", "property", true, nil},
		{"PATCH", "/api/v1/properties/test-id/status", "Change property status", "property", true, nil},
		
		// Property listings
		{"GET", "/api/v1/listings/sales", "List sales listings", "property", true, nil},
		{"POST", "/api/v1/listings/sales", "Create sales listing", "property", true, nil},
		{"GET", "/api/v1/listings/rentals", "List rental listings", "property", true, nil},
		{"POST", "/api/v1/listings/rentals", "Create rental listing", "property", true, nil},
		
		// Property viewings
		{"POST", "/api/v1/viewings", "Schedule property viewing", "property", true, nil},
		{"GET", "/api/v1/viewings/test-id", "Get viewing details", "property", true, nil},

		// Financial endpoints
		{"GET", "/api/v1/invoices", "List invoices", "financial", true, nil},
		{"POST", "/api/v1/invoices", "Create invoice", "financial", true, nil},
		{"GET", "/api/v1/invoices/test-id", "Get invoice details", "financial", true, nil},
		{"GET", "/api/v1/invoices/stats", "Get invoice statistics", "financial", true, nil},
		
		{"GET", "/api/v1/payments", "List payments", "financial", true, nil},
		{"POST", "/api/v1/payments", "Initiate payment", "financial", true, nil},
		{"GET", "/api/v1/payments/stats", "Get payment statistics", "financial", true, nil},
		
		{"GET", "/api/v1/revenue/stats", "Get revenue statistics", "financial", true, nil},
		{"GET", "/api/v1/reporting/financial-summary", "Get financial summary", "financial", true, nil},

		// Rental endpoints
		{"GET", "/api/v1/rental/leases", "List leases", "rental", true, nil},
		{"POST", "/api/v1/rental/leases", "Create lease", "rental", true, nil},
		{"GET", "/api/v1/rental/leases/test-id", "Get lease details", "rental", true, nil},
		{"PATCH", "/api/v1/rental/leases/test-id", "Update lease (partial)", "rental", true, nil},
		{"GET", "/api/v1/rental/leases/active", "Get active leases", "rental", true, nil},
		{"GET", "/api/v1/rental/leases/expiring", "Get expiring leases", "rental", true, nil},
		
		{"GET", "/api/v1/rental/payments", "List rental payments", "rental", true, nil},
		{"POST", "/api/v1/rental/payments", "Create rental payment", "rental", true, nil},
		{"GET", "/api/v1/rental/payments/overdue", "Get overdue payments", "rental", true, nil},
		{"GET", "/api/v1/rental/payments/pending", "Get pending payments", "rental", true, nil},
		
		{"GET", "/api/v1/rental/renter-profiles", "List renter profiles", "rental", true, nil},
		{"POST", "/api/v1/rental/renter-profiles", "Create renter profile", "rental", true, nil},
		{"GET", "/api/v1/rental/tenant-profiles/pending-verification", "Get pending verifications", "rental", true, nil},

		// Maintenance endpoints
		{"GET", "/api/v1/maintenance/requests", "List maintenance requests", "maintenance", true, nil},
		{"POST", "/api/v1/maintenance/requests", "Create maintenance request", "maintenance", true, nil},
		{"GET", "/api/v1/maintenance/requests/test-id", "Get maintenance request", "maintenance", true, nil},
		{"GET", "/api/v1/maintenance/requests/emergency", "Get emergency requests", "maintenance", true, nil},
		{"GET", "/api/v1/maintenance/requests/overdue", "Get overdue requests", "maintenance", true, nil},
		
		{"GET", "/api/v1/maintenance/work-orders", "List work orders", "maintenance", true, nil},
		{"POST", "/api/v1/maintenance/work-orders", "Create work order", "maintenance", true, nil},
		{"GET", "/api/v1/maintenance/work-orders/overdue", "Get overdue work orders", "maintenance", true, nil},
		
		{"GET", "/api/v1/maintenance/contractors", "List contractors", "maintenance", true, nil},
		{"POST", "/api/v1/maintenance/contractors", "Create contractor", "maintenance", true, nil},
		{"GET", "/api/v1/maintenance/contractors/available", "Find available contractors", "maintenance", true, nil},
		
		{"GET", "/api/v1/maintenance/analytics", "Get maintenance analytics", "maintenance", true, nil},
		{"GET", "/api/v1/maintenance/dashboard", "Get maintenance dashboard", "maintenance", true, nil},

		// Tax endpoints
		{"GET", "/api/v1/tax/accounts", "List tax accounts", "tax", true, nil},
		{"POST", "/api/v1/tax/accounts", "Create tax account", "tax", true, nil},
		{"GET", "/api/v1/tax/accounts/test-id", "Get tax account", "tax", true, nil},
		
		{"GET", "/api/v1/tax/declarations", "List tax declarations", "tax", true, nil},
		{"POST", "/api/v1/tax/declarations", "Create tax declaration", "tax", true, nil},
		{"GET", "/api/v1/tax/declarations/pending", "Get pending declarations", "tax", true, nil},
		{"GET", "/api/v1/tax/declarations/overdue", "Get overdue declarations", "tax", true, nil},
		
		{"GET", "/api/v1/tax/payments", "List tax payments", "tax", true, nil},
		{"POST", "/api/v1/tax/payments", "Create tax payment", "tax", true, nil},
		{"GET", "/api/v1/tax/payments/pending", "Get pending tax payments", "tax", true, nil},
		
		{"GET", "/api/v1/tax/compliance/status", "Get compliance status", "tax", true, nil},
		{"GET", "/api/v1/tax/compliance/notices", "List tax notices", "tax", true, nil},
		{"GET", "/api/v1/tax/compliance/alerts", "Get compliance alerts", "tax", true, nil},

		// Public tax endpoints (no auth required)
		{"GET", "/api/v1/public/tax/rates/SN", "Get public tax rates", "tax", false, nil},
		{"GET", "/api/v1/public/tax/deadlines/SN", "Get tax deadlines", "tax", false, nil},
		{"GET", "/api/v1/public/tax/forms/SN", "Get tax forms", "tax", false, nil},
		{"GET", "/api/v1/public/tax/faqs", "Get tax FAQs", "tax", false, nil},

		// Reporting endpoints
		{"GET", "/api/v1/reports", "List reports", "reporting", true, nil},
		{"POST", "/api/v1/reports", "Create report", "reporting", true, nil},
		{"GET", "/api/v1/reports/test-id", "Get report details", "reporting", true, nil},
		{"POST", "/api/v1/reports/test-id/execute", "Execute report", "reporting", true, nil},
		{"GET", "/api/v1/reports/templates", "Get report templates", "reporting", true, nil},
		
		{"GET", "/api/v1/dashboards", "List dashboards", "reporting", true, nil},
		{"POST", "/api/v1/dashboards", "Create dashboard", "reporting", true, nil},
		{"GET", "/api/v1/dashboards/test-id", "Get dashboard", "reporting", true, nil},
		{"GET", "/api/v1/dashboards/test-id/data", "Get dashboard data", "reporting", true, nil},
		
		{"GET", "/api/v1/analytics/properties/overview", "Property analytics overview", "reporting", true, nil},
		{"GET", "/api/v1/analytics/financial/overview", "Financial analytics overview", "reporting", true, nil},
		{"GET", "/api/v1/analytics/tenants/overview", "Tenant analytics overview", "reporting", true, nil},
		{"GET", "/api/v1/analytics/maintenance/overview", "Maintenance analytics overview", "reporting", true, nil},
		{"GET", "/api/v1/analytics/market/overview", "Market analytics overview", "reporting", true, nil},

		// Tenant endpoints
		{"GET", "/api/v1/tenants", "List tenants", "tenant", true, nil},
		{"POST", "/api/v1/tenants", "Create tenant", "tenant", true, nil},
		{"GET", "/api/v1/tenants/test-id", "Get tenant details", "tenant", true, nil},
		{"PUT", "/api/v1/tenants/test-id", "Update tenant", "tenant", true, nil},
	}
}

// TestEndpoint tests a single API endpoint
func (runner *APITestRunner) TestEndpoint(endpoint APIEndpoint) TestResult {
	start := time.Now()
	
	// Create request
	req, err := http.NewRequest(endpoint.Method, runner.BaseURL+endpoint.Path, nil)
	if err != nil {
		return TestResult{
			Endpoint:     endpoint,
			Success:      false,
			Error:        fmt.Sprintf("Failed to create request: %v", err),
			ResponseTime: time.Since(start),
		}
	}
	
	// Add headers
	req.Header.Set("Content-Type", "application/json")
	if endpoint.Headers != nil {
		for key, value := range endpoint.Headers {
			req.Header.Set(key, value)
		}
	}
	
	// Add auth token for endpoints that require authentication
	if endpoint.RequiresAuth && runner.Token != "" {
		req.Header.Set("Authorization", "Bearer "+runner.Token)
	}
	
	// Make request
	resp, err := runner.Client.Do(req)
	if err != nil {
		return TestResult{
			Endpoint:     endpoint,
			Success:      false,
			Error:        fmt.Sprintf("Request failed: %v", err),
			ResponseTime: time.Since(start),
		}
	}
	defer resp.Body.Close()
	
	// Read response body (for debugging)
	body, _ := io.ReadAll(resp.Body)
	
	// Determine success based on expected behavior
	success := runner.isExpectedResponse(endpoint, resp.StatusCode)
	
	result := TestResult{
		Endpoint:     endpoint,
		StatusCode:   resp.StatusCode,
		Success:      success,
		ResponseTime: time.Since(start),
	}
	
	if !success && len(body) < 500 {
		result.Error = fmt.Sprintf("Unexpected status %d. Response: %s", resp.StatusCode, string(body))
	}
	
	return result
}

// isExpectedResponse determines if the response status code is expected
func (runner *APITestRunner) isExpectedResponse(endpoint APIEndpoint, statusCode int) bool {
	// For endpoints requiring auth without token, expect 401
	if endpoint.RequiresAuth && runner.Token == "" {
		return statusCode == 401
	}
	
	// For health endpoints, expect 200
	if strings.HasPrefix(endpoint.Path, "/health") {
		return statusCode == 200
	}
	
	// For public endpoints, should not return 401
	if !endpoint.RequiresAuth {
		return statusCode != 401
	}
	
	// For other endpoints with auth, expect anything except 404 (endpoint exists)
	// and anything except 500 (no server errors)
	return statusCode != 404 && statusCode < 500
}

// RunAllTests runs all API endpoint tests
func (runner *APITestRunner) RunAllTests() {
	endpoints := runner.GetAllAPIEndpoints()
	
	fmt.Printf("🧪 Running API endpoint tests against %s\n", runner.BaseURL)
	fmt.Printf("📊 Total endpoints to test: %d\n\n", len(endpoints))
	
	results := make(map[string][]TestResult)
	var totalTests, successfulTests int
	
	for _, endpoint := range endpoints {
		result := runner.TestEndpoint(endpoint)
		
		if results[endpoint.Module] == nil {
			results[endpoint.Module] = []TestResult{}
		}
		results[endpoint.Module] = append(results[endpoint.Module], result)
		
		totalTests++
		if result.Success {
			successfulTests++
		}
		
		// Print result
		status := "✅"
		if !result.Success {
			status = "❌"
		}
		
		fmt.Printf("%s [%s] %s %s (%d) - %v\n", 
			status, 
			endpoint.Module, 
			endpoint.Method, 
			endpoint.Path,
			result.StatusCode,
			result.ResponseTime.Round(time.Millisecond))
		
		if result.Error != "" {
			fmt.Printf("   Error: %s\n", result.Error)
		}
	}
	
	// Print summary
	fmt.Printf("\n📋 Test Summary:\n")
	fmt.Printf("   Total tests: %d\n", totalTests)
	fmt.Printf("   Successful: %d\n", successfulTests)
	fmt.Printf("   Failed: %d\n", totalTests-successfulTests)
	fmt.Printf("   Success rate: %.1f%%\n", float64(successfulTests)/float64(totalTests)*100)
	
	// Print results by module
	fmt.Printf("\n📊 Results by Module:\n")
	for module, moduleResults := range results {
		successful := 0
		for _, result := range moduleResults {
			if result.Success {
				successful++
			}
		}
		fmt.Printf("   %s: %d/%d (%.1f%%)\n", 
			module, 
			successful, 
			len(moduleResults), 
			float64(successful)/float64(len(moduleResults))*100)
	}
	
	// Save detailed results to file
	runner.saveResultsToFile(results)
}

// saveResultsToFile saves test results to a JSON file
func (runner *APITestRunner) saveResultsToFile(results map[string][]TestResult) {
	filename := fmt.Sprintf("api_test_results_%s.json", time.Now().Format("2006-01-02_15-04-05"))
	
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to create results file: %v", err)
		return
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	
	if err := encoder.Encode(results); err != nil {
		log.Printf("Failed to write results to file: %v", err)
		return
	}
	
	fmt.Printf("\n💾 Detailed results saved to: %s\n", filename)
}

func main() {
	// Get base URL from command line or use default
	baseURL := "http://localhost:8080"
	if len(os.Args) > 1 {
		baseURL = os.Args[1]
	}
	
	// Create test runner
	runner := NewAPITestRunner(baseURL)
	
	// Get auth token from environment variable if available
	if token := os.Getenv("API_TEST_TOKEN"); token != "" {
		runner.Token = token
		fmt.Printf("🔑 Using authentication token from API_TEST_TOKEN\n")
	} else {
		fmt.Printf("⚠️  No authentication token provided. Tests will check unauthorized access.\n")
		fmt.Printf("   Set API_TEST_TOKEN environment variable to test authenticated endpoints.\n")
	}
	
	fmt.Printf("\n")
	
	// Run all tests
	runner.RunAllTests()
}
