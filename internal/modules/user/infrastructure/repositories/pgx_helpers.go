package repositories

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// pgx_helpers.go — raw-pgx plumbing shared by the user module's repositories as
// they migrate off GORM. runInTenantTx enlists in the caller's per-request pgx
// unit-of-work when present, else opens a fresh tenant-scoped tx (SET LOCAL ROLE
// + tenant GUC) so FORCE row-level security scopes every row.

func runInTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(context.Context, pgx.Tx) error) error {
	return database.InTenantTx(ctx, pool, tenantID, database.UserRoleFromContext(ctx), fn)
}

// --- uuid ---

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

func idOrNull(id sharedDomain.ID) pgtype.UUID {
	if id.IsEmpty() {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

func idPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

func pgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}

func idsToPgUUIDs(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = idToPgUUID(id)
	}
	return out
}

// --- text / bool / int / time ---

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func pgTextVal(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// pgTextPtrEmpty maps a Go string to pgtype.Text, "" ⇒ SQL NULL.
func pgTextPtrEmpty(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func pgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }

func pgBoolVal(b pgtype.Bool) bool { return b.Valid && b.Bool }

func pgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

func pgInt4Val(i pgtype.Int4) int {
	if !i.Valid {
		return 0
	}
	return int(i.Int32)
}

// --- float8 (user_activities.risk_score) ---

func pgFloat8(f float64) pgtype.Float8 { return pgtype.Float8{Float64: f, Valid: true} }

func pgFloat8Val(f pgtype.Float8) float64 {
	if !f.Valid {
		return 0
	}
	return f.Float64
}

func pgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func pgTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func timeFromPg(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time
}

func timePtrFromTz(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// --- timestamp WITHOUT time zone (team_invitations uses these) ---

func pgTimestamp(t time.Time) pgtype.Timestamp { return pgtype.Timestamp{Time: t, Valid: true} }

func pgTimestampPtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: *t, Valid: true}
}

func timeFromTimestamp(ts pgtype.Timestamp) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time
}

func timePtrFromTimestamp(ts pgtype.Timestamp) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// --- jsonb ---

// marshalJSON marshals v to jsonb bytes (nil-ish ⇒ nil so the column is NULL).
func marshalJSON(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

// unmarshalJSON decodes jsonb bytes into dst (NULL/empty/"null" ⇒ left as-is).
func unmarshalJSON(b []byte, dst any) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	return json.Unmarshal(b, dst)
}
