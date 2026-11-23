package repositories

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// pgx_helpers.go — shared pgtype↔domain conversion helpers for the maintenance
// module's sqlc-backed repositories (GORM exit / sqlc reconcile). The generated
// queriers (maintenancesqlc.NewQuerier) speak pgx, so every repo maps its domain
// aggregate to/from the generated pgtype-shaped row and param structs through
// these helpers. All maintenance tables are FORCE row-level security, so every
// query runs inside database.InTenantTx.

// runInTenantTx runs fn inside database.InTenantTx on the given pool: it enlists
// in the caller's per-request pgx unit-of-work when present, otherwise opens a
// fresh tenant-scoped tx (SET LOCAL ROLE + tenant GUC) so FORCE row-level
// security scopes every row.
func runInTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(context.Context, pgx.Tx) error) error {
	return database.InTenantTx(ctx, pool, tenantID, database.UserRoleFromContext(ctx), fn)
}

// --- pgtype <-> Go conversion helpers ---------------------------------------

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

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

func pgDatePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func timePtrFromDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

func pgFloat8Ptr(f *float64) pgtype.Float8 {
	if f == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *f, Valid: true}
}

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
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

func idsToPgUUIDs(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = idToPgUUID(id)
	}
	return out
}

// timeFromTz reads a nullable timestamptz column into a plain time.Time (NULL ⇒
// zero time), mirroring the retired repo's non-pointer created_at/updated_at.
func timeFromTz(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time
}

// pgNumeric encodes a float64 into a numeric column.
func pgNumeric(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(f, 'f', -1, 64))
	return n
}

// pgNumericPtr encodes an optional float64 into a numeric column (nil ⇒ NULL).
func pgNumericPtr(f *float64) pgtype.Numeric {
	if f == nil {
		return pgtype.Numeric{}
	}
	return pgNumeric(*f)
}

// numericToFloat reads a numeric column into a float64 (NULL/invalid ⇒ 0).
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

// float64PtrFromNumeric reads a nullable numeric column into an optional float64
// (NULL/invalid ⇒ nil).
func float64PtrFromNumeric(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	v := f.Float64
	return &v
}
