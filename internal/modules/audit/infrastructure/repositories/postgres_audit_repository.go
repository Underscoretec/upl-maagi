package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditDomain "maagi/internal/modules/audit/domain"
	auditdb "maagi/internal/modules/audit/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// PostgresAuditRepository implements audit repository using PostgreSQL on pgx/sqlc.
//
// `pool` is the RLS-bypassing superuser pgx pool (SuperPgxPool). Static statements go
// through the sqlc querier `q` (GetEventByID, DeleteOldEvents, RecordEvent, and the
// RecordEvents batch); the dynamic filter queries (QueryEvents/GetAuditTrail/
// GetAuditStats) are raw pgx since their WHERE clause is built at runtime; DDL
// (CreatePartition) is raw pgx. Methods that set tenant context acquire a dedicated
// connection and pin set_tenant_context → query → clear_tenant_context to it: the
// function uses session-scoped set_config, so a pooled handle could otherwise run the
// SET and the query on different connections. The audit module is now fully off
// database/sql. See docs/proposals/architecture/gorm-exit/audit-sqlc-migration.md.
type PostgresAuditRepository struct {
	pool   *pgxpool.Pool
	q      *auditdb.Queries
	logger domain.Logger
}

// NewPostgresAuditRepository creates a new PostgreSQL audit repository over the pgx
// superuser pool (SuperPgxPool — bypasses RLS, for pre-auth/audit writes).
func NewPostgresAuditRepository(pool *pgxpool.Pool, logger domain.Logger) auditDomain.AuditRepository {
	return &PostgresAuditRepository{
		pool:   pool,
		q:      auditdb.New(pool),
		logger: logger,
	}
}

// setTenantContextConn sets the tenant context for RLS policies on a specific
// connection. set_tenant_context uses session-scoped set_config, so the SET and the
// query that relies on it MUST run on the same pinned connection (acquired from the
// pool) — see RecordEvent/GetAuditTrail/GetAuditStats.
func (r *PostgresAuditRepository) setTenantContextConn(ctx context.Context, conn *pgxpool.Conn, tenantID string) error {
	if tenantID == "" {
		return fmt.Errorf("tenant ID cannot be empty")
	}

	_, err := conn.Exec(ctx, "SELECT audit.set_tenant_context($1)", tenantID)
	if err != nil {
		r.logger.Error("Failed to set tenant context",
			domain.Field{Key: "tenant_id", Value: tenantID},
			domain.Field{Key: "error", Value: err},
		)
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	r.logger.Debug("Tenant context set", domain.Field{Key: "tenant_id", Value: tenantID})
	return nil
}

// clearTenantContextConn clears the tenant context on the pinned connection before it
// returns to the pool (session GUC does not reset on its own). Best-effort: used in a
// defer, so it logs rather than returning an error.
func (r *PostgresAuditRepository) clearTenantContextConn(ctx context.Context, conn *pgxpool.Conn) {
	if _, err := conn.Exec(ctx, "SELECT audit.clear_tenant_context()"); err != nil {
		r.logger.Warn("Failed to clear tenant context", domain.Field{Key: "error", Value: err})
	}
}

// pgUUID parses a UUID string into pgtype.UUID; an empty string yields a NULL
// (invalid) value. A non-empty, non-UUID string is a hard error (matches the old
// behaviour where Postgres rejected the cast).
func pgUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if s == "" {
		return u, nil
	}
	if err := u.Scan(s); err != nil {
		return u, fmt.Errorf("invalid uuid %q: %w", s, err)
	}
	return u, nil
}

// buildRecordAuditEventParams projects the protobuf event onto the indexed columns +
// the event_data jsonb blob. Same field selection and NULL rules as the original
// insert, expressed as sqlc/pgtype params.
func buildRecordAuditEventParams(event *auditpb.AuditEvent) (auditdb.RecordAuditEventParams, error) {
	var p auditdb.RecordAuditEventParams

	eventData, err := protojson.Marshal(event)
	if err != nil {
		return p, fmt.Errorf("failed to marshal event to JSON: %w", err)
	}

	eventID, err := pgUUID(event.EventId)
	if err != nil {
		return p, err
	}
	correlationID, err := pgUUID(event.CorrelationId)
	if err != nil {
		return p, err
	}

	var serviceName, methodName, protocol string
	if event.ServiceContext != nil {
		serviceName = event.ServiceContext.ServiceName
		methodName = event.ServiceContext.MethodName
		protocol = event.ServiceContext.Protocol
	}

	var userID, tenantID pgtype.UUID
	var sessionID pgtype.Text
	if event.UserContext != nil {
		if userID, err = pgUUID(event.UserContext.UserId); err != nil {
			return p, err
		}
		if tenantID, err = pgUUID(event.UserContext.TenantId); err != nil {
			return p, err
		}
		sessionID = pgtype.Text{String: event.UserContext.SessionId, Valid: event.UserContext.SessionId != ""}
	}

	var durationMs, requestSize, responseSize pgtype.Int8
	if event.Performance != nil {
		durationMs = pgtype.Int8{Int64: event.Performance.DurationMs, Valid: event.Performance.DurationMs > 0}
		requestSize = pgtype.Int8{Int64: event.Performance.RequestSizeBytes, Valid: event.Performance.RequestSizeBytes > 0}
		responseSize = pgtype.Int8{Int64: event.Performance.ResponseSizeBytes, Valid: event.Performance.ResponseSizeBytes > 0}
	}

	var statusCode pgtype.Int4
	var errorMessage pgtype.Text
	if event.ResponseContext != nil {
		statusCode = pgtype.Int4{Int32: event.ResponseContext.StatusCode, Valid: event.ResponseContext.StatusCode != 0}
		if event.ResponseContext.StatusMessage != "" {
			errorMessage = pgtype.Text{String: event.ResponseContext.StatusMessage, Valid: true}
		}
	}
	if event.ErrorContext != nil && event.ErrorContext.ErrorMessage != "" {
		errorMessage = pgtype.Text{String: event.ErrorContext.ErrorMessage, Valid: true}
	}

	p = auditdb.RecordAuditEventParams{
		EventID:           eventID,
		CorrelationID:     correlationID,
		Timestamp:         pgtype.Timestamptz{Time: event.Timestamp.AsTime(), Valid: true},
		ServiceName:       serviceName,
		MethodName:        methodName,
		Protocol:          protocol,
		UserID:            userID,
		TenantID:          tenantID,
		SessionID:         sessionID,
		DurationMs:        durationMs,
		RequestSizeBytes:  requestSize,
		ResponseSizeBytes: responseSize,
		StatusCode:        statusCode,
		ErrorMessage:      errorMessage,
		EventData:         eventData,
	}
	return p, nil
}

// RecordEvent records a single audit event
func (r *PostgresAuditRepository) RecordEvent(ctx context.Context, event *auditpb.AuditEvent) error {
	params, err := buildRecordAuditEventParams(event)
	if err != nil {
		return err
	}

	// Pin a connection so set_tenant_context (session-scoped) and the insert share it.
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	if event.UserContext != nil && event.UserContext.TenantId != "" {
		if err := r.setTenantContextConn(ctx, conn, event.UserContext.TenantId); err != nil {
			return fmt.Errorf("failed to set tenant context: %w", err)
		}
		defer r.clearTenantContextConn(ctx, conn)
	}

	if err := auditdb.New(conn).RecordAuditEvent(ctx, params); err != nil {
		r.logger.Error("Failed to insert audit event", domain.Field{Key: "error", Value: err})
		return fmt.Errorf("failed to insert audit event: %w", err)
	}

	return nil
}

// RecordEvents records multiple audit events in batch
func (r *PostgresAuditRepository) RecordEvents(ctx context.Context, events []*auditpb.AuditEvent) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	q := auditdb.New(tx)
	for _, event := range events {
		params, err := buildRecordAuditEventParams(event)
		if err != nil {
			r.logger.Error("Failed to build audit event params",
				domain.Field{Key: "event_id", Value: event.EventId},
				domain.Field{Key: "error", Value: err},
			)
			continue
		}

		if err := q.RecordAuditEvent(ctx, params); err != nil {
			r.logger.Error("Failed to insert audit event in batch",
				domain.Field{Key: "event_id", Value: event.EventId},
				domain.Field{Key: "error", Value: err},
			)
			continue
		}
	}

	return tx.Commit(ctx)
}

// QueryEvents queries audit events with filtering and pagination
func (r *PostgresAuditRepository) QueryEvents(ctx context.Context, filter *auditpb.AuditEventFilter, limit int32, offset string) ([]*auditpb.AuditEvent, string, int64, error) {
	// Build WHERE clause from filter
	var whereClauses []string
	var args []interface{}
	argCounter := 1

	if filter != nil {
		if filter.StartTime != nil {
			whereClauses = append(whereClauses, fmt.Sprintf("timestamp >= $%d", argCounter))
			args = append(args, filter.StartTime.AsTime())
			argCounter++
		}

		if filter.EndTime != nil {
			whereClauses = append(whereClauses, fmt.Sprintf("timestamp <= $%d", argCounter))
			args = append(args, filter.EndTime.AsTime())
			argCounter++
		}

		// pgx encodes a []string as text[], so the UUID columns need an explicit
		// ::uuid[] cast (lib/pq used to send an untyped array that PG inferred).
		if len(filter.UserIds) > 0 {
			whereClauses = append(whereClauses, fmt.Sprintf("user_id = ANY($%d::uuid[])", argCounter))
			args = append(args, filter.UserIds)
			argCounter++
		}

		if len(filter.TenantIds) > 0 {
			whereClauses = append(whereClauses, fmt.Sprintf("tenant_id = ANY($%d::uuid[])", argCounter))
			args = append(args, filter.TenantIds)
			argCounter++
		}

		if len(filter.ServiceNames) > 0 {
			whereClauses = append(whereClauses, fmt.Sprintf("service_name = ANY($%d::text[])", argCounter))
			args = append(args, filter.ServiceNames)
			argCounter++
		}

		if len(filter.MethodNames) > 0 {
			whereClauses = append(whereClauses, fmt.Sprintf("method_name = ANY($%d::text[])", argCounter))
			args = append(args, filter.MethodNames)
			argCounter++
		}

		if filter.ErrorsOnly {
			whereClauses = append(whereClauses, "error_message IS NOT NULL")
		}

		if filter.MinDurationMs > 0 {
			whereClauses = append(whereClauses, fmt.Sprintf("duration_ms >= $%d", argCounter))
			args = append(args, filter.MinDurationMs)
			argCounter++
		}

		if filter.MaxDurationMs > 0 {
			whereClauses = append(whereClauses, fmt.Sprintf("duration_ms <= $%d", argCounter))
			args = append(args, filter.MaxDurationMs)
			argCounter++
		}

		if filter.SearchQuery != "" {
			whereClauses = append(whereClauses, fmt.Sprintf("event_data::text ILIKE $%d", argCounter))
			args = append(args, "%"+filter.SearchQuery+"%")
			argCounter++
		}
	}

	// Handle pagination offset
	if offset != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("timestamp > $%d", argCounter))
		if offsetTime, err := time.Parse(time.RFC3339, offset); err == nil {
			args = append(args, offsetTime)
			argCounter++
		}
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Build query
	query := fmt.Sprintf(`
		SELECT event_data, timestamp 
		FROM audit.audit_events 
		%s 
		ORDER BY timestamp DESC 
		LIMIT $%d`, whereClause, argCounter)

	args = append(args, limit+1) // Get one extra to determine if there are more results

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, "", 0, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var events []*auditpb.AuditEvent
	var nextPageToken string

	for rows.Next() {
		var eventData []byte
		var timestamp time.Time

		if err := rows.Scan(&eventData, &timestamp); err != nil {
			r.logger.Error("Failed to scan audit event row", domain.Field{Key: "error", Value: err})
			continue
		}

		if len(events) >= int(limit) {
			// We have one extra row, use its timestamp as next page token
			nextPageToken = timestamp.Format(time.RFC3339)
			break
		}

		event := &auditpb.AuditEvent{}
		if err := protojson.Unmarshal(eventData, event); err != nil {
			r.logger.Error("Failed to unmarshal audit event", domain.Field{Key: "error", Value: err})
			continue
		}

		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, "", 0, fmt.Errorf("failed to iterate events: %w", err)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit.audit_events %s", whereClause)
	var totalCount int64
	if err := r.pool.QueryRow(ctx, countQuery, args[:len(args)-1]...).Scan(&totalCount); err != nil {
		r.logger.Warn("Failed to get total count", domain.Field{Key: "error", Value: err})
	}

	return events, nextPageToken, totalCount, nil
}

// GetAuditTrail retrieves audit trail for a specific resource
func (r *PostgresAuditRepository) GetAuditTrail(ctx context.Context, resourceType, resourceID, tenantID string, startTime, endTime *time.Time, limit int32) ([]*auditpb.AuditEvent, int64, error) {
	// Pin a connection so set_tenant_context (session-scoped) and the query share it.
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	// Set tenant context for RLS if provided (pinned to this connection).
	if tenantID != "" {
		if err := r.setTenantContextConn(ctx, conn, tenantID); err != nil {
			return nil, 0, fmt.Errorf("failed to set tenant context: %w", err)
		}
		defer r.clearTenantContextConn(ctx, conn)
	}

	var whereClauses []string
	var args []interface{}
	argCounter := 1

	// Resource context filter. Two pre-existing bugs fixed here:
	//   1. `->` then `->>`: the nested object must be fetched as jsonb before
	//      extracting a text field; the old `->>...->>` chained ->> on text, which
	//      Postgres rejects outright.
	//   2. camelCase keys: event_data is protojson (default JSON names), so the keys
	//      are resourceContext/resourceType/resourceId, not snake_case — the old
	//      snake_case paths could never match a stored row.
	whereClauses = append(whereClauses, fmt.Sprintf("event_data->'resourceContext'->>'resourceType' = $%d", argCounter))
	args = append(args, resourceType)
	argCounter++

	whereClauses = append(whereClauses, fmt.Sprintf("event_data->'resourceContext'->>'resourceId' = $%d", argCounter))
	args = append(args, resourceID)
	argCounter++

	if tenantID != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("tenant_id = $%d::uuid", argCounter))
		args = append(args, tenantID)
		argCounter++
	}

	if startTime != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("timestamp >= $%d", argCounter))
		args = append(args, *startTime)
		argCounter++
	}

	if endTime != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("timestamp <= $%d", argCounter))
		args = append(args, *endTime)
		argCounter++
	}

	whereClause := "WHERE " + strings.Join(whereClauses, " AND ")

	// Query events
	query := fmt.Sprintf(`
		SELECT event_data 
		FROM audit.audit_events 
		%s 
		ORDER BY timestamp DESC 
		LIMIT $%d`, whereClause, argCounter)

	args = append(args, limit)

	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query audit trail: %w", err)
	}
	defer rows.Close()

	var events []*auditpb.AuditEvent

	for rows.Next() {
		var eventData []byte
		if err := rows.Scan(&eventData); err != nil {
			r.logger.Error("Failed to scan audit trail row", domain.Field{Key: "error", Value: err})
			continue
		}

		event := &auditpb.AuditEvent{}
		if err := protojson.Unmarshal(eventData, event); err != nil {
			r.logger.Error("Failed to unmarshal audit trail event", domain.Field{Key: "error", Value: err})
			continue
		}

		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate audit trail: %w", err)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit.audit_events %s", whereClause)
	var totalCount int64
	if err := conn.QueryRow(ctx, countQuery, args[:len(args)-1]...).Scan(&totalCount); err != nil {
		r.logger.Warn("Failed to get audit trail count", domain.Field{Key: "error", Value: err})
	}

	return events, totalCount, nil
}

// GetEventByID retrieves a single audit event by ID
func (r *PostgresAuditRepository) GetEventByID(ctx context.Context, eventID string) (*auditpb.AuditEvent, error) {
	var uid pgtype.UUID
	if err := uid.Scan(eventID); err != nil {
		return nil, fmt.Errorf("invalid event id %q: %w", eventID, err)
	}
	eventData, err := r.q.GetAuditEventData(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Event not found
		}
		return nil, fmt.Errorf("failed to get event by ID: %w", err)
	}

	event := &auditpb.AuditEvent{}
	if err := protojson.Unmarshal(eventData, event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}

	return event, nil
}

// GetAuditStats retrieves audit statistics and analytics
func (r *PostgresAuditRepository) GetAuditStats(ctx context.Context, tenantID string, startTime, endTime *time.Time, granularity string) (*auditpb.AuditStatistics, error) {
	// Pin a connection so set_tenant_context (session-scoped) and the query share it.
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	// Set tenant context for RLS if provided (pinned to this connection).
	if tenantID != "" {
		if err := r.setTenantContextConn(ctx, conn, tenantID); err != nil {
			return nil, fmt.Errorf("failed to set tenant context: %w", err)
		}
		defer r.clearTenantContextConn(ctx, conn)
	}

	var whereClauses []string
	var args []interface{}
	argCounter := 1

	if tenantID != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("tenant_id = $%d::uuid", argCounter))
		args = append(args, tenantID)
		argCounter++
	}

	if startTime != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("timestamp >= $%d", argCounter))
		args = append(args, *startTime)
		argCounter++
	}

	if endTime != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("timestamp <= $%d", argCounter))
		args = append(args, *endTime)
		argCounter++
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Get basic statistics
	statsQuery := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_events,
			COUNT(DISTINCT user_id) as unique_users,
			COUNT(DISTINCT service_name) as unique_services,
			COUNT(CASE WHEN error_message IS NOT NULL THEN 1 END) as error_count,
			AVG(duration_ms) as avg_response_time
		FROM audit.audit_events 
		%s`, whereClause)

	var stats auditpb.AuditStatistics
	var avgResponseTime pgtype.Float8

	if err := conn.QueryRow(ctx, statsQuery, args...).Scan(
		&stats.TotalEvents,
		&stats.UniqueUsers,
		&stats.UniqueServices,
		&stats.ErrorCount,
		&avgResponseTime,
	); err != nil {
		return nil, fmt.Errorf("failed to get audit statistics: %w", err)
	}

	if avgResponseTime.Valid {
		stats.AverageResponseTimeMs = avgResponseTime.Float64
	}

	if stats.TotalEvents > 0 {
		stats.ErrorRate = float64(stats.ErrorCount) / float64(stats.TotalEvents)
	}

	// TODO: Implement time series data, top entities based on granularity
	// This would require more complex queries based on the granularity parameter

	return &stats, nil
}

// DeleteOldEvents removes old audit events based on cutoff date
func (r *PostgresAuditRepository) DeleteOldEvents(ctx context.Context, cutoffDate time.Time) (int64, error) {
	deletedCount, err := r.q.DeleteAuditEventsBefore(ctx, pgtype.Timestamptz{Time: cutoffDate, Valid: true})
	if err != nil {
		return 0, fmt.Errorf("failed to delete old events: %w", err)
	}
	return deletedCount, nil
}

// CreatePartition creates a time-based partition for audit events
func (r *PostgresAuditRepository) CreatePartition(ctx context.Context, startDate, endDate time.Time) error {
	partitionName := fmt.Sprintf("audit_events_%d_%02d", startDate.Year(), startDate.Month())

	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS audit.%s 
		PARTITION OF audit.audit_events
		FOR VALUES FROM ('%s') TO ('%s')`,
		partitionName,
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"))

	if _, err := r.pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("failed to create partition %s: %w", partitionName, err)
	}

	return nil
}

// HealthCheck performs a health check on the repository
func (r *PostgresAuditRepository) HealthCheck(ctx context.Context) error {
	if err := r.pool.Ping(ctx); err != nil {
		return fmt.Errorf("audit repository health check failed: %w", err)
	}
	return nil
}
