package signals

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestTouchesPaymentCenter(t *testing.T) {
	for _, path := range []string{
		"/api/v1/disbursements/1", "/api/v1/payment-batches", "/api/v1/payment-exceptions/signature:1", "/api/v1/owner-recovery-plans/1",
		"/api/v1/payment-destinations", "/api/v1/owners/1/advances/2", "/api/v1/accounts/owners/funds",
		"/api/v1/owners/1/bank-accounts", "/api/v1/owners/1/bank-accounts/2",
	} {
		assert.True(t, touchesPaymentCenter(path), path)
	}
	for _, path := range []string{"/api/v1/properties/1", "/api/v1/tasks", "/api/v1/leases"} {
		assert.False(t, touchesPaymentCenter(path), path)
	}
}

func TestPaymentCenterChanged_NilConnectionIsHarmless(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(PaymentCenterChanged(nil))
	r.POST("/api/v1/disbursements", func(c *gin.Context) { c.Set("tenant_id", "t1"); c.Status(http.StatusCreated) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", nil))
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "financial.t1.payment_center.changed", PaymentCenterSubject("t1"))
}
