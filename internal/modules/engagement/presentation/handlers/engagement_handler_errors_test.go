package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"maagi/internal/shared/domain"
)

// TestSendError answers every service error with a code and never with database
// or driver text.
func TestSendError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"domain error", domain.NewDomainError("ENGAGEMENT_COMMISSION_TIERS_REQUIRED", "a tiered commission needs at least one band"), http.StatusBadRequest, "ENGAGEMENT_COMMISSION_TIERS_REQUIRED"},
		{"close date in future", domain.NewDomainError("ENGAGEMENT_CLOSE_DATE_IN_FUTURE", "x"), http.StatusBadRequest, "ENGAGEMENT_CLOSE_DATE_IN_FUTURE"},
		{"end before start", domain.NewDomainError("ENGAGEMENT_END_BEFORE_START", "x"), http.StatusBadRequest, "ENGAGEMENT_END_BEFORE_START"},
		{"already active", domain.NewDomainError("ENGAGEMENT_ALREADY_ACTIVE", "x"), http.StatusConflict, "ENGAGEMENT_ALREADY_ACTIVE"},
		{"rule validation", domain.NewValidationError("COMMISSION_RULE_TIERS_NOT_ASCENDING", "y"), http.StatusBadRequest, "COMMISSION_RULE_TIERS_NOT_ASCENDING"},
		{"not found", domain.NewNotFoundError("Engagement", "1"), http.StatusNotFound, "ENGAGEMENT_NOT_FOUND"},
		{"unique violation on activate", fmt.Errorf("failed to update engagement: %w",
			&pgconn.PgError{Code: "23505", ConstraintName: "idx_engagements_unique_active", Message: `duplicate key value violates unique constraint "idx_engagements_unique_active"`}),
			http.StatusConflict, "ENGAGEMENT_ALREADY_ACTIVE"},
		{"anything else", errors.New(`ERROR: relation "engagement.engagements" does not exist (SQLSTATE 42P01)`), http.StatusInternalServerError, "ENGAGEMENT_UNEXPECTED_ERROR"},
	}
	h := &EngagementHandler{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
			h.sendError(c, tc.err)

			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
			var body map[string]any
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if body["code"] != tc.code {
				t.Fatalf("code = %v, want %s", body["code"], tc.code)
			}
			for _, leak := range []string{"SQLSTATE", "duplicate key", "engagement.engagements"} {
				if contains(w.Body.String(), leak) {
					t.Fatalf("response leaks %q: %s", leak, w.Body.String())
				}
			}
		})
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

// A close body whose end_date is not a YYYY-MM-DD date is refused with a code.
func TestCloseEngagement_InvalidEndDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"action":"close","end_date":"31/12/2026"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: domain.NewID().String()}}
	c.Set("tenant_id", domain.NewID())
	c.Set("user_id", domain.NewID())

	(&EngagementHandler{}).CloseEngagement(c)

	if w.Code != http.StatusBadRequest || !contains(w.Body.String(), "ENGAGEMENT_END_DATE_INVALID") {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
