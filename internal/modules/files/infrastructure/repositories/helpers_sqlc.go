package repositories

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// helpers_sqlc.go — pgtype <-> domain conversion helpers for the files
// sub-module's sqlc/pgx FileRepository. Mirrors the documents-module helpers;
// kept package-private (the files repo lives in its own package).

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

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

func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func pgTextFromPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textVal(t pgtype.Text) string { return t.String }

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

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

func pgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

func pgInt4FromPtr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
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

func int8ToInt64Ptr(i pgtype.Int8) *int64 {
	if !i.Valid {
		return nil
	}
	v := i.Int64
	return &v
}

func pgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }

func boolVal(b pgtype.Bool) bool { return b.Valid && b.Bool }

// jsonMapToBytes / jsonMapFromBytes preserve GORM's JSONMap NULL semantics.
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

func jsonMapFromBytes(raw []byte) sharedDomain.JSONMap {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	m := make(sharedDomain.JSONMap)
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	return m
}

// nullFileStatus wraps a domain FileStatus as the generated NullStorageFileStatus
// (file_status is a nullable enum column; the domain always sets it).
func nullFileStatus(s string) documentsdb.NullStorageFileStatus {
	return documentsdb.NullStorageFileStatus{
		StorageFileStatus: documentsdb.StorageFileStatus(s),
		Valid:           true,
	}
}

// fileStatusValue returns the string form of a nullable file_status column
// ("" when NULL).
func fileStatusValue(s documentsdb.NullStorageFileStatus) string {
	if !s.Valid {
		return ""
	}
	return string(s.StorageFileStatus)
}
