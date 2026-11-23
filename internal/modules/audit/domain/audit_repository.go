package domain

import (
	"context"
	"time"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	"maagi/internal/shared/domain"
)

// AuditRepository defines the interface for audit event persistence
type AuditRepository interface {
	// Create operations
	RecordEvent(ctx context.Context, event *auditpb.AuditEvent) error
	RecordEvents(ctx context.Context, events []*auditpb.AuditEvent) error

	// Query operations
	QueryEvents(ctx context.Context, filter *auditpb.AuditEventFilter, limit int32, offset string) ([]*auditpb.AuditEvent, string, int64, error)
	GetAuditTrail(ctx context.Context, resourceType, resourceID, tenantID string, startTime, endTime *time.Time, limit int32) ([]*auditpb.AuditEvent, int64, error)
	GetEventByID(ctx context.Context, eventID string) (*auditpb.AuditEvent, error)

	// Analytics operations
	GetAuditStats(ctx context.Context, tenantID string, startTime, endTime *time.Time, granularity string) (*auditpb.AuditStatistics, error)

	// Maintenance operations
	DeleteOldEvents(ctx context.Context, cutoffDate time.Time) (int64, error)
	CreatePartition(ctx context.Context, startDate, endDate time.Time) error
	HealthCheck(ctx context.Context) error
}

// AuditEventService defines the business logic interface for audit operations
type AuditEventService interface {
	// Event recording
	RecordEvent(ctx context.Context, event *auditpb.AuditEvent, async bool) (*auditpb.RecordEventResponse, error)
	RecordEvents(ctx context.Context, events []*auditpb.AuditEvent, async bool) (*auditpb.RecordEventsResponse, error)

	// Event querying
	QueryEvents(ctx context.Context, req *auditpb.QueryEventsRequest) (*auditpb.QueryEventsResponse, error)
	GetAuditTrail(ctx context.Context, req *auditpb.GetAuditTrailRequest) (*auditpb.GetAuditTrailResponse, error)

	// Analytics
	GetAuditStats(ctx context.Context, req *auditpb.GetAuditStatsRequest) (*auditpb.GetAuditStatsResponse, error)

	// Streaming
	StreamEvents(ctx context.Context, filter *auditpb.AuditEventFilter, includeHistorical bool) (<-chan *auditpb.AuditEvent, error)

	// Maintenance
	CleanupOldEvents(ctx context.Context, retentionPeriod time.Duration) (int64, error)
	CreateTimePartition(ctx context.Context, date time.Time) error
}

// AuditEventEnricher enriches audit events with additional context
type AuditEventEnricher interface {
	EnrichEvent(ctx context.Context, event *auditpb.AuditEvent) error
	AddGeolocation(ctx context.Context, event *auditpb.AuditEvent, clientIP string) error
	AddUserContext(ctx context.Context, event *auditpb.AuditEvent, userID domain.ID) error
	AddTenantContext(ctx context.Context, event *auditpb.AuditEvent, tenantID domain.ID) error
	AddSecurityContext(ctx context.Context, event *auditpb.AuditEvent) error
}

// AuditEventValidator validates audit events
type AuditEventValidator interface {
	ValidateEvent(event *auditpb.AuditEvent) error
	ValidateFilter(filter *auditpb.AuditEventFilter) error
	SanitizePayload(payload interface{}) interface{}
	MaskSensitiveData(event *auditpb.AuditEvent) error
}