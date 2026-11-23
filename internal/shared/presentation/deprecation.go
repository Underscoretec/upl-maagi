package presentation

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// DeprecationInfo describes a deprecated (still-live) or removed (410) endpoint
// for the standard RFC 8594 response headers. It is the single source of the
// Deprecation/Sunset/Link/X-Deprecation-Message wire format that was previously
// duplicated across per-module `set*DeprecationHeaders` helpers.
type DeprecationInfo struct {
	// Sunset is an RFC 1123 date, e.g. "Mon, 11 Aug 2026 00:00:00 GMT". Optional.
	Sunset string
	// Successor is the replacement resource path, e.g. "/api/v1/tenants/:id".
	// Emitted as a Link header with rel="successor-version". Optional.
	Successor string
	// Message is a human-facing migration hint, e.g.
	// `Use PATCH /api/v1/tenants/:id with {"action":"suspend"}`. Optional.
	Message string
}

// SetDeprecationHeaders annotates a still-live response with the RFC 8594
// deprecation signals so clients can migrate before the sunset date. Use this in
// the pre-sunset phase (endpoint still returns its normal 2xx). Callers keep
// their own drop-off metric next to this call.
func SetDeprecationHeaders(c *gin.Context, info DeprecationInfo) {
	c.Header("Deprecation", "true")
	if info.Sunset != "" {
		c.Header("Sunset", info.Sunset)
	}
	if info.Successor != "" {
		c.Header("Link", "<"+info.Successor+`>; rel="successor-version"`)
	}
	if info.Message != "" {
		c.Header("X-Deprecation-Message", info.Message)
	}
}

// Deprecated returns gin middleware that stamps the RFC 8594 deprecation headers
// (via SetDeprecationHeaders) on an otherwise-normal response, then continues.
// Use it for still-live routes in the pre-sunset phase so route groups share one
// implementation instead of each defining a local deprecationMiddleware.
func Deprecated(info DeprecationInfo) gin.HandlerFunc {
	return func(c *gin.Context) {
		SetDeprecationHeaders(c, info)
		c.Next()
	}
}

// Removed returns a gin handler (or group middleware) that answers 410 Gone via
// SendEndpointRemoved and aborts the chain — for retired routes kept registered
// one release for a discoverable 410. Defaults a helpful Message from Successor
// when none is given. Use this instead of a per-module endpointRemoved helper.
func Removed(info DeprecationInfo) gin.HandlerFunc {
	if info.Message == "" && info.Successor != "" {
		info.Message = "This endpoint has been removed. Use " + info.Successor + " instead."
	}
	return func(c *gin.Context) {
		SendEndpointRemoved(c, info)
		c.Abort()
	}
}

// SendEndpointRemoved responds 410 Gone for an endpoint past its sunset, keeping
// the RFC 8594 headers so clients still see the successor. This is the canonical
// Phase-4 "flip to 410" response (error code ENDPOINT_REMOVED) — replaces the
// legacy handler body once its drop-off counter has been zero for the agreed
// window. See docs/proposals/api-simplification.
func SendEndpointRemoved(c *gin.Context, info DeprecationInfo) {
	SetDeprecationHeaders(c, info)
	message := info.Message
	if message == "" {
		message = "This endpoint has been removed."
	}
	SendErrorResponseWithCode(c, http.StatusGone, "ENDPOINT_REMOVED", message, nil)
}
