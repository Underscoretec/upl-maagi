package domain

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/bcrypt"
	"maagi/internal/shared/domain"
)

// RenterActivation represents a passwordless activation request for a renter
type RenterActivation struct {
	domain.AggregateRoot

	// Core Identity
	RenterProfileID domain.ID `json:"renter_profile_id"`
	UserID          domain.ID `json:"user_id"`

	// Security - Activation Code
	ActivationCodeHash string    `json:"-"`             // bcrypt hashed code (never store plain text)
	ExpiresAt          time.Time `json:"expires_at"`    // 7-day default expiration
	MaxAttempts        int       `json:"max_attempts"`  // Maximum allowed attempts
	AttemptCount       int       `json:"attempt_count"` // Current attempt count

	// Status and Results
	Status       ActivationStatus `json:"status"`
	ActivatedAt  *time.Time       `json:"activated_at,omitempty"`
	ActivationIP *string          `json:"activation_ip,omitempty"` // IP of successful activation (inet column)
	UserAgent    *string          `json:"user_agent,omitempty"`    // User agent of successful activation

	// Security + Notification tracking — NOT persisted. The rental.renter_activations
	// Goose schema has no columns for these (it consolidates delivery into a
	// delivery_status jsonb + delivery_method it never modelled here), so they are
	// in-memory only (gorm:"-"), preserving the pre-existing effective behavior
	// where the GORM writes referenced non-existent columns. Restoring persistence
	// needs a domain+schema redesign (tracked as a follow-up).
	SecurityEvents      []SecurityEvent            `json:"security_events"`
	RiskScore           int                        `json:"risk_score"`
	DeliveryAttempts    int                        `json:"delivery_attempts"`
	LastDeliveryAttempt *time.Time                 `json:"last_delivery_attempt,omitempty"`
	DeliveryStatus      NotificationDeliveryStatus `json:"delivery_status"`
	DeliveryProvider    *string                    `json:"delivery_provider,omitempty"`
	DeliveryErrors      []DeliveryError            `json:"delivery_errors"`

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// ActivationStatus represents the current status of an activation request
type ActivationStatus string

const (
	ActivationStatusPending   ActivationStatus = "pending"   // Created but not yet attempted
	ActivationStatusDelivered ActivationStatus = "delivered" // Code delivered to user
	ActivationStatusAttempted ActivationStatus = "attempted" // User has attempted activation
	ActivationStatusCompleted ActivationStatus = "completed" // Successfully activated
	ActivationStatusExpired   ActivationStatus = "expired"   // Expired without completion
	ActivationStatusFailed    ActivationStatus = "failed"    // Failed due to too many attempts or security
	ActivationStatusCancelled ActivationStatus = "cancelled" // Manually cancelled
)

// NotificationDeliveryStatus represents the delivery status of the activation notification
type NotificationDeliveryStatus string

const (
	DeliveryStatusPending NotificationDeliveryStatus = "pending" // Waiting to be sent
	DeliveryStatusSent    NotificationDeliveryStatus = "sent"    // Successfully sent
	DeliveryStatusFailed  NotificationDeliveryStatus = "failed"  // Failed to send
	DeliveryStatusBounced NotificationDeliveryStatus = "bounced" // Email bounced
	DeliveryStatusClicked NotificationDeliveryStatus = "clicked" // User clicked activation link
)

// SecurityEvent represents a security-related event during activation
type SecurityEvent struct {
	Type        SecurityEventType      `json:"type"`
	Timestamp   time.Time              `json:"timestamp"`
	IPAddress   *string                `json:"ip_address,omitempty"`
	UserAgent   *string                `json:"user_agent,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
	RiskScore   int                    `json:"risk_score"` // Risk score for this event (0-100)
	Description string                 `json:"description"`
}

// SecurityEventType represents types of security events
type SecurityEventType string

const (
	SecurityEventCreated     SecurityEventType = "created"
	SecurityEventDelivered   SecurityEventType = "delivered"
	SecurityEventAttempted   SecurityEventType = "attempted"
	SecurityEventSuccessful  SecurityEventType = "successful"
	SecurityEventFailed      SecurityEventType = "failed"
	SecurityEventSuspicious  SecurityEventType = "suspicious"
	SecurityEventRateLimited SecurityEventType = "rate_limited"
	SecurityEventExpired     SecurityEventType = "expired"
	SecurityEventCancelled   SecurityEventType = "cancelled"
)

// DeliveryError represents a delivery failure
type DeliveryError struct {
	Timestamp time.Time `json:"timestamp"`
	Provider  string    `json:"provider"` // email, sms
	ErrorCode string    `json:"error_code"`
	Message   string    `json:"message"`
	Retryable bool      `json:"retryable"`
}

// NewRenterActivation creates a new activation request
func NewRenterActivation(
	renterProfileID, userID domain.ID,
	tenantID domain.ID,
	expirationHours int,
	createdBy domain.ID,
) (*RenterActivation, error) {

	if expirationHours <= 0 {
		expirationHours = 168 // Default 7 days
	}

	if expirationHours > 720 { // Max 30 days
		return nil, fmt.Errorf("expiration cannot exceed 30 days")
	}

	// Generate secure activation code
	activationCode, err := generateSecureActivationCode()
	if err != nil {
		return nil, fmt.Errorf("failed to generate activation code: %w", err)
	}

	// Hash the activation code
	hashedCode, err := bcrypt.GenerateFromPassword([]byte(activationCode), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash activation code: %w", err)
	}

	activation := &RenterActivation{
		AggregateRoot:      domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		RenterProfileID:    renterProfileID,
		UserID:             userID,
		ActivationCodeHash: string(hashedCode),
		ExpiresAt:          time.Now().Add(time.Duration(expirationHours) * time.Hour),
		MaxAttempts:        5, // Default maximum attempts
		AttemptCount:       0,
		Status:             ActivationStatusPending,
		SecurityEvents:     []SecurityEvent{},
		RiskScore:          0,
		DeliveryAttempts:   0,
		DeliveryStatus:     DeliveryStatusPending,
		DeliveryErrors:     []DeliveryError{},
		CreatedBy:          createdBy,
		UpdatedBy:          createdBy,
	}

	// Add creation security event
	activation.addSecurityEvent(SecurityEventCreated, nil, nil, map[string]interface{}{
		"expiration_hours": expirationHours,
		"max_attempts":     activation.MaxAttempts,
	}, 0, "Activation request created")

	return activation, nil
}

// ValidateActivationCode validates the provided activation code
func (ra *RenterActivation) ValidateActivationCode(
	code string,
	clientIP net.IP,
	userAgent string,
	validatedBy domain.ID,
) error {

	// Check if activation is in valid state
	if err := ra.validateActivationState(); err != nil {
		return err
	}

	// Record attempt
	ra.AttemptCount++
	ra.UpdatedBy = validatedBy
	ra.UpdatedAt = time.Now()

	ipStr := ""
	if clientIP != nil {
		ipStr = clientIP.String()
	}

	// Check rate limiting
	if ra.AttemptCount > ra.MaxAttempts {
		ra.Status = ActivationStatusFailed
		ra.addSecurityEvent(SecurityEventRateLimited, &ipStr, &userAgent, map[string]interface{}{
			"attempt_count": ra.AttemptCount,
			"max_attempts":  ra.MaxAttempts,
		}, 80, "Too many failed attempts")
		return fmt.Errorf("maximum attempts exceeded")
	}

	// Validate the activation code
	err := bcrypt.CompareHashAndPassword([]byte(ra.ActivationCodeHash), []byte(code))
	if err != nil {
		ra.Status = ActivationStatusAttempted
		ra.addSecurityEvent(SecurityEventFailed, &ipStr, &userAgent, map[string]interface{}{
			"attempt_count": ra.AttemptCount,
			"code_length":   len(code),
		}, 40, "Invalid activation code provided")

		// Check if this was the last attempt
		if ra.AttemptCount >= ra.MaxAttempts {
			ra.Status = ActivationStatusFailed
			ra.addSecurityEvent(SecurityEventRateLimited, &ipStr, &userAgent, map[string]interface{}{
				"final_attempt": true,
			}, 90, "Maximum attempts reached - activation failed")
		}

		return fmt.Errorf("invalid activation code")
	}

	// Success - complete the activation
	now := time.Now()
	ra.Status = ActivationStatusCompleted
	ra.ActivatedAt = &now
	ra.ActivationIP = &ipStr
	ra.UserAgent = &userAgent

	ra.addSecurityEvent(SecurityEventSuccessful, &ipStr, &userAgent, map[string]interface{}{
		"attempt_count":    ra.AttemptCount,
		"time_to_activate": now.Sub(ra.CreatedAt).String(),
	}, 0, "Activation completed successfully")

	// Recalculate risk score
	ra.recalculateRiskScore()

	return nil
}

// MarkAsDelivered marks the activation code as delivered
func (ra *RenterActivation) MarkAsDelivered(
	provider string,
	deliveryID string,
	deliveredBy domain.ID,
) error {

	if ra.Status != ActivationStatusPending {
		return fmt.Errorf("can only mark pending activations as delivered")
	}

	ra.Status = ActivationStatusDelivered
	ra.DeliveryStatus = DeliveryStatusSent
	ra.DeliveryAttempts++
	ra.DeliveryProvider = &provider
	now := time.Now()
	ra.LastDeliveryAttempt = &now
	ra.UpdatedBy = deliveredBy
	ra.UpdatedAt = now

	ra.addSecurityEvent(SecurityEventDelivered, nil, nil, map[string]interface{}{
		"provider":    provider,
		"delivery_id": deliveryID,
	}, 0, fmt.Sprintf("Activation code delivered via %s", provider))

	return nil
}

// MarkDeliveryFailed marks a delivery attempt as failed
func (ra *RenterActivation) MarkDeliveryFailed(
	provider, errorCode, errorMessage string,
	retryable bool,
	updatedBy domain.ID,
) error {

	ra.DeliveryAttempts++
	now := time.Now()
	ra.LastDeliveryAttempt = &now
	ra.UpdatedBy = updatedBy
	ra.UpdatedAt = now

	// Add delivery error
	deliveryError := DeliveryError{
		Timestamp: now,
		Provider:  provider,
		ErrorCode: errorCode,
		Message:   errorMessage,
		Retryable: retryable,
	}
	ra.DeliveryErrors = append(ra.DeliveryErrors, deliveryError)

	// Update delivery status
	if retryable && ra.DeliveryAttempts < 3 {
		ra.DeliveryStatus = DeliveryStatusPending // Allow retry
	} else {
		ra.DeliveryStatus = DeliveryStatusFailed
	}

	ra.addSecurityEvent(SecurityEventFailed, nil, nil, map[string]interface{}{
		"provider":   provider,
		"error_code": errorCode,
		"error_msg":  errorMessage,
		"retryable":  retryable,
		"attempt":    ra.DeliveryAttempts,
	}, 20, fmt.Sprintf("Delivery failed: %s", errorMessage))

	return nil
}

// Cancel cancels the activation request
func (ra *RenterActivation) Cancel(reason string, cancelledBy domain.ID) error {
	if ra.Status == ActivationStatusCompleted {
		return fmt.Errorf("cannot cancel completed activation")
	}

	if ra.Status == ActivationStatusCancelled {
		return fmt.Errorf("activation is already cancelled")
	}

	ra.Status = ActivationStatusCancelled
	ra.UpdatedBy = cancelledBy
	ra.UpdatedAt = time.Now()

	ra.addSecurityEvent(SecurityEventCancelled, nil, nil, map[string]interface{}{
		"reason":       reason,
		"cancelled_by": cancelledBy.String(),
	}, 0, fmt.Sprintf("Activation cancelled: %s", reason))

	return nil
}

// Expire marks the activation as expired
func (ra *RenterActivation) Expire() error {
	if ra.Status == ActivationStatusCompleted {
		return fmt.Errorf("cannot expire completed activation")
	}

	if ra.Status == ActivationStatusExpired {
		return nil // Already expired
	}

	ra.Status = ActivationStatusExpired
	ra.UpdatedAt = time.Now()

	ra.addSecurityEvent(SecurityEventExpired, nil, nil, map[string]interface{}{
		"expired_at":      time.Now().Format(time.RFC3339),
		"original_expiry": ra.ExpiresAt.Format(time.RFC3339),
	}, 10, "Activation expired")

	return nil
}

// IsExpired checks if the activation has expired
func (ra *RenterActivation) IsExpired() bool {
	return time.Now().After(ra.ExpiresAt)
}

// IsCompleted checks if activation was completed successfully
func (ra *RenterActivation) IsCompleted() bool {
	return ra.Status == ActivationStatusCompleted
}

// CanAttemptActivation checks if activation can be attempted
func (ra *RenterActivation) CanAttemptActivation() bool {
	return ra.Status == ActivationStatusDelivered &&
		!ra.IsExpired() &&
		ra.AttemptCount < ra.MaxAttempts
}

// GetRemainingAttempts returns the number of remaining attempts
func (ra *RenterActivation) GetRemainingAttempts() int {
	remaining := ra.MaxAttempts - ra.AttemptCount
	if remaining < 0 {
		return 0
	}
	return remaining
}

// GetTimeUntilExpiration returns the time until expiration
func (ra *RenterActivation) GetTimeUntilExpiration() time.Duration {
	if ra.IsExpired() {
		return 0
	}
	return time.Until(ra.ExpiresAt)
}

// GetRiskScore returns the current risk score
func (ra *RenterActivation) GetRiskScore() int {
	return ra.RiskScore
}

// GetSecurityEvents returns all security events
func (ra *RenterActivation) GetSecurityEvents() []SecurityEvent {
	return ra.SecurityEvents
}

// GetHighRiskEvents returns security events with high risk scores
func (ra *RenterActivation) GetHighRiskEvents() []SecurityEvent {
	var highRiskEvents []SecurityEvent
	for _, event := range ra.SecurityEvents {
		if event.RiskScore >= 50 {
			highRiskEvents = append(highRiskEvents, event)
		}
	}
	return highRiskEvents
}

// Private methods

// validateActivationState validates if activation is in a valid state for code validation
func (ra *RenterActivation) validateActivationState() error {
	if ra.IsExpired() {
		ra.Status = ActivationStatusExpired
		return fmt.Errorf("activation has expired")
	}

	if ra.Status == ActivationStatusCompleted {
		return fmt.Errorf("activation already completed")
	}

	if ra.Status == ActivationStatusFailed {
		return fmt.Errorf("activation has failed")
	}

	if ra.Status == ActivationStatusCancelled {
		return fmt.Errorf("activation was cancelled")
	}

	if ra.Status == ActivationStatusPending {
		return fmt.Errorf("activation code has not been delivered yet")
	}

	return nil
}

// addSecurityEvent adds a security event to the activation
func (ra *RenterActivation) addSecurityEvent(
	eventType SecurityEventType,
	ipAddress *string,
	userAgent *string,
	details map[string]interface{},
	riskScore int,
	description string,
) {
	event := SecurityEvent{
		Type:        eventType,
		Timestamp:   time.Now(),
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		Details:     details,
		RiskScore:   riskScore,
		Description: description,
	}

	ra.SecurityEvents = append(ra.SecurityEvents, event)

	// Update overall risk score if this event has higher risk
	if riskScore > ra.RiskScore {
		ra.RiskScore = riskScore
	}
}

// recalculateRiskScore recalculates the overall risk score based on all events
func (ra *RenterActivation) recalculateRiskScore() {
	maxRisk := 0
	for _, event := range ra.SecurityEvents {
		if event.RiskScore > maxRisk {
			maxRisk = event.RiskScore
		}
	}

	// Apply additional risk factors
	if ra.AttemptCount > 2 {
		maxRisk += 10
	}

	if len(ra.DeliveryErrors) > 0 {
		maxRisk += 5
	}

	// Cap at 100
	if maxRisk > 100 {
		maxRisk = 100
	}

	ra.RiskScore = maxRisk
}

// generateSecureActivationCode generates a cryptographically secure activation code
func generateSecureActivationCode() (string, error) {
	// Generate 32 bytes of random data (256 bits)
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	// Convert to alphanumeric string (avoiding ambiguous characters)
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 40) // Resulting in a 40-character code

	for i := range code {
		code[i] = charset[int(bytes[i%32])%len(charset)]
	}

	// Format as groups of 8 characters separated by dashes
	result := string(code)
	formatted := fmt.Sprintf("%s-%s-%s-%s-%s",
		result[0:8], result[8:16], result[16:24], result[24:32], result[32:40])

	return formatted, nil
}

// Database interface implementations

// ActivationStatus validation and database methods
func (as ActivationStatus) IsValid() bool {
	switch as {
	case ActivationStatusPending, ActivationStatusDelivered, ActivationStatusAttempted,
		ActivationStatusCompleted, ActivationStatusExpired, ActivationStatusFailed,
		ActivationStatusCancelled:
		return true
	}
	return false
}

func (as ActivationStatus) String() string {
	return string(as)
}

func (as *ActivationStatus) Scan(value interface{}) error {
	if value == nil {
		*as = ActivationStatusPending
		return nil
	}

	switch s := value.(type) {
	case string:
		*as = ActivationStatus(s)
	case []byte:
		*as = ActivationStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into ActivationStatus", value)
	}

	if !as.IsValid() {
		return fmt.Errorf("invalid ActivationStatus: %s", string(*as))
	}

	return nil
}

func (as ActivationStatus) Value() (driver.Value, error) {
	return string(as), nil
}

// NotificationDeliveryStatus validation and database methods
func (nds NotificationDeliveryStatus) IsValid() bool {
	switch nds {
	case DeliveryStatusPending, DeliveryStatusSent, DeliveryStatusFailed,
		DeliveryStatusBounced, DeliveryStatusClicked:
		return true
	}
	return false
}

func (nds NotificationDeliveryStatus) String() string {
	return string(nds)
}

func (nds *NotificationDeliveryStatus) Scan(value interface{}) error {
	if value == nil {
		*nds = DeliveryStatusPending
		return nil
	}

	switch s := value.(type) {
	case string:
		*nds = NotificationDeliveryStatus(s)
	case []byte:
		*nds = NotificationDeliveryStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into NotificationDeliveryStatus", value)
	}

	if !nds.IsValid() {
		return fmt.Errorf("invalid NotificationDeliveryStatus: %s", string(*nds))
	}

	return nil
}

func (nds NotificationDeliveryStatus) Value() (driver.Value, error) {
	return string(nds), nil
}

// JSONB field implementations
func (se *SecurityEvent) Scan(value interface{}) error {
	return scanJSONValue(value, se)
}

func (se SecurityEvent) Value() (driver.Value, error) {
	return json.Marshal(se)
}

func (de *DeliveryError) Scan(value interface{}) error {
	return scanJSONValue(value, de)
}

func (de DeliveryError) Value() (driver.Value, error) {
	return json.Marshal(de)
}

// Table name for GORM
func (RenterActivation) TableName() string {
	return "rental.renter_activations"
}

// String methods for enums
func (set SecurityEventType) String() string {
	return string(set)
}

// Validation methods
func (set SecurityEventType) IsValid() bool {
	switch set {
	case SecurityEventCreated, SecurityEventDelivered, SecurityEventAttempted,
		SecurityEventSuccessful, SecurityEventFailed, SecurityEventSuspicious,
		SecurityEventRateLimited, SecurityEventExpired, SecurityEventCancelled:
		return true
	}
	return false
}

// Helper functions for working with security events
func (ra *RenterActivation) HasSecurityEvents() bool {
	return len(ra.SecurityEvents) > 0
}

func (ra *RenterActivation) GetEventsByType(eventType SecurityEventType) []SecurityEvent {
	var events []SecurityEvent
	for _, event := range ra.SecurityEvents {
		if event.Type == eventType {
			events = append(events, event)
		}
	}
	return events
}

func (ra *RenterActivation) GetLatestEvent() *SecurityEvent {
	if len(ra.SecurityEvents) == 0 {
		return nil
	}
	return &ra.SecurityEvents[len(ra.SecurityEvents)-1]
}

// IP address helper methods
func (ra *RenterActivation) GetActivationIPAddress() net.IP {
	if ra.ActivationIP == nil {
		return nil
	}
	return net.ParseIP(*ra.ActivationIP)
}

func (ra *RenterActivation) HasSuspiciousActivity() bool {
	for _, event := range ra.SecurityEvents {
		if event.Type == SecurityEventSuspicious || event.RiskScore >= 70 {
			return true
		}
	}
	return false
}

// Summary methods for reporting
func (ra *RenterActivation) GetActivationSummary() map[string]interface{} {
	summary := map[string]interface{}{
		"id":                 ra.ID.String(),
		"renter_profile_id":  ra.RenterProfileID.String(),
		"user_id":            ra.UserID.String(),
		"status":             ra.Status.String(),
		"created_at":         ra.CreatedAt.Format(time.RFC3339),
		"expires_at":         ra.ExpiresAt.Format(time.RFC3339),
		"is_expired":         ra.IsExpired(),
		"attempt_count":      ra.AttemptCount,
		"max_attempts":       ra.MaxAttempts,
		"remaining_attempts": ra.GetRemainingAttempts(),
		"risk_score":         ra.RiskScore,
		"delivery_status":    ra.DeliveryStatus.String(),
		"delivery_attempts":  ra.DeliveryAttempts,
		"security_events":    len(ra.SecurityEvents),
		"high_risk_events":   len(ra.GetHighRiskEvents()),
		"has_suspicious":     ra.HasSuspiciousActivity(),
	}

	if ra.ActivatedAt != nil {
		summary["activated_at"] = ra.ActivatedAt.Format(time.RFC3339)
		summary["time_to_activate"] = ra.ActivatedAt.Sub(ra.CreatedAt).String()
	}

	if !ra.IsExpired() {
		summary["time_until_expiration"] = ra.GetTimeUntilExpiration().String()
	}

	return summary
}
