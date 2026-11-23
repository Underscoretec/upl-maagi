//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	"maagi/internal/shared/domain"
	sit "maagi/internal/shared/integration_tests"
)

type auditNoopLogger struct{}

func (auditNoopLogger) Debug(string, ...domain.Field)        {}
func (auditNoopLogger) Info(string, ...domain.Field)         {}
func (auditNoopLogger) Warn(string, ...domain.Field)         {}
func (auditNoopLogger) Error(string, ...domain.Field)        {}
func (auditNoopLogger) Fatal(string, ...domain.Field)        {}
func (n auditNoopLogger) With(...domain.Field) domain.Logger { return n }

// GORM-exit §3 Phase 1: validates the sqlc-converted audit methods (GetEventByID,
// DeleteOldEvents) + HealthCheck over the pgx superuser pool. Seeds a row directly
// and round-trips it through the sqlc read; the not-yet-converted write path
// (RecordEvent) is Phase 2.
func TestAuditRepository_Sqlc_GetByIDAndDelete(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	repo := NewPostgresAuditRepository(pool, auditNoopLogger{})
	ctx := context.Background()

	id := uuid.NewString()
	// Seed directly. timestamp lands in the pre-created 2026_02 partition;
	// event_data is the jsonb protojson blob GetEventByID unmarshals.
	_, err = pool.Exec(ctx, `
		INSERT INTO audit.audit_events
			(event_id, "timestamp", service_name, method_name, protocol, event_data)
		VALUES ($1::uuid, '2026-02-15T12:00:00Z', 'svc', 'mth', 'grpc', '{}'::jsonb)`, id)
	require.NoError(t, err, "seed audit event")

	// GetEventByID (sqlc) round-trips the stored event.
	ev, err := repo.GetEventByID(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, ev, "seeded event must be found")

	// Unknown id → (nil, nil), not an error.
	missing, err := repo.GetEventByID(ctx, uuid.NewString())
	require.NoError(t, err)
	assert.Nil(t, missing)

	// HealthCheck (pool.Ping).
	require.NoError(t, repo.HealthCheck(ctx))

	// DeleteOldEvents (sqlc) removes the seeded row (cutoff after its timestamp).
	n, err := repo.DeleteOldEvents(ctx, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.GreaterOrEqual(t, n, int64(1))

	gone, err := repo.GetEventByID(ctx, id)
	require.NoError(t, err)
	assert.Nil(t, gone, "deleted event must no longer be found")
}

// GORM-exit §3 Phase 2: validates the sqlc-converted write path (RecordEvent, on a
// tenant-context-pinned connection) and the dynamic reads (QueryEvents, GetAuditTrail,
// GetAuditStats) over the pgx pool — the full record→read round-trip with no
// database/sql handle.
func TestAuditRepository_Sqlc_Phase2_RecordAndRead(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	repo := NewPostgresAuditRepository(pool, auditNoopLogger{})
	ctx := context.Background()

	tenantID := uuid.NewString()
	userID := uuid.NewString()
	eventID := uuid.NewString()
	resourceID := uuid.NewString()
	// Lands in the pre-created 2026_02 partition.
	ts := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	event := &auditpb.AuditEvent{
		EventId:         eventID,
		Timestamp:       timestamppb.New(ts),
		ServiceContext:  &auditpb.ServiceContext{ServiceName: "audit-svc", MethodName: "DoThing", Protocol: "grpc"},
		UserContext:     &auditpb.UserContext{UserId: userID, TenantId: tenantID, SessionId: "sess-1"},
		ResponseContext: &auditpb.ResponseContext{StatusCode: 200},
		Performance:     &auditpb.PerformanceMetrics{DurationMs: 42},
		ResourceContext: &auditpb.ResourceContext{ResourceType: "lease", ResourceId: resourceID},
	}

	// RecordEvent: sqlc insert on a connection pinned with set_tenant_context.
	require.NoError(t, repo.RecordEvent(ctx, event))

	// GetEventByID round-trips the projected + jsonb-stored event.
	got, err := repo.GetEventByID(ctx, eventID)
	require.NoError(t, err)
	require.NotNil(t, got, "recorded event must be found")
	assert.Equal(t, "audit-svc", got.GetServiceContext().GetServiceName())
	assert.Equal(t, tenantID, got.GetUserContext().GetTenantId())

	// QueryEvents filtered by tenant (exercises the ::uuid[] ANY cast).
	events, _, total, err := repo.QueryEvents(ctx, &auditpb.AuditEventFilter{TenantIds: []string{tenantID}}, 10, "")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))
	require.Len(t, events, 1)
	assert.Equal(t, eventID, events[0].GetEventId())

	// GetAuditTrail by resource (exercises the fixed jsonb path + ::uuid cast).
	trail, trailTotal, err := repo.GetAuditTrail(ctx, "lease", resourceID, tenantID, nil, nil, 10)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, trailTotal, int64(1))
	require.Len(t, trail, 1)
	assert.Equal(t, eventID, trail[0].GetEventId())

	// GetAuditStats aggregates the one matching row.
	stats, err := repo.GetAuditStats(ctx, tenantID, nil, nil, "day")
	require.NoError(t, err)
	assert.Equal(t, int64(1), stats.GetTotalEvents())
	assert.Equal(t, int64(0), stats.GetErrorCount())
	assert.InDelta(t, 42.0, stats.GetAverageResponseTimeMs(), 0.001)
}

// GORM-exit §3 Phase 3: validates the pgx-converted batch write (RecordEvents) and the
// DDL path (CreatePartition) — the last methods off database/sql. CreatePartition makes
// a partition for a month with no pre-created partition, then the batch lands in it.
func TestAuditRepository_Sqlc_Phase3_BatchAndPartition(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	repo := NewPostgresAuditRepository(pool, auditNoopLogger{})
	ctx := context.Background()

	// 2027_03 has no pre-created partition (migrations seed through 2026_12).
	start := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.CreatePartition(ctx, start, end))
	// Idempotent (CREATE TABLE IF NOT EXISTS).
	require.NoError(t, repo.CreatePartition(ctx, start, end))

	tenantID := uuid.NewString()
	e1 := &auditpb.AuditEvent{
		EventId:        uuid.NewString(),
		Timestamp:      timestamppb.New(time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC)),
		ServiceContext: &auditpb.ServiceContext{ServiceName: "svc-a", Protocol: "grpc"},
		UserContext:    &auditpb.UserContext{TenantId: tenantID},
	}
	e2 := &auditpb.AuditEvent{
		EventId:        uuid.NewString(),
		Timestamp:      timestamppb.New(time.Date(2027, 3, 11, 12, 0, 0, 0, time.UTC)),
		ServiceContext: &auditpb.ServiceContext{ServiceName: "svc-b", Protocol: "grpc"},
		UserContext:    &auditpb.UserContext{TenantId: tenantID},
	}

	// RecordEvents batch into the freshly created partition.
	require.NoError(t, repo.RecordEvents(ctx, []*auditpb.AuditEvent{e1, e2}))

	got1, err := repo.GetEventByID(ctx, e1.EventId)
	require.NoError(t, err)
	require.NotNil(t, got1, "batch event 1 must be found")
	got2, err := repo.GetEventByID(ctx, e2.EventId)
	require.NoError(t, err)
	require.NotNil(t, got2, "batch event 2 must be found")

	_, _, total, err := repo.QueryEvents(ctx, &auditpb.AuditEventFilter{TenantIds: []string{tenantID}}, 10, "")
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)

	// Empty batch is a no-op.
	require.NoError(t, repo.RecordEvents(ctx, nil))
}
