package repositories

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// helpers_sqlc.go — pgtype <-> domain conversion helpers shared by the documents
// module's sqlc/pgx repositories. Mirrors the per-package helpers in the
// financial repositories package (idToPgUUID, pgText, pgTimestamp*, …); kept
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

// idOrNilToPgUUID maps a value ID that may be "empty" to a NULL when empty.
func idOrNilToPgUUID(id sharedDomain.ID) pgtype.UUID {
	if id.IsEmpty() {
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

// pgText wraps a Go string as a non-NULL pgtype.Text — GORM wrote "" (not NULL)
// for a non-pointer string column, so this is always Valid.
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

// --- timestamps (without time zone) ----------------------------------------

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

// --- timestamps (with time zone) -------------------------------------------

func pgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func pgTimestamptzFromPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func tstzToTime(ts pgtype.Timestamptz) time.Time { return ts.Time }

func tstzToTimePtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// --- ints -------------------------------------------------------------------

func pgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

func pgInt4FromPtr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
}

func int4ToInt(i pgtype.Int4) int {
	if !i.Valid {
		return 0
	}
	return int(i.Int32)
}

func int4ToIntPtr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

func pgInt8(i int64) pgtype.Int8 { return pgtype.Int8{Int64: i, Valid: true} }

func pgInt8FromPtr(i *int64) pgtype.Int8 {
	if i == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *i, Valid: true}
}

func int8ToInt64(i pgtype.Int8) int64 {
	if !i.Valid {
		return 0
	}
	return i.Int64
}

func int8ToInt64Ptr(i pgtype.Int8) *int64 {
	if !i.Valid {
		return nil
	}
	v := i.Int64
	return &v
}

// --- bool -------------------------------------------------------------------

func pgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }

func boolVal(b pgtype.Bool) bool { return b.Valid && b.Bool }

// --- numeric ----------------------------------------------------------------

// pgNumericFromFloat converts a float64 to pgtype.Numeric via its string form
// (the reliable path — pgtype has no direct float setter). The DB column's scale
// rounds it, exactly as GORM's float→numeric write did.
func pgNumericFromFloat(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	// FormatFloat(-1) yields the shortest exact representation; Scan cannot fail
	// for a well-formed float string.
	_ = n.Scan(strconv.FormatFloat(f, 'f', -1, 64))
	return n
}

// numericToFloat converts a pgtype.Numeric to float64 (0 when NULL/invalid).
func numericToFloat(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}

// --- jsonb ------------------------------------------------------------------

// jsonMapToBytes serializes a JSONMap to raw jsonb bytes, preserving GORM's NULL
// semantics: a nil map ⇒ nil (SQL NULL); a non-nil map (even empty) ⇒ its JSON.
func jsonMapToBytes(m sharedDomain.JSONMap) []byte {
	if m == nil {
		return nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return b
}

// jsonMapFromBytes decodes a nullable jsonb column into a JSONMap. NULL/empty ⇒
// an empty (non-nil) map, matching GORM's JSONMap.Scan(nil).
func jsonMapFromBytes(raw []byte) sharedDomain.JSONMap {
	m := make(sharedDomain.JSONMap)
	if len(raw) == 0 || string(raw) == "null" {
		return m
	}
	_ = json.Unmarshal(raw, &m)
	return m
}

// --- tx helper for the non-tenant tables (template_versions, template_variables)

// inAmbientOrSystemTx runs fn on the ambient pgx transaction if ctx carries one
// (i.e. the call is inside a service's TxManager.WithinTenantTx unit-of-work),
// otherwise opens a standalone RunInSystemTx. RunInSystemTx applies SET LOCAL
// ROLE (privileges for the dedicated pilot pool in prod) but sets no tenant GUC
// — correct for template_versions/template_variables, which have no tenant_id
// column and no RLS policy (they are scoped through their template_id FK).
func inAmbientOrSystemTx(
	ctx context.Context,
	pool *pgxpool.Pool,
	fn func(ctx context.Context, tx pgx.Tx) error,
) error {
	if tx := database.PgxTxFromContext(ctx); tx != nil {
		return fn(ctx, tx)
	}
	return database.RunInSystemTx(ctx, pool, fn)
}

// pgRevision stores 0 (no revision yet) as NULL.
func pgRevision(n int) pgtype.Int4 {
	return pgtype.Int4{Int32: int32(n), Valid: n > 0}
}
