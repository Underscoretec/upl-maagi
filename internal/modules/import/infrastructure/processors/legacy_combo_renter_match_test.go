package processors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

func TestNameKey_IgnoresCaseAccentsAndWordOrder(t *testing.T) {
	assert.Equal(t, nameKey("Kouassi Épse Touré", "Hermance"), nameKey("hermance", "KOUASSI epse toure"))
	assert.Equal(t, "", nameKey("  ", "-"))
}

func TestSameRenterName(t *testing.T) {
	type renter struct{ first, last, company string }
	fadi := renter{first: "Bittar", last: "Fadi"}
	company := renter{company: "SCI Les Palmiers"}

	cases := []struct {
		name   string
		record map[string]string
		rp     renter
		want   bool
	}{
		{"same person, words swapped", map[string]string{"renter_first_name": "Fadi", "renter_last_name": "Bittar"}, fadi, true},
		{"another person on the same phone", map[string]string{"renter_first_name": "Fouad", "renter_last_name": "Bitar"}, fadi, false},
		{"company by company name", map[string]string{"renter_company_name": "sci les palmiers"}, company, true},
		{"row without a name matches on contact", map[string]string{"renter_phone": "+2250700000000"}, fadi, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, sameRenterName(rowRenterNameKeys(tc.record), tc.rp.first, tc.rp.last, tc.rp.company))
		})
	}
}

func TestPlaceholderSuffix_UsesLegacyRenterID(t *testing.T) {
	assert.Equal(t, "r281", placeholderSuffix(map[string]string{"legacy_renter_id": " 281 "}))
	assert.NotEmpty(t, placeholderSuffix(map[string]string{}))
}

// Rows sharing the source's renter id are one renter even with different phones.
func TestEnsureRenterExists_SameLegacyRenterIDIsOneRenter(t *testing.T) {
	p := &LegacyComboImportProcessor{renterCache: map[string]domain.ID{}}
	opts := importDomain.ProcessOptions{DryRun: true}
	row := func(phone string) map[string]string {
		return map[string]string{"legacy_renter_id": "286", "renter_first_name": "Hussein", "renter_last_name": "Mhanna", "renter_phone": phone}
	}
	first, err := p.ensureRenterExists(context.Background(), row("+2250748090003"), domain.NewID(), domain.NewID(), opts, nil)
	assert.NoError(t, err)
	second, err := p.ensureRenterExists(context.Background(), row("+225707302030"), domain.NewID(), domain.NewID(), opts, nil)
	assert.NoError(t, err)
	assert.Equal(t, first, second)

	other, err := p.ensureRenterExists(context.Background(), map[string]string{"legacy_renter_id": "287", "renter_first_name": "Hussein", "renter_last_name": "Mhanna", "renter_phone": "+225700000000"}, domain.NewID(), domain.NewID(), opts, nil)
	assert.NoError(t, err)
	assert.NotEqual(t, first, other, "another renter id is another renter")
}
