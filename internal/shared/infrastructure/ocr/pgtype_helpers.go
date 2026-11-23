package ocr

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	sharedDomain "maagi/internal/shared/domain"
)

// pgtype_helpers.go — local pgx/pgtype conversion helpers for the sqlc-backed
// OCR repositories. Mirrors the shared repositories package helpers (which live
// in a different package and expose only unexported symbols) so the OCR row↔
// domain mappers stay uniform with the rest of the GORM-exit.

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

func pgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

// pgText wraps a string as a valid pgtype.Text (empty string ⇒ valid empty,
// matching the GORM columns which are NOT NULL-defaulted to '').
func pgText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}

// pgTextValue reads a pgtype.Text (NULL ⇒ "").
func pgTextValue(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func pgTimestamptzFromTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// timePtrFromPg converts a nullable timestamptz to *time.Time (NULL ⇒ nil).
func timePtrFromPg(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}
