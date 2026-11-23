package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/services"
	authsqlc "maagi/internal/modules/auth/infrastructure/sqlc"
	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// PostgresAuthorizationAuditLog records authorization decisions via sqlc on the
// superuser pgx pool. Audit writes must never be suppressed by RLS, so they run
// under database.RunInSuperTx (bypasses RLS) — matching the retired raw *sql.DB
// path that used the GORM SuperDB connection.
type PostgresAuthorizationAuditLog struct {
	pool   *pgxpool.Pool
	logger domain.Logger
}

// NewPostgresAuthorizationAuditLog creates a new PostgreSQL-backed authorization audit log.
func NewPostgresAuthorizationAuditLog(pool *pgxpool.Pool, logger domain.Logger) *PostgresAuthorizationAuditLog {
	return &PostgresAuthorizationAuditLog{
		pool:   pool,
		logger: logger,
	}
}

// Log records an authorization decision in the audit log.
func (r *PostgresAuthorizationAuditLog) Log(ctx context.Context, req services.AuthorizationRequest, result *services.AuthorizationResult) error {
	decision := "deny"
	if result.Allowed {
		decision = "allow"
	}

	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).InsertAuthorizationDecision(ctx, authdb.InsertAuthorizationDecisionParams{
			UserID:        idToPgUUID(req.UserID),
			TenantID:      idToPgUUID(req.TenantID),
			Resource:      req.Resource,
			Action:        req.Action,
			ResourceID:    idPtrToPgUUID(req.ResourceID),
			Decision:      decision,
			Reason:        pgTextPtrEmpty(result.Reason),
			RequestPath:   pgTextPtrEmpty(req.RequestPath),
			RequestMethod: pgTextPtrEmpty(req.RequestMethod),
			DurationMs:    pgInt4(int(result.DurationMs)),
		})
	})
	if err != nil {
		if r.logger != nil {
			r.logger.Warn("failed to log authorization decision",
				domain.Field{Key: "error", Value: err},
				domain.Field{Key: "user_id", Value: req.UserID},
				domain.Field{Key: "resource", Value: req.Resource},
				domain.Field{Key: "action", Value: req.Action},
			)
		}
		return fmt.Errorf("failed to log authorization decision: %w", err)
	}
	return nil
}

// AuthorizationDecision represents a logged authorization decision.
type AuthorizationDecision struct {
	ID            domain.ID
	UserID        domain.ID
	TenantID      domain.ID
	Resource      string
	Action        string
	ResourceID    *domain.ID
	Decision      string
	Reason        string
	RequestPath   string
	RequestMethod string
	DurationMs    int
	CreatedAt     domain.Timestamp
}

func authorizationDecisionToDomain(m authdb.AuditAuthorizationDecision) *AuthorizationDecision {
	return &AuthorizationDecision{
		ID:            pgUUIDToID(m.ID),
		UserID:        pgUUIDToID(m.UserID),
		TenantID:      pgUUIDToID(m.TenantID),
		Resource:      m.Resource,
		Action:        m.Action,
		ResourceID:    pgUUIDToIDPtr(m.ResourceID),
		Decision:      m.Decision,
		Reason:        pgTextVal(m.Reason),
		RequestPath:   pgTextVal(m.RequestPath),
		RequestMethod: pgTextVal(m.RequestMethod),
		DurationMs:    pgInt4Val(m.DurationMs),
		CreatedAt:     domain.TimestampFromTime(timeFromTimestamp(m.CreatedAt)),
	}
}

// FindByUserID retrieves authorization decisions for a specific user.
func (r *PostgresAuthorizationAuditLog) FindByUserID(ctx context.Context, userID domain.ID, limit int) ([]*AuthorizationDecision, error) {
	var out []*AuthorizationDecision
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListAuthorizationDecisionsByUser(ctx, authdb.ListAuthorizationDecisionsByUserParams{
			UserID: idToPgUUID(userID),
			Limit:  int32(limit),
		})
		if err != nil {
			return fmt.Errorf("failed to query authorization decisions: %w", err)
		}
		for _, row := range rows {
			out = append(out, authorizationDecisionToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindByTenantID retrieves authorization decisions for a specific tenant.
func (r *PostgresAuthorizationAuditLog) FindByTenantID(ctx context.Context, tenantID domain.ID, limit int) ([]*AuthorizationDecision, error) {
	var out []*AuthorizationDecision
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListAuthorizationDecisionsByTenant(ctx, authdb.ListAuthorizationDecisionsByTenantParams{
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
		})
		if err != nil {
			return fmt.Errorf("failed to query authorization decisions: %w", err)
		}
		for _, row := range rows {
			out = append(out, authorizationDecisionToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindDeniedByTenantID retrieves denied authorization decisions for a specific tenant.
func (r *PostgresAuthorizationAuditLog) FindDeniedByTenantID(ctx context.Context, tenantID domain.ID, limit int) ([]*AuthorizationDecision, error) {
	var out []*AuthorizationDecision
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := authsqlc.NewQuerier(tx).ListDeniedAuthorizationDecisionsByTenant(ctx, authdb.ListDeniedAuthorizationDecisionsByTenantParams{
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
		})
		if err != nil {
			return fmt.Errorf("failed to query authorization decisions: %w", err)
		}
		for _, row := range rows {
			out = append(out, authorizationDecisionToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CleanupOldDecisions removes decisions older than the specified number of days.
func (r *PostgresAuthorizationAuditLog) CleanupOldDecisions(ctx context.Context, retentionDays int) (int64, error) {
	var rowsAffected int64
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := authsqlc.NewQuerier(tx).DeleteAuthorizationDecisionsOlderThan(ctx, int32(retentionDays))
		if err != nil {
			return fmt.Errorf("failed to cleanup old decisions: %w", err)
		}
		rowsAffected = a
		return nil
	})
	if err != nil {
		return 0, err
	}
	if r.logger != nil && rowsAffected > 0 {
		r.logger.Info("cleaned up old authorization decisions",
			domain.Field{Key: "rows_affected", Value: rowsAffected},
			domain.Field{Key: "retention_days", Value: retentionDays},
		)
	}
	return rowsAffected, nil
}
