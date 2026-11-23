// Package pgconv holds shared pgtype↔domain conversion helpers for sqlc/pgx
// repositories. sqlc (pgx/v5) generates params/rows shaped with pgtype.* and
// treats uuid/text/timestamptz columns as nullable wrappers; every repo maps its
// domain aggregate through these. Historically each module carried its own copy
// (idToPgUUID/pgText/…); this package is the single reusable home — new
// conversions use it, and the per-module copies collapse onto it over time.
package pgconv

import (
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	sharedDomain "maagi/internal/shared/domain"
)

// ---- uuid ----

// IDToPgUUID maps a non-null domain.ID to pgtype.UUID.
func IDToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// IDOrNull maps a value ID to pgtype.UUID; a zero/empty ID becomes SQL NULL.
func IDOrNull(id sharedDomain.ID) pgtype.UUID {
	if id.IsEmpty() {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// IDPtrToPgUUID maps a *domain.ID (nil/empty ⇒ SQL NULL) to pgtype.UUID.
func IDPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil || id.IsEmpty() {
		return pgtype.UUID{}
	}
	return IDToPgUUID(*id)
}

// PgUUIDToID maps a pgtype.UUID to domain.ID (NULL ⇒ zero ID).
func PgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

// UUIDStringToPg parses a text UUID into pgtype.UUID (unparseable ⇒ SQL NULL).
func UUIDStringToPg(s string) pgtype.UUID {
	u, err := uuid.Parse(s)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: u, Valid: true}
}

// UUIDStringsToPg parses text UUIDs into []pgtype.UUID for `= ANY($1::uuid[])`
// array params; unparseable entries are skipped.
func UUIDStringsToPg(ss []string) []pgtype.UUID {
	out := make([]pgtype.UUID, 0, len(ss))
	for _, s := range ss {
		if u, err := uuid.Parse(s); err == nil {
			out = append(out, pgtype.UUID{Bytes: u, Valid: true})
		}
	}
	return out
}

// PgUUIDToIDPtr maps a pgtype.UUID to *domain.ID (NULL ⇒ nil).
func PgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}

// ---- text ----

// PgText maps a string to pgtype.Text; "" becomes SQL NULL.
func PgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

// PgTextVal maps a pgtype.Text to string (NULL ⇒ "").
func PgTextVal(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// PgTextFromPtr maps a *string to pgtype.Text (nil ⇒ SQL NULL).
func PgTextFromPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// PgTextPtr maps a pgtype.Text to *string (NULL ⇒ nil).
func PgTextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// ---- timestamptz ----

func PgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func PgTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func TimePtrFromTz(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func TimeFromTz(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time
}

// ---- timestamp (no time zone) ----

// PgTimestampPtr maps a *time.Time to pgtype.Timestamp (nil ⇒ SQL NULL) — for
// `timestamp without time zone` columns.
func PgTimestampPtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: *t, Valid: true}
}

// TimePtrFromTimestamp maps a pgtype.Timestamp to *time.Time (NULL ⇒ nil).
func TimePtrFromTimestamp(ts pgtype.Timestamp) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// ---- date ----

func PgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

func DateToTime(d pgtype.Date) time.Time {
	if !d.Valid {
		return time.Time{}
	}
	return d.Time
}

// PgDatePtr maps a *time.Time to pgtype.Date (nil ⇒ SQL NULL).
func PgDatePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

// DateToTimePtr maps a pgtype.Date to *time.Time (NULL ⇒ nil).
func DateToTimePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

// ---- numeric ----

// PgNumeric encodes a float64 into a pgtype.Numeric.
func PgNumeric(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(f, 'f', -1, 64))
	return n
}

// NumericToFloat reads a pgtype.Numeric into float64 (NULL/invalid ⇒ 0).
func NumericToFloat(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}

// ---- int ----

func PgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

func PgInt4Val(i pgtype.Int4) int {
	if !i.Valid {
		return 0
	}
	return int(i.Int32)
}

func PgInt4Ptr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
}

func IntPtrFromPg(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// PgInt8Ptr maps a *int64 to pgtype.Int8 (nil ⇒ SQL NULL) — for nullable bigint
// narg params (e.g. jsonb minor-unit amount bounds).
func PgInt8Ptr(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

// PgInt8 maps an int64 to a (valid) pgtype.Int8.
func PgInt8(v int64) pgtype.Int8 { return pgtype.Int8{Int64: v, Valid: true} }

// ---- bool ----

func PgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }

// PgBoolPtr maps a *bool to pgtype.Bool (nil ⇒ SQL NULL) — for tri-state narg flags.
func PgBoolPtr(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func PgBoolVal(b pgtype.Bool) bool { return b.Valid && b.Bool }

// ---- raw-pgx ($N positional) nullable helpers ----

// NilIfEmpty maps "" → nil (SQL NULL) for nullable text columns written via raw
// pgx positional args (where a Go "" would otherwise be written literally).
func NilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// IDPtrOrNil renders a nullable uuid column for raw-pgx writers: the UUID text, or nil.
func IDPtrOrNil(id *sharedDomain.ID) interface{} {
	if id == nil || id.IsEmpty() {
		return nil
	}
	return id.String()
}

// ParseNullableID maps a nullable uuid text (raw-pgx scan target) to *domain.ID.
func ParseNullableID(s *string) *sharedDomain.ID {
	if s == nil || *s == "" {
		return nil
	}
	if id, err := sharedDomain.ParseID(*s); err == nil {
		return &id
	}
	return nil
}
