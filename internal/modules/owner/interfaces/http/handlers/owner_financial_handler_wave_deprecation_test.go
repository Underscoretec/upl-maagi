package handlers_test

// F2b-A mechanism-B deprecation — ProcessPaymentWave must answer 410 Gone
// with a stable PAYMENT_WAVE_PROCESS_DEPRECATED code, pointing clients to the
// disbursement-based owner-payout flow, without ever reaching
// OwnerPayoutService (nil here — a reached call would nil-pointer panic,
// which is itself a useful assertion that the handler short-circuits).

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/owner/interfaces/http/handlers"
)

func TestOwnerFinancialHandler_ProcessPaymentWave_Returns410Deprecated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := handlers.NewOwnerFinancialHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/owners/payment-waves/process", nil)
	c.Request.Header.Set("Content-Type", "application/json")

	h.ProcessPaymentWave(c)

	require.Equal(t, http.StatusGone, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "PAYMENT_WAVE_PROCESS_DEPRECATED", body["code"])

	// RFC 8594 deprecation headers must still be present on the 410.
	assert.Equal(t, "true", w.Header().Get("Deprecation"))
	assert.Contains(t, w.Header().Get("Link"), "/api/v1/disbursements")
}
