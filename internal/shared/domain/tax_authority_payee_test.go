package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTaxAuthorityPayeeID_StablePerTenantAndPost(t *testing.T) {
	tenant, other := NewID(), NewID()
	a := TaxAuthorityPayeeID(tenant, "PC-ABJ-NORD")
	assert.False(t, a.IsEmpty())
	assert.Equal(t, a, TaxAuthorityPayeeID(tenant, " pc-abj-nord "), "the same post always gives the same payee")
	assert.NotEqual(t, a, TaxAuthorityPayeeID(tenant, "PC-ABJ-SUD"), "one payee per post")
	assert.NotEqual(t, a, TaxAuthorityPayeeID(other, "PC-ABJ-NORD"), "one payee per agency")
	assert.NotEqual(t, a, TaxAuthorityPayeeID(tenant, ""), "the authority without a post is its own payee")
}
