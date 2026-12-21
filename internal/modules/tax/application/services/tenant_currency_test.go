package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Reports and statements use the currency of the agency's country from its pack, and assume none when
// the country or its currency is unknown.
func TestTenantCurrency(t *testing.T) {
	domain.SetCountryCurrencies(map[string]string{"GH": "ghs", "CI": "XOF"})
	country := func(c string) TenantCountryResolver {
		return func(context.Context, sharedDomain.ID) string { return c }
	}
	ctx, tenant := context.Background(), sharedDomain.NewID()
	assert.Equal(t, "GHS", tenantCurrency(ctx, country("gh"), tenant))
	assert.Equal(t, "XOF", tenantCurrency(ctx, country("CI"), tenant))
	assert.Equal(t, "", tenantCurrency(ctx, country("ZZ"), tenant))
	assert.Equal(t, "", tenantCurrency(ctx, country(""), tenant))
	assert.Equal(t, "", tenantCurrency(ctx, nil, tenant))
}
