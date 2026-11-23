package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/health/infrastructure/population"
)

// HealthTelemetry records per-request API-call metrics into health.api_call_logs
// (async, batched — never blocks the request) and, on a 403, also records a
// permission_violation security event. Only authenticated, tenant-scoped requests
// are recorded — the tables are per-tenant, so unauthenticated calls (login,
// health probes) and platform calls without a tenant are skipped.
//
// Register it globally and EARLY (before the auth/tenant middleware): its c.Next()
// cascades through the chain, so by the time the deferred recording runs, the auth
// middleware has populated tenant_id/user_id in the gin context.
func HealthTelemetry(writer *population.ApiCallLogWriter, recorder *population.SecurityEventRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		tenantID, ok := ctxID(c, "tenant_id")
		if !ok {
			return // not a tenant-scoped request → not attributable
		}
		userID, _ := ctxID(c, "user_id")
		status := c.Writer.Status()

		writer.Record(population.ApiCallLog{
			TenantID:   tenantID,
			UserID:     userID,
			Method:     c.Request.Method,
			Path:       c.FullPath(), // route pattern, not the raw URL → bounded cardinality
			StatusCode: status,
			ResponseMs: int(time.Since(start).Milliseconds()),
		})

		// A 403 on an authenticated request is an access-control violation.
		if status == 403 {
			recorder.Record(c.Request.Context(), tenantID, "permission_violation", userID, c.ClientIP())
		}
	}
}

// ctxID reads a gin-context id that may be a string or a domain.ID (fmt.Stringer),
// returning "" (ok=false) when absent or a zero UUID.
func ctxID(c *gin.Context, key string) (string, bool) {
	v, ok := c.Get(key)
	if !ok {
		return "", false
	}
	switch t := v.(type) {
	case string:
		return t, t != ""
	case interface{ String() string }:
		s := t.String()
		return s, s != "" && s != "00000000-0000-0000-0000-000000000000"
	}
	return "", false
}
