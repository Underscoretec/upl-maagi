package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditDomain "maagi/internal/modules/audit/domain"
	"maagi/internal/shared/domain"
)

// AuditService implements the domain audit event service interface
type AuditService struct {
	repository auditDomain.AuditRepository
	enricher   auditDomain.AuditEventEnricher
	validator  auditDomain.AuditEventValidator
	logger     domain.Logger
}

// NewAuditService creates a new audit service instance
func NewAuditService(
	repository auditDomain.AuditRepository,
	enricher auditDomain.AuditEventEnricher,
	validator auditDomain.AuditEventValidator,
	logger domain.Logger,
) *AuditService {
	return &AuditService{
		repository: repository,
		enricher:   enricher,
		validator:  validator,
		logger:     logger,
	}
}

// validateTenantAccess validates that the requesting user has access to the specified tenant
func (s *AuditService) validateTenantAccess(ctx context.Context, requestedTenantID string) error {
	// Extract authenticated user's tenant ID from context
	if userTenantID, ok := ctx.Value("tenant_id").(string); ok {
		if userTenantID != "" && requestedTenantID != "" && userTenantID != requestedTenantID {
			s.logger.Warn("Cross-tenant audit access denied",
				domain.Field{Key: "user_tenant_id", Value: userTenantID},
				domain.Field{Key: "requested_tenant_id", Value: requestedTenantID},
			)
			return fmt.Errorf("cross-tenant access denied: user tenant %s cannot access tenant %s", 
				userTenantID, requestedTenantID)
		}
	}
	
	// Extract from domain.ID type if available
	if userTenantID, ok := ctx.Value("tenant_id").(domain.ID); ok {
		userTenantStr := userTenantID.String()
		if userTenantStr != "" && requestedTenantID != "" && userTenantStr != requestedTenantID {
			s.logger.Warn("Cross-tenant audit access denied",
				domain.Field{Key: "user_tenant_id", Value: userTenantStr},
				domain.Field{Key: "requested_tenant_id", Value: requestedTenantID},
			)
			return fmt.Errorf("cross-tenant access denied: user tenant %s cannot access tenant %s", 
				userTenantStr, requestedTenantID)
		}
	}
	
	return nil
}

// RecordEvent records a single audit event
func (s *AuditService) RecordEvent(ctx context.Context, event *auditpb.AuditEvent, async bool) (*auditpb.RecordEventResponse, error) {
	s.logger.Debug("Recording audit event",
		domain.Field{Key: "event_id", Value: event.EventId},
		domain.Field{Key: "event_type", Value: event.EventType.String()},
		domain.Field{Key: "async", Value: async},
	)

	// Generate event ID if not provided
	if event.EventId == "" {
		event.EventId = uuid.New().String()
	}

	// Set timestamp if not provided
	if event.Timestamp == nil {
		event.Timestamp = timestamppb.Now()
	}

	// Validate event
	if err := s.validator.ValidateEvent(event); err != nil {
		s.logger.Error("Event validation failed", domain.Field{Key: "error", Value: err})
		return &auditpb.RecordEventResponse{
			Success: false,
			Message: fmt.Sprintf("Validation failed: %v", err),
			EventId: event.EventId,
		}, nil
	}

	// Enrich event with additional context
	if err := s.enricher.EnrichEvent(ctx, event); err != nil {
		s.logger.Warn("Event enrichment failed", domain.Field{Key: "error", Value: err})
		// Continue processing even if enrichment fails
	}

	// Mask sensitive data
	if err := s.validator.MaskSensitiveData(event); err != nil {
		s.logger.Warn("Sensitive data masking failed", domain.Field{Key: "error", Value: err})
	}

	// Record the event
	var err error
	if async {
		go func() {
			if recordErr := s.repository.RecordEvent(context.Background(), event); recordErr != nil {
				s.logger.Error("Async event recording failed",
					domain.Field{Key: "event_id", Value: event.EventId},
					domain.Field{Key: "error", Value: recordErr},
				)
			}
		}()
	} else {
		err = s.repository.RecordEvent(ctx, event)
	}

	if err != nil {
		s.logger.Error("Event recording failed",
			domain.Field{Key: "event_id", Value: event.EventId},
			domain.Field{Key: "error", Value: err},
		)
		return &auditpb.RecordEventResponse{
			Success: false,
			Message: fmt.Sprintf("Recording failed: %v", err),
			EventId: event.EventId,
		}, nil
	}

	s.logger.Info("Audit event recorded successfully",
		domain.Field{Key: "event_id", Value: event.EventId},
		domain.Field{Key: "event_type", Value: event.EventType.String()},
	)

	return &auditpb.RecordEventResponse{
		Success: true,
		Message: "Event recorded successfully",
		EventId: event.EventId,
	}, nil
}

// RecordEvents records multiple audit events
func (s *AuditService) RecordEvents(ctx context.Context, events []*auditpb.AuditEvent, async bool) (*auditpb.RecordEventsResponse, error) {
	s.logger.Debug("Recording bulk audit events",
		domain.Field{Key: "event_count", Value: len(events)},
		domain.Field{Key: "async", Value: async},
	)

	if len(events) == 0 {
		return &auditpb.RecordEventsResponse{
			Success:       true,
			Message:       "No events to record",
			RecordedCount: 0,
			FailedCount:   0,
			EventIds:      []string{},
		}, nil
	}

	// Process each event
	var eventIds []string
	var failedCount int32

	for _, event := range events {
		// Generate event ID if not provided
		if event.EventId == "" {
			event.EventId = uuid.New().String()
		}

		// Set timestamp if not provided
		if event.Timestamp == nil {
			event.Timestamp = timestamppb.Now()
		}

		eventIds = append(eventIds, event.EventId)

		// Validate event
		if err := s.validator.ValidateEvent(event); err != nil {
			s.logger.Warn("Bulk event validation failed",
				domain.Field{Key: "event_id", Value: event.EventId},
				domain.Field{Key: "error", Value: err},
			)
			failedCount++
			continue
		}

		// Enrich event
		if err := s.enricher.EnrichEvent(ctx, event); err != nil {
			s.logger.Warn("Bulk event enrichment failed",
				domain.Field{Key: "event_id", Value: event.EventId},
				domain.Field{Key: "error", Value: err},
			)
		}

		// Mask sensitive data
		if err := s.validator.MaskSensitiveData(event); err != nil {
			s.logger.Warn("Bulk sensitive data masking failed",
				domain.Field{Key: "event_id", Value: event.EventId},
				domain.Field{Key: "error", Value: err},
			)
		}
	}

	// Record valid events
	validEvents := make([]*auditpb.AuditEvent, 0, len(events))
	for _, event := range events {
		if err := s.validator.ValidateEvent(event); err == nil {
			validEvents = append(validEvents, event)
		}
	}

	var err error
	if async {
		go func() {
			if recordErr := s.repository.RecordEvents(context.Background(), validEvents); recordErr != nil {
				s.logger.Error("Async bulk event recording failed",
					domain.Field{Key: "error", Value: recordErr},
				)
			}
		}()
	} else {
		err = s.repository.RecordEvents(ctx, validEvents)
	}

	if err != nil {
		s.logger.Error("Bulk event recording failed", domain.Field{Key: "error", Value: err})
		return &auditpb.RecordEventsResponse{
			Success:       false,
			Message:       fmt.Sprintf("Bulk recording failed: %v", err),
			RecordedCount: 0,
			FailedCount:   int32(len(events)),
			EventIds:      eventIds,
		}, nil
	}

	recordedCount := int32(len(validEvents))
	
	s.logger.Info("Bulk audit events recorded",
		domain.Field{Key: "total_events", Value: len(events)},
		domain.Field{Key: "recorded_count", Value: recordedCount},
		domain.Field{Key: "failed_count", Value: failedCount},
	)

	return &auditpb.RecordEventsResponse{
		Success:       true,
		Message:       fmt.Sprintf("Recorded %d of %d events successfully", recordedCount, len(events)),
		RecordedCount: recordedCount,
		FailedCount:   failedCount,
		EventIds:      eventIds,
	}, nil
}

// QueryEvents queries audit events with filtering and pagination
func (s *AuditService) QueryEvents(ctx context.Context, req *auditpb.QueryEventsRequest) (*auditpb.QueryEventsResponse, error) {
	s.logger.Debug("Querying audit events",
		domain.Field{Key: "page_size", Value: req.PageSize},
		domain.Field{Key: "page_token", Value: req.PageToken},
	)

	// Validate request
	if req.Filter != nil {
		if err := s.validator.ValidateFilter(req.Filter); err != nil {
			return nil, fmt.Errorf("invalid filter: %w", err)
		}
	}

	// Set default page size if not specified
	pageSize := req.PageSize
	if pageSize == 0 {
		pageSize = 100
	}
	if pageSize > 1000 {
		pageSize = 1000 // Max page size
	}

	// Query events
	events, nextPageToken, totalCount, err := s.repository.QueryEvents(ctx, req.Filter, pageSize, req.PageToken)
	if err != nil {
		s.logger.Error("Event query failed", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("query failed: %w", err)
	}

	s.logger.Info("Audit events queried successfully",
		domain.Field{Key: "result_count", Value: len(events)},
		domain.Field{Key: "total_count", Value: totalCount},
	)

	return &auditpb.QueryEventsResponse{
		Events:        events,
		NextPageToken: nextPageToken,
		TotalCount:    totalCount,
		HasMore:       nextPageToken != "",
	}, nil
}

// GetAuditTrail retrieves audit trail for a specific resource
func (s *AuditService) GetAuditTrail(ctx context.Context, req *auditpb.GetAuditTrailRequest) (*auditpb.GetAuditTrailResponse, error) {
	s.logger.Debug("Getting audit trail",
		domain.Field{Key: "resource_type", Value: req.ResourceType},
		domain.Field{Key: "resource_id", Value: req.ResourceId},
		domain.Field{Key: "tenant_id", Value: req.TenantId},
	)

	// Validate tenant access
	if err := s.validateTenantAccess(ctx, req.TenantId); err != nil {
		return nil, fmt.Errorf("tenant access validation failed: %w", err)
	}

	var startTime, endTime *time.Time
	if req.StartTime != nil {
		t := req.StartTime.AsTime()
		startTime = &t
	}
	if req.EndTime != nil {
		t := req.EndTime.AsTime()
		endTime = &t
	}

	limit := req.Limit
	if limit == 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	events, totalCount, err := s.repository.GetAuditTrail(ctx, req.ResourceType, req.ResourceId, req.TenantId, startTime, endTime, limit)
	if err != nil {
		s.logger.Error("Audit trail retrieval failed", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("audit trail retrieval failed: %w", err)
	}

	s.logger.Info("Audit trail retrieved successfully",
		domain.Field{Key: "resource_type", Value: req.ResourceType},
		domain.Field{Key: "resource_id", Value: req.ResourceId},
		domain.Field{Key: "event_count", Value: len(events)},
		domain.Field{Key: "total_count", Value: totalCount},
	)

	return &auditpb.GetAuditTrailResponse{
		Events:       events,
		TotalCount:   totalCount,
		ResourceType: req.ResourceType,
		ResourceId:   req.ResourceId,
	}, nil
}

// GetAuditStats retrieves audit statistics and analytics
func (s *AuditService) GetAuditStats(ctx context.Context, req *auditpb.GetAuditStatsRequest) (*auditpb.GetAuditStatsResponse, error) {
	s.logger.Debug("Getting audit statistics",
		domain.Field{Key: "tenant_id", Value: req.TenantId},
		domain.Field{Key: "granularity", Value: req.Granularity},
	)

	// Validate tenant access
	if err := s.validateTenantAccess(ctx, req.TenantId); err != nil {
		return nil, fmt.Errorf("tenant access validation failed: %w", err)
	}

	var startTime, endTime *time.Time
	if req.StartTime != nil {
		t := req.StartTime.AsTime()
		startTime = &t
	}
	if req.EndTime != nil {
		t := req.EndTime.AsTime()
		endTime = &t
	}

	stats, err := s.repository.GetAuditStats(ctx, req.TenantId, startTime, endTime, req.Granularity)
	if err != nil {
		s.logger.Error("Audit stats retrieval failed", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("audit stats retrieval failed: %w", err)
	}

	s.logger.Info("Audit statistics retrieved successfully",
		domain.Field{Key: "tenant_id", Value: req.TenantId},
		domain.Field{Key: "total_events", Value: stats.TotalEvents},
	)

	return &auditpb.GetAuditStatsResponse{
		Stats: stats,
	}, nil
}

// StreamEvents streams audit events in real-time
func (s *AuditService) StreamEvents(ctx context.Context, filter *auditpb.AuditEventFilter, includeHistorical bool) (<-chan *auditpb.AuditEvent, error) {
	s.logger.Debug("Starting audit event stream",
		domain.Field{Key: "include_historical", Value: includeHistorical},
	)

	// Validate filter
	if filter != nil {
		if err := s.validator.ValidateFilter(filter); err != nil {
			return nil, fmt.Errorf("invalid filter: %w", err)
		}
	}

	// For now, return a simple channel implementation
	// In production, this would connect to a real-time event stream
	eventChan := make(chan *auditpb.AuditEvent, 100)
	
	go func() {
		defer close(eventChan)
		
		if includeHistorical {
			// Get historical events first
			queryReq := &auditpb.QueryEventsRequest{
				Filter:   filter,
				PageSize: 100,
			}
			
			resp, err := s.QueryEvents(ctx, queryReq)
			if err != nil {
				s.logger.Error("Failed to get historical events for stream", domain.Field{Key: "error", Value: err})
				return
			}
			
			for _, event := range resp.Events {
				select {
				case eventChan <- event:
				case <-ctx.Done():
					return
				}
			}
		}
		
		// In production, this would listen to a real-time event stream
		<-ctx.Done()
	}()

	return eventChan, nil
}

// CleanupOldEvents removes old audit events based on retention period
func (s *AuditService) CleanupOldEvents(ctx context.Context, retentionPeriod time.Duration) (int64, error) {
	s.logger.Info("Starting audit event cleanup",
		domain.Field{Key: "retention_period", Value: retentionPeriod.String()},
	)

	cutoffDate := time.Now().UTC().Add(-retentionPeriod)
	
	deletedCount, err := s.repository.DeleteOldEvents(ctx, cutoffDate)
	if err != nil {
		s.logger.Error("Audit event cleanup failed", domain.Field{Key: "error", Value: err})
		return 0, fmt.Errorf("cleanup failed: %w", err)
	}

	s.logger.Info("Audit event cleanup completed",
		domain.Field{Key: "deleted_count", Value: deletedCount},
		domain.Field{Key: "cutoff_date", Value: cutoffDate},
	)

	return deletedCount, nil
}

// CreateTimePartition creates a time-based partition for audit events
func (s *AuditService) CreateTimePartition(ctx context.Context, date time.Time) error {
	s.logger.Info("Creating time partition for audit events",
		domain.Field{Key: "partition_date", Value: date.Format("2006-01-02")},
	)

	startOfMonth := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	err := s.repository.CreatePartition(ctx, startOfMonth, endOfMonth)
	if err != nil {
		s.logger.Error("Time partition creation failed", domain.Field{Key: "error", Value: err})
		return fmt.Errorf("partition creation failed: %w", err)
	}

	s.logger.Info("Time partition created successfully",
		domain.Field{Key: "start_date", Value: startOfMonth},
		domain.Field{Key: "end_date", Value: endOfMonth},
	)

	return nil
}