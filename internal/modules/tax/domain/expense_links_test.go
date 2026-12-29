package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
)

func TestSuggestTaxFile(t *testing.T) {
	villa, flat := domain.NewID(), domain.NewID()
	f26 := OwnerTaxFile{ID: domain.NewID(), FiscalYear: 2026, Open: true, PropertyIDs: []domain.ID{villa}}
	g26 := OwnerTaxFile{ID: domain.NewID(), FiscalYear: 2026, Open: true, PropertyIDs: []domain.ID{flat}}
	f27 := OwnerTaxFile{ID: domain.NewID(), FiscalYear: 2027, Open: true, PropertyIDs: []domain.ID{villa}}
	closed := OwnerTaxFile{ID: domain.NewID(), FiscalYear: 2025, Open: false, PropertyIDs: []domain.ID{villa}}

	got, reason := SuggestTaxFile(2026, []OwnerTaxFile{f26, f27}, []domain.ID{villa, flat})
	assert.Equal(t, SuggestSingleFile, reason)
	assert.Equal(t, f26.ID, got.ID, "the only open tax file of the year")

	// Two tax files of the year: the owner's single property decides.
	land := OwnerTaxFile{ID: domain.NewID(), FiscalYear: 2026, Open: true}
	got, reason = SuggestTaxFile(2026, []OwnerTaxFile{f26, land}, []domain.ID{villa})
	assert.Equal(t, SuggestSingleProperty, reason)
	assert.Equal(t, f26.ID, got.ID)

	got, reason = SuggestTaxFile(2026, []OwnerTaxFile{f26, g26}, []domain.ID{villa, flat})
	assert.Nil(t, got)
	assert.Equal(t, SuggestChoose, reason, "two properties, two tax files: the agency chooses")

	got, reason = SuggestTaxFile(2025, []OwnerTaxFile{closed, f26}, []domain.ID{villa})
	assert.Nil(t, got)
	assert.Equal(t, SuggestNoTaxFile, reason, "a closed tax file takes no payment")
}
