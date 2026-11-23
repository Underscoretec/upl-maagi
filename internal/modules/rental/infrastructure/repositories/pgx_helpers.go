package repositories

import (
	"context"
	"encoding/json"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// pgx_helpers.go — shared plumbing for the rental module's sqlc-on-pgx
// repositories (GORM-exit). runInTenantTx enlists in the caller's per-request /
// tx-writer pgx unit-of-work when present, else opens a fresh tenant-scoped tx
// (SET LOCAL ROLE + tenant GUC) so FORCE row-level security scopes every row.

func runInTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(context.Context, pgx.Tx) error) error {
	return database.InTenantTx(ctx, pool, tenantID, database.UserRoleFromContext(ctx), fn)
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

// --- text ---

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func pgTextVal(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// pgTextPtr maps *string → pgtype.Text (nil ⇒ SQL NULL).
func pgTextPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// pgTextToPtr maps pgtype.Text → *string (NULL ⇒ nil).
func pgTextToPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// --- int ---

// pgInt4Ptr maps *int → pgtype.Int4 (nil ⇒ SQL NULL).
func pgInt4Ptr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
}

// pgInt4ToPtr maps pgtype.Int4 → *int (NULL ⇒ nil).
func pgInt4ToPtr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// --- timestamptz ---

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

// --- date (timestamp-less DATE columns) ---

func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

func pgDatePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func dateFromPg(d pgtype.Date) time.Time {
	if !d.Valid {
		return time.Time{}
	}
	return d.Time
}

func datePtrFromPg(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

// --- money (jsonb value object; nil pointer ⇒ SQL NULL, matching GORM) ---

func moneyToJSON(m *sharedDomain.Money) ([]byte, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

func moneyFromJSON(b []byte) (*sharedDomain.Money, error) {
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}
	var m sharedDomain.Money
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// --- numeric (integer-valued NUMERIC columns carried as int64 in the domain) ---

func pgNumericFromInt64(v int64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(v), Exp: 0, Valid: true}
}

func int64FromNumeric(n pgtype.Numeric) int64 {
	if !n.Valid {
		return 0
	}
	iv, err := n.Int64Value()
	if err != nil || !iv.Valid {
		return 0
	}
	return iv.Int64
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
