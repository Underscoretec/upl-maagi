package audit

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditservice "maagi/internal/modules/audit/application/services"
	"maagi/internal/shared/domain"
)

// AccessLevel represents the level of data access
type AccessLevel string

const (
	AccessLevelMasked    AccessLevel = "masked"
	AccessLevelFull      AccessLevel = "full"
	AccessLevelEncrypted AccessLevel = "encrypted"
)

// AccessAction represents the type of access action
type AccessAction string

const (
	AccessActionView   AccessAction = "view"
	AccessActionModify AccessAction = "modify"
	AccessActionDelete AccessAction = "delete"
	AccessActionExport AccessAction = "export"
)

// SensitiveAccessEvent represents a sensitive data access event
type SensitiveAccessEvent struct {
	TenantID           domain.ID
	UserID             domain.ID
	SessionID          string
	CorrelationID      string
	ResourceType       string            // "bank_account", "owner_document", "owner_profile"
	ResourceID         string
	FieldsAccessed     []string          // ["account_number", "iban"]
	AccessLevel        AccessLevel       // "masked", "full", "encrypted"
	Action             AccessAction      // "view", "modify", "delete", "export"
	DataClassification string            // "CRITICAL", "HIGH", "MEDIUM"
	IPAddress          string
	UserAgent          string
	Success            bool
	FailureReason      string
	BeforeValue        map[string]string // For modifications (values should already be masked)
	AfterValue         map[string]string // For modifications (values should already be masked)
}

// SensitiveDataAuditor wraps the existing AuditService for PII/financial data access
type SensitiveDataAuditor struct {
	auditService *auditservice.AuditService
	logger       domain.Logger
}

// NewSensitiveDataAuditor creates a new sensitive data auditor
func NewSensitiveDataAuditor(
	auditService *auditservice.AuditService,
	logger domain.Logger,
) *SensitiveDataAuditor {
	return &SensitiveDataAuditor{
		auditService: auditService,
		logger:       logger,
	}
}

// LogAccess records a sensitive data access event using the existing audit infrastructure
func (a *SensitiveDataAuditor) LogAccess(ctx context.Context, event SensitiveAccessEvent) error {
	// Generate unique event ID
	eventID := uuid.New().String()

	// Get correlation ID from context or event
	correlationID := event.CorrelationID
	if correlationID == "" {
		correlationID = getCorrelationIDFromContext(ctx)
	}

	// Build the audit event using existing protobuf structures
	auditEvent := &auditpb.AuditEvent{
		EventId:       eventID,
		Timestamp:     timestamppb.Now(),
		CorrelationId: correlationID,

		// Mark as COMPLIANCE_EVENT for sensitive data
		EventType:   auditpb.AuditEventType_AUDIT_EVENT_TYPE_COMPLIANCE_EVENT,
		Category:    "sensitive_data_access",
		Subcategory: event.ResourceType,

		// Severity based on data classification
		Severity: mapClassificationToSeverity(event.DataClassification),

		// Service context
		ServiceContext: &auditpb.ServiceContext{
			ServiceName: "owner-service",
			MethodName:  string(event.Action) + "_" + event.ResourceType,
			Protocol:    "rest",
		},

		// User context
		UserContext: &auditpb.UserContext{
			UserId:    event.UserID.String(),
			TenantId:  event.TenantID.String(),
			SessionId: event.SessionID,
		},

		// Request context
		RequestContext: &auditpb.RequestContext{
			ClientIp:  event.IPAddress,
			UserAgent: event.UserAgent,
		},

		// Resource context - key for tracking what was accessed
		ResourceContext: &auditpb.ResourceContext{
			ResourceType:   event.ResourceType,
			ResourceId:     event.ResourceID,
			OperationType:  mapActionToOperationString(event.Action),
			AffectedFields: event.FieldsAccessed,
			BeforeValues:   mapToStructpb(event.BeforeValue),
			AfterValues:    mapToStructpb(event.AfterValue),
		},

		// Security context
		SecurityContext: &auditpb.SecurityContext{
			RiskLevel:   mapClassificationToRiskLevel(event.DataClassification),
			RiskFactors: buildRiskFactors(event),
		},

		// Custom metadata for sensitive data tracking
		Metadata: map[string]string{
			"data_classification": event.DataClassification,
			"access_level":        string(event.AccessLevel),
			"fields_accessed":     strings.Join(event.FieldsAccessed, ","),
			"success":             boolToString(event.Success),
		},

		Tags: []string{
			"sensitive_data",
			"pii_access",
			event.DataClassification,
			event.ResourceType,
		},
	}

	// Add error context if access failed
	if !event.Success {
		auditEvent.ErrorContext = &auditpb.ErrorContext{
			ErrorMessage: event.FailureReason,
			ErrorType:    "access_denied",
		}
	}

	// Use existing audit service to record (async for performance)
	_, err := a.auditService.RecordEvent(ctx, auditEvent, true)
	if err != nil {
		a.logger.Error("Failed to record sensitive data access audit",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "resource_type", Value: event.ResourceType},
			domain.Field{Key: "resource_id", Value: event.ResourceID})
		return err
	}

	a.logger.Debug("Sensitive data access logged",
		domain.Field{Key: "event_id", Value: eventID},
		domain.Field{Key: "resource_type", Value: event.ResourceType},
		domain.Field{Key: "action", Value: string(event.Action)},
		domain.Field{Key: "classification", Value: event.DataClassification})

	return nil
}

// LogBankAccountAccess is a convenience method for logging bank account access
func (a *SensitiveDataAuditor) LogBankAccountAccess(
	ctx context.Context,
	tenantID, userID domain.ID,
	accountID string,
	fieldsAccessed []string,
	accessLevel AccessLevel,
	action AccessAction,
	success bool,
	failureReason string,
) error {
	return a.LogAccess(ctx, SensitiveAccessEvent{
		TenantID:           tenantID,
		UserID:             userID,
		SessionID:          getSessionIDFromContext(ctx),
		ResourceType:       "bank_account",
		ResourceID:         accountID,
		FieldsAccessed:     fieldsAccessed,
		AccessLevel:        accessLevel,
		Action:             action,
		DataClassification: "CRITICAL",
		IPAddress:          getClientIPFromContext(ctx),
		UserAgent:          getUserAgentFromContext(ctx),
		Success:            success,
		FailureReason:      failureReason,
	})
}

// LogOwnerDocumentAccess is a convenience method for logging document access
func (a *SensitiveDataAuditor) LogOwnerDocumentAccess(
	ctx context.Context,
	tenantID, userID domain.ID,
	documentID string,
	documentType string,
	accessLevel AccessLevel,
	action AccessAction,
	success bool,
	failureReason string,
) error {
	classification := "HIGH"
	if documentType == "passport" || documentType == "identity_card" {
		classification = "CRITICAL"
	}

	return a.LogAccess(ctx, SensitiveAccessEvent{
		TenantID:           tenantID,
		UserID:             userID,
		SessionID:          getSessionIDFromContext(ctx),
		ResourceType:       "owner_document",
		ResourceID:         documentID,
		FieldsAccessed:     []string{documentType},
		AccessLevel:        accessLevel,
		Action:             action,
		DataClassification: classification,
		IPAddress:          getClientIPFromContext(ctx),
		UserAgent:          getUserAgentFromContext(ctx),
		Success:            success,
		FailureReason:      failureReason,
	})
}

// LogOwnerProfileAccess is a convenience method for logging owner profile access
func (a *SensitiveDataAuditor) LogOwnerProfileAccess(
	ctx context.Context,
	tenantID, userID domain.ID,
	ownerID string,
	fieldsAccessed []string,
	accessLevel AccessLevel,
	action AccessAction,
	success bool,
	failureReason string,
) error {
	// Determine classification based on fields accessed
	classification := "MEDIUM"
	for _, field := range fieldsAccessed {
		if field == "passport_number" || field == "national_id" {
			classification = "CRITICAL"
			break
		}
		if field == "tax_id" || field == "date_of_birth" {
			classification = "HIGH"
		}
	}

	return a.LogAccess(ctx, SensitiveAccessEvent{
		TenantID:           tenantID,
		UserID:             userID,
		SessionID:          getSessionIDFromContext(ctx),
		ResourceType:       "owner_profile",
		ResourceID:         ownerID,
		FieldsAccessed:     fieldsAccessed,
		AccessLevel:        accessLevel,
		Action:             action,
		DataClassification: classification,
		IPAddress:          getClientIPFromContext(ctx),
		UserAgent:          getUserAgentFromContext(ctx),
		Success:            success,
		FailureReason:      failureReason,
	})
}

// LogDataModification logs a sensitive data modification with before/after values
func (a *SensitiveDataAuditor) LogDataModification(
	ctx context.Context,
	tenantID, userID domain.ID,
	resourceType, resourceID string,
	fieldsModified []string,
	beforeValues, afterValues map[string]string,
	classification string,
	success bool,
	failureReason string,
) error {
	return a.LogAccess(ctx, SensitiveAccessEvent{
		TenantID:           tenantID,
		UserID:             userID,
		SessionID:          getSessionIDFromContext(ctx),
		ResourceType:       resourceType,
		ResourceID:         resourceID,
		FieldsAccessed:     fieldsModified,
		AccessLevel:        AccessLevelFull,
		Action:             AccessActionModify,
		DataClassification: classification,
		IPAddress:          getClientIPFromContext(ctx),
		UserAgent:          getUserAgentFromContext(ctx),
		Success:            success,
		FailureReason:      failureReason,
		BeforeValue:        beforeValues,
		AfterValue:         afterValues,
	})
}

// Helper functions

func getCorrelationIDFromContext(ctx context.Context) string {
	if correlationID, ok := ctx.Value("correlation_id").(string); ok {
		return correlationID
	}
	if correlationID, ok := ctx.Value("request_id").(string); ok {
		return correlationID
	}
	return uuid.New().String()
}

func getSessionIDFromContext(ctx context.Context) string {
	if sessionID, ok := ctx.Value("session_id").(string); ok {
		return sessionID
	}
	return ""
}

func getClientIPFromContext(ctx context.Context) string {
	if clientIP, ok := ctx.Value("client_ip").(string); ok {
		return clientIP
	}
	return ""
}

func getUserAgentFromContext(ctx context.Context) string {
	if userAgent, ok := ctx.Value("user_agent").(string); ok {
		return userAgent
	}
	return ""
}

func mapClassificationToSeverity(classification string) auditpb.AuditSeverity {
	switch classification {
	case "CRITICAL":
		return auditpb.AuditSeverity_AUDIT_SEVERITY_CRITICAL
	case "HIGH":
		return auditpb.AuditSeverity_AUDIT_SEVERITY_HIGH
	case "MEDIUM":
		return auditpb.AuditSeverity_AUDIT_SEVERITY_MEDIUM
	default:
		return auditpb.AuditSeverity_AUDIT_SEVERITY_LOW
	}
}

func mapClassificationToRiskLevel(classification string) auditpb.RiskLevel {
	switch classification {
	case "CRITICAL":
		return auditpb.RiskLevel_RISK_LEVEL_CRITICAL
	case "HIGH":
		return auditpb.RiskLevel_RISK_LEVEL_HIGH
	case "MEDIUM":
		return auditpb.RiskLevel_RISK_LEVEL_MEDIUM
	default:
		return auditpb.RiskLevel_RISK_LEVEL_LOW
	}
}

func mapActionToOperationString(action AccessAction) string {
	switch action {
	case AccessActionView:
		return "read"
	case AccessActionModify:
		return "update"
	case AccessActionDelete:
		return "delete"
	case AccessActionExport:
		return "read"
	default:
		return "unknown"
	}
}

func buildRiskFactors(event SensitiveAccessEvent) []string {
	factors := []string{}

	if event.DataClassification == "CRITICAL" {
		factors = append(factors, "critical_data_access")
	}

	if event.AccessLevel == AccessLevelFull {
		factors = append(factors, "unmasked_data_access")
	}

	if event.Action == AccessActionExport {
		factors = append(factors, "data_export")
	}

	if !event.Success {
		factors = append(factors, "access_denied")
	}

	return factors
}

func mapToStructpb(values map[string]string) *structpb.Struct {
	if values == nil || len(values) == 0 {
		return nil
	}

	// Convert map[string]string to map[string]interface{} for structpb
	iface := make(map[string]interface{})
	for k, v := range values {
		iface[k] = v
	}

	s, err := structpb.NewStruct(iface)
	if err != nil {
		return nil
	}
	return s
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// Context key types for type-safe context access
type contextKey string

const (
	ContextKeyTenantID      contextKey = "tenant_id"
	ContextKeyUserID        contextKey = "user_id"
	ContextKeySessionID     contextKey = "session_id"
	ContextKeyCorrelationID contextKey = "correlation_id"
	ContextKeyClientIP      contextKey = "client_ip"
	ContextKeyUserAgent     contextKey = "user_agent"
)

// ContextWithSensitiveAuditInfo adds audit-relevant info to context
func ContextWithSensitiveAuditInfo(
	ctx context.Context,
	sessionID, correlationID, clientIP, userAgent string,
) context.Context {
	ctx = context.WithValue(ctx, ContextKeySessionID, sessionID)
	ctx = context.WithValue(ctx, ContextKeyCorrelationID, correlationID)
	ctx = context.WithValue(ctx, ContextKeyClientIP, clientIP)
	ctx = context.WithValue(ctx, ContextKeyUserAgent, userAgent)
	return ctx
}

// SensitiveDataAccessReport represents a summary of sensitive data access
type SensitiveDataAccessReport struct {
	TenantID         string                   `json:"tenant_id"`
	StartDate        time.Time                `json:"start_date"`
	EndDate          time.Time                `json:"end_date"`
	TotalAccesses    int64                    `json:"total_accesses"`
	ByClassification map[string]int64         `json:"by_classification"`
	ByResourceType   map[string]int64         `json:"by_resource_type"`
	ByUser           map[string]int64         `json:"by_user"`
	FailedAccesses   int64                    `json:"failed_accesses"`
	UnmaskedAccesses int64                    `json:"unmasked_accesses"`
	Events           []SensitiveAccessSummary `json:"events,omitempty"`
}

// SensitiveAccessSummary is a summary of a single access event
type SensitiveAccessSummary struct {
	Timestamp      time.Time `json:"timestamp"`
	UserID         string    `json:"user_id"`
	ResourceType   string    `json:"resource_type"`
	ResourceID     string    `json:"resource_id"`
	Action         string    `json:"action"`
	Classification string    `json:"classification"`
	AccessLevel    string    `json:"access_level"`
	Success        bool      `json:"success"`
}
