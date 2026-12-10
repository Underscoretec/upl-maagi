package documentgen

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeProformaComposer records which composition path the assembler took and echoes the sample inputs.
type fakeProformaComposer struct {
	leaseComp  *ProformaComposition
	err        error
	leaseCalls []sharedDomain.ID
	sampleRent int64
	sampleCur  string
	sampleCall int
}

func (f *fakeProformaComposer) ComposeForLease(_ context.Context, _, leaseID sharedDomain.ID) (*ProformaComposition, error) {
	f.leaseCalls = append(f.leaseCalls, leaseID)
	if f.err != nil {
		return nil, f.err
	}
	if f.leaseComp != nil {
		return f.leaseComp, nil
	}
	return &ProformaComposition{}, nil
}

func (f *fakeProformaComposer) ComposeForSample(_ context.Context, _ sharedDomain.ID, rent int64, currency, leaseType string) (*ProformaComposition, error) {
	f.sampleCall++
	f.sampleRent, f.sampleCur = rent, currency
	if f.err != nil {
		return nil, f.err
	}
	return &ProformaComposition{Currency: currency, LeaseType: leaseType, MonthlyRentMinor: rent,
		Lines:      []ProformaLine{{Code: "prepaid_rent", Description: "Loyer d'avance", Quantity: 1, UnitPriceMinor: rent, TotalMinor: rent}},
		TotalMinor: rent}, nil
}

func TestProformaAssembler_NoDraftLease_ComposesDefaultsAtBudgetRent(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	repo := &proformaMockProspectRepo{prospects: map[string]*rentalDomain.Prospect{prospect.ID.String(): prospect}}
	composer := &fakeProformaComposer{}

	data, err := NewProformaAssembler(repo, nil, composer, &leaseReceiptMockLogger{}).
		AssembleData(context.Background(), services.EntityRef{EntityType: "prospect", EntityID: prospect.ID}, tenantID, map[string]interface{}{})
	require.NoError(t, err)

	assert.Equal(t, 1, composer.sampleCall, "no draft lease → tenant defaults at the budget rent")
	assert.Empty(t, composer.leaseCalls)
	assert.Equal(t, int64(150000), composer.sampleRent)
	items := data["lineItems"].([]map[string]interface{})
	require.Len(t, items, 1)
	assert.Equal(t, "Loyer d'avance", items[0]["designation"])
	assert.Equal(t, "150 000", data["totalAmount"])
}

func TestProformaAssembler_DraftLease_ComposesFromTheLease(t *testing.T) {
	tenantID, leaseID := sharedDomain.NewID(), sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	prospect.LeaseID = &leaseID
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	composer := &fakeProformaComposer{leaseComp: &ProformaComposition{
		Currency: "XOF", LeaseType: "commercial", MonthlyRentMinor: 130000, MonthlyChargesMinor: 10000, TotalMinor: 520000 - 20000,
		StartDate: &start, TermMonths: 24,
		Lines: []ProformaLine{
			{Code: "security_deposit", Description: "Caution", Quantity: 2, UnitPriceMinor: 130000, TotalMinor: 260000},
			{Code: "prepaid_rent", Description: "Loyer d'avance", Quantity: 2, UnitPriceMinor: 130000, TotalMinor: 260000},
			{Code: "custom_discount_1", Description: "Remise", Quantity: 1, UnitPriceMinor: -20000, TotalMinor: -20000},
		},
	}}
	repo := &proformaMockProspectRepo{prospects: map[string]*rentalDomain.Prospect{prospect.ID.String(): prospect}}

	data, err := NewProformaAssembler(repo, nil, composer, &leaseReceiptMockLogger{}).
		AssembleData(context.Background(), services.EntityRef{EntityType: "prospect", EntityID: prospect.ID}, tenantID, map[string]interface{}{})
	require.NoError(t, err)

	assert.Equal(t, []sharedDomain.ID{leaseID}, composer.leaseCalls, "draft lease → composed from the lease")
	assert.Zero(t, composer.sampleCall)
	assert.Equal(t, int64(130000), data["proposedRent"], "the lease's rent, not the prospect budget")
	assert.Equal(t, "01/12/2026", data["moveInDate"], "the lease start date")
	assert.Equal(t, "500 000", data["totalAmount"])
	lease := data["lease"].(map[string]interface{})
	assert.Equal(t, "Commercial", lease["type"])
	assert.Equal(t, "2 ans", lease["duration"])
	assert.Equal(t, "10 000", lease["chargesAmount"], "the lease's monthly charges")
	items := data["lineItems"].([]map[string]interface{})
	require.Len(t, items, 3)
	assert.Equal(t, "2", items[0]["quantity"])
	assert.Equal(t, "-20 000", items[2]["amount"], "a discount is a negative line")
}

func TestProformaAssembler_ComposerError_Fails(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	repo := &proformaMockProspectRepo{prospects: map[string]*rentalDomain.Prospect{prospect.ID.String(): prospect}}
	_, err := NewProformaAssembler(repo, nil, &fakeProformaComposer{err: errors.New("boom")}, &leaseReceiptMockLogger{}).
		AssembleData(context.Background(), services.EntityRef{EntityType: "prospect", EntityID: prospect.ID}, tenantID, map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "compose proforma")
}

func TestProformaAssembler_NoComposer_FailsLoud(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	repo := &proformaMockProspectRepo{prospects: map[string]*rentalDomain.Prospect{prospect.ID.String(): prospect}}
	_, err := NewProformaAssembler(repo, nil, nil, &leaseReceiptMockLogger{}).
		AssembleData(context.Background(), services.EntityRef{EntityType: "prospect", EntityID: prospect.ID}, tenantID, map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "composer not configured")
}

func TestDurationAndQuantityLabels(t *testing.T) {
	assert.Equal(t, "1 an", durationLabelFR(0))
	assert.Equal(t, "1 an", durationLabelFR(12))
	assert.Equal(t, "3 ans", durationLabelFR(36))
	assert.Equal(t, "18 mois", durationLabelFR(18))
	assert.Equal(t, "15", formatQuantity(15))
	assert.Equal(t, "1.5", formatQuantity(1.5))
}

func TestProformaAssembler_SalutationFillsCivility(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	mrs := "mrs"
	prospect.Salutation = &mrs
	repo := &proformaMockProspectRepo{prospects: map[string]*rentalDomain.Prospect{prospect.ID.String(): prospect}}
	ref := services.EntityRef{EntityType: "prospect", EntityID: prospect.ID}

	for lang, want := range map[string]string{"": "Mme", "fr": "Mme", "en": "Mrs"} {
		opts := map[string]interface{}{}
		if lang != "" {
			opts["language"] = lang
		}
		data, err := NewProformaAssembler(repo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{}).AssembleData(context.Background(), ref, tenantID, opts)
		require.NoError(t, err)
		assert.Equal(t, want, data["prospect"].(map[string]interface{})["civility"], lang)
		assert.Equal(t, want, data["tenant"].(map[string]interface{})["civility"], lang)
		assert.Equal(t, "", data["prospect"].(map[string]interface{})["representative_civility"])
	}

	prospect.Salutation = nil
	data, err := NewProformaAssembler(repo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{}).AssembleData(context.Background(), ref, tenantID, map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, "", data["prospect"].(map[string]interface{})["civility"])
}
