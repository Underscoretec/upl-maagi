package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/owner/domain"
)

// ownerSalutationSQL reads (id, title code) of owners: a person's title, none for a company.
const ownerSalutationSQL = `
		SELECT o.id::text,
		       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type,''),'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(o.salutation,'') END, '')
		FROM owner.owners o
		WHERE o.id = ANY($1::uuid[])`

// enrichOwnerSalutations reads the title code of each statement's owner (a person's
// title; none for a company) and hands it to set. Best-effort: a failed read leaves
// the titles empty rather than failing the statement read.
func enrichOwnerSalutations(ctx context.Context, tx pgx.Tx, items []domain.OwnerStatement, set func(i int, salutation string)) {
	if len(items) == 0 {
		return
	}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.OwnerID.String())
	}
	byID := readSalutations(ctx, tx, ownerSalutationSQL, ids)
	for i, it := range items {
		set(i, byID[it.OwnerID.String()])
	}
}

// enrichIncomeRenterSalutations fills RenterSalutation on rental incomes from the
// renter row (a person's title; none for a company).
func enrichIncomeRenterSalutations(ctx context.Context, tx pgx.Tx, items []domain.OwnerRentalIncome) {
	ids := make([]string, 0, len(items))
	for _, it := range items {
		if it.RenterID != nil && !it.RenterID.IsEmpty() {
			ids = append(ids, it.RenterID.String())
		}
	}
	if len(ids) == 0 {
		return
	}
	byID := readSalutations(ctx, tx, `
		SELECT r.id::text,
		       COALESCE(CASE WHEN COALESCE(r.renter_type,'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(r.salutation,'') END, '')
		FROM rental.renters r
		WHERE r.id = ANY($1::uuid[])`, ids)
	for i := range items {
		if items[i].RenterID != nil {
			items[i].RenterSalutation = byID[items[i].RenterID.String()]
		}
	}
}

// readSalutations runs a two-column (id, salutation) query and returns id -> code.
func readSalutations(ctx context.Context, tx pgx.Tx, query string, ids []string) map[string]string {
	out := make(map[string]string, len(ids))
	rows, err := tx.Query(ctx, query, ids)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, sal string
		if rows.Scan(&id, &sal) == nil {
			out[id] = sal
		}
	}
	return out
}
