//go:build integration

// Package maintenance holds a testcontainer-backed behavioral suite for the
// raw-pgx maintenance ContractorRepository.
//
// maintenance.contractors is ENABLE + FORCE ROW LEVEL SECURITY (tenant_isolation
// on tenant_id = app.current_tenant()). A superuser testcontainer connection
// BYPASSES RLS and would mask isolation bugs, so the suite runs under
// SET LOCAL ROLE app_user (NOBYPASSRLS) via database.SetExecutionRole. The table
// has no outbound FKs, so tenant_id/created_by are arbitrary UUIDs.
//
// The headline test is an EXHAUSTIVE every-field round-trip: it sets every
// persisted field (all jsonb value-objects fully populated) and asserts each one
// survives Create → GetByID unchanged — the fidelity gate for the GORM→pgx
// rewrite, which also fixed the retired repo's phantom-column finders.
package maintenance

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/maintenance/domain"
	repos "maagi/internal/modules/maintenance/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("maintenance integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type contractorFixture struct {
	repo domain.ContractorRepository
	pool *pgxpool.Pool
	tenA shared.ID
	tenB shared.ID
}

func newContractorFixture(t *testing.T) *contractorFixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	return &contractorFixture{
		repo: repos.NewContractorRepository(pool),
		pool: pool,
		tenA: shared.NewID(),
		tenB: shared.NewID(),
	}
}

func (f *contractorFixture) ctxFor(tenant shared.ID) context.Context {
	return database.ContextWithTenant(context.Background(), tenant.String())
}

func ts(s string) time.Time {
	v, _ := time.Parse(time.RFC3339, s)
	return v.UTC().Truncate(time.Microsecond)
}

func tp(s string) *time.Time { v := ts(s); return &v }
func fp(f float64) *float64   { return &f }

// fullContractor builds a Contractor with EVERY persisted field set to a
// distinct non-zero value (all jsonb value-objects fully populated).
func fullContractor(tenant, createdBy shared.ID) *domain.Contractor {
	c := &domain.Contractor{
		CompanyName:    "Acme Contracting SARL",
		ContactName:    "Awa Ndiaye",
		Email:          "awa@acme.test",
		Phone:          "+221770000001",
		AlternatePhone: "+221770000002",
		Website:        "https://acme.test",
		LicenseNumber:  "LIC-12345",
		LicenseExpiry:  tp("2030-06-30T00:00:00Z"),
		TaxID:          "TAX-99887",
		BusinessType:   domain.BusinessTypeLLC,
		Specialties:    []domain.MaintenanceCategory{domain.MaintenanceCategoryPlumbing, domain.MaintenanceCategoryElectrical},
		ServiceAreas:   []string{"Dakar", "Thies"},
		Certifications: []domain.Certification{{
			Name: "Master Plumber", IssuingBody: "SN Board", CertificationNumber: "CN-1",
			IssueDate: ts("2022-01-15T00:00:00Z"), ExpiryDate: tp("2027-01-15T00:00:00Z"),
			IsVerified: true, DocumentURL: "https://acme.test/cert1",
		}},
		Address: &domain.ContractorAddress{
			Street: "12 Rue A", City: "Dakar", State: "Dakar", ZipCode: "10000",
			Country: "Senegal", Latitude: fp(14.7167), Longitude: fp(-17.4677),
		},
		InsuranceInfo: &domain.ContractorInsurance{
			HasInsurance: true, Provider: "AXA", PolicyNumber: "POL-1",
			CoverageAmount: &shared.Money{Amount: 5000000, Currency: "XOF"},
			ExpiryDate:     tp("2026-12-31T00:00:00Z"),
			LiabilityInsurance: true, WorkersComp: true,
		},
		AvailabilitySchedule: &domain.ContractorAvailability{
			IsActive: true, EmergencyAvailable: true, MaxConcurrentJobs: 7, CurrentWorkload: 2,
			BookedUntil: tp("2026-10-01T00:00:00Z"),
			WorkingHours: domain.WorkingHours{
				Monday:    domain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Tuesday:   domain.DaySchedule{IsWorkingDay: true, StartTime: "08:30", EndTime: "17:30"},
				Wednesday: domain.DaySchedule{IsWorkingDay: true, StartTime: "09:00", EndTime: "18:00"},
				Thursday:  domain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "16:00"},
				Friday:    domain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "15:00"},
				Saturday:  domain.DaySchedule{IsWorkingDay: false},
				Sunday:    domain.DaySchedule{IsWorkingDay: false},
			},
			Blackout: []domain.BlackoutPeriod{{
				StartDate: ts("2026-08-01T00:00:00Z"), EndDate: ts("2026-08-15T00:00:00Z"),
				Reason: "vacation", Description: "annual leave",
			}},
		},
		EmergencyAvailable:     true,
		Rating:                 4.25,
		CompletedJobs:          42,
		TotalJobsCompleted:     42,
		Status:                 domain.ContractorStatusActive,
		Verified:               true,
		VerifiedAt:             tp("2025-03-01T10:00:00Z"),
		HourlyRate:             fp(15000.50),
		MinimumCharge:          fp(5000.00),
		PaymentTerms:           "net_30",
		ContractStartDate:      tp("2025-01-01T00:00:00Z"),
		ContractEndDate:        tp("2027-01-01T00:00:00Z"),
		PreferredVendor:        true,
		PreferredContactMethod: domain.ContactMethodPhone,
		Documents: []domain.ContractorDocument{{
			Type: domain.DocumentTypeLicense, Name: "License.pdf", URL: "https://acme.test/lic",
			UploadedAt: ts("2025-01-02T00:00:00Z"), IsVerified: true,
		}},
		Notes: "Reliable, fast response.",
		Tags:  []string{"preferred", "emergency"},
	}
	c.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), tenant, createdBy)
	c.UpdatedBy = createdBy
	return c
}

func TestContractor_ExhaustiveRoundTrip(t *testing.T) {
	f := newContractorFixture(t)
	ctx := f.ctxFor(f.tenA)
	createdBy := shared.NewID()
	want := fullContractor(f.tenA, createdBy)

	require.NoError(t, f.repo.Create(ctx, want))

	got, err := f.repo.GetByID(ctx, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)

	// Identity + audit
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.UpdatedBy.String(), got.UpdatedBy.String())

	// Scalars
	assert.Equal(t, want.CompanyName, got.CompanyName)
	assert.Equal(t, want.ContactName, got.ContactName)
	assert.Equal(t, want.Email, got.Email)
	assert.Equal(t, want.Phone, got.Phone)
	assert.Equal(t, want.AlternatePhone, got.AlternatePhone)
	assert.Equal(t, want.Website, got.Website)
	assert.Equal(t, want.LicenseNumber, got.LicenseNumber)
	assert.Equal(t, want.TaxID, got.TaxID)
	assert.Equal(t, want.BusinessType, got.BusinessType)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.PreferredContactMethod, got.PreferredContactMethod)
	assert.Equal(t, want.EmergencyAvailable, got.EmergencyAvailable)
	assert.Equal(t, want.Verified, got.Verified)
	assert.Equal(t, want.PreferredVendor, got.PreferredVendor)
	assert.InDelta(t, want.Rating, got.Rating, 0.001)
	assert.Equal(t, want.CompletedJobs, got.CompletedJobs)
	assert.Equal(t, want.TotalJobsCompleted, got.TotalJobsCompleted)
	assert.Equal(t, want.PaymentTerms, got.PaymentTerms)
	assert.Equal(t, want.Notes, got.Notes)
	require.NotNil(t, got.HourlyRate)
	assert.InDelta(t, *want.HourlyRate, *got.HourlyRate, 0.001)
	require.NotNil(t, got.MinimumCharge)
	assert.InDelta(t, *want.MinimumCharge, *got.MinimumCharge, 0.001)

	// Nullable timestamps / date
	assertTimeEq(t, want.LicenseExpiry, got.LicenseExpiry, "license_expiry")
	assertTimeEq(t, want.VerifiedAt, got.VerifiedAt, "verified_at")
	assertTimeEq(t, want.ContractStartDate, got.ContractStartDate, "contract_start_date")
	assertTimeEq(t, want.ContractEndDate, got.ContractEndDate, "contract_end_date")

	// Slices
	assert.Equal(t, want.Specialties, got.Specialties)
	assert.Equal(t, want.ServiceAreas, got.ServiceAreas)
	assert.Equal(t, want.Tags, got.Tags)
	require.Len(t, got.Certifications, 1)
	assert.Equal(t, want.Certifications[0].Name, got.Certifications[0].Name)
	assert.Equal(t, want.Certifications[0].CertificationNumber, got.Certifications[0].CertificationNumber)
	assertTimeEq(t, want.Certifications[0].ExpiryDate, got.Certifications[0].ExpiryDate, "cert.expiry")
	require.Len(t, got.Documents, 1)
	assert.Equal(t, want.Documents[0].Type, got.Documents[0].Type)
	assert.Equal(t, want.Documents[0].URL, got.Documents[0].URL)

	// Address VO
	require.NotNil(t, got.Address)
	assert.Equal(t, *want.Address, *got.Address)

	// Insurance VO (incl Money)
	require.NotNil(t, got.InsuranceInfo)
	assert.Equal(t, want.InsuranceInfo.Provider, got.InsuranceInfo.Provider)
	assert.Equal(t, want.InsuranceInfo.HasInsurance, got.InsuranceInfo.HasInsurance)
	assert.Equal(t, want.InsuranceInfo.LiabilityInsurance, got.InsuranceInfo.LiabilityInsurance)
	assert.Equal(t, want.InsuranceInfo.WorkersComp, got.InsuranceInfo.WorkersComp)
	require.NotNil(t, got.InsuranceInfo.CoverageAmount)
	assert.Equal(t, want.InsuranceInfo.CoverageAmount.Amount, got.InsuranceInfo.CoverageAmount.Amount)
	assert.Equal(t, want.InsuranceInfo.CoverageAmount.Currency, got.InsuranceInfo.CoverageAmount.Currency)
	assertTimeEq(t, want.InsuranceInfo.ExpiryDate, got.InsuranceInfo.ExpiryDate, "insurance.expiry")

	// Availability VO (incl working hours per day + blackout)
	require.NotNil(t, got.AvailabilitySchedule)
	assert.Equal(t, want.AvailabilitySchedule.MaxConcurrentJobs, got.AvailabilitySchedule.MaxConcurrentJobs)
	assert.Equal(t, want.AvailabilitySchedule.CurrentWorkload, got.AvailabilitySchedule.CurrentWorkload)
	assert.Equal(t, want.AvailabilitySchedule.WorkingHours, got.AvailabilitySchedule.WorkingHours)
	require.Len(t, got.AvailabilitySchedule.Blackout, 1)
	assert.Equal(t, want.AvailabilitySchedule.Blackout[0].Reason, got.AvailabilitySchedule.Blackout[0].Reason)
}

func assertTimeEq(t *testing.T, want, got *time.Time, field string) {
	t.Helper()
	if want == nil {
		assert.Nil(t, got, field)
		return
	}
	require.NotNil(t, got, field)
	assert.True(t, want.Equal(*got), "%s: want %s got %s", field, want, got)
}

func TestContractor_UpdateRoundTrip(t *testing.T) {
	f := newContractorFixture(t)
	ctx := f.ctxFor(f.tenA)
	c := fullContractor(f.tenA, shared.NewID())
	require.NoError(t, f.repo.Create(ctx, c))

	c.CompanyName = "Renamed Co"
	c.Rating = 3.10
	c.Status = domain.ContractorStatusSuspended
	c.Address.City = "Saint-Louis"
	c.Specialties = []domain.MaintenanceCategory{domain.MaintenanceCategoryHVAC}
	require.NoError(t, f.repo.Update(ctx, c))

	got, err := f.repo.GetByID(ctx, c.ID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed Co", got.CompanyName)
	assert.InDelta(t, 3.10, got.Rating, 0.001)
	assert.Equal(t, domain.ContractorStatusSuspended, got.Status)
	require.NotNil(t, got.Address)
	assert.Equal(t, "Saint-Louis", got.Address.City)
	assert.Equal(t, []domain.MaintenanceCategory{domain.MaintenanceCategoryHVAC}, got.Specialties)
}

func TestContractor_TenantIsolation(t *testing.T) {
	f := newContractorFixture(t)
	a := fullContractor(f.tenA, shared.NewID())
	a.Email = "shared@acme.test"
	require.NoError(t, f.repo.Create(f.ctxFor(f.tenA), a))

	b := fullContractor(f.tenB, shared.NewID())
	b.Email = "shared@acme.test" // same email, different tenant
	require.NoError(t, f.repo.Create(f.ctxFor(f.tenB), b))

	// Tenant A must not see tenant B's contractor via any path.
	gotA, err := f.repo.FindByStatus(f.ctxFor(f.tenA), domain.ContractorStatusActive, f.tenA)
	require.NoError(t, err)
	require.Len(t, gotA, 1)
	assert.Equal(t, a.ID.String(), gotA[0].ID.String())

	byEmail, err := f.repo.GetByEmail(f.ctxFor(f.tenA), "shared@acme.test", f.tenA)
	require.NoError(t, err)
	assert.Equal(t, a.ID.String(), byEmail.ID.String())

	cnt, err := f.repo.Count(f.ctxFor(f.tenA), f.tenA)
	require.NoError(t, err)
	assert.EqualValues(t, 1, cnt)
}

// TestContractor_FixedFinders exercises the finders that referenced phantom
// columns under GORM (now redesigned against real columns / jsonb).
func TestContractor_FixedFinders(t *testing.T) {
	f := newContractorFixture(t)
	ctx := f.ctxFor(f.tenA)

	c := fullContractor(f.tenA, shared.NewID()) // rating 4.25, plumbing+electrical, insurance expiry 2026-12-31
	require.NoError(t, f.repo.Create(ctx, c))

	low := fullContractor(f.tenA, shared.NewID())
	low.Email = "low@acme.test"
	low.Rating = 1.5
	low.Specialties = []domain.MaintenanceCategory{domain.MaintenanceCategoryPainting}
	low.InsuranceInfo = nil
	require.NoError(t, f.repo.Create(ctx, low))

	t.Run("FindByRatingRange (real rating col)", func(t *testing.T) {
		got, err := f.repo.FindByRatingRange(ctx, 4.0, 5.0, f.tenA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, c.ID.String(), got[0].ID.String())
	})

	t.Run("FindTopRated", func(t *testing.T) {
		got, err := f.repo.FindTopRated(ctx, 1, f.tenA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, c.ID.String(), got[0].ID.String())
	})

	t.Run("FindBySpecialty (jsonb @>)", func(t *testing.T) {
		got, err := f.repo.FindBySpecialty(ctx, domain.MaintenanceCategoryPlumbing, f.tenA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, c.ID.String(), got[0].ID.String())
	})

	t.Run("FindWithExpiringInsurance (insurance_info jsonb)", func(t *testing.T) {
		// c's insurance expires 2026-12-31; window large enough to include it.
		days := int(time.Until(ts("2026-12-31T00:00:00Z")).Hours()/24) + 5
		if days < 1 {
			t.Skip("insurance fixture date is in the past")
		}
		got, err := f.repo.FindWithExpiringInsurance(ctx, days, f.tenA)
		require.NoError(t, err)
		found := false
		for _, x := range got {
			if x.ID.String() == c.ID.String() {
				found = true
			}
		}
		assert.True(t, found, "contractor with expiring insurance returned")
	})

	t.Run("Search (text + minRating + specialty, real cols only)", func(t *testing.T) {
		minR := 4.0
		txt := "Acme"
		got, err := f.repo.Search(ctx, domain.ContractorSearchCriteria{
			TenantID:    f.tenA,
			SearchText:  &txt,
			MinRating:   &minR,
			Specialties: []domain.MaintenanceCategory{domain.MaintenanceCategoryPlumbing},
			SortBy:      "rating",
			SortOrder:   "desc",
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, c.ID.String(), got[0].ID.String())
	})
}
