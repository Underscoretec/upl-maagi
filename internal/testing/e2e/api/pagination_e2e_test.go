package api_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	c := &testClient{
		baseURL: e2eEnv("E2E_API_BASE_URL", defaultBaseURL),
		http:    &http.Client{Timeout: 15 * time.Second},
	}

	// Login once for all tests (E2E_EMAIL / E2E_PASSWORD override the demo user,
	// e.g. E2E_EMAIL=admin@kcra.com on the dev database).
	body := fmt.Sprintf(`{"email":"%s","password":"%s"}`, e2eEnv("E2E_EMAIL", defaultEmail), e2ePassword())
	resp, err := c.http.Post(c.baseURL+"/auth/login", "application/json", strings.NewReader(body))
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: login request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "FATAL: login returned %d: %s\n", resp.StatusCode, string(b))
		os.Exit(1)
	}

	var lr loginResponse
	if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil || lr.Data.AccessToken == "" {
		fmt.Fprintf(os.Stderr, "FATAL: login returned empty token\n")
		os.Exit(1)
	}
	c.token = lr.Data.AccessToken
	sharedClient = c

	os.Exit(m.Run())
}

// Config — override via env vars or flags before running
const (
	defaultBaseURL  = "http://localhost:8080/api/v1"
	defaultEmail    = "admin@maagi-demo.com"
	defaultPassword = "password123"
)

// e2eEnv returns the environment variable, or def when it is unset.
func e2eEnv(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func e2ePassword() string { return e2eEnv("E2E_PASSWORD", defaultPassword) }

// Shared client — login once via TestMain, reuse across all tests
var sharedClient *testClient

// SuccessEnvelope is the standard response wrapper
type SuccessEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// PaginatedData is the standard pagination payload inside data
type PaginatedData struct {
	Items       json.RawMessage `json:"items"`
	Total       int64           `json:"total"`
	Page        int             `json:"page"`
	PageSize    int             `json:"page_size"`
	TotalPages  int             `json:"total_pages"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}

// ErrorEnvelope is the standard error response
type ErrorEnvelope struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// loginResponse is the shape of /auth/login
type loginResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AccessToken string `json:"access_token"`
	} `json:"data"`
}

// testClient is a thin HTTP helper that carries the auth token
type testClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// get performs an authenticated GET and returns the raw body bytes
func (c *testClient) get(t *testing.T, path string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest("GET", c.baseURL+path, nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatalf("GET %s failed: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// ── Assertion helpers ─────────────────────────────────────────────────

// assertPaginatedEndpoint validates the standard pagination contract
func assertPaginatedEndpoint(t *testing.T, client *testClient, path, label string) {
	t.Helper()
	t.Run(label, func(t *testing.T) {
		t.Run("returns_standard_envelope", func(t *testing.T) {
			status, body := client.get(t, path+"?page=1&page_size=5")
			if status != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", status, truncate(body, 300))
			}

			var env SuccessEnvelope
			if err := json.Unmarshal(body, &env); err != nil {
				t.Fatalf("failed to decode response: %v\nbody: %s", err, truncate(body, 500))
			}

			if !env.Success {
				t.Errorf("expected success=true, got false. message=%s", env.Message)
			}
			if env.Message == "" {
				t.Error("expected non-empty message")
			}
			if env.Data == nil {
				t.Fatal("expected data field, got nil")
			}
		})

		t.Run("returns_pagination_metadata", func(t *testing.T) {
			status, body := client.get(t, path+"?page=1&page_size=5")
			if status != http.StatusOK {
				t.Skipf("endpoint returned %d, skipping pagination check", status)
			}

			var env SuccessEnvelope
			json.Unmarshal(body, &env)

			var pd PaginatedData
			if err := json.Unmarshal(env.Data, &pd); err != nil {
				t.Fatalf("data is not PaginatedData: %v\nraw: %s", err, truncate(env.Data, 500))
			}

			// items must be present (even if empty array)
			if pd.Items == nil {
				t.Error("expected items field in data")
			}

			// page must match requested
			if pd.Page != 1 {
				t.Errorf("expected page=1, got %d", pd.Page)
			}

			// page_size must match requested (capped at 100)
			if pd.PageSize != 5 {
				t.Errorf("expected page_size=5, got %d", pd.PageSize)
			}

			// total must be non-negative
			if pd.Total < 0 {
				t.Errorf("expected total >= 0, got %d", pd.Total)
			}

			// total_pages consistency
			if pd.Total > 0 && pd.TotalPages < 1 {
				t.Errorf("total=%d but total_pages=%d", pd.Total, pd.TotalPages)
			}

			// has_next / has_previous consistency
			if pd.Page == 1 && pd.HasPrevious {
				t.Error("page 1 should have has_previous=false")
			}
			if pd.TotalPages > 0 && pd.Page >= pd.TotalPages && pd.HasNext {
				t.Errorf("last page (%d/%d) should have has_next=false", pd.Page, pd.TotalPages)
			}
		})

		t.Run("respects_page_size_param", func(t *testing.T) {
			status, body := client.get(t, path+"?page=1&page_size=2")
			if status != http.StatusOK {
				t.Skipf("endpoint returned %d", status)
			}

			var env SuccessEnvelope
			json.Unmarshal(body, &env)
			var pd PaginatedData
			json.Unmarshal(env.Data, &pd)

			// Count items
			var items []json.RawMessage
			json.Unmarshal(pd.Items, &items)

			if pd.Total > 2 && len(items) > 2 {
				t.Errorf("requested page_size=2 but got %d items", len(items))
			}
			if pd.PageSize != 2 {
				t.Errorf("expected page_size=2 in response, got %d", pd.PageSize)
			}
		})

		t.Run("page_size_capped_at_100", func(t *testing.T) {
			status, body := client.get(t, path+"?page=1&page_size=999")
			if status != http.StatusOK {
				t.Skipf("endpoint returned %d", status)
			}

			var env SuccessEnvelope
			json.Unmarshal(body, &env)
			var pd PaginatedData
			json.Unmarshal(env.Data, &pd)

			if pd.PageSize > 100 {
				t.Errorf("page_size should be capped at 100, got %d", pd.PageSize)
			}
		})

		t.Run("defaults_without_params", func(t *testing.T) {
			status, body := client.get(t, path)
			if status != http.StatusOK {
				t.Skipf("endpoint returned %d", status)
			}

			var env SuccessEnvelope
			json.Unmarshal(body, &env)
			var pd PaginatedData
			json.Unmarshal(env.Data, &pd)

			if pd.Page != 1 {
				t.Errorf("expected default page=1, got %d", pd.Page)
			}
			if pd.PageSize < 1 || pd.PageSize > 100 {
				t.Errorf("expected default page_size between 1-100, got %d", pd.PageSize)
			}
		})

		t.Run("second_page_has_previous", func(t *testing.T) {
			// First check there's enough data for 2 pages
			status, body := client.get(t, path+"?page=1&page_size=1")
			if status != http.StatusOK {
				t.Skipf("endpoint returned %d", status)
			}
			var env SuccessEnvelope
			json.Unmarshal(body, &env)
			var pd PaginatedData
			json.Unmarshal(env.Data, &pd)

			if pd.Total < 2 {
				t.Skipf("only %d items, need 2+ for multi-page test", pd.Total)
			}

			// Fetch page 2
			status, body = client.get(t, path+"?page=2&page_size=1")
			if status != http.StatusOK {
				t.Fatalf("page 2 returned %d", status)
			}
			json.Unmarshal(body, &env)
			json.Unmarshal(env.Data, &pd)

			if pd.Page != 2 {
				t.Errorf("expected page=2, got %d", pd.Page)
			}
			if !pd.HasPrevious {
				t.Error("page 2 should have has_previous=true")
			}
		})

		t.Run("empty_result_structure", func(t *testing.T) {
			// Request a very high page number to get empty results
			status, body := client.get(t, path+"?page=99999&page_size=10")
			if status != http.StatusOK {
				t.Skipf("endpoint returned %d", status)
			}

			var env SuccessEnvelope
			json.Unmarshal(body, &env)
			var pd PaginatedData
			json.Unmarshal(env.Data, &pd)

			var items []json.RawMessage
			json.Unmarshal(pd.Items, &items)

			if len(items) != 0 {
				t.Errorf("expected empty items on page 99999, got %d", len(items))
			}
			if !pd.HasPrevious && pd.Total > 0 {
				t.Error("high page with data should have has_previous=true")
			}
			if pd.HasNext {
				t.Error("last/empty page should have has_next=false")
			}
		})
	})
}

// assertResponseWrapper validates just the success envelope (for non-paginated endpoints)
func assertResponseWrapper(t *testing.T, client *testClient, path, label string) {
	t.Helper()
	t.Run(label, func(t *testing.T) {
		status, body := client.get(t, path)
		if status != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", status, truncate(body, 300))
		}

		var env SuccessEnvelope
		if err := json.Unmarshal(body, &env); err != nil {
			t.Fatalf("failed to decode: %v", err)
		}
		if !env.Success {
			t.Errorf("expected success=true. message=%s", env.Message)
		}

		// Verify NO direct c.JSON fields leak (like bare "error" at root without "success")
		var raw map[string]interface{}
		json.Unmarshal(body, &raw)
		if _, ok := raw["success"]; !ok {
			t.Error("response missing 'success' field — may not use standard wrapper")
		}
	})
}

func truncate(b []byte, max int) string {
	s := string(b)
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}

// ══════════════════════════════════════════════════════════════════════
// Test suites — one per module
// ══════════════════════════════════════════════════════════════════════

func TestPagination_OwnerEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/owners", "GET_/owners")
}

func TestPagination_PropertyEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/properties", "GET_/properties")
}

func TestPagination_RentalEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/rental/leases", "GET_/rental/leases")
	assertPaginatedEndpoint(t, c, "/rental/renters", "GET_/rental/renters")
	assertPaginatedEndpoint(t, c, "/rental/payments", "GET_/rental/payments")
}

func TestPagination_FinancialEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/invoices", "GET_/invoices")
}

func TestPagination_MaintenanceEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/maintenance/requests", "GET_/maintenance/requests")
	assertPaginatedEndpoint(t, c, "/maintenance/work-orders", "GET_/maintenance/work-orders")
}

func TestPagination_UserEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/users", "GET_/users")
}

func TestPagination_EngagementEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/engagements", "GET_/engagements")
}

func TestPagination_MessagingEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/conversations", "GET_/conversations")
	assertPaginatedEndpoint(t, c, "/announcements", "GET_/announcements")
}

func TestPagination_NotificationEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/notifications", "GET_/notifications")
}

func TestPagination_DocumentEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/documents", "GET_/documents")
}

func TestPagination_TaxEndpoints(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/tax/accounts", "GET_/tax/accounts")
}

// ── Response Wrapper Tests (Phase 2 — non-paginated endpoints) ──────

func TestResponseWrapper_RecurringSchedules(t *testing.T) {
	c := sharedClient

	assertPaginatedEndpoint(t, c, "/recurring-schedules", "GET_/recurring-schedules")
}

func TestResponseWrapper_NotificationPreferences(t *testing.T) {
	c := sharedClient

	// This endpoint depends on the notification_preferences table existing
	status, _ := c.get(t, "/notifications/preferences")
	if status == 500 {
		t.Skip("notification_preferences table may not exist in this environment")
	}
	assertResponseWrapper(t, c, "/notifications/preferences", "GET_/notifications/preferences")
}

// ── Portal Tests (different user roles) ──────────────────────────────

// loginAs creates a test client authenticated as a specific user.
// Skips the test if the user doesn't exist.
func loginAs(t *testing.T, email string) *testClient {
	t.Helper()
	c := &testClient{
		baseURL: e2eEnv("E2E_API_BASE_URL", defaultBaseURL),
		http:    &http.Client{Timeout: 15 * time.Second},
	}
	body := fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, e2ePassword())
	resp, err := c.http.Post(c.baseURL+"/auth/login", "application/json", strings.NewReader(body))
	if err != nil {
		t.Skipf("%s login request failed: %v", email, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Skipf("%s login returned %d: %s", email, resp.StatusCode, truncate(b, 200))
	}

	var lr loginResponse
	json.NewDecoder(resp.Body).Decode(&lr)
	if lr.Data.AccessToken == "" {
		t.Skipf("%s login returned empty token", email)
	}
	c.token = lr.Data.AccessToken
	return c
}

func TestPagination_OwnerPortal(t *testing.T) {
	c := loginAs(t, "amadou.diop@example.com")

	assertPaginatedEndpoint(t, c, "/owners/me/documents", "GET_/owners/me/documents")
	assertPaginatedEndpoint(t, c, "/owners/me/messages", "GET_/owners/me/messages")
	assertPaginatedEndpoint(t, c, "/owners/me/activities", "GET_/owners/me/activities")
}

func TestPagination_RenterPortal(t *testing.T) {
	c := loginAs(t, "renter01@maagi-demo.com")

	assertPaginatedEndpoint(t, c, "/rental/renters/me/leases", "GET_/rental/renters/me/leases")
	assertPaginatedEndpoint(t, c, "/rental/renters/me/payments", "GET_/rental/renters/me/payments")
	assertPaginatedEndpoint(t, c, "/rental/renters/me/maintenance", "GET_/rental/renters/me/maintenance")
	assertPaginatedEndpoint(t, c, "/rental/renters/me/messages", "GET_/rental/renters/me/messages")
	assertPaginatedEndpoint(t, c, "/rental/renters/me/documents", "GET_/rental/renters/me/documents")
}
