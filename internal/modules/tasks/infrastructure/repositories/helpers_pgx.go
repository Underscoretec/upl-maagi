package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	sharedDomain "maagi/internal/shared/domain"
)

// helpers_pgx.go — pgtype <-> domain conversion helpers for the tasks module's
// sqlc/pgx repository. Mirrors the per-package helpers in documents/financial
// (idToPgUUID, pgText, pgTimestamptz*, …); kept package-private so this module
// owns its own small conversion surface.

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

// pgText wraps a Go string as a non-NULL pgtype.Text.
func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func textVal(t pgtype.Text) string { return t.String }

// pgTimestamptz wraps a non-nullable UTC instant as a pgtype.Timestamptz.
func pgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

// pgTimestamptzFromPtr maps a nullable *time.Time to a pgtype.Timestamptz
// (nil ⇒ SQL NULL). Timestamps are always normalized to UTC.
func pgTimestamptzFromPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func tstzToTime(ts pgtype.Timestamptz) time.Time { return ts.Time.UTC() }

// tstzToTimePtr returns nil for a NULL timestamptz, else a *time.Time (UTC).
func tstzToTimePtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time.UTC()
	return &t
}
