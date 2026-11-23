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

type mockAggRentPaymentRepository struct {
	payments map[string][]*rentalDomain.RentPayment
	err      error
}

func (m *mockAggRentPaymentRepository) FindApplicationByReceiptID(_ context.Context, _ sharedDomain.ID, _ string, _ sharedDomain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}

func (m *mockAggRentPaymentRepository) FindOldestUnpaidRecurring(_ context.Context, _ sharedDomain.ID, _ string, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockAggRentPaymentRepository) FindRecurringByIndex(_ context.Context, _ sharedDomain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockAggRentPaymentRepository) FindByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	if m.err != nil {
		return nil, m.err
	}
	if ps, ok := m.payments[leaseID.String()]; ok {
		return ps, nil
	}
	return []*rentalDomain.RentPayment{}, nil
}

func (m *mockAggRentPaymentRepository) Create(ctx context.Context, payment *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockAggRentPaymentRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) Update(ctx context.Context, payment *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockAggRentPaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockAggRentPaymentRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindByLeaseAndStatus(ctx context.Context, leaseID sharedDomain.ID, status rentalDomain.PaymentStatus, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindOverduePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindPendingPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) GetTotalCollected(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}
func (m *mockAggRentPaymentRepository) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}
func (m *mockAggRentPaymentRepository) GetCollectionRate(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (float64, error) {
	return 0, nil
}
func (m *mockAggRentPaymentRepository) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockAggRentPaymentRepository) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockAggRentPaymentRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockAggRentPaymentRepository) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}
func (m *mockAggRentPaymentRepository) FindByLeaseAndDueDate(ctx context.Context, leaseID sharedDomain.ID, dueDate time.Time, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindOpeningBalanceByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockAggRentPaymentRepository) FindFirstPaymentByLease(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID sharedDomain.ID, newAmount sharedDomain.Money) error {
	return nil
}
func (m *mockAggRentPaymentRepository) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID sharedDomain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindByImportJobID(ctx context.Context, importJobID string, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockAggRentPaymentRepository) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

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

func (f aggFixture) buildAggregator(payments []*rentalDomain.RentPayment) OwnerStatementAggregator {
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
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): payments}},
		nil, // expenseReader: nil → aggregator skips expense projection (unit tests for expenses use dedicated fixtures)
		&mockAggLogger{},
	)
}

func (f aggFixture) aggregate(t *testing.T, payments []*rentalDomain.RentPayment, periodStr string) *OwnerStatementSnapshot {
	t.Helper()
	return f.aggregateWithOpts(t, payments, periodStr, AggregateOptions{})
}

func (f aggFixture) aggregateWithOpts(t *testing.T, payments []*rentalDomain.RentPayment, periodStr string, opts AggregateOptions) *OwnerStatementSnapshot {
	t.Helper()
	agg := f.buildAggregator(payments)
	period, err := ParsePeriod(periodStr)
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, opts)
	require.NoError(t, err)
	require.NotNil(t, snap)
	return snap
}

func newAggPayment(t *testing.T, f aggFixture, dueDate time.Time, amountDue, amountPaid int64, status rentalDomain.PaymentStatus) *rentalDomain.RentPayment {
	t.Helper()
	paidDate := dueDate.AddDate(0, 0, 1)
	return &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), f.tenantID, sharedDomain.NewID()),
		LeaseID:         f.leaseID,
		AmountDue:       sharedDomain.Money{Amount: amountDue, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: amountPaid, Currency: "XOF"},
		DueDate:         dueDate,
		PaidDate:        &paidDate,
		Status:          status,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared, // cleared by default (existing rows)
	}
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

// REGRESSION: this was the exact scenario the user reported — July rent due
// 400 000, renter paid 200 000 by cheque, Status set to Partial. PDF showed
// MONTANT RECOUVRÉ=0 / Total=0. Must now report the cash that came in.
func TestAggregation_PartialPayment_IsRecovered(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, 400_000, 200_000, rentalDomain.PaymentStatusPartial),
	}

	snap := f.aggregate(t, payments, "2026-07")
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(200_000), tenant.AmountRecovered,
		"partial payment must contribute its AmountPaid to AmountRecovered")
	assert.Equal(t, "Acpte Juil-2026", tenant.MonthsRecovered,
		"partial payment shows the billing month with the 'Acpte' prefix")
	assert.Equal(t, int64(200_000), tenant.UnpaidAmount,
		"unpaid for the row = remaining balance = 200 000")
	assert.Equal(t, int64(200_000), snap.Totals.TotalRecovered,
		"cross-property Total loyers encaissés must include the partial cash")
}

// REGRESSION: same root cause as Partial — Overpaid was also silently dropped.
// April 400 000 due, paid 800 000 (cheque covering 2 months upfront).
func TestAggregation_OverpaidPayment_IsRecovered(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, 400_000, 800_000, rentalDomain.PaymentStatusOverpaid),
	}

	snap := f.aggregate(t, payments, "2026-04")
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(800_000), tenant.AmountRecovered,
		"overpaid: full cash received counts toward AmountRecovered (Q1 decision)")
	assert.Equal(t, "Avr-2026", tenant.MonthsRecovered,
		"overpaid: month fully covered, label has no 'Acpte' prefix")
	assert.Equal(t, int64(0), tenant.UnpaidAmount,
		"overpaid: nothing unpaid; excess sits as renter credit")
}

func TestAggregation_FullyPaid_IsRecovered(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}

	snap := f.aggregate(t, payments, "2026-06")
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(400_000), tenant.AmountRecovered)
	assert.Equal(t, "Juin-2026", tenant.MonthsRecovered)
	assert.Equal(t, int64(0), tenant.UnpaidAmount)
}

func TestAggregation_Overdue_NothingRecovered(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, 400_000, 0, rentalDomain.PaymentStatusOverdue),
	}

	snap := f.aggregate(t, payments, "2026-05")
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(0), tenant.AmountRecovered)
	assert.Equal(t, "", tenant.MonthsRecovered,
		"overdue with no cash → empty label")
	assert.Equal(t, int64(400_000), tenant.UnpaidAmount)
}

// ---------------------------------------------------------------------------
// Multi-payment scenarios (period-scope + site-level totals)
// ---------------------------------------------------------------------------

// The exact mix from the user's screenshot (subset that falls in July).
// July alone has one Partial payment of 200 000 against a 400 000 due — and
// the rest of the year is outside the rendered statement period.
func TestAggregation_JulyOnly_PartialPayment_SiteTotalsMatchUser(t *testing.T) {
	f := newAggFixture()
	junePaid := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	julyPartial := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	augustPaid := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, junePaid, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
		newAggPayment(t, f, julyPartial, 400_000, 200_000, rentalDomain.PaymentStatusPartial),
		newAggPayment(t, f, augustPaid, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}

	snap := f.aggregate(t, payments, "2026-07")
	tenant := firstTenantSnap(t, snap)

	// Only July is in-period; June and August must be ignored entirely.
	assert.Equal(t, int64(400_000), tenant.RentDue,
		"RentDue should reflect ONLY in-period payments (July alone)")
	assert.Equal(t, int64(200_000), tenant.AmountRecovered,
		"recovered = July's partial 200 000; June/August are outside the period")
	assert.Equal(t, int64(200_000), tenant.UnpaidAmount)

	// Cross-property scalar (consumed by the PDF's "Total loyers encaissés" row).
	assert.Equal(t, int64(200_000), snap.Totals.TotalRecovered,
		"this is the value that the PDF reported as 0 before the fix")
}

// Mixed-status month — useful for catching either side of the boundary in one go.
func TestAggregation_MixedStatusMonth(t *testing.T) {
	f := newAggFixture()
	dueAprPaid := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	dueAprPartial := time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC)
	dueAprOverpaid := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	dueAprOverdue := time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, dueAprPaid, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
		newAggPayment(t, f, dueAprPartial, 400_000, 150_000, rentalDomain.PaymentStatusPartial),
		newAggPayment(t, f, dueAprOverpaid, 400_000, 600_000, rentalDomain.PaymentStatusOverpaid),
		newAggPayment(t, f, dueAprOverdue, 400_000, 0, rentalDomain.PaymentStatusOverdue),
	}

	snap := f.aggregate(t, payments, "2026-04")
	tenant := firstTenantSnap(t, snap)

	// rentDue: 4 × 400 000
	assert.Equal(t, int64(1_600_000), tenant.RentDue)
	// recovered: 400 000 (paid) + 150 000 (partial) + 600 000 (overpaid) + 0 (overdue) = 1 150 000
	assert.Equal(t, int64(1_150_000), tenant.AmountRecovered)
	// monthsRecovered: ordered by payment order in the fixture.
	// Paid+overpaid → bare month; partial → Acpte prefix; overdue (AmountPaid=0) → no label.
	assert.Equal(t, "Avr-2026 - Acpte Avr-2026 - Avr-2026", tenant.MonthsRecovered)
	// unpaid: paid=0, partial=250 000, overpaid=0 (clamped), overdue=400 000 → 650 000
	assert.Equal(t, int64(650_000), tenant.UnpaidAmount,
		"overpaid row must NOT subtract from total unpaid (remaining balance clamped to 0)")

	// commission = recovered × 10% (DefaultCommissionValue in fixture)
	assert.Equal(t, int64(115_000), tenant.AgencyCommission)
}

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

// Arrears use IsFullyPaid() — both Paid and Overpaid count as "no arrears".
func TestAggregation_Arrears_OverpaidDoesNotCountAsArrears(t *testing.T) {
	f := newAggFixture()
	beforePeriodOverpaid := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC) // before period
	beforePeriodOverdue := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)  // before period
	inPeriod := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)             // in period
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, beforePeriodOverpaid, 400_000, 800_000, rentalDomain.PaymentStatusOverpaid),
		newAggPayment(t, f, beforePeriodOverdue, 400_000, 0, rentalDomain.PaymentStatusOverdue),
		newAggPayment(t, f, inPeriod, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}

	snap := f.aggregate(t, payments, "2026-06")
	tenant := firstTenantSnap(t, snap)

	// Arrears = remaining balance of pre-period unpaid rows.
	// March (overpaid): IsFullyPaid → excluded
	// February (overdue): remaining = 400 000 — included
	assert.Equal(t, int64(400_000), tenant.Arrears,
		"only February overdue contributes arrears; overpaid March must be excluded")
}

// ---------------------------------------------------------------------------
// Q2 — Pending-clearance payments (new behaviour encoded by the aggregator)
// ---------------------------------------------------------------------------

// A pending-clearance payment must NOT count toward AmountRecovered. It must
// appear in ScheduledRecovery instead.
func TestAggregation_PendingClearance_GoesTo_ScheduledRecovery(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

	// Build a pending-clearance payment: ClearanceStatus = pending, PendingAmount > 0
	pendingPayment := &rentalDomain.RentPayment{
		AggregateRoot:        sharedDomain.NewAggregateRoot(sharedDomain.NewID(), f.tenantID, sharedDomain.NewID()),
		LeaseID:              f.leaseID,
		AmountDue:            sharedDomain.Money{Amount: 400_000, Currency: "XOF"},
		AmountPaid:           sharedDomain.Money{Amount: 0, Currency: "XOF"}, // not yet applied
		DueDate:              due,
		Status:               rentalDomain.PaymentStatusPending,
		ClearanceStatus:      rentalDomain.ClearanceStatusPending,
		PendingAmount:        400_000,
		PendingPaymentMethod: "cheque",
		PendingTransactionID: "CHQ-001",
	}

	snap := f.aggregate(t, []*rentalDomain.RentPayment{pendingPayment}, "2026-07")
	tenant := firstTenantSnap(t, snap)

	// Not recovered: pending cheque must not contribute to the owner's income
	assert.Equal(t, int64(0), tenant.AmountRecovered,
		"pending-clearance cheque must NOT contribute to AmountRecovered (Q2)")
	assert.Equal(t, "", tenant.MonthsRecovered,
		"no month label for a pending-clearance payment")

	// Appears in ScheduledRecovery
	require.Len(t, snap.ScheduledRecovery, 1,
		"pending-clearance payment must appear in ScheduledRecovery")
	sr := snap.ScheduledRecovery[0]
	assert.Equal(t, int64(400_000), sr.Amount)
	assert.Equal(t, "cheque", sr.PaymentMethod)
	assert.Equal(t, "CHQ-001", sr.Reference)
	assert.Equal(t, "XOF", sr.Currency)
}

// A payment that has both been cleared AND is Partial should be recovered normally.
// This tests that the Q2 gate (pending check) doesn't accidentally block cleared payments.
func TestAggregation_ClearedPartial_IsRecovered_NotScheduled(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	paidDate := due.AddDate(0, 0, 5) // 5 days after due

	clearedPartial := &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), f.tenantID, sharedDomain.NewID()),
		LeaseID:         f.leaseID,
		AmountDue:       sharedDomain.Money{Amount: 400_000, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		DueDate:         due,
		PaidDate:        &paidDate,
		Status:          rentalDomain.PaymentStatusPartial,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared, // bank confirmed
		PendingAmount:   0,                                   // zeroed on clearance
	}

	snap := f.aggregate(t, []*rentalDomain.RentPayment{clearedPartial}, "2026-07")
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(200_000), tenant.AmountRecovered,
		"cleared partial payment must be recovered normally")
	assert.Equal(t, "Acpte Juil-2026", tenant.MonthsRecovered)
	assert.Empty(t, snap.ScheduledRecovery,
		"cleared payment must not appear in ScheduledRecovery")
}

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

// TestAttributionMode_ClearanceMode_UsesDueDate verifies that the default
// (clearance) mode gates in-period membership by DueDate. A payment whose
// DueDate falls in August is excluded from the July snapshot even when its
// PaidDate is July.
func TestAttributionMode_ClearanceMode_UsesDueDate(t *testing.T) {
	f := newAggFixture()

	// DueDate = August (outside July period); PaidDate = July (inside July period).
	augustDue := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	julyPaid := time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC)

	payment := &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), f.tenantID, sharedDomain.NewID()),
		LeaseID:         f.leaseID,
		AmountDue:       sharedDomain.Money{Amount: 400_000, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: 400_000, Currency: "XOF"},
		DueDate:         augustDue,
		PaidDate:        &julyPaid,
		Status:          rentalDomain.PaymentStatusPaid,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared,
	}

	// clearance mode (zero value of AggregateOptions) — DueDate governs.
	snap := f.aggregateWithOpts(t, []*rentalDomain.RentPayment{payment}, "2026-07",
		AggregateOptions{AttributionMode: AttributionModeClearance})

	// The property has a lease but no in-period payments under clearance mode.
	// The property is included because the lease is active; tenant row is still
	// emitted with zeros.
	require.Len(t, snap.Properties, 1)
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(0), tenant.AmountRecovered,
		"clearance mode: DueDate=Aug falls outside July period → not recovered in July")
	assert.Equal(t, int64(0), tenant.RentDue,
		"clearance mode: DueDate=Aug → not counted in July rentDue either")
	assert.Equal(t, int64(0), snap.Totals.TotalRecovered)
}

// TestAttributionMode_DepositMode_UsesPaidDate verifies that deposit mode gates
// in-period membership by PaidDate. The same payment (DueDate=August,
// PaidDate=July) IS recovered in the July period under deposit mode.
func TestAttributionMode_DepositMode_UsesPaidDate(t *testing.T) {
	f := newAggFixture()

	// DueDate = August (outside July period); PaidDate = July (inside July period).
	augustDue := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	julyPaid := time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC)

	payment := &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), f.tenantID, sharedDomain.NewID()),
		LeaseID:         f.leaseID,
		AmountDue:       sharedDomain.Money{Amount: 400_000, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: 400_000, Currency: "XOF"},
		DueDate:         augustDue,
		PaidDate:        &julyPaid,
		Status:          rentalDomain.PaymentStatusPaid,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared,
	}

	// deposit mode — PaidDate governs in-period membership.
	snap := f.aggregateWithOpts(t, []*rentalDomain.RentPayment{payment}, "2026-07",
		AggregateOptions{AttributionMode: AttributionModeDeposit})

	require.Len(t, snap.Properties, 1)
	tenant := firstTenantSnap(t, snap)

	assert.Equal(t, int64(400_000), tenant.AmountRecovered,
		"deposit mode: PaidDate=July is in period → full payment recovered in July")
	// rentDue uses DueDate (contractual): DueDate=Aug is outside July → 0.
	assert.Equal(t, int64(0), tenant.RentDue,
		"deposit mode: rentDue uses DueDate regardless — Aug due is not July's obligation")
	assert.Equal(t, int64(400_000), snap.Totals.TotalRecovered)
	assert.Empty(t, snap.ScheduledRecovery,
		"cleared payment must not appear in ScheduledRecovery")
}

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
	payments []*rentalDomain.RentPayment,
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
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): payments}},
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

	agg := f.buildAggregatorWithExpenseReader([]*rentalDomain.RentPayment{}, reader)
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

	agg := f.buildAggregatorWithExpenseReader([]*rentalDomain.RentPayment{}, reader)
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

	agg := f.buildAggregatorWithExpenseReader([]*rentalDomain.RentPayment{}, reader)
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

// buildAggregatorWithScheduleAttrs is a fixture variant that builds the
// aggregator using a lease with a known StartDate and wires the schedule
// attributes provider. Used for the prepaid-rent synthesis tests below.
func (f aggFixture) buildAggregatorWithScheduleAttrs(
	leaseStart time.Time,
	payments []*rentalDomain.RentPayment,
	attrs LeaseScheduleAttributes,
) OwnerStatementAggregator {
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID,
		FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", Phone: "+225 0102030405",
		OwnerCode: &ownerCode, DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:         "Villa Test", City: "Abidjan", Neighborhood: "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
		StartDate:     leaseStart,
		Status:        rentalDomain.LeaseStatusActive,
	}
	first, last := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &first, LastName: &last,
	}
	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): payments}},
		nil,
		&mockAggLogger{},
	)
	agg.(*ownerStatementAggregatorImpl).WithLeaseScheduleAttributesProvider(
		&stubLeaseScheduleAttrs{attrs: attrs},
	)
	return agg
}

// TestSyntheticPrepaidRent_CoveredMonth_EmitsRecoveredRow verifies that for a
// lease starting 2026-06-01 with prepaid_rent_months=2, the June statement
// shows 1 synthetic recovered row labelled "Prépayé Juin-2026" plus the
// monthly_rent amount contributed to amountRecovered + rentDue.
func TestSyntheticPrepaidRent_CoveredMonth_EmitsRecoveredRow(t *testing.T) {
	f := newAggFixture()
	leaseStart := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	attrs := LeaseScheduleAttributes{
		PrepaidRentMonths: 2,
		MonthlyRent:       sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
	}
	agg := f.buildAggregatorWithScheduleAttrs(leaseStart, nil, attrs)
	period, err := ParsePeriod("2026-06")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, f.monthlyRent, tenant.AmountRecovered, "June covered by prepaid window — full monthly rent must be recovered")
	assert.Equal(t, f.monthlyRent, tenant.RentDue, "Prepaid rent still counts toward rentDue (the contractual obligation)")
	assert.Equal(t, "Prépayé Juin-2026", tenant.MonthsRecovered, "label must mark the row as prepaid")
}

// TestSyntheticPrepaidRent_NonCoveredMonth_NoSyntheticRow verifies the
// synthesis is bounded: August is outside the 2-month prepaid window starting
// June, so no synthetic row is emitted.
func TestSyntheticPrepaidRent_NonCoveredMonth_NoSyntheticRow(t *testing.T) {
	f := newAggFixture()
	leaseStart := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	attrs := LeaseScheduleAttributes{
		PrepaidRentMonths: 2, // covers June + July only
		MonthlyRent:       sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
	}
	agg := f.buildAggregatorWithScheduleAttrs(leaseStart, nil, attrs)
	period, err := ParsePeriod("2026-08")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, int64(0), tenant.AmountRecovered, "August outside prepaid window — no synthetic row")
	assert.Equal(t, "", tenant.MonthsRecovered, "no recovery → empty label")
}

// TestSyntheticPrepaidRent_NoProvider_NoSyntheticRow verifies the legacy
// behaviour is preserved when the provider is not wired (unit-test default).
// Without the provider, the June statement for a freshly-started lease has
// no synthetic rent — only what's in rental.rent_payments.
func TestSyntheticPrepaidRent_NoProvider_NoSyntheticRow(t *testing.T) {
	f := newAggFixture()
	// Standard buildAggregator (line 526) does NOT wire the schedule attrs provider.
	agg := f.buildAggregator(nil)
	period, err := ParsePeriod("2026-06")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, int64(0), tenant.AmountRecovered, "no provider wired → no synthesis → no recovery")
	assert.Equal(t, "", tenant.MonthsRecovered)
}

// ---------------------------------------------------------------------------
// Wave 1E.1.10.2 — Per-cadence period attribution
// ---------------------------------------------------------------------------
//
// These cases verify that for non-monthly cadences a single payment is
// attributed to the FIRST covered month rather than the due_date's month.
// Monthly cadence is exercised throughout the rest of this file and must
// stay byte-identical — guarded by the "no regression" case at the bottom.

// TestPerCadence_QuarterlyArrears_AttributesToFirstCoveredMonth verifies
// that a quarterly arrears payment with due_date 2026-09-30 (covering
// Jul/Aug/Sep) shows up in the Jul-2026 statement — NOT the Sep one.
func TestPerCadence_QuarterlyArrears_AttributesToFirstCoveredMonth(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	// Amount is the quarterly total (3 × monthly rent).
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, f.monthlyRent*3, f.monthlyRent*3, rentalDomain.PaymentStatusPaid),
	}
	attrs := LeaseScheduleAttributes{
		Basis:     BillingBasisArrears,
		Frequency: "quarterly",
		// PrepaidRentMonths intentionally 0 so we don't conflate with the synthesis path.
	}
	agg := f.buildAggregatorWithScheduleAttrs(
		time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), // leaseStart (unused for this case)
		payments, attrs)

	// Jul statement: the FIRST covered month — should include the payment.
	periodJul, _ := ParsePeriod("2026-07")
	snapJul, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodJul, AggregateOptions{})
	require.NoError(t, err)
	tenJul := firstTenantSnap(t, snapJul)
	assert.Equal(t, f.monthlyRent*3, tenJul.AmountRecovered,
		"Jul-2026 must include the quarterly payment (first covered month)")
	assert.Equal(t, f.monthlyRent*3, tenJul.RentDue,
		"rentDue must move with amountRecovered to the first covered month")
	assert.Equal(t, "Juil-2026", tenJul.MonthsRecovered,
		"label must show the first covered month, not the due_date month")

	// Sep statement: the due_date's month — should NOT include the payment
	// (it was already attributed to Jul; we don't double-count).
	periodSep, _ := ParsePeriod("2026-09")
	snapSep, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodSep, AggregateOptions{})
	require.NoError(t, err)
	tenSep := firstTenantSnap(t, snapSep)
	assert.Equal(t, int64(0), tenSep.AmountRecovered,
		"Sep-2026 must NOT include the quarterly payment (attributed to Jul, the first covered month)")
	assert.Equal(t, int64(0), tenSep.RentDue,
		"Sep-2026 must NOT show rentDue for the payment attributed to Jul")
}

// TestPerCadence_QuarterlyAdvance_AttributesToDueMonth verifies that an
// advance quarterly payment (due_date 2026-07-01, covers Jul/Aug/Sep)
// stays in the Jul-2026 statement — same as before this wave for advance.
func TestPerCadence_QuarterlyAdvance_AttributesToDueMonth(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, f.monthlyRent*3, f.monthlyRent*3, rentalDomain.PaymentStatusPaid),
	}
	attrs := LeaseScheduleAttributes{
		Basis:     BillingBasisAdvance,
		Frequency: "quarterly",
	}
	agg := f.buildAggregatorWithScheduleAttrs(
		time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), payments, attrs)

	periodJul, _ := ParsePeriod("2026-07")
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodJul, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, f.monthlyRent*3, tenant.AmountRecovered)
	assert.Equal(t, f.monthlyRent*3, tenant.RentDue)
	assert.Equal(t, "Juil-2026", tenant.MonthsRecovered)
}

// TestPerCadence_BimonthlyArrears_AttributesToFirstMonth — Aug-31 due,
// covers Jul-Aug, attributed to Jul.
func TestPerCadence_BimonthlyArrears_AttributesToFirstMonth(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, f.monthlyRent*2, f.monthlyRent*2, rentalDomain.PaymentStatusPaid),
	}
	attrs := LeaseScheduleAttributes{
		Basis:     BillingBasisArrears,
		Frequency: "bimonthly",
	}
	agg := f.buildAggregatorWithScheduleAttrs(
		time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), payments, attrs)

	periodJul, _ := ParsePeriod("2026-07")
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodJul, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, f.monthlyRent*2, tenant.AmountRecovered,
		"Jul must include the bimonthly arrears payment (first covered month)")
	assert.Equal(t, "Juil-2026", tenant.MonthsRecovered)

	// Aug statement (due_date month) — should NOT include it.
	periodAug, _ := ParsePeriod("2026-08")
	snapAug, _ := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodAug, AggregateOptions{})
	tenAug := firstTenantSnap(t, snapAug)
	assert.Equal(t, int64(0), tenAug.AmountRecovered,
		"Aug must NOT include the bimonthly payment (attributed to Jul)")
}

// TestPerCadence_AnnuallyArrears_YearBoundary verifies the
// year-rollback path for arrears+annually: a payment due Dec 31 covers
// Jan through Dec of that year; attributed to Jan.
func TestPerCadence_AnnuallyArrears_YearBoundary(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, f.monthlyRent*12, f.monthlyRent*12, rentalDomain.PaymentStatusPaid),
	}
	attrs := LeaseScheduleAttributes{
		Basis:     BillingBasisArrears,
		Frequency: "annually",
	}
	agg := f.buildAggregatorWithScheduleAttrs(
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), payments, attrs)

	periodJan, _ := ParsePeriod("2026-01")
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodJan, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, f.monthlyRent*12, tenant.AmountRecovered,
		"Jan must include the annual payment (first covered month)")
	assert.Equal(t, "Janv-2026", tenant.MonthsRecovered)

	// Dec statement (due_date month) — should NOT include it.
	periodDec, _ := ParsePeriod("2026-12")
	snapDec, _ := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, periodDec, AggregateOptions{})
	tenDec := firstTenantSnap(t, snapDec)
	assert.Equal(t, int64(0), tenDec.AmountRecovered,
		"Dec must NOT include the annual payment (attributed to Jan, the first covered month)")
}

// TestPerCadence_NoRegressionForMonthly verifies that monthly cadence
// behaviour is byte-identical to the pre-Wave-1E.1.10.2 path. Same
// input, same output, regardless of basis.
func TestPerCadence_NoRegressionForMonthly(t *testing.T) {
	f := newAggFixture()
	due := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, due, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}
	// Wire the provider with monthly cadence; behaviour MUST be identical
	// to the unwired case (TestAggregation_FullyPaid_IsRecovered above).
	attrs := LeaseScheduleAttributes{
		Basis:     BillingBasisAdvance,
		Frequency: "monthly",
	}
	agg := f.buildAggregatorWithScheduleAttrs(due, payments, attrs)
	period, _ := ParsePeriod("2026-06")
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)
	assert.Equal(t, int64(400_000), tenant.AmountRecovered)
	assert.Equal(t, "Juin-2026", tenant.MonthsRecovered)
	assert.Equal(t, int64(0), tenant.UnpaidAmount)
}

// TestF3_Aggregator_NilReader_NoExpenses verifies the existing nil-reader call
// site (line 566 in buildAggregator) continues to work: no panic, no expense
// projection.
func TestF3_Aggregator_NilReader_NoExpenses(t *testing.T) {
	f := newAggFixture()
	// buildAggregator passes nil for expenseReader — the standard unit-test path.
	agg := f.buildAggregator([]*rentalDomain.RentPayment{})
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
	called                              bool
}

func (r *fakeOwnerStatementInvoiceReader) OwnerStatementFiguresForLease(_ context.Context, _, _ sharedDomain.ID, _, _ time.Time) (MonthlyLeaseFigures, error) {
	r.called = true
	cr := r.commissionableRecovered
	if cr == 0 {
		cr = r.recovered
	}
	return MonthlyLeaseFigures{
		Arrears: r.arrears, RentDue: r.rentDue, Recovered: r.recovered,
		CommissionableRecovered: cr, Unpaid: r.unpaid,
		PostedCommission: r.postedCommission, HasPostedCommission: r.hasPostedCommission,
	}, nil
}

// An invoice-mode lease's owner-statement figures come from the invoice ledger,
// not rent_payments — even when rent_payments carries a stale balance.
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
	// Stale rent_payments that MUST be ignored for an invoice-mode lease.
	stale := []*rentalDomain.RentPayment{
		newAggPayment(t, f, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), 999_999, 0, rentalDomain.PaymentStatusOverdue),
	}

	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): stale}},
		nil,
		&mockAggLogger{},
	)
	reader := &fakeOwnerStatementInvoiceReader{arrears: 300_000, rentDue: 200_000, recovered: 150_000, unpaid: 50_000}
	agg.(OwnerStatementInvoiceReaderSetter).WithInvoiceReader(reader)

	period, err := ParsePeriod("2026-08")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
	require.NoError(t, err)
	tenant := firstTenantSnap(t, snap)

	assert.True(t, reader.called, "invoice-mode lease must read from the invoice ledger")
	assert.Equal(t, int64(300_000), tenant.Arrears)
	assert.Equal(t, int64(200_000), tenant.RentDue)
	assert.Equal(t, int64(150_000), tenant.AmountRecovered, "recovered from the ledger, not the stale 999_999 rent_payments")
	assert.Equal(t, int64(50_000), tenant.UnpaidAmount)
	assert.Equal(t, int64(15_000), tenant.AgencyCommission, "10%% of 150_000 recovered")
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
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{}},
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
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{}},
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

	assert.Equal(t, int64(300_000), tenant.AmountRecovered, "displays the full recovered")
	assert.Equal(t, int64(20_000), tenant.AgencyCommission, "10%% of the 200k commissionable, NOT the 300k recovered")
}
