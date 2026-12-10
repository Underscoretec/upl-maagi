package services

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
)

type ctxRow struct{ vals []string }

func (r ctxRow) Scan(dest ...any) error {
	for i, d := range dest {
		*(d.(*string)) = r.vals[i]
	}
	return nil
}

type ctxQuerier struct{ args []any }

func (q *ctxQuerier) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	q.args = args
	return ctxRow{vals: []string{"Y5CW4", "LSE-20260101-AB12CD34", "Y5CW4-2PR5N-J", "P-36RGB"}}
}

var _ numbering.RowQuerier = (*ctxQuerier)(nil)

// Each financial numberer passes the entity code plus the agency / lease /
// property / owner context tokens, so a template using any of them renders.
func TestFinancialNumberers_PassContextTokens(t *testing.T) {
	ctx := context.Background()
	tid, lease := sharedDomain.NewID(), sharedDomain.NewID()
	ref := []numbering.DocumentRef{{LeaseID: lease}}
	want := func(renter string) map[string]string {
		return map[string]string{
			"RENTER_CODE": renter, "CLIENT_CODE": renter, "TENANT_CODE": "Y5CW4",
			"LEASE_CODE": "LSE-20260101-AB12CD34", "PROP_CODE": "Y5CW4-2PR5N-J", "PROP": "Y5CW4-2PR5N-J", "OWNER_CODE": "P-36RGB",
		}
	}

	q := &ctxQuerier{}
	got, err := NewInvoiceNumberer().tokens(ctx, q, tid, "R-1", ref)
	require.NoError(t, err)
	assert.Equal(t, want("R-1"), got)
	assert.Equal(t, lease.String(), q.args[1], "lease id reaches the resolver")

	got, err = NewReceiptNumberer().tokens(ctx, &ctxQuerier{}, tid, "R-2", ref)
	require.NoError(t, err)
	assert.Equal(t, want("R-2"), got)

	got, err = NewStatementNumberer().tokens(ctx, &ctxQuerier{}, tid, "R-3", ref)
	require.NoError(t, err)
	assert.Equal(t, want("R-3"), got)

	// No reference: TENANT_CODE is still supplied.
	got, err = NewInvoiceNumberer().tokens(ctx, &ctxQuerier{}, tid, "R-4", nil)
	require.NoError(t, err)
	assert.Equal(t, "Y5CW4", got["TENANT_CODE"])
}

func TestDocRef(t *testing.T) {
	l, p, o := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	assert.Equal(t, numbering.DocumentRef{LeaseID: l, PropertyID: p, OwnerID: o}, docRef(&l, &p, &o))
	assert.Equal(t, numbering.DocumentRef{}, docRef(nil, nil, nil))
}
