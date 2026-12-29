package services

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// The authority comes from the tenant country's pack; a tenant without a country, or a country whose pack
// has no authority, gets its own error code.
func TestFiscalService_TaxAuthority(t *testing.T) {
	domain.SetCountryTaxAuthorities(map[string]domain.TaxAuthority{"YY": {
		Name: map[string]string{"en": "Revenue Authority"}, ShortName: map[string]string{"en": "RA"},
		AccountingPosts: []domain.TaxAuthorityOffice{{Code: "PC-1", Name: "Post one"}},
	}})
	svc, _, _ := newFiscalSvc()
	tenant := sharedDomain.NewID()

	got, err := svc.TaxAuthority(tenant, "yy")
	require.NoError(t, err)
	assert.Equal(t, "YY", got.CountryCode)
	assert.Equal(t, "RA", got.ShortName["en"])
	assert.NotNil(t, got.TaxCentres, "lists serialize as []")
	require.Len(t, got.AccountingPosts, 1)
	assert.Equal(t, "PC-1", got.AccountingPosts[0].Code)
	assert.Equal(t, sharedDomain.TaxAuthorityPayeeID(tenant, "PC-1"), got.AccountingPosts[0].PayeeID, "one payee per post")
	assert.Equal(t, sharedDomain.TaxAuthorityPayeeID(tenant, ""), got.PayeeID)
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"accounting_posts":[{"code":"PC-1","name":"Post one","payee_id":"`)

	var fe *domain.FiscalError
	_, err = svc.TaxAuthority(tenant, "")
	require.True(t, errors.As(err, &fe))
	assert.Equal(t, domain.ErrCodeCountryUnknown, fe.Code)
	_, err = svc.TaxAuthority(tenant, "QQ")
	require.True(t, errors.As(err, &fe))
	assert.Equal(t, domain.ErrCodeAuthorityNotFound, fe.Code)
}
