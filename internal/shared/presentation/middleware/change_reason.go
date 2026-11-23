package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// ChangeReasonHeader carries the justification for a configuration write when the body cannot.
const ChangeReasonHeader = "X-Change-Reason"

// ErrCodeChangeReasonRequired is returned when a configuration write carries no justification.
const ErrCodeChangeReasonRequired = "CONFIG_CHANGE_REASON_REQUIRED"

// maxChangeReasonBody bounds how much of a request body is read to find the reason.
const maxChangeReasonBody = 2 << 20

// maxChangeReasonLength bounds the stored justification.
const maxChangeReasonLength = 500

// RequireChangeReason enforces a justification on every configuration write (platform, country, agency
// and entity levels alike): a non-empty "reason" in the JSON body, or the X-Change-Reason header. It
// then puts the reason and the acting user on the request context, which is where the config
// versioning records changed_by + reason on the version row — so no write path can leave either blank.
// Safe methods pass through.
func RequireChangeReason() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		reason := strings.TrimSpace(c.GetHeader(ChangeReasonHeader))
		if reason == "" && c.Request.Body != nil {
			raw, err := io.ReadAll(io.LimitReader(c.Request.Body, maxChangeReasonBody))
			_ = c.Request.Body.Close()
			c.Request.Body = io.NopCloser(bytes.NewReader(raw)) // the handler still binds the full body
			if err == nil && len(raw) > 0 {
				var probe struct {
					Reason string `json:"reason"`
				}
				if json.Unmarshal(raw, &probe) == nil {
					reason = strings.TrimSpace(probe.Reason)
				}
			}
		}
		if reason == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, ErrCodeChangeReasonRequired,
				"A justification is required to change configuration", nil)
			c.Abort()
			return
		}
		if len(reason) > maxChangeReasonLength {
			reason = reason[:maxChangeReasonLength]
		}

		ctx := database.ContextWithChangeReason(c.Request.Context(), reason)
		if uid := actingUser(c); uid != "" {
			ctx = database.ContextWithUserID(ctx, uid)
		}
		c.Request = c.Request.WithContext(ctx)
		c.Set("change_reason", reason)
		c.Next()
	}
}

// actingUser reads the authenticated user id set by the auth middleware ("user_id": domain.ID or string).
func actingUser(c *gin.Context) string {
	v, ok := c.Get("user_id")
	if !ok {
		return ""
	}
	switch id := v.(type) {
	case domain.ID:
		return id.String()
	case string:
		return id
	}
	return ""
}
