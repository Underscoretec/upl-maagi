// Package signals sends lightweight "something changed" notices to the realtime streams, so
// screens refetch instead of polling.
package signals

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

// paymentCenterPaths are the API paths whose writes change what the Payment Center shows: funds,
// payables, batches, approvals, history. Owner advances (/owners/{id}/advances) and bank accounts
// (/owners/{id}/bank-accounts, and the same for other payees) are matched by segment.
var paymentCenterPaths = []string{
	"/api/v1/disbursements",
	"/api/v1/payment-batches",
	"/api/v1/payment-exceptions",
	"/api/v1/owner-recovery-plans",
	"/api/v1/payment-destinations",
	"/api/v1/expenses",
	"/api/v1/payments",
	"/api/v1/invoices",
	"/api/v1/accounts/",
}

// PaymentCenterSubject is the NATS subject a tenant's Payment Center changes are announced on; the
// financial SSE stream relays it.
func PaymentCenterSubject(tenantID string) string {
	return fmt.Sprintf("financial.%s.payment_center.changed", tenantID)
}

func touchesPaymentCenter(path string) bool {
	if strings.Contains(path, "/advances") || strings.Contains(path, "/bank-accounts") {
		return true
	}
	for _, p := range paymentCenterPaths {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// PaymentCenterChanged announces every successful write on a payment path to the tenant's open
// Payment Center screens. Register it on the engine before the routes. It carries no data: screens
// refetch what they show, and every check is made against the database. A nil connection does
// nothing (tests, or NATS down: screens then refresh on the next action).
func PaymentCenterChanged(nc *nats.Conn) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if nc == nil || c.Request.Method == "GET" || c.Writer.Status() >= 400 || !touchesPaymentCenter(c.Request.URL.Path) {
			return
		}
		if tenant := tenantFromContext(c); tenant != "" {
			publish(nc, tenant, c.Request.URL.Path, c.Request.Method)
		}
	}
}

// tenantFromContext reads the tenant the auth middleware set, whatever its type.
func tenantFromContext(c *gin.Context) string {
	v, ok := c.Get("tenant_id")
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func publish(nc *nats.Conn, tenantID, path, method string) {
	data, _ := json.Marshal(map[string]any{
		"type":         "payment_center.changed",
		"aggregate_id": "",
		"data":         map[string]any{"path": path, "method": method},
		"occurred_at":  time.Now().UTC().Format(time.RFC3339),
	})
	_ = nc.Publish(PaymentCenterSubject(tenantID), data)
}
