package interceptors

import (
	"context"
	"fmt"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditDomain "maagi/internal/modules/audit/domain"
	"maagi/internal/shared/domain"
)

// AuditServiceAdapter adapts the domain audit service to the interceptor interface
type AuditServiceAdapter struct {
	auditService auditDomain.AuditEventService
	logger       domain.Logger
}

// NewAuditServiceAdapter creates a new audit service adapter
func NewAuditServiceAdapter(auditService auditDomain.AuditEventService, logger domain.Logger) AuditService {
	return &AuditServiceAdapter{
		auditService: auditService,
		logger:       logger,
	}
}

// RecordEvent records an audit event synchronously
func (a *AuditServiceAdapter) RecordEvent(ctx context.Context, event *auditpb.AuditEvent) error {
	response, err := a.auditService.RecordEvent(ctx, event, false) // synchronous
	if err != nil {
		a.logger.Error("Failed to record audit event via adapter",
			domain.Field{Key: "event_id", Value: event.EventId},
			domain.Field{Key: "error", Value: err},
		)
		return err
	}

	if !response.Success {
		a.logger.Error("Audit event recording failed",
			domain.Field{Key: "event_id", Value: event.EventId},
			domain.Field{Key: "message", Value: response.Message},
		)
		return fmt.Errorf("audit event recording failed: %s", response.Message)
	}

	return nil
}

// RecordEventAsync records an audit event asynchronously
func (a *AuditServiceAdapter) RecordEventAsync(ctx context.Context, event *auditpb.AuditEvent) error {
	response, err := a.auditService.RecordEvent(ctx, event, true) // asynchronous
	if err != nil {
		a.logger.Error("Failed to record audit event asynchronously via adapter",
			domain.Field{Key: "event_id", Value: event.EventId},
			domain.Field{Key: "error", Value: err},
		)
		return err
	}

	if !response.Success {
		a.logger.Warn("Async audit event recording reported failure",
			domain.Field{Key: "event_id", Value: event.EventId},
			domain.Field{Key: "message", Value: response.Message},
		)
		// For async operations, we might not want to return an error since
		// the request should continue processing even if audit fails
	}

	return nil
}