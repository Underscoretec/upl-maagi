package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsePartyCategory(t *testing.T) {
	cases := map[string]string{
		"individual": PartyCategoryIndividual, " INDIVIDUAL_ENTERPRISE ": PartyCategoryIndividualEnterprise,
		"company": PartyCategoryCompany, "corporate": PartyCategoryCompany,
		"association": PartyCategoryNonprofit, "government": PartyCategoryPublicBody,
		"joint_tenancy": PartyCategoryJointTenancy, "trust": PartyCategoryTrust,
	}
	for in, want := range cases {
		got, ok := ParsePartyCategory(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	got, ok := ParsePartyCategory("  ")
	assert.True(t, ok)
	assert.Empty(t, got)
	// Labels are country vocabulary (the pack), never platform code.
	for _, label := range []string{"Particulier", "EI", "Société", "Indivision"} {
		_, ok = ParsePartyCategory(label)
		assert.False(t, ok, label)
	}
}

func TestPartyCategoryRolesAndIdentity(t *testing.T) {
	for _, c := range PartyCategories {
		assert.True(t, IsOwnerCategory(c), c)
		assert.True(t, IsRenterCategory(c), c)
	}
	for _, c := range []string{PartyCategoryTrust, PartyCategoryPartnership, PartyCategoryJointTenancy} {
		assert.True(t, IsOwnerCategory(c), c)
		assert.False(t, IsRenterCategory(c), "a renter never stores %s", c)
		assert.True(t, IsOrganizationCategory(c), c)
	}
	assert.False(t, IsRenterCategory("association"), "old renter codes are migrated, not stored")

	assert.True(t, IsNaturalPersonCategory(PartyCategoryIndividual))
	assert.True(t, IsNaturalPersonCategory(PartyCategoryIndividualEnterprise))
	assert.False(t, IsOrganizationCategory(PartyCategoryIndividualEnterprise))
	for _, c := range []string{PartyCategoryCompany, PartyCategoryNonprofit, PartyCategoryPublicBody, PartyCategoryOtherOrganization} {
		assert.True(t, IsOrganizationCategory(c), c)
		assert.False(t, IsNaturalPersonCategory(c), c)
	}
	assert.False(t, IsOrganizationCategory("unknown"))
}

func TestParseLegalForm(t *testing.T) {
	cases := map[string]string{
		"S.C.I": "sci", "sci": "sci", "SARL": "sarl", "S.A.S": "sas",
		"sa_conseil_administration": "sa_conseil_administration", " GIE ": "gie", "": "",
	}
	for in, want := range cases {
		got, ok := ParseLegalForm(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	_, ok := ParseLegalForm("123 Ltd")
	assert.False(t, ok)
	assert.True(t, IsValidLegalFormCode(""))
	assert.False(t, IsValidLegalFormCode("SARL"))
}
