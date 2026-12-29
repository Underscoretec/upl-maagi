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

// pgx_helpers.go — plumbing shared by the auth module's repositories as they
// migrate off GORM (Phase 1). Unlike the tenant-scoped user/financial pilots,
// these repos run on the SUPERUSER pool via database.RunInSuperTx: their lookups
// happen before any tenant/auth context exists (login, session creation,
// password reset, magic links, passkeys, authorization audit), so the tx
// deliberately bypasses RLS exactly like the retired GORM SuperDB connection.

// runInSuperTx runs fn inside a superuser (RLS-bypassing) pgx transaction.
func runInSuperTx(ctx context.Context, pool *pgxpool.Pool, fn func(context.Context, pgx.Tx) error) error {
	return database.RunInSuperTx(ctx, pool, fn)
}

// --- uuid ---

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

func idPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil || id.IsEmpty() {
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

// --- text / bool / int ---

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

// --- timestamptz (timestamp WITH time zone) ---

func pgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// pgTimestamptzOrNow mimics GORM autoCreateTime/autoUpdateTime: a zero value is
// written as now() rather than 0001-01-01.
func pgTimestamptzOrNow(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func pgTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func timeFromTz(ts pgtype.Timestamptz) time.Time {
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

// --- timestamp WITHOUT time zone (magic_links) ---
// The column keeps a wall clock with no zone and the queries compare it with UTC instants, so every value is
// written as its UTC wall clock: a local time.Time (time.Now() on a server outside UTC) would otherwise be stored
// hours off, and an expired link would read as valid.

func pgTimestamp(t time.Time) pgtype.Timestamp { return pgtype.Timestamp{Time: t.UTC(), Valid: true} }

func pgTimestampOrNow(t time.Time) pgtype.Timestamp {
	if t.IsZero() {
		return pgtype.Timestamp{Time: time.Now().UTC(), Valid: true}
	}
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

func pgTimestampPtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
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
