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
	"github.com/lib/pq"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// pgx_helpers.go — shared pgtype↔domain conversion helpers for the sales
// module's sqlc-backed repositories (GORM exit / sqlc reconcile). The generated
// queriers (salessqlc.NewQuerier) speak pgx, so every repo maps its domain
// aggregate to/from the generated pgtype-shaped row and param structs through
// these helpers. All sales tables are FORCE row-level security, so every query
// runs inside database.InTenantTx.

func runInTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(context.Context, pgx.Tx) error) error {
	return database.InTenantTx(ctx, pool, tenantID, database.UserRoleFromContext(ctx), fn)
}

// --- pgtype <-> domain helpers ----------------------------------------------

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// idOrNull maps a value ID to pgtype.UUID, empty ⇒ SQL NULL (for nullable FK
// columns like engagement_id whose domain field is a value, not a pointer).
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

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func pgTextPtrEmpty(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func pgTextVal(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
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

func pgInt4Ptr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
}

func intPtrFromPg(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// pgNumeric encodes a float64 into a numeric column.
func pgNumeric(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(f, 'f', -1, 64))
	return n
}

// numericToFloat reads a numeric column into a float64 (NULL/invalid ⇒ 0),
// mirroring the retired repo's `commission_rate::double precision` read cast.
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

func pgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func pgTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func timePtrFromTz(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func timeFromTz(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time
}

// --- jsonb / string-array helpers -------------------------------------------

// jsonbOrNull passes a json.RawMessage through as jsonb bytes (nil/empty ⇒ NULL).
func jsonbOrNull(b json.RawMessage) []byte {
	if len(b) == 0 {
		return nil
	}
	return []byte(b)
}

// rawOrNil copies jsonb bytes into a json.RawMessage (NULL/empty ⇒ nil).
func rawOrNil(b []byte) json.RawMessage {
	if len(b) == 0 {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// marshalStringArray stores a pq.StringArray as a jsonb array (nil ⇒ '[]').
func marshalStringArray(a pq.StringArray) ([]byte, error) {
	if a == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(a))
}

func unmarshalStringArray(b []byte, dst *pq.StringArray) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	var ss []string
	if err := json.Unmarshal(b, &ss); err != nil {
		return err
	}
	*dst = ss
	return nil
}
