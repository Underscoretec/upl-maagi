package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	sharedDomain "maagi/internal/shared/domain"
)

// pgtype_helpers.go — the shared pgx/pgtype conversion helpers for the sqlc
// migration of the shared infrastructure repositories (scheduling, and the
// sibling schedule/workflow repos as they move off GORM). Mirrors the financial
// module's helpers exactly (ID ↔ pgtype.UUID via the 16-byte form, timestamptz,
// text) so the row↔domain mappers stay uniform across the codebase.

// idToPgUUID wraps a domain ID as a valid pgtype.UUID.
func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// pgUUIDToID converts a pgtype.UUID from a sqlc row back to a domain ID (NULL ⇒
// zero ID).
func pgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

// idsToPgUUIDs maps a slice of domain IDs to pgtype.UUIDs for = ANY($1) queries.
func idsToPgUUIDs(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = idToPgUUID(id)
	}
	return out
}

// pgText wraps a string as a valid pgtype.Text (empty string ⇒ '' , not NULL —
// matching a non-pointer GORM string field).
func pgText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}

// pgTextValue reads a pgtype.Text into a plain string (NULL ⇒ "").
func pgTextValue(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// pgTextNullable maps a Go string to a nullable pgtype.Text where "" ⇒ SQL NULL.
// Used for optional filter args (the sqlc.narg "NULL OR" idiom).
func pgTextNullable(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

// pgTimestamptzFromTime wraps a non-nullable time.Time as a valid pgtype.Timestamptz.
func pgTimestamptzFromTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// timestampFromPg converts a pgtype.Timestamptz to a domain Timestamp (NULL ⇒ zero).
func timestampFromPg(ts pgtype.Timestamptz) sharedDomain.Timestamp {
	if !ts.Valid {
		return sharedDomain.TimestampFromTime(time.Time{})
	}
	return sharedDomain.TimestampFromTime(ts.Time)
}

// pgUUIDToIDPtr converts a nullable pgtype.UUID to a *domain ID (NULL ⇒ nil).
func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}

// idPtrToPgUUID maps an optional domain ID to a pgtype.UUID (nil ⇒ SQL NULL).
func idPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

// timeFromPg reads a non-nullable pgtype.Timestamptz into a plain time.Time
// (NULL ⇒ zero time).
func timeFromPg(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time
}

// timePtrFromPg reads a nullable pgtype.Timestamptz into a *time.Time (NULL ⇒ nil).
func timePtrFromPg(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// pgTimestamptzFromTimePtr maps an optional time to pgtype.Timestamptz (nil ⇒ SQL NULL).
func pgTimestamptzFromTimePtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

// pgInt4FromIntPtr maps an optional int to pgtype.Int4 (nil ⇒ SQL NULL).
func pgInt4FromIntPtr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
}

// pgInt4ToIntPtr reads a nullable pgtype.Int4 into a *int (NULL ⇒ nil).
func pgInt4ToIntPtr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// --- additional helpers for tenant_schedule (nullable scalar columns that map
// to non-pointer domain fields, DATE columns, and *Timestamp) ---

// pgBool wraps a bool as a valid pgtype.Bool (for nullable bool columns whose
// domain field is a plain bool — NULL never written, matching GORM's bool).
func pgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }

// pgBoolValue reads a pgtype.Bool into a plain bool (NULL ⇒ false).
func pgBoolValue(b pgtype.Bool) bool { return b.Valid && b.Bool }

// pgInt4 wraps an int as a valid pgtype.Int4 (nullable int column, non-pointer
// domain field).
func pgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

// pgInt4Value reads a pgtype.Int4 into a plain int (NULL ⇒ 0).
func pgInt4Value(i pgtype.Int4) int {
	if !i.Valid {
		return 0
	}
	return int(i.Int32)
}

// pgDateFromTimePtr wraps a *time.Time as a pgtype.Date (nil ⇒ SQL NULL).
func pgDateFromTimePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

// timePtrFromPgDate reads a pgtype.Date into a *time.Time (NULL ⇒ nil).
func timePtrFromPgDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

// pgTimestamptzFromTimestampPtr wraps a *sharedDomain.Timestamp as a
// pgtype.Timestamptz (nil ⇒ SQL NULL).
func pgTimestamptzFromTimestampPtr(ts *sharedDomain.Timestamp) pgtype.Timestamptz {
	if ts == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: ts.Time(), Valid: true}
}

// timestampPtrFromPg reads a pgtype.Timestamptz into a *sharedDomain.Timestamp
// (NULL ⇒ nil).
func timestampPtrFromPg(ts pgtype.Timestamptz) *sharedDomain.Timestamp {
	if !ts.Valid {
		return nil
	}
	t := sharedDomain.TimestampFromTime(ts.Time)
	return &t
}
