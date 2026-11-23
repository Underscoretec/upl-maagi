package audit

import (
	"context"
	"strings"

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

// RenterSensitiveAccessEvent represents a sensitive data access event for renter data
type RenterSensitiveAccessEvent struct {
	TenantID           domain.ID
	UserID             domain.ID
	SessionID          string
	CorrelationID      string
	ResourceType       string            // "renter_identity", "renter_document"
	ResourceID         string
	FieldsAccessed     []string          // ["passport_number", "national_id"]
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

// RenterSensitiveDataAuditor wraps the existing AuditService for renter PII access
type RenterSensitiveDataAuditor struct {
	auditService *auditservice.AuditService
	logger       domain.Logger
}

// NewRenterSensitiveDataAuditor creates a new renter sensitive data auditor
func NewRenterSensitiveDataAuditor(
	auditService *auditservice.AuditService,
	logger domain.Logger,
) *RenterSensitiveDataAuditor {
	return &RenterSensitiveDataAuditor{
		auditService: auditService,
		logger:       logger,
	}
}

// LogAccess records a sensitive data access event using the existing audit infrastructure
func (a *RenterSensitiveDataAuditor) LogAccess(ctx context.Context, event RenterSensitiveAccessEvent) error {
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
			ServiceName: "rental-service",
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
			"renter_data",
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
		a.logger.Error("Failed to record renter sensitive data access audit",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "resource_type", Value: event.ResourceType},
			domain.Field{Key: "resource_id", Value: event.ResourceID})
		return err
	}

	a.logger.Debug("Renter sensitive data access logged",
		domain.Field{Key: "event_id", Value: eventID},
		domain.Field{Key: "resource_type", Value: event.ResourceType},
		domain.Field{Key: "action", Value: string(event.Action)},
		domain.Field{Key: "classification", Value: event.DataClassification})

	return nil
}

// LogRenterIdentityAccess is a convenience method for logging renter identity access
func (a *RenterSensitiveDataAuditor) LogRenterIdentityAccess(
	ctx context.Context,
	tenantID, userID domain.ID,
	renterProfileID string,
	fieldsAccessed []string,
	accessLevel AccessLevel,
	action AccessAction,
	success bool,
	failureReason string,
) error {
	// Determine classification based on fields accessed
	classification := "HIGH"
	for _, field := range fieldsAccessed {
		if field == "passport_number" || field == "national_id" {
			classification = "CRITICAL"
			break
		}
	}

	return a.LogAccess(ctx, RenterSensitiveAccessEvent{
		TenantID:           tenantID,
		UserID:             userID,
		SessionID:          getSessionIDFromContext(ctx),
		ResourceType:       "renter_identity",
		ResourceID:         renterProfileID,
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

// LogRenterDocumentAccess is a convenience method for logging renter document access
func (a *RenterSensitiveDataAuditor) LogRenterDocumentAccess(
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
	if documentType == "passport" || documentType == "identity_card" || documentType == "national_id" {
		classification = "CRITICAL"
	}

	return a.LogAccess(ctx, RenterSensitiveAccessEvent{
		TenantID:           tenantID,
		UserID:             userID,
		SessionID:          getSessionIDFromContext(ctx),
		ResourceType:       "renter_document",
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

func buildRiskFactors(event RenterSensitiveAccessEvent) []string {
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
