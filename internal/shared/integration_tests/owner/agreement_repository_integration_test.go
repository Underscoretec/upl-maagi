//go:build integration

package owner

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func newAgreement(f *fixture, ownerID shared.ID, number string, props []shared.ID) *ownerDomain.ManagementAgreement {
	return &ownerDomain.ManagementAgreement{
		ID:                          shared.NewID(),
		TenantID:                    f.tenA,
		OwnerID:                     ownerID,
		AgencyID:                    shared.NewID(),
		CreatedBy:                   shared.NewID(),
		UpdatedBy:                   shared.NewID(),
		Version:                     0,
		AgreementNumber:             number,
		AgreementType:               ownerDomain.AgreementTypeStandard,
		PropertyIDs:                 props,
		PropertyScope:               ownerDomain.PropertyScopeSpecific,
		StartDate:                   ts("2026-01-01T00:00:00Z"),
		EndDate:                     tp("2027-01-01T00:00:00Z"),
		DurationMonths:              ip(12),
		AutoRenewal:                 true,
		RenewalNoticeDays:           30,
		ManagementFeeType:           ownerDomain.ManagementFeeTypePercentage,
		ManagementFeePercentage:     fp(8.5),
		ManagementFeeCurrency:       "XOF",
		LettingCommissionPercentage: fp(50),
		ServicesIncluded:            shared.JSONMap{"rent_collection": true, "maintenance": true},
		ServiceExclusions:           shared.JSONMap{"legal": true},
		RegulatoryCompliance:        shared.JSONMap{"kyc": "done"},
		WitnessSignatures:           shared.JSONMap{"witness": "none"},
		Metadata:                    shared.JSONMap{"source": "integration-test"},
		PaymentFrequency:            ownerDomain.PaymentFrequencyMonthly,
		PaymentDueDays:              5,
		Status:                      ownerDomain.AgreementStatusActive,
		GoverningLaw:                "Senegal",
		DisputeResolution:           "arbitration",
		Notes:                       "test agreement",
		SpecialTerms:                "none",
	}
}

func TestAgreement_RoundTrip(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Agr", "Owner", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewAgreementRepository(f.pool)

	p1, p2 := shared.NewID(), shared.NewID()
	want := newAgreement(f, ownerID, "AGR-001", []shared.ID{p1, p2})
	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.GetByID(ctx, f.tenA, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, ownerID.String(), got.OwnerID.String())
	assert.Equal(t, want.AgencyID.String(), got.AgencyID.String())
	assert.Equal(t, "AGR-001", got.AgreementNumber)
	assert.Equal(t, ownerDomain.AgreementTypeStandard, got.AgreementType)
	assert.Equal(t, ownerDomain.PropertyScopeSpecific, got.PropertyScope)
	require.Len(t, got.PropertyIDs, 2)
	gotProps := map[string]bool{got.PropertyIDs[0].String(): true, got.PropertyIDs[1].String(): true}
	assert.True(t, gotProps[p1.String()] && gotProps[p2.String()], "property_ids uuid[] round-trips")
	assert.True(t, got.AutoRenewal)
	assert.Equal(t, 30, got.RenewalNoticeDays)
	assert.Equal(t, ownerDomain.ManagementFeeTypePercentage, got.ManagementFeeType)
	require.NotNil(t, got.ManagementFeePercentage)
	assert.InDelta(t, 8.5, *got.ManagementFeePercentage, 0.001)
	require.NotNil(t, got.LettingCommissionPercentage)
	assert.InDelta(t, 50, *got.LettingCommissionPercentage, 0.001)
	assert.Equal(t, "XOF", got.ManagementFeeCurrency)
	assert.Equal(t, ownerDomain.PaymentFrequencyMonthly, got.PaymentFrequency)
	assert.Equal(t, ownerDomain.AgreementStatusActive, got.Status)
	assert.Equal(t, "Senegal", got.GoverningLaw)
	assert.Equal(t, "test agreement", got.Notes)
	// jsonb round-trips
	assert.Equal(t, true, got.ServicesIncluded["rent_collection"])
	assert.Equal(t, "done", got.RegulatoryCompliance["kyc"])
	assert.Equal(t, "integration-test", got.Metadata["source"])
	require.NotNil(t, got.EndDate)
	assert.WithinDuration(t, *want.EndDate, *got.EndDate, 0)
}

func TestAgreement_QueriesAndLifecycle(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Q", "Owner", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewAgreementRepository(f.pool)

	prop := shared.NewID()
	a := newAgreement(f, ownerID, "AGR-Q1", []shared.ID{prop})
	require.NoError(t, repo.Create(ctx, a))

	byNum, err := repo.GetByNumber(ctx, f.tenA, "AGR-Q1")
	require.NoError(t, err)
	require.NotNil(t, byNum)
	assert.Equal(t, a.ID.String(), byNum.ID.String())

	// List with status filter
	list, err := repo.List(ctx, f.tenA, ownerDomain.AgreementFilters{
		Status: ownerDomain.AgreementStatusActive, Page: 1, Limit: 10,
	})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, list.Total, int64(1))

	active, err := repo.GetActiveByOwner(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	require.Len(t, active, 1)

	byProp, err := repo.GetByProperty(ctx, f.tenA, prop)
	require.NoError(t, err)
	require.Len(t, byProp, 1)
	assert.Equal(t, a.ID.String(), byProp[0].ID.String())

	// Update
	a.Notes = "updated notes"
	a.ManagementFeePercentage = fp(9.0)
	require.NoError(t, repo.Update(ctx, a))
	got, err := repo.GetByID(ctx, f.tenA, a.ID)
	require.NoError(t, err)
	assert.Equal(t, "updated notes", got.Notes)
	assert.InDelta(t, 9.0, *got.ManagementFeePercentage, 0.001)

	// Soft delete
	require.NoError(t, repo.Delete(ctx, f.tenA, a.ID))
	gone, err := repo.GetByID(ctx, f.tenA, a.ID)
	require.NoError(t, err)
	assert.Nil(t, gone)
}

func TestAgreement_SubEntities(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Sub", "Owner", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewAgreementRepository(f.pool)

	a := newAgreement(f, ownerID, "AGR-SUB", []shared.ID{shared.NewID()})
	require.NoError(t, repo.Create(ctx, a))

	// Amendment
	amendment := &ownerDomain.AgreementAmendment{
		ID:              shared.NewID(),
		AgreementID:     a.ID,
		AmendmentNumber: 1,
		AmendmentType:   "fee_change",
		Title:           "Fee bump",
		Description:     "raise management fee",
		ChangesJSON:     json.RawMessage(`{"management_fee_percentage":9.0}`),
		EffectiveDate:   ts("2026-06-01T00:00:00Z"),
		Status:          "draft",
		CreatedBy:       shared.NewID(),
	}
	require.NoError(t, repo.CreateAmendment(ctx, amendment))
	amendments, err := repo.GetAmendments(ctx, f.tenA, a.ID)
	require.NoError(t, err)
	require.Len(t, amendments, 1)
	assert.Equal(t, "Fee bump", amendments[0].Title)
	assert.JSONEq(t, `{"management_fee_percentage":9.0}`, string(amendments[0].ChangesJSON))

	// Template
	tmpl := &ownerDomain.AgreementTemplate{
		ID:              shared.NewID(),
		TenantID:        f.tenA,
		Name:            "Standard FR",
		TemplateType:    ownerDomain.AgreementTypeStandard,
		Version:         "1.0",
		TemplateContent: "== contract ==",
		Variables:       shared.JSONMap{"fee": "percentage"},
		DefaultTerms:    shared.JSONMap{"governing_law": "Senegal"},
		IsActive:        true,
		IsDefault:       true,
		RequiredFields:  shared.JSONMap{"owner_id": true},
		CreatedBy:       shared.NewID(),
	}
	require.NoError(t, repo.CreateTemplate(ctx, tmpl))
	tmpls, err := repo.GetTemplates(ctx, f.tenA, ownerDomain.AgreementTypeStandard)
	require.NoError(t, err)
	require.Len(t, tmpls, 1)
	assert.Equal(t, "Standard FR", tmpls[0].Name)
	assert.Equal(t, "percentage", tmpls[0].Variables["fee"])

	def, err := repo.GetDefaultTemplate(ctx, f.tenA, ownerDomain.AgreementTypeStandard)
	require.NoError(t, err)
	require.NotNil(t, def)
	assert.Equal(t, tmpl.ID.String(), def.ID.String())

	// Notification (scheduled in the past → pending)
	notif := &ownerDomain.AgreementNotification{
		ID:               shared.NewID(),
		AgreementID:      a.ID,
		NotificationType: "renewal_due",
		Title:            "Renewal soon",
		Message:          "your agreement renews",
		RecipientType:    "owner",
		ScheduledFor:     time.Now().UTC().Add(-time.Hour),
		Status:           "scheduled",
		DaysBeforeEvent:  30,
	}
	require.NoError(t, repo.CreateNotification(ctx, notif))
	pending, err := repo.GetPendingNotifications(ctx, f.tenA)
	require.NoError(t, err)
	require.Len(t, pending, 1)
	assert.Equal(t, "Renewal soon", pending[0].Title)

	// Metrics
	metrics := &ownerDomain.AgreementMetrics{
		ID:                   shared.NewID(),
		AgreementID:          a.ID,
		PeriodStart:          ts("2026-01-01T00:00:00Z"),
		PeriodEnd:            ts("2026-03-31T00:00:00Z"),
		MetricType:           "quarterly",
		TotalRevenue:         1000000,
		ManagementFeesEarned: 85000,
		OccupancyRate:        0.95,
		PropertiesManaged:    3,
		CalculatedAt:         time.Now().UTC(),
	}
	require.NoError(t, repo.CreateMetrics(ctx, metrics))
	got, err := repo.GetMetrics(ctx, f.tenA, a.ID, "quarterly")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.InDelta(t, 1000000, got[0].TotalRevenue, 0.001)
	assert.InDelta(t, 0.95, got[0].OccupancyRate, 0.001)
	assert.Equal(t, 3, got[0].PropertiesManaged)
}
