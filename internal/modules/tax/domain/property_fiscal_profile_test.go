package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

func builtResidential() domain.FiscalFacts {
	area := 120.5
	return domain.FiscalFacts{
		AuthorityFiscalReference: " DGI-001 ",
		DevelopmentStatus:        domain.DevelopmentStatusBuilt,
		Use:                      domain.PropertyUseResidential,
		BuiltAreaSqm:             &area,
	}
}

func TestNewPropertyFiscalProfile(t *testing.T) {
	tenant, property, user := shared.NewID(), shared.NewID(), shared.NewID()
	from := time.Date(2027, 3, 14, 18, 30, 0, 0, time.FixedZone("x", 3600))

	p, err := domain.NewPropertyFiscalProfile(tenant, property, nil, from, builtResidential(), "", user)
	require.NoError(t, err)
	assert.True(t, p.IsOpen())
	assert.Equal(t, "DGI-001", p.AuthorityFiscalReference, "text fields are trimmed")
	assert.Equal(t, time.Date(2027, 3, 14, 0, 0, 0, 0, time.UTC), p.EffectiveFrom, "effective dates are calendar dates")
	assert.Nil(t, p.UnitID)
}

func TestNewPropertyFiscalProfile_Validation(t *testing.T) {
	tenant, property, user := shared.NewID(), shared.NewID(), shared.NewID()
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	facts := builtResidential()
	facts.DevelopmentStatus = "ruins"
	_, err := domain.NewPropertyFiscalProfile(tenant, property, nil, from, facts, "", user)
	assertFiscalCode(t, err, domain.ErrCodeInvalidDevelopmentStatus)

	facts = builtResidential()
	facts.Use = "industrial"
	_, err = domain.NewPropertyFiscalProfile(tenant, property, nil, from, facts, "", user)
	assertFiscalCode(t, err, domain.ErrCodeInvalidPropertyUse)

	facts = builtResidential()
	neg := -1.0
	facts.LandAreaSqm = &neg
	_, err = domain.NewPropertyFiscalProfile(tenant, property, nil, from, facts, "", user)
	assertFiscalCode(t, err, domain.ErrCodeInvalidArea)

	_, err = domain.NewPropertyFiscalProfile(tenant, property, nil, time.Time{}, builtResidential(), "", user)
	assertFiscalCode(t, err, domain.ErrCodeEffectiveFromRequired)

	_, err = domain.NewPropertyFiscalProfile(tenant, shared.ID{}, nil, from, builtResidential(), "", user)
	assertFiscalCode(t, err, domain.ErrCodePropertyRequired)
}

// A change creates a new row and closes the previous one the day before; the closed row's facts stay.
func TestSupersedeWith_ClosesPreviousVersion(t *testing.T) {
	tenant, property, user := shared.NewID(), shared.NewID(), shared.NewID()
	first, err := domain.NewPropertyFiscalProfile(tenant, property, nil, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), builtResidential(), "", user)
	require.NoError(t, err)

	commercial := builtResidential()
	commercial.Use = domain.PropertyUseCommercial
	second, err := domain.NewPropertyFiscalProfile(tenant, property, nil, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), commercial, "", user)
	require.NoError(t, err)

	require.NoError(t, first.SupersedeWith(second, user))
	require.NotNil(t, first.EffectiveTo)
	assert.Equal(t, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), *first.EffectiveTo)
	assert.False(t, first.IsOpen())
	assert.Equal(t, domain.PropertyUseResidential, first.Use, "closed version keeps its facts")
	assert.True(t, second.IsOpen())

	// A closed version cannot be closed again.
	third, _ := domain.NewPropertyFiscalProfile(tenant, property, nil, time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC), commercial, "", user)
	assertFiscalCode(t, first.SupersedeWith(third, user), domain.ErrCodeFiscalProfileClosed)
}

func TestSupersedeWith_NewVersionMustStartLater(t *testing.T) {
	tenant, property, user := shared.NewID(), shared.NewID(), shared.NewID()
	day := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	current, _ := domain.NewPropertyFiscalProfile(tenant, property, nil, day, builtResidential(), "", user)
	sameDay, _ := domain.NewPropertyFiscalProfile(tenant, property, nil, day, builtResidential(), "", user)
	earlier, _ := domain.NewPropertyFiscalProfile(tenant, property, nil, day.AddDate(0, 0, -5), builtResidential(), "", user)

	assertFiscalCode(t, current.SupersedeWith(sameDay, user), domain.ErrCodeEffectiveFromNotAfter)
	assertFiscalCode(t, current.SupersedeWith(earlier, user), domain.ErrCodeEffectiveFromNotAfter)
	assert.True(t, current.IsOpen(), "a refused change leaves the version open")
}

func TestTaxableAsset(t *testing.T) {
	tenant, user := shared.NewID(), shared.NewID()

	a, err := domain.NewTaxableAsset(tenant, domain.TaxableAssetKindBuilding, "  Building A  ", " 123 ", user)
	require.NoError(t, err)
	assert.Equal(t, "Building A", a.Label)
	assert.Equal(t, "123", a.AuthorityReference)
	assert.Equal(t, domain.TaxableAssetStatusActive, a.Status)

	_, err = domain.NewTaxableAsset(tenant, "castle", "x", "", user)
	assertFiscalCode(t, err, domain.ErrCodeInvalidAssetKind)
	_, err = domain.NewTaxableAsset(tenant, domain.TaxableAssetKindUnit, "   ", "", user)
	assertFiscalCode(t, err, domain.ErrCodeAssetLabelRequired)

	inactive := domain.TaxableAssetStatusInactive
	newLabel := "Building B"
	require.NoError(t, a.Update(nil, &newLabel, nil, &inactive, user))
	assert.Equal(t, "Building B", a.Label)
	assert.Equal(t, domain.TaxableAssetStatusInactive, a.Status)
	assert.Equal(t, "123", a.AuthorityReference, "nil leaves a field unchanged")

	bad := domain.TaxableAssetStatus("gone")
	assertFiscalCode(t, a.Update(nil, nil, nil, &bad, user), domain.ErrCodeInvalidAssetStatus)
}

func TestTaxableAssetProperty_SeveralUnitsOneAsset(t *testing.T) {
	tenant, user, asset, property := shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID()
	unit1, unit2 := shared.NewID(), shared.NewID()

	l1, err := domain.NewTaxableAssetProperty(tenant, asset, property, &unit1, user)
	require.NoError(t, err)
	l2, err := domain.NewTaxableAssetProperty(tenant, asset, property, &unit2, user)
	require.NoError(t, err)
	assert.NotEqual(t, l1.ID, l2.ID)

	whole, err := domain.NewTaxableAssetProperty(tenant, asset, property, nil, user)
	require.NoError(t, err)
	assert.Nil(t, whole.UnitID)

	_, err = domain.NewTaxableAssetProperty(tenant, asset, shared.ID{}, nil, user)
	assertFiscalCode(t, err, domain.ErrCodePropertyRequired)
}

func TestTaxpayerProfileFields(t *testing.T) {
	tenant, owner, user := shared.NewID(), shared.NewID(), shared.NewID()
	acct, err := domain.NewPropertyTaxAccount(tenant, owner, user, "CI", nil)
	require.NoError(t, err)
	assert.Equal(t, domain.TaxpayerTypeUnknown, acct.TaxpayerType, "never guessed")
	assert.Equal(t, domain.ProfileOriginManual, acct.Origin)
	assert.Nil(t, acct.TaxRegime)

	cats := ciCategories()
	large := tpLargeEnterprise
	regime := "real_regime"
	sector := "services"
	require.NoError(t, acct.SetTaxpayerProfile(cats, "company", &large, &regime, &sector, user))
	assert.Equal(t, tpLargeEnterprise, acct.TaxpayerType)
	require.NotNil(t, acct.TaxRegime)
	assert.Equal(t, "real_regime", *acct.TaxRegime)

	empty := ""
	require.NoError(t, acct.SetTaxpayerProfile(cats, "company", nil, &empty, nil, user))
	assert.Nil(t, acct.TaxRegime, "empty clears the regime")
	assert.Equal(t, tpLargeEnterprise, acct.TaxpayerType, "nil keeps the type")

	bad := domain.TaxpayerType("martian")
	assertFiscalCode(t, acct.SetTaxpayerProfile(cats, "company", &bad, nil, nil, user), domain.ErrCodeInvalidTaxpayerType)
	assert.Equal(t, tpLargeEnterprise, acct.TaxpayerType, "rejected change leaves the type")
	assert.Equal(t, "services", acct.TaxpayerSubcategory)

	// A legal entity cannot be classified as an individual.
	individual := tpIndividual
	assertFiscalCode(t, acct.SetTaxpayerProfile(cats, "company", &individual, nil, nil, user), domain.ErrCodeClassificationLegalIdentity)
}
