package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
)

// The authority comes from the tenant country's pack; a tenant without a country, or a country whose pack
// has no authority, gets its own error code.
func TestFiscalService_TaxAuthority(t *testing.T) {
	domain.SetCountryTaxAuthorities(map[string]domain.TaxAuthority{"YY": {
		Name: map[string]string{"en": "Revenue Authority"}, ShortName: map[string]string{"en": "RA"},
	}})
	svc, _, _ := newFiscalSvc()

	got, err := svc.TaxAuthority("yy")
	require.NoError(t, err)
	assert.Equal(t, "YY", got.CountryCode)
	assert.Equal(t, "RA", got.ShortName["en"])
	assert.NotNil(t, got.TaxCentres, "lists serialize as []")

	var fe *domain.FiscalError
	_, err = svc.TaxAuthority("")
	require.True(t, errors.As(err, &fe))
	assert.Equal(t, domain.ErrCodeCountryUnknown, fe.Code)
	_, err = svc.TaxAuthority("QQ")
	require.True(t, errors.As(err, &fe))
	assert.Equal(t, domain.ErrCodeAuthorityNotFound, fe.Code)
}
