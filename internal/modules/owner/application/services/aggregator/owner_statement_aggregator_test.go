package aggregator

// Aggregation matrix tests for OwnerStatementAggregator — moved from
// internal/modules/owner/infrastructure/adapters/documentgen/owner_statement_aggregation_test.go
// as part of Phase A of the owner-statements-unification plan.
//
// These tests pin the per-payment recovery rules introduced when fixing the
// partial-payment / overpayment bug:
//
//   Bug (the recurring one users keep hitting):
//     - July rent due 400 000, renter paid 200 000, Status = Partial.
//       PDF showed MONTANT RECOUVRÉ = 0 and Total loyers encaissés = 0.
//     - April rent due 400 000, renter paid 800 000, Status = Overpaid.
//       PDF showed 0 again.
//
//   Root cause: the loop counted only payment.Status == PaymentStatusPaid.
//   Partial and Overpaid were silently dropped even though cash was received.
//
//   Corrected matrix (Q1 + Q2 from decisions.md):
//     Paid            → AmountPaid recovered (cleared), month label "MMM-YYYY"
//     Overpaid        → AmountPaid recovered (cleared), month label "MMM-YYYY"  (Q1)
//     Partial         → AmountPaid recovered (cleared), month label "Acpte MMM-YYYY"
//     Pending-cleared → same rules as above (ClearanceStatus = cleared)
//     Pending-pending → PendingAmount goes to ScheduledRecovery, NOT recovered (Q2)
//     Other           → 0 recovered

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock implementations — minimal surface, only methods exercised by the
// aggregator. The assembler's full mock set stays in the assembler package.
// ---------------------------------------------------------------------------

type mockAggOwnerRepository struct {
	owners map[string]*ownerDomain.Owner
	err    error
}

func (m *mockAggOwnerRepository) LinkUserByEmail(_ context.Context, _, _ sharedDomain.ID, _ string) (int, error) {
	return 0, nil
}

func (m *mockAggOwnerRepository) GetByID(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.Owner, error) {
	if m.err != nil {
		return nil, m.err
	}
	if o, ok := m.owners[ownerID.String()]; ok {
		return o, nil
	}
	return nil, sharedDomain.ErrNotFound
}

// Remaining interface methods — not exercised, return zero values.
func (m *mockAggOwnerRepository) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	return nil
}
func (m *mockAggOwnerRepository) GetByUserID(ctx context.Context, tenantID, userID sharedDomain.ID) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetByEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetByPhone(ctx context.Context, tenantID sharedDomain.ID, phone string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetByEmailOrOriginalEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetByOwnerCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) OwnerCodeExists(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (bool, error) {
	return false, nil
}
func (m *mockAggOwnerRepository) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	return nil
}
func (m *mockAggOwnerRepository) Delete(ctx context.Context, tenantID, ownerID sharedDomain.ID) error {
	return nil
}
func (m *mockAggOwnerRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return nil
}
func (m *mockAggOwnerRepository) UpdateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return nil
}
func (m *mockAggOwnerRepository) DeleteBankAccount(ctx context.Context, tenantID, accountID sharedDomain.ID) error {
	return nil
}
func (m *mockAggOwnerRepository) GetBankAccounts(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID sharedDomain.ID) error {
	return nil
}
func (m *mockAggOwnerRepository) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return nil
}
func (m *mockAggOwnerRepository) UpdatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return nil
}
func (m *mockAggOwnerRepository) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID sharedDomain.ID) error {
	return nil
}
func (m *mockAggOwnerRepository) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.PropertyOwner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetOwnersByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) CreateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return nil
}
func (m *mockAggOwnerRepository) UpdateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return nil
}
func (m *mockAggOwnerRepository) DeleteInsurance(ctx context.Context, tenantID, insuranceID sharedDomain.ID) error {
	return nil
}
func (m *mockAggOwnerRepository) GetInsurances(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetExpiringInsurances(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return nil
}
func (m *mockAggOwnerRepository) UpdateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return nil
}
func (m *mockAggOwnerRepository) DeleteDocument(ctx context.Context, tenantID, documentID sharedDomain.ID) error {
	return nil
}
func (m *mockAggOwnerRepository) GetDocuments(ctx context.Context, tenantID, ownerID sharedDomain.ID, documentType string) ([]ownerDomain.Document, error) {
	return nil, nil
}
func (m *mockAggOwnerRepository) GetExpiringDocuments(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Document, error) {
	return nil, nil
}

// ---- property repo ----

type mockAggPropertyRepository struct {
	properties map[string][]*propertyDomain.Property
	err        error
}

func (m *mockAggPropertyRepository) FindByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	if props, ok := m.properties[ownerID.String()]; ok {
		return props, int64(len(props)), nil
	}
	return []*propertyDomain.Property{}, 0, nil
}

func (m *mockAggPropertyRepository) Save(ctx context.Context, property *propertyDomain.Property) error {
	return nil
}
func (m *mockAggPropertyRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockAggPropertyRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockAggPropertyRepository) FindByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockAggPropertyRepository) FindByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockAggPropertyRepository) FindByType(ctx context.Context, propertyType propertyDomain.PropertyType, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockAggPropertyRepository) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockAggPropertyRepository) FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockAggPropertyRepository) FindByIDWithDetails(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockAggPropertyRepository) FindByIDWithImages(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockAggPropertyRepository) FindByIDWithDocuments(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockAggPropertyRepository) FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockAggPropertyRepository) PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error) {
	return false, nil
}
func (m *mockAggPropertyRepository) FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockAggPropertyRepository) GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID sharedDomain.ID) (string, error) {
	return "", nil
}
func (m *mockAggPropertyRepository) ReservePropertyCode(ctx context.Context, propertyCode string, propertyID sharedDomain.ID) error {
	return nil
}
func (m *mockAggPropertyRepository) CountByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockAggPropertyRepository) CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockAggPropertyRepository) GetPropertyValueStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyValueStats, error) {
	return propertyDomain.PropertyValueStats{}, nil
}
func (m *mockAggPropertyRepository) GetPropertyCodeStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyCodeStats, error) {
	return propertyDomain.PropertyCodeStats{}, nil
}

// ---- lease repo ----

type mockAggLeaseRepository struct {
	leases map[string][]*rentalDomain.Lease
	err    error
}

func (m *mockAggLeaseRepository) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	if m.err != nil {
		return nil, m.err
	}
	if ls, ok := m.leases[propertyID.String()]; ok {
		return ls, nil
	}
	return []*rentalDomain.Lease{}, nil
}

func (m *mockAggLeaseRepository) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	return nil
}
func (m *mockAggLeaseRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	return nil
}
func (m *mockAggLeaseRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockAggLeaseRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID sharedDomain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindByUnit(ctx context.Context, unitID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindByTenant(ctx context.Context, tenantUserID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindByLandlord(ctx context.Context, landlordID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindActiveLeases(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindExpiringLeases(ctx context.Context, withinDays int, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindRenewableLeases(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) ListWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockAggLeaseRepository) CountWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}
func (m *mockAggLeaseRepository) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockAggLeaseRepository) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}
func (m *mockAggLeaseRepository) FindActiveByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockAggLeaseRepository) GetLeaseStats(ctx context.Context, tenantID sharedDomain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// ---- renter repo ----

type mockAggRenterProfileRepository struct {
	renters map[string]*rentalDomain.Renter
	err     error
}

func (m *mockAggRenterProfileRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	if m.err != nil {
		return nil, m.err
	}
	if r, ok := m.renters[id.String()]; ok {
		return r, nil
	}
	return nil, sharedDomain.ErrNotFound
}

func (m *mockAggRenterProfileRepository) Create(ctx context.Context, profile *rentalDomain.Renter) error {
	return nil
}
func (m *mockAggRenterProfileRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) Update(ctx context.Context, profile *rentalDomain.Renter) error {
	return nil
}
func (m *mockAggRenterProfileRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockAggRenterProfileRepository) GetByUserID(ctx context.Context, userID, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) GetByIDs(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string]*rentalDomain.Renter, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make(map[string]*rentalDomain.Renter, len(ids))
	for _, id := range ids {
		if r, ok := m.renters[id.String()]; ok {
			out[id.String()] = r
		}
	}
	return out, nil
}
func (m *mockAggRenterProfileRepository) FindByVerificationStatus(ctx context.Context, status rentalDomain.VerificationStatus, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) FindPendingVerification(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) FindVerified(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) GetByRenterCode(ctx context.Context, renterCode string, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) RenterCodeExists(ctx context.Context, tenantID sharedDomain.ID, renterCode string) (bool, error) {
	return false, nil
}
func (m *mockAggRenterProfileRepository) GetByEmail(ctx context.Context, email string, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) GetByPhone(ctx context.Context, phone string, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) GetByInvitationToken(ctx context.Context, token string) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) LookupInvitationTenant(ctx context.Context, token string) (sharedDomain.ID, sharedDomain.ID, error) {
	return sharedDomain.ID{}, sharedDomain.ID{}, nil
}
func (m *mockAggRenterProfileRepository) FindByInvitationStatus(ctx context.Context, status string, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) Search(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) ListWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockAggRenterProfileRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockAggRenterProfileRepository) CountWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	return 0, nil
}

// ---- payment repo ----

// ---- logger ----

type mockAggLogger struct{}

func (m *mockAggLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (m *mockAggLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (m *mockAggLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (m *mockAggLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (m *mockAggLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (m *mockAggLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return m }

// ---------------------------------------------------------------------------
// Fixture helpers
// ---------------------------------------------------------------------------

// aggFixture is the single-property / single-lease / single-renter test fixture.
// Only the payment slice varies between tests.
type aggFixture struct {
	tenantID    sharedDomain.ID
	ownerID     sharedDomain.ID
	propertyID  sharedDomain.ID
	leaseID     sharedDomain.ID
	renterID    sharedDomain.ID
	monthlyRent int64
}

func newAggFixture() aggFixture {
	return aggFixture{
		tenantID:    sharedDomain.NewID(),
		ownerID:     sharedDomain.NewID(),
		propertyID:  sharedDomain.NewID(),
		leaseID:     sharedDomain.NewID(),
		renterID:    sharedDomain.NewID(),
		monthlyRent: 400_000, // matches the user's repro
	}
}

func (f aggFixture) buildAggregator() OwnerStatementAggregator {
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID:                     f.ownerID,
		TenantID:               f.tenantID,
		FirstName:              "Test",
		LastName:               "Owner",
		Email:                  "owner@example.com",
		Phone:                  "+225 0102030405",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:          "Villa Test",
		City:           "Abidjan",
		Neighborhood:   "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}
	renterFirst := "Jane"
	renterLast := "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &renterFirst,
		LastName:      &renterLast,
	}

	return NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		nil, // expenseReader: nil → aggregator skips expense projection (unit tests for expenses use dedicated fixtures)
		&mockAggLogger{},
	)
}

// firstTenantSnap returns the single TenantSnapshot from the fixture's one property.
func firstTenantSnap(t *testing.T, snap *OwnerStatementSnapshot) TenantSnapshot {
	t.Helper()
	require.Len(t, snap.Properties, 1, "expected exactly one property in snapshot")
	require.Len(t, snap.Properties[0].Tenants, 1, "expected exactly one tenant in property")
	return snap.Properties[0].Tenants[0]
}

// ---------------------------------------------------------------------------
// Single-status regression matrix — mirrors owner_statement_aggregation_test.go
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Multi-payment scenarios (period-scope + site-level totals)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// French month-label formatter — pins the canonical abbreviations used in
// docs/proposals/agency/templates/source/releve_proprietaire.pdf
// ---------------------------------------------------------------------------

func TestFormatFrenchMonthYear(t *testing.T) {
	cases := []struct {
		month time.Month
		want  string
	}{
		{time.January, "Janv"},
		{time.February, "Fev"},
		{time.March, "Mars"},
		{time.April, "Avr"},
		{time.May, "Mai"},
		{time.June, "Juin"},
		{time.July, "Juil"},      // not "Juill" or "Jul"
		{time.August, "Aout"},    // no accent — matches the source PDF verbatim
		{time.September, "Sept"}, // not "Sep"
		{time.October, "Oct"},
		{time.November, "Nov"},
		{time.December, "Dec"},
	}
	for _, c := range cases {
		got := FormatFrenchMonthYear(time.Date(2026, c.month, 1, 0, 0, 0, 0, time.UTC))
		want := c.want + "-2026"
		assert.Equal(t, want, got, "month label for %s", c.month)
	}
}

// ---------------------------------------------------------------------------
// Arrears (out-of-period overdue)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Q2 — Pending-clearance payments (new behaviour encoded by the aggregator)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Q2 (Phase A.5) — AttributionMode: clearance vs deposit
//
// Fixture: a cleared Paid payment whose DueDate is in August 2026 but whose
// PaidDate is in July 2026 (agent recorded the receipt in July before the
// August billing cycle opened).
//
// clearance mode (default): DueDate governs → August; payment is OUTSIDE the
//   July period → not recovered in July.
// deposit mode: PaidDate governs → July; payment IS inside the July period →
//   recovered in July.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// F3 — ExpenseReader integration (snap.Expenses[] populated by financial reader)
// ---------------------------------------------------------------------------

// fakeExpenseReader is a minimal ExpenseReader that returns a fixed slice for
// one known (tenantID, ownerID, period) triple and returns empty for all others.
type fakeExpenseReader struct {
	tenantID sharedDomain.ID
	ownerID  sharedDomain.ID
	// periodYear/Month identify the single period this fake knows about.
	periodYear  int
	periodMonth time.Month
	rows        []FinancialExpenseRow
	err         error
}

func (r *fakeExpenseReader) ListByOwnerInPeriod(
	ctx context.Context,
	tenantID, ownerID sharedDomain.ID,
	period Period,
) ([]FinancialExpenseRow, error) {
	if r.err != nil {
		return nil, r.err
	}
	if tenantID == r.tenantID && ownerID == r.ownerID &&
		period.Start.Year() == r.periodYear && period.Start.Month() == r.periodMonth {
		return r.rows, nil
	}
	return []FinancialExpenseRow{}, nil
}

// buildAggregatorWithExpenseReader mirrors buildAggregator but wires a real
// ExpenseReader so the expense-projection path is exercised.
func (f aggFixture) buildAggregatorWithExpenseReader(
	reader ExpenseReader,
) OwnerStatementAggregator {
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID:                     f.ownerID,
		TenantID:               f.tenantID,
		FirstName:              "Test",
		LastName:               "Owner",
		Email:                  "owner@example.com",
		Phone:                  "+225 0102030405",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:          "Villa Test",
		City:           "Abidjan",
		Neighborhood:   "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}
	renterFirst := "Jane"
	renterLast := "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &renterFirst,
		LastName:      &renterLast,
	}

	return NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		reader,
		&mockAggLogger{},
	)
}

// TestF3_Aggregator_ExpensesPopulated_HappyPath verifies that when the
// ExpenseReader returns rows, snap.Expenses[] mirrors those rows and
// snap.Totals.TotalExpenses equals the sum of their amounts.
func TestF3_Aggregator_ExpensesPopulated_HappyPath(t *testing.T) {
	f := newAggFixture()
	expID1 := sharedDomain.NewID()
	expID2 := sharedDomain.NewID()

	reader := &fakeExpenseReader{
		tenantID:    f.tenantID,
		ownerID:     f.ownerID,
		periodYear:  2026,
		periodMonth: time.April,
		rows: []FinancialExpenseRow{
			{
				ID:           expID1,
				Description:  "Plomberie",
				Category:     "maintenance",
				VendorName:   "Société Plomberie CI",
				IncurredDate: "15/04/2026",
				TotalAmount:  44_000,
				Status:       "approved",
			},
			{
				ID:           expID2,
				Description:  "Assurance incendie",
				Category:     "insurance",
				VendorName:   "Assur CI",
				IncurredDate: "20/04/2026",
				TotalAmount:  12_000,
				Status:       "paid",
			},
		},
	}

	agg := f.buildAggregatorWithExpenseReader(reader)
	period, err := ParsePeriod("2026-04")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	require.NotNil(t, snap)

	require.Len(t, snap.Expenses, 2,
		"snap.Expenses must contain both rows returned by the reader")

	assert.Equal(t, expID1, snap.Expenses[0].ID)
	assert.Equal(t, int64(44_000), snap.Expenses[0].Amount)
	assert.Equal(t, "maintenance", snap.Expenses[0].Category)
	assert.Equal(t, "Société Plomberie CI", snap.Expenses[0].VendorName)
	assert.Equal(t, "15/04/2026", snap.Expenses[0].Date)

	assert.Equal(t, expID2, snap.Expenses[1].ID)
	assert.Equal(t, int64(12_000), snap.Expenses[1].Amount)
	assert.Equal(t, "insurance", snap.Expenses[1].Category)

	assert.Equal(t, int64(56_000), snap.Totals.TotalExpenses,
		"TotalExpenses must be the sum of all row amounts (44 000 + 12 000)")
}

// TestF3_Aggregator_ExpensesEmpty verifies that when the reader returns an
// empty slice, snap.Expenses is empty and TotalExpenses is zero.
func TestF3_Aggregator_ExpensesEmpty(t *testing.T) {
	f := newAggFixture()
	reader := &fakeExpenseReader{
		tenantID:    f.tenantID,
		ownerID:     f.ownerID,
		periodYear:  2026,
		periodMonth: time.April,
		rows:        []FinancialExpenseRow{},
	}

	agg := f.buildAggregatorWithExpenseReader(reader)
	period, err := ParsePeriod("2026-04")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)

	assert.Empty(t, snap.Expenses)
	assert.Equal(t, int64(0), snap.Totals.TotalExpenses)
}

// TestF3_Aggregator_ReaderError_NonFatal verifies that when the reader returns
// an error the aggregator logs-and-continues: Expenses is empty, TotalExpenses
// is zero, and no error is returned to the caller (matches the aggregator's
// "non-fatal" comment at line 433).
func TestF3_Aggregator_ReaderError_NonFatal(t *testing.T) {
	f := newAggFixture()
	reader := &fakeExpenseReader{
		tenantID:    f.tenantID,
		ownerID:     f.ownerID,
		periodYear:  2026,
		periodMonth: time.April,
		err:         sharedDomain.NewDomainError("db_error", "simulated read failure"),
	}

	agg := f.buildAggregatorWithExpenseReader(reader)
	period, err := ParsePeriod("2026-04")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})

	// The aggregator must NOT propagate the reader error
	require.NoError(t, err, "aggregator must not propagate an expense reader error")
	require.NotNil(t, snap)
	assert.Empty(t, snap.Expenses,
		"Expenses must be empty when the reader errors")
	assert.Equal(t, int64(0), snap.Totals.TotalExpenses,
		"TotalExpenses must be 0 when the reader errors")
}

// ---------------------------------------------------------------------------
// Wave 1E.1.10.3 — Synthetic prepaid-rent rows
// ---------------------------------------------------------------------------

// stubLeaseScheduleAttrs is a minimal LeaseScheduleAttributesProvider that
// returns a configured LeaseScheduleAttributes value for every (leaseID,
// tenantID) pair. Used to exercise the synthetic prepaid-rent path.
type stubLeaseScheduleAttrs struct {
	attrs LeaseScheduleAttributes
	err   error
}

func (s *stubLeaseScheduleAttrs) GetLeaseScheduleAttributes(_ context.Context, _, _ sharedDomain.ID) (LeaseScheduleAttributes, error) {
	return s.attrs, s.err
}

// ---------------------------------------------------------------------------
// Wave 1E.1.10.2 — Per-cadence period attribution
// ---------------------------------------------------------------------------
//
// These cases verify that for non-monthly cadences a single payment is
// attributed to the FIRST covered month rather than the due_date's month.
// Monthly cadence is exercised throughout the rest of this file and must
// stay byte-identical — guarded by the "no regression" case at the bottom.

// TestF3_Aggregator_NilReader_NoExpenses verifies the existing nil-reader call
// site (line 566 in buildAggregator) continues to work: no panic, no expense
// projection.
func TestF3_Aggregator_NilReader_NoExpenses(t *testing.T) {
	f := newAggFixture()
	// buildAggregator passes nil for expenseReader — the standard unit-test path.
	agg := f.buildAggregator()
	period, err := ParsePeriod("2026-04")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	require.NotNil(t, snap)
	assert.Empty(t, snap.Expenses,
		"nil reader: Expenses must be empty (not nil — the aggregator initialises to [])")
	assert.Equal(t, int64(0), snap.Totals.TotalExpenses,
		"nil reader: TotalExpenses must be 0")
}

// ---------------------------------------------------------------------------
// IF-7 — invoice-mode leases source figures from the invoice ledger
// ---------------------------------------------------------------------------

type fakeOwnerStatementInvoiceReader struct {
	arrears, rentDue, recovered, unpaid int64
	commissionableRecovered             int64 // 0 ⇒ defaults to recovered (fully commissionable)
	postedCommission                    int64 // §8 posted agency commission
	hasPostedCommission                 bool  // false ⇒ statement falls back to commissionFor
	withheld                            int64 // renter withholding on the period's invoices
	called                              bool
	err                                 error // when set, every read fails
}

func (r *fakeOwnerStatementInvoiceReader) OwnerStatementFiguresForLease(_ context.Context, _, _ sharedDomain.ID, _, _ time.Time) (MonthlyLeaseFigures, error) {
	r.called = true
	if r.err != nil {
		return MonthlyLeaseFigures{}, r.err
	}
	cr := r.commissionableRecovered
	if cr == 0 {
		cr = r.recovered
	}
	return MonthlyLeaseFigures{
		Arrears: r.arrears, RentDue: r.rentDue, Recovered: r.recovered,
		CommissionableRecovered: cr, Unpaid: r.unpaid,
		PostedCommission: r.postedCommission, HasPostedCommission: r.hasPostedCommission,
		Withheld: r.withheld,
	}, nil
}

// A lease's owner-statement figures come from the invoice ledger.
func TestAggregation_InvoiceModeLease_SourcesFromInvoiceLedger(t *testing.T) {
	f := newAggFixture()
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID, FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", Phone: "+225 0102030405", OwnerCode: &ownerCode,
		DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:          "Villa Test",
		City:           "Abidjan",
		Neighborhood:   "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
		BillingMode:   rentalDomain.BillingModeInvoice,
	}
	rf, rl := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &rf,
		LastName:      &rl,
	}

	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		nil,
		&mockAggLogger{},
	)
	reader := &fakeOwnerStatementInvoiceReader{arrears: 300_000, rentDue: 200_000, recovered: 150_000, unpaid: 50_000, withheld: 30_000}
	agg.(OwnerStatementInvoiceReaderSetter).WithInvoiceReader(reader)

	period, err := ParsePeriod("2026-08")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(30_000), tenant.AmountWithheld, "the renter's withholding for the owner's tax")
	assert.Equal(t, int64(30_000), snap.Properties[0].TotalWithheld)
	assert.Equal(t, int64(30_000), snap.Totals.TotalWithheld)
	assert.True(t, reader.called, "invoice-mode lease must read from the invoice ledger")
	assert.Equal(t, int64(300_000), tenant.Arrears)
	assert.Equal(t, int64(200_000), tenant.RentDue)
	assert.Equal(t, int64(150_000), tenant.AmountRecovered, "recovered from the ledger")
	assert.Equal(t, int64(50_000), tenant.UnpaidAmount)
	assert.Equal(t, int64(15_000), tenant.AgencyCommission, "10%% of 150_000 recovered")
}

// A failed invoice read fails the statement (monthly and yearly) rather than
// showing the owner no rent.
func TestAggregation_InvoiceReadError_FailsTheStatement(t *testing.T) {
	f := newAggFixture()
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID, FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", Phone: "+225 0102030405", OwnerCode: &ownerCode,
		DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:          "Villa Test",
		City:           "Abidjan",
		Neighborhood:   "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
		BillingMode:   rentalDomain.BillingModeInvoice,
	}
	rf, rl := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &rf,
		LastName:      &rl,
	}

	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		nil,
		&mockAggLogger{},
	)
	reader := &fakeOwnerStatementInvoiceReader{err: errors.New("ledger unavailable")}
	agg.(OwnerStatementInvoiceReaderSetter).WithInvoiceReader(reader)

	period, err := ParsePeriod("2026-08")
	require.NoError(t, err)
	_, err = agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.Error(t, err)
	_, err = agg.(AnnualOwnerStatementAggregator).AggregateYear(context.Background(), f.tenantID, f.ownerID, 2026, AggregateOptions{})
	require.Error(t, err)
}

// §8 — when a commission leg WAS posted to the ledger, the owner statement sums
// the posted figure rather than re-computing, so the payout equals what was
// booked (honouring a fixed amount or an override the owner default wouldn't
// produce). The fallback-to-recompute when nothing is posted is covered by
// TestAggregation_InvoiceModeLease_SourcesFromInvoiceLedger (hasPostedCommission
// defaults false there).
func TestAggregation_InvoiceMode_SumsPostedCommission(t *testing.T) {
	f := newAggFixture()
	ownerCode := "P-AGGP"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID, FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", Phone: "+225 0102030405", OwnerCode: &ownerCode,
		DefaultCommissionValue: 10.0, // a recompute would give 15_000 on 150_000
	}
	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:         "Villa Test", City: "Abidjan", Neighborhood: "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID, RenterID: &f.renterID,
		MonthlyRent: sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		Status:      rentalDomain.LeaseStatusActive, BillingMode: rentalDomain.BillingModeInvoice,
	}
	rf, rl := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &rf, LastName: &rl,
	}

	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		nil,
		&mockAggLogger{},
	)
	// Posted commission of 12_345 — NOT 10% of anything here — proves the statement
	// sums the booked figure instead of re-deriving it from the owner default.
	reader := &fakeOwnerStatementInvoiceReader{
		arrears: 0, rentDue: 200_000, recovered: 150_000, unpaid: 50_000,
		postedCommission: 12_345, hasPostedCommission: true,
	}
	agg.(OwnerStatementInvoiceReaderSetter).WithInvoiceReader(reader)

	period, err := ParsePeriod("2026-08")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(12_345), tenant.AgencyCommission, "statement sums the POSTED commission, not a recompute (would be 15_000)")
	assert.Equal(t, int64(12_345), snap.Totals.TotalCommission, "property/site totals roll up the posted commission")
}

// 2c — commission applies to the commission-eligible (rent) share of what was
// recovered, not the full recovered (which includes deposits/fees).
func TestAggregation_InvoiceMode_CommissionScopedToCommissionableRecovered(t *testing.T) {
	f := newAggFixture()
	ownerCode := "P-AGGC"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID, FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", Phone: "+225 0102030405", OwnerCode: &ownerCode,
		DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:         "Villa Test", City: "Abidjan", Neighborhood: "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID, RenterID: &f.renterID,
		MonthlyRent: sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		Status:      rentalDomain.LeaseStatusActive, BillingMode: rentalDomain.BillingModeInvoice,
	}
	rf, rl := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &rf, LastName: &rl,
	}
	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		nil,
		&mockAggLogger{},
	)
	// Recovered 300k includes a 100k deposit settlement; only 200k is rent.
	reader := &fakeOwnerStatementInvoiceReader{recovered: 300_000, commissionableRecovered: 200_000}
	agg.(OwnerStatementInvoiceReaderSetter).WithInvoiceReader(reader)

	period, err := ParsePeriod("2026-08")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(200_000), tenant.AmountRecovered, "rent received excludes the deposit settlement")
	assert.Equal(t, int64(20_000), tenant.AgencyCommission, "10%% of the 200k commissionable, NOT the 300k recovered")
}
