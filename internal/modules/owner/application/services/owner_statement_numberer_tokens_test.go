package services

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

type ownerCtxRow struct{}

func (ownerCtxRow) Scan(dest ...any) error {
	for i, v := range []string{"Y5CW4", "", "", "P-36RGB"} {
		*(dest[i].(*string)) = v
	}
	return nil
}

type ownerCtxQuerier struct{}

func (ownerCtxQuerier) QueryRow(context.Context, string, ...any) pgx.Row { return ownerCtxRow{} }

func TestOwnerStatementNumberer_PassesOwnerAndTenantTokens(t *testing.T) {
	tid := sharedDomain.NewID()
	got, err := NewOwnerStatementNumberer().tokens(context.Background(), ownerCtxQuerier{}, tid, "P-explicit", nil)
	require.NoError(t, err)
	assert.Equal(t, "P-explicit", got["OWNER_CODE"], "the pre-resolved owner code wins")
	assert.Equal(t, "Y5CW4", got["TENANT_CODE"])
}
