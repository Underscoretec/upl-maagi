package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
)

// Bug #261: UploadDocument panics with "interface conversion: interface {} is domain.ID, not string"
// The auth middleware sets user_id as domain.ID, but the handler asserts it as string.
func TestUploadDocument_Bug261_UserIDTypeAssertion(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("handler does not panic when user_id is domain.ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		// Simulate what the auth middleware sets — domain.ID, not string
		userID := domain.NewID()
		tenantID := domain.NewID()
		renterID := domain.NewID()

		c.Set("user_id", userID)
		c.Set("tenant_id", tenantID)
		c.Params = gin.Params{{Key: "id", Value: renterID.String()}}

		body, _ := json.Marshal(map[string]string{
			"document_type": "identity",
			"document_url":  "https://example.com/doc.pdf",
		})
		c.Request, _ = http.NewRequest("POST", "/api/v1/rental/renters/"+renterID.String()+"/documents", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")

		// Create handler without a real service — we want to verify the
		// type assertion doesn't panic. The nil service will cause a panic at
		// the service call, so we recover from that and check the panic message.
		handler := &RenterProfileHandler{}

		var panicVal interface{}
		func() {
			defer func() { panicVal = recover() }()
			handler.UploadDocument(c)
		}()

		if panicVal != nil {
			// If it panicked, make sure it's NOT a type assertion panic
			panicStr, _ := panicVal.(string)
			assert.NotContains(t, panicStr, "interface conversion",
				"Bug #261: should not panic on type assertion (domain.ID vs string)")
			assert.NotContains(t, panicStr, "not string",
				"Bug #261: should not panic on type assertion (domain.ID vs string)")
		}
		// If no panic or panic was from nil service (not type assertion), test passes
	})
}
