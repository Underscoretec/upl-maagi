package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// helpers_sqlc.go — pgtype <-> domain conversion helpers and the RLS-tx helper
// shared by the tenant module's sqlc/pgx repositories. Mirrors the per-package
// helpers in the documents + financial repositories packages; kept
// package-private so each module owns its own small conversion surface.

// --- UUID -------------------------------------------------------------------

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// idPtrToPgUUID maps a nullable *ID to a pgtype.UUID (nil/empty ⇒ SQL NULL).
func idPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil || id.IsEmpty() {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

func pgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

// pgUUIDToIDPtr returns nil for a NULL uuid, else a *ID.
func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}

// --- text -------------------------------------------------------------------

// pgText wraps a Go string as a non-NULL pgtype.Text.
func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

// pgTextFromPtr maps a nullable *string to a pgtype.Text (nil ⇒ SQL NULL).
func pgTextFromPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// textVal returns the string ("" when NULL), matching the GORM read of a
// non-pointer string column.
func textVal(t pgtype.Text) string { return t.String }

// textPtr returns nil for a NULL text, else a *string.
func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// --- timestamps -------------------------------------------------------------

func pgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func tstzToTime(ts pgtype.Timestamptz) time.Time { return ts.Time }

func pgTimestamp(t time.Time) pgtype.Timestamp { return pgtype.Timestamp{Time: t, Valid: true} }

func pgTimestampFromPtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: *t, Valid: true}
}

func tsToTime(ts pgtype.Timestamp) time.Time { return ts.Time }

func tsToTimePtr(ts pgtype.Timestamp) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// --- soft delete ------------------------------------------------------------

// deletedAtFromTz maps a nullable deleted_at column onto the domain's
// *time.Time field (a NULL column ⇒ nil, not-deleted).
func deletedAtFromTz(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// deletedAtToTz maps the domain's *time.Time deleted_at back onto a nullable column.
func deletedAtToTz(d *time.Time) pgtype.Timestamptz {
	if d == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *d, Valid: true}
}

// --- RLS tx helper ----------------------------------------------------------

// inCtxRLSTx runs fn under the SAME RLS posture the retired GORM path had: it
// reproduces the request's ambient tenant/role GUCs when ctx carries them, and
// otherwise falls back to a system tx (SET LOCAL ROLE only, no tenant GUC) —
// exactly matching a bare app.DB read that ran without a per-request RLS
// transaction.
//
//   - ctx already carries a pgx tx (a service's WithinTenantTx unit of work)
//     ⇒ fn enlists in it;
//   - ctx carries a tenant (a normal authenticated request) ⇒ open a
//     tenant-scoped tx with that tenant + role, so tenant_isolation and the
//     platform_admin_* policies resolve exactly as they did under GORM;
//   - no tenant in ctx (login / public sign-up / background sweep) ⇒ RunInSystemTx,
//     which under FORCE RLS returns no rows for a non-privileged role and every
//     row for the dev superuser pool — identical to the old bare-connection read.
//
// It never passes an empty tenant to RunInTenantTx (which refuses it).
func inCtxRLSTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	if tx := database.PgxTxFromContext(ctx); tx != nil {
		return fn(ctx, tx)
	}
	tenantID := database.TenantFromContext(ctx)
	role := database.UserRoleFromContext(ctx)
	if tenantID != "" {
		return database.RunInTenantTx(ctx, pool, tenantID, role, fn)
	}
	return database.RunInSystemTx(ctx, pool, fn)
}
