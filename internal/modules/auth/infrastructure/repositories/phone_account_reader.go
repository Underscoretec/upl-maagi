package repositories

import (
	"context"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
)

// PhoneAccountReader finds the user accounts registered under a phone number,
// across agencies. Phone sign-in runs before any tenant context exists, so it
// reads on the superuser pgx pool (RunInSuperTx, RLS bypassed), like the other
// pre-sign-in lookups.
type PhoneAccountReader struct {
	pool *pgxpool.Pool
}

// NewPhoneAccountReader builds the reader over the superuser pgx pool.
func NewPhoneAccountReader(pool *pgxpool.Pool) *PhoneAccountReader {
	return &PhoneAccountReader{pool: pool}
}

// UserIDsByPhone returns the ids of every account (any status) whose phone is
// the same number, compared on digits only so "+225 07 07 07 09 09" and
// "+2250707070909" match. Oldest account first.
func (r *PhoneAccountReader) UserIDsByPhone(ctx context.Context, phoneNumber string) ([]domain.ID, error) {
	digits := phoneDigits(phoneNumber)
	if digits == "" {
		return nil, nil
	}
	var ids []domain.ID
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `
			SELECT id FROM identity.users
			WHERE phone IS NOT NULL AND regexp_replace(phone, '\D', '', 'g') = $1
			ORDER BY created_at, id`, digits)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var id pgtype.UUID
			if e := rows.Scan(&id); e != nil {
				return e
			}
			ids = append(ids, pgUUIDToID(id))
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// phoneDigits keeps only the digits of a phone number.
func phoneDigits(phoneNumber string) string {
	var b strings.Builder
	for _, c := range phoneNumber {
		if unicode.IsDigit(c) {
			b.WriteRune(c)
		}
	}
	return b.String()
}
