package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/shared/authz/persona"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SSEHandler handles Server-Sent Events for one-way real-time communication
type SSEHandler struct {
	natsConn *nats.Conn
	logger   domain.Logger
}

// NewSSEHandler creates a new SSE handler
func NewSSEHandler(natsConn *nats.Conn, logger domain.Logger) *SSEHandler {
	return &SSEHandler{
		natsConn: natsConn,
		logger:   logger,
	}
}

// natsReady returns true when the NATS connection is usable for subscriptions.
func (h *SSEHandler) natsReady() bool {
	return h.natsConn != nil && h.natsConn.IsConnected()
}

// subscribeAll subscribes to every subject, returning the successful subscriptions.
// Errors are logged but do not abort the caller — the caller decides whether
// zero successful subscriptions is acceptable.
func (h *SSEHandler) subscribeAll(subjects []string, ch chan *nats.Msg) []*nats.Subscription {
	var subs []*nats.Subscription
	for _, subject := range subjects {
		sub, err := h.natsConn.ChanSubscribe(subject, ch)
		if err != nil {
			h.logger.Error("NATS subscribe failed",
				domain.Field{Key: "subject", Value: subject},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
		subs = append(subs, sub)
	}
	return subs
}

// unsubscribeAll cleanly tears down a list of subscriptions.
func unsubscribeAll(subs []*nats.Subscription) {
	for _, sub := range subs {
		_ = sub.Unsubscribe()
	}
}

// initSSEStream validates the NATS connection, sets SSE headers, flushes the
// initial `: connected` comment, and starts a heartbeat ticker.
// Returns nil ticker if the connection cannot be established (caller should return).
func (h *SSEHandler) initSSEStream(c *gin.Context) *time.Ticker {
	if !h.natsReady() {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable,
			"Real-time service temporarily unavailable", nil)
		return nil
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	c.Writer.WriteHeaderNow()
	fmt.Fprintf(c.Writer, ": connected\n\n")
	c.Writer.Flush()

	return time.NewTicker(25 * time.Second)
}

// StreamNotifications streams general notifications to the client
func (h *SSEHandler) StreamNotifications(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID
	userID := userClaims.UserID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		fmt.Sprintf("notification.%s.%s", tenantID, userID),
		fmt.Sprintf("notification.%s.*", tenantID),
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	h.logger.Info("SSE stream established",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "stream_type", Value: "notifications"})

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				responseData, _ := json.Marshal(map[string]interface{}{
					"type":      eventData["type"],
					"data":      eventData["data"],
					"timestamp": eventData["occurred_at"],
					"subject":   msg.Subject,
				})
				c.SSEvent("message", string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// StreamPropertyUpdates streams property-related updates
func (h *SSEHandler) StreamPropertyUpdates(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		fmt.Sprintf("property.%s.created", tenantID),
		fmt.Sprintf("property.%s.updated", tenantID),
		fmt.Sprintf("property.%s.deleted", tenantID),
		fmt.Sprintf("listing.%s.created", tenantID),
		fmt.Sprintf("listing.%s.updated", tenantID),
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				filteredData := h.filterPropertyData(eventData["data"], []string{userClaims.Role})
				responseData, _ := json.Marshal(map[string]interface{}{
					"event_type":  eventData["type"],
					"property_id": eventData["aggregate_id"],
					"data":        filteredData,
					"timestamp":   eventData["occurred_at"],
				})
				c.SSEvent("property_update", string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// StreamMaintenanceUpdates streams maintenance-related updates
func (h *SSEHandler) StreamMaintenanceUpdates(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID
	userID := userClaims.UserID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		"maintenance.request.>",
		"maintenance.work_order.>",
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	staff := isStaff(userClaims)

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				if !maintenanceEventVisible(eventData, tenantID.String(), userID.String(), staff) {
					return true
				}

				responseData, _ := json.Marshal(map[string]interface{}{
					"event_type": eventData["event_type"],
					"request_id": eventData["aggregate_id"],
					"data":       eventData["payload"],
					"timestamp":  eventData["occurred_at"],
				})
				c.SSEvent("maintenance_update", string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// StreamFinancialUpdates streams financial-related updates
func (h *SSEHandler) StreamFinancialUpdates(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	if !isStaff(userClaims) {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Operation failed", nil)
		return
	}

	tenantID := userClaims.TenantID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		fmt.Sprintf("financial.%s.invoice.>", tenantID),
		fmt.Sprintf("financial.%s.payment.>", tenantID),
		fmt.Sprintf("financial.%s.revenue.>", tenantID),
		// Payment Center writes (disbursements, batches, advances, approvals, bank details).
		fmt.Sprintf("financial.%s.payment_center.>", tenantID),
		// DGI receipts: a receipt read from the DGI is settled (property tax redesign P0.4d).
		fmt.Sprintf("financial.%s.tax_receipt.>", tenantID),
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				filteredData := h.filterFinancialData(eventData["data"], []string{userClaims.Role})
				responseData, _ := json.Marshal(map[string]interface{}{
					"event_type": eventData["type"],
					"entity_id":  eventData["aggregate_id"],
					"data":       filteredData,
					"timestamp":  eventData["occurred_at"],
				})
				c.SSEvent("financial_update", string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// hasRole checks if the user has a specific role
func (h *SSEHandler) hasRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// isStaff reports whether the user is agency staff: any role that is not an external persona (renter,
// property owner, vendor). Role names are not compared literally — the JWT carries role names such as
// "Agency Administrator", which an "admin"/"agent" equality check never matched.
func isStaff(claims *middleware.UserClaims) bool {
	if claims == nil {
		return false
	}
	roles := append([]string{claims.Role}, claims.Roles...)
	return len(persona.Of(roles)) == 0
}

// maintenanceEventVisible decides whether a maintenance event reaches a user's stream: same tenant
// always required; staff see every request of the agency; a persona (renter) sees the events they
// triggered or that concern a request they filed (payload requestor_id).
func maintenanceEventVisible(eventData map[string]interface{}, tenantID, userID string, staff bool) bool {
	if evtTenantID, ok := eventData["tenant_id"].(string); ok && evtTenantID != tenantID {
		return false
	}
	if staff {
		return true
	}
	if evtUserID, ok := eventData["user_id"].(string); ok && evtUserID == userID {
		return true
	}
	if payload, ok := eventData["payload"].(map[string]interface{}); ok {
		if requestor, ok := payload["requestor_id"].(string); ok && requestor == userID {
			return true
		}
	}
	return false
}

// filterPropertyData filters sensitive property data based on user roles
func (h *SSEHandler) filterPropertyData(data interface{}, roles []string) interface{} {
	// Implement data filtering logic based on roles
	// For now, return all data for agents and admins
	if h.hasRole(roles, "agent") || h.hasRole(roles, "admin") {
		return data
	}

	// Filter sensitive fields for regular users
	// This would need to be implemented based on your data structure
	return data
}

// filterFinancialData filters sensitive financial data based on user roles
func (h *SSEHandler) filterFinancialData(data interface{}, roles []string) interface{} {
	// Only show full financial data to admins
	if h.hasRole(roles, "admin") {
		return data
	}

	// Agents see limited financial data
	// This would need to be implemented based on your data structure
	return data
}

// StreamAnnouncements streams announcement-related updates to users
func (h *SSEHandler) StreamAnnouncements(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID
	userRole := userClaims.Role

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		fmt.Sprintf("messaging.%s.announcement.>", tenantID),
		"messaging.announcement.published",
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				if eventTenantID, ok := eventData["tenant_id"].(string); ok {
					if eventTenantID != tenantID.String() {
						return true
					}
				}

				if data, ok := eventData["data"].(map[string]interface{}); ok {
					if audience, ok := data["target_audience"].(map[string]interface{}); ok {
						if !h.shouldSendAnnouncementToUser(audience, userRole) {
							return true
						}
					}
				}

				responseData, _ := json.Marshal(map[string]interface{}{
					"event_type":      "announcement",
					"announcement_id": eventData["aggregate_id"],
					"data":            eventData["data"],
					"timestamp":       eventData["occurred_at"],
				})
				c.SSEvent("announcement_update", string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// StreamOwnerDashboard streams real-time dashboard updates for property owners
func (h *SSEHandler) StreamOwnerDashboard(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID
	userID := userClaims.UserID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		"maintenance.request.>",
		"maintenance.work_order.>",
		"payment.>",
		"notification.>",
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	h.logger.Info("SSE owner dashboard stream established",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "stream_type", Value: "owner-dashboard"})

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				if evtTenantID, ok := eventData["tenant_id"].(string); ok && evtTenantID != tenantID.String() {
					return true
				}

				sseEventType := "dashboard-update"
				if strings.HasPrefix(msg.Subject, "maintenance.") {
					sseEventType = "maintenance-update"
				} else if strings.HasPrefix(msg.Subject, "payment.") {
					sseEventType = "payment-received"
				} else if strings.HasPrefix(msg.Subject, "notification.") {
					sseEventType = "message-received"
				}

				responseData, _ := json.Marshal(map[string]interface{}{
					"type":      sseEventType,
					"data":      eventData["payload"],
					"timestamp": eventData["occurred_at"],
					"subject":   msg.Subject,
				})
				c.SSEvent(sseEventType, string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// StreamRenterDashboard streams real-time dashboard updates for renters
func (h *SSEHandler) StreamRenterDashboard(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID
	userID := userClaims.UserID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		"maintenance.request.>",
		"maintenance.work_order.>",
		"payment.>",
		"notification.>",
		"messaging.message.>",
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	h.logger.Info("SSE renter dashboard stream established",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "stream_type", Value: "renter-dashboard"})

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				if evtTenantID, ok := eventData["tenant_id"].(string); ok && evtTenantID != tenantID.String() {
					return true
				}

				sseEventType := "dashboard-update"
				if strings.HasPrefix(msg.Subject, "maintenance.") {
					sseEventType = "maintenance-update"
				} else if strings.HasPrefix(msg.Subject, "payment.") {
					sseEventType = "payment-received"
				} else if strings.HasPrefix(msg.Subject, "messaging.") {
					sseEventType = "message-received"
				} else if strings.HasPrefix(msg.Subject, "notification.") {
					sseEventType = "notification"
				}

				responseData, _ := json.Marshal(map[string]interface{}{
					"type":      sseEventType,
					"data":      eventData["payload"],
					"timestamp": eventData["occurred_at"],
					"subject":   msg.Subject,
				})
				c.SSEvent(sseEventType, string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}

// shouldSendAnnouncementToUser checks if the announcement should be sent to the user based on target audience
func (h *SSEHandler) shouldSendAnnouncementToUser(audience map[string]interface{}, userRole string) bool {
	// Check if targeting all users
	if allUsers, ok := audience["all_users"].(bool); ok && allUsers {
		return true
	}

	// Check role-specific targeting
	roleStr := strings.ToLower(userRole)

	// Renters
	if strings.Contains(roleStr, "renter") || strings.Contains(roleStr, "tenant") {
		if allRenters, ok := audience["all_renters"].(bool); ok && allRenters {
			return true
		}
	}

	// Owners
	if strings.Contains(roleStr, "owner") {
		if allOwners, ok := audience["all_owners"].(bool); ok && allOwners {
			return true
		}
	}

	// Staff/Agents always receive announcements
	if strings.Contains(roleStr, "admin") || strings.Contains(roleStr, "manager") ||
		strings.Contains(roleStr, "staff") || strings.Contains(roleStr, "agent") {
		return true
	}

	return false
}

// StreamReports streams agency-rollup report completion/failure events to the client.
// It subscribes to the per-user subject as well as the tenant-wide wildcard so that
// future "team feed" views can be enabled without a code change.
func (h *SSEHandler) StreamReports(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}
	tenantID := userClaims.TenantID
	userID := userClaims.UserID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		fmt.Sprintf("analytics.report.%s.%s", tenantID, userID),
		fmt.Sprintf("analytics.report.%s.*", tenantID), // tenant-wide team-feed (admins may opt in later)
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	h.logger.Info("SSE stream established",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "stream_type", Value: "agency_rollup_reports"})

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			// Relay the worker's payload verbatim — it already contains
			// type, job_id, report_type, status, completed_at, duration_ms,
			// row_count, format, result_url, result_expires_at, error_message.
			c.SSEvent("message", string(msg.Data))
			return true
		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}

// StreamMessaging streams messaging-related updates (new messages, conversation updates)
func (h *SSEHandler) StreamMessaging(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	tenantID := userClaims.TenantID
	userID := userClaims.UserID

	heartbeat := h.initSSEStream(c)
	if heartbeat == nil {
		return
	}
	defer heartbeat.Stop()

	messageChan := make(chan *nats.Msg, 100)
	subjects := []string{
		fmt.Sprintf("messaging.%s.%s.>", tenantID, userID),
		fmt.Sprintf("messaging.%s.message.sent", tenantID),
		fmt.Sprintf("messaging.%s.conversation.>", tenantID),
	}
	subs := h.subscribeAll(subjects, messageChan)
	defer unsubscribeAll(subs)

	c.Stream(func(w io.Writer) bool {
		select {
		case msg := <-messageChan:
			var eventData map[string]interface{}
			if err := json.Unmarshal(msg.Data, &eventData); err == nil {
				eventType := "message"
				if typeStr, ok := eventData["type"].(string); ok {
					if typeStr == "messaging.conversation.started" ||
						typeStr == "messaging.conversation.archived" {
						eventType = "conversation"
					} else if typeStr == "messaging.message.read" {
						eventType = "read_receipt"
					}
				}

				responseData, _ := json.Marshal(map[string]interface{}{
					"event_type": eventType,
					"data":       eventData["data"],
					"timestamp":  eventData["occurred_at"],
					"subject":    msg.Subject,
				})
				c.SSEvent("messaging_update", string(responseData))
				return true
			}

		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}

		return true
	})
}
