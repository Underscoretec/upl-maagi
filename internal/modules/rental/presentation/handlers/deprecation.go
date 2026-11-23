package handlers

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// LegacyActionVerbCounter increments per call to a deprecated POST verb URL.
// Use the metric to watch drop-off before flipping the 410 Gone switch on
// 2026-07-31 (T+60 from 2026-06-01 deprecation date).
var LegacyActionVerbCounter = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "rental_legacy_action_verb_calls_total",
	Help: "Calls to deprecated POST /rental/payments/:id/{process,refund,late-fee} endpoints. Removal: 2026-07-31.",
}, []string{"action"})

// markDeprecated stamps RFC 8594 Deprecation/Sunset/Link headers on the
// response and increments the legacy-action-verb counter. Call at the top
// of each legacy POST handler.
func markDeprecated(c *gin.Context, action string) {
	c.Header("Deprecation", "@1748736000") // Unix ts of 2026-06-01 00:00 UTC
	c.Header("Sunset", "Fri, 31 Jul 2026 00:00:00 GMT")
	c.Header("Link", fmt.Sprintf(`</api/v1/rental/payments/%s>; rel="successor-version"; type="PATCH"`, c.Param("id")))
	LegacyActionVerbCounter.WithLabelValues(action).Inc()
}
