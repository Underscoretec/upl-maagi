package documentgen

import (
	"context"
	"fmt"
	"testing"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestCatalog returns a real PaymentMethodCatalog loaded from the embedded YAML.
// Tests that exercise formatPaymentMethod must use this to get a catalog-backed assembler.
func newTestCatalog(t *testing.T) *financialServices.PaymentMethodCatalog {
	t.Helper()
	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err, "failed to load payment method catalog for test")
	return catalog
}

// Mock implementations for lease receipt assembler tests - using unique names to avoid conflicts

type leaseReceiptMockLeaseRepo struct {
	leases map[string]*rentalDomain.Lease
}

func (m *leaseReceiptMockLeaseRepo) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Lease, error) {
	lease, ok := m.leases[id.String()]
	if !ok {
		return nil, fmt.Errorf("lease not found")
	}
	return lease, nil
}

func (m *leaseReceiptMockLeaseRepo) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID sharedDomain.ID) (*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByUnit(ctx context.Context, unitID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByTenant(ctx context.Context, tenantUserID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByLandlord(ctx context.Context, landlordID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindActiveLeases(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindExpiringLeases(ctx context.Context, withinDays int, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindRenewableLeases(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) ListWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) CountWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	panic("not implemented")
}
func (m *leaseReceiptMockLeaseRepo) FindActiveByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *leaseReceiptMockLeaseRepo) GetLeaseStats(ctx context.Context, tenantID sharedDomain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

type leaseReceiptMockRenterRepo struct {
	renters map[string]*rentalDomain.Renter
}

func (m *leaseReceiptMockRenterRepo) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	renter, ok := m.renters[id.String()]
	if !ok {
		return nil, fmt.Errorf("renter not found")
	}
	return renter, nil
}

func (m *leaseReceiptMockRenterRepo) Create(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) Update(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByUserID(ctx context.Context, userID, tenantID sharedDomain.ID) (*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByIDs(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) FindByVerificationStatus(ctx context.Context, status rentalDomain.VerificationStatus, tenantID sharedDomain.ID) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) FindPendingVerification(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) FindVerified(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByRenterCode(ctx context.Context, renterCode string, tenantID sharedDomain.ID) (*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) RenterCodeExists(ctx context.Context, tenantID sharedDomain.ID, renterCode string) (bool, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByEmail(ctx context.Context, email string, tenantID sharedDomain.ID) (*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByPhone(ctx context.Context, phone string, tenantID sharedDomain.ID) (*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) GetByInvitationToken(ctx context.Context, token string) (*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) LookupInvitationTenant(ctx context.Context, token string) (sharedDomain.ID, sharedDomain.ID, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) FindByInvitationStatus(ctx context.Context, status string, tenantID sharedDomain.ID) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) Search(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) ListWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockRenterRepo) CountWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	panic("not implemented")
}

type leaseReceiptMockPropertyRepo struct {
	properties map[string]*propertyDomain.Property
}

func (m *leaseReceiptMockPropertyRepo) FindByID(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	property, ok := m.properties[id.String()]
	if !ok {
		return nil, fmt.Errorf("property not found")
	}
	return property, nil
}

func (m *leaseReceiptMockPropertyRepo) Save(ctx context.Context, property *propertyDomain.Property) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByOwner(ctx context.Context, ownerID sharedDomain.ID, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByType(ctx context.Context, propertyType propertyDomain.PropertyType, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByIDWithDetails(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByIDWithImages(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByIDWithDocuments(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID sharedDomain.ID) (string, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) ReservePropertyCode(ctx context.Context, propertyCode string, propertyID sharedDomain.ID) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) CountByOwner(ctx context.Context, ownerID sharedDomain.ID, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) GetPropertyValueStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyValueStats, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPropertyRepo) GetPropertyCodeStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyCodeStats, error) {
	panic("not implemented")
}

type leaseReceiptMockPaymentRepo struct {
	payments map[string]*rentalDomain.RentPayment
	byLease  map[string][]*rentalDomain.RentPayment
}

func (m *leaseReceiptMockPaymentRepo) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	payment, ok := m.payments[id.String()]
	if !ok {
		return nil, fmt.Errorf("payment not found")
	}
	return payment, nil
}

func (m *leaseReceiptMockPaymentRepo) FindByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	payments, ok := m.byLease[leaseID.String()]
	if !ok {
		return []*rentalDomain.RentPayment{}, nil
	}
	return payments, nil
}

func (m *leaseReceiptMockPaymentRepo) Create(ctx context.Context, payment *rentalDomain.RentPayment) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) FindOldestUnpaidRecurring(ctx context.Context, leaseID sharedDomain.ID, currency string, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) FindRecurringByIndex(ctx context.Context, leaseID sharedDomain.ID, periodIndex int, currency string, statuses []rentalDomain.PaymentStatus, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) FindApplicationByReceiptID(ctx context.Context, leaseID sharedDomain.ID, receiptID string, tenantID sharedDomain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) Update(ctx context.Context, payment *rentalDomain.RentPayment) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) FindByLeaseAndStatus(ctx context.Context, leaseID sharedDomain.ID, status rentalDomain.PaymentStatus, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) FindOverduePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) FindPendingPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) GetTotalCollected(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (sharedDomain.Money, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (sharedDomain.Money, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) GetCollectionRate(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (float64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	panic("not implemented")
}
func (m *leaseReceiptMockPaymentRepo) FindByLeaseAndDueDate(ctx context.Context, leaseID sharedDomain.ID, dueDate time.Time, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) FindOpeningBalanceByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *leaseReceiptMockPaymentRepo) FindFirstPaymentByLease(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID sharedDomain.ID, newAmount sharedDomain.Money) error {
	return nil
}
func (m *leaseReceiptMockPaymentRepo) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID sharedDomain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) FindByImportJobID(ctx context.Context, importJobID string, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *leaseReceiptMockPaymentRepo) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

type leaseReceiptMockLogger struct{}

func (m *leaseReceiptMockLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (m *leaseReceiptMockLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (m *leaseReceiptMockLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (m *leaseReceiptMockLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (m *leaseReceiptMockLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (m *leaseReceiptMockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return m }

// Test cases

func TestLeaseReceiptAssembler_SupportedEntityType(t *testing.T) {
	assembler := createLeaseReceiptTestAssembler()
	assert.Equal(t, "lease", assembler.SupportedEntityType())
}

func TestLeaseReceiptAssembler_SupportedDocumentTypes(t *testing.T) {
	assembler := createLeaseReceiptTestAssembler()
	docTypes := assembler.SupportedDocumentTypes()

	require.Len(t, docTypes, 3)
	assert.Contains(t, docTypes, domain.TypeReceipt)
	assert.Contains(t, docTypes, domain.TypeInvoice)
	assert.Contains(t, docTypes, domain.TypeLease)
}

func TestLeaseReceiptAssembler_AssembleData_WithBillingMonth(t *testing.T) {
	// Setup
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	// Create test data
	firstName := "Jean"
	lastName := "Dupont"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName,
		LastName:      &lastName,
		Email:         "jean.dupont@example.com",
		Phone:         "+221771234567",
		RenterType:    rentalDomain.RenterTypeIndividual,
	}

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Appartement Plateau",
		City:          "Dakar",
		PropertyType:  propertyDomain.PropertyTypeApartment,
		Characteristics: propertyDomain.PropertyCharacteristics{
			Bedrooms:  3,
			Bathrooms: 2,
		},
	}
	property.Address.Street = "Avenue Cheikh Anta Diop"

	dueDate := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		DueDate:       dueDate,
		Status:        rentalDomain.PaymentStatusPaid,
	}
	method := "bank_transfer"
	payment.PaymentMethod = &method

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 200000, Currency: "XOF"},
	}

	// Add to repositories
	repos.leases[leaseID.String()] = lease
	repos.renters[renterID.String()] = renter
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment
	repos.paymentsByLease[leaseID.String()] = []*rentalDomain.RentPayment{payment}

	// Execute
	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"billingMonth": "2025-10",
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	// Assert - new template-compatible structure
	require.NoError(t, err)
	customer := data["customer"].(map[string]interface{})
	assert.Equal(t, "Jean Dupont", customer["name"])
	assert.Equal(t, "XOF", data["currency"])
	assert.Equal(t, int64(200000), data["amountPaid"])
	// Catalog label for bank_transfer is "Virement Bancaire" (capital B matches YAML).
	assert.Equal(t, "Virement Bancaire", data["paymentMethod"])

	// Check items (template format: description, details, amount)
	items, ok := data["items"].([]map[string]interface{})
	require.True(t, ok)
	require.Len(t, items, 1)
	assert.Contains(t, items[0]["description"], "Loyer Octobre 2025")
	assert.Equal(t, int64(200000), items[0]["amount"])
}

func TestLeaseReceiptAssembler_AssembleData_WithPaymentID(t *testing.T) {
	// Setup
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	// Create test data
	firstName := "Marie"
	lastName := "Diallo"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName,
		LastName:      &lastName,
		Email:         "marie.diallo@example.com",
		Phone:         "+221775555555",
		RenterType:    rentalDomain.RenterTypeIndividual,
	}

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Villa Almadies",
		City:          "Dakar",
		Neighborhood:  "Almadies",
		PropertyType:  propertyDomain.PropertyTypeHouse,
	}

	dueDate := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		DueDate:       dueDate,
		Status:        rentalDomain.PaymentStatusPaid,
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 500000, Currency: "XOF"},
	}

	// Add to repositories
	repos.leases[leaseID.String()] = lease
	repos.renters[renterID.String()] = renter
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment

	// Execute
	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"paymentID": paymentID.String(),
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	// Assert - new template-compatible structure
	require.NoError(t, err)
	customer := data["customer"].(map[string]interface{})
	assert.Equal(t, "Marie Diallo", customer["name"])
	assert.Equal(t, int64(500000), data["amountPaid"])
}

func TestLeaseReceiptAssembler_AssembleData_LeaseNotFound(t *testing.T) {
	// Setup
	assembler, _ := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()

	// Execute
	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"billingMonth": "2025-10",
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	// Assert
	require.Error(t, err)
	assert.Nil(t, data)
	assert.Contains(t, err.Error(), "failed to fetch lease")
}

func TestLeaseReceiptAssembler_AssembleData_NoPaymentForMonth(t *testing.T) {
	// Setup
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Test Property",
		City:          "Dakar",
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 200000, Currency: "XOF"},
	}

	// Add to repositories - no payments
	repos.leases[leaseID.String()] = lease
	repos.properties[propertyID.String()] = property
	repos.paymentsByLease[leaseID.String()] = []*rentalDomain.RentPayment{} // Empty payments

	// Execute
	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"billingMonth": "2025-10",
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	// Assert - should now succeed using lease data as fallback
	require.NoError(t, err)
	require.NotNil(t, data)
	assert.Equal(t, int64(200000), data["amountPaid"])
	assert.Equal(t, "XOF", data["currency"])
}

func TestLeaseReceiptAssembler_AssembleData_NilRenterID(t *testing.T) {
	// Setup
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Test Property",
		City:          "Dakar",
	}

	dueDate := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		DueDate:       dueDate,
		Status:        rentalDomain.PaymentStatusPaid,
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      nil, // No renter assigned
		MonthlyRent:   sharedDomain.Money{Amount: 200000, Currency: "XOF"},
	}

	// Add to repositories
	repos.leases[leaseID.String()] = lease
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment

	// Execute
	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"paymentID": paymentID.String(),
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	// Assert - should succeed but with N/A customer name
	require.NoError(t, err)
	customer := data["customer"].(map[string]interface{})
	assert.Equal(t, "N/A", customer["name"])
	assert.Equal(t, int64(200000), data["amountPaid"])
}

// Helper functions

func createLeaseReceiptTestAssembler(t ...testing.TB) *LeaseReceiptAssembler {
	var catalog *financialServices.PaymentMethodCatalog
	if len(t) > 0 {
		c, err := financialServices.NewPaymentMethodCatalog()
		require.NoError(t[0], err)
		catalog = c
	} else {
		// Fallback for callers that don't provide testing.TB — catalog may be nil.
		// formatPaymentMethod will fall through to raw-code for nil catalog.
		c, _ := financialServices.NewPaymentMethodCatalog()
		catalog = c
	}
	return NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)
}

type leaseReceiptTestRepos struct {
	leases          map[string]*rentalDomain.Lease
	renters         map[string]*rentalDomain.Renter
	properties      map[string]*propertyDomain.Property
	payments        map[string]*rentalDomain.RentPayment
	paymentsByLease map[string][]*rentalDomain.RentPayment
}

func createLeaseReceiptTestAssemblerWithRepos(t ...testing.TB) (*LeaseReceiptAssembler, *leaseReceiptTestRepos) {
	repos := &leaseReceiptTestRepos{
		leases:          make(map[string]*rentalDomain.Lease),
		renters:         make(map[string]*rentalDomain.Renter),
		properties:      make(map[string]*propertyDomain.Property),
		payments:        make(map[string]*rentalDomain.RentPayment),
		paymentsByLease: make(map[string][]*rentalDomain.RentPayment),
	}

	var catalog *financialServices.PaymentMethodCatalog
	if len(t) > 0 {
		c, err := financialServices.NewPaymentMethodCatalog()
		require.NoError(t[0], err)
		catalog = c
	} else {
		c, _ := financialServices.NewPaymentMethodCatalog()
		catalog = c
	}

	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: repos.leases},
		&leaseReceiptMockRenterRepo{renters: repos.renters},
		&leaseReceiptMockPropertyRepo{properties: repos.properties},
		&leaseReceiptMockPaymentRepo{payments: repos.payments, byLease: repos.paymentsByLease},
		&leaseReceiptMockLogger{},
		catalog,
	)

	return assembler, repos
}

// ---------------------------------------------------------------------------
// Cheque-specific assembler tests
// ---------------------------------------------------------------------------

func TestLeaseReceiptAssembler_BuildTemplateData_ChequePayment(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Appartement Centre-Ville",
		City:          "Abidjan",
		PropertyType:  propertyDomain.PropertyTypeApartment,
	}

	paymentMethod := "check"
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		DueDate:       time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Status:        rentalDomain.PaymentStatusPaid,
		PaymentMethod: &paymentMethod,
	}
	// Store cheque details in metadata
	require.NoError(t, payment.SetChequeDetails("BNI", "0073141", nil))

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
	}

	repos.leases[leaseID.String()] = lease
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment

	ref := services.EntityRef{EntityType: "lease", EntityID: leaseID}
	options := map[string]interface{}{"paymentID": paymentID.String()}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)
	require.NoError(t, err)

	assert.True(t, data["isChequePayment"].(bool), "isChequePayment should be true for check payment method")
	assert.Equal(t, "BNI", data["chequeBank"], "chequeBank should be populated from payment metadata")
	assert.Equal(t, "0073141", data["chequeNumber"], "chequeNumber should be populated from payment metadata")
	assert.Equal(t, "Chèque", data["paymentMethod"], "paymentMethod should be translated to French")
}

func TestLeaseReceiptAssembler_BuildTemplateData_CashPayment_NoChequeFields(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Studio",
		City:          "Abidjan",
		PropertyType:  propertyDomain.PropertyTypeApartment,
	}

	paymentMethod := "cash"
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		DueDate:       time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Status:        rentalDomain.PaymentStatusPaid,
		PaymentMethod: &paymentMethod,
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 150000, Currency: "XOF"},
	}

	repos.leases[leaseID.String()] = lease
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment

	ref := services.EntityRef{EntityType: "lease", EntityID: leaseID}
	options := map[string]interface{}{"paymentID": paymentID.String()}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)
	require.NoError(t, err)

	assert.False(t, data["isChequePayment"].(bool), "isChequePayment should be false for cash payment")
	assert.Equal(t, "", data["chequeBank"], "chequeBank should be empty for cash payment")
	assert.Equal(t, "", data["chequeNumber"], "chequeNumber should be empty for cash payment")
}

// ---------------------------------------------------------------------------
// Receipt should show amount_paid, not amount_due
// ---------------------------------------------------------------------------

func TestLeaseReceiptAssembler_PartialPayment_AmountPaidVsAmountDue(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	firstName := "Amadou"
	lastName := "Ba"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName,
		LastName:      &lastName,
		Email:         "amadou.ba@example.com",
		Phone:         "+225070000001",
		RenterType:    rentalDomain.RenterTypeIndividual,
	}

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Appartement Cocody",
		City:          "Abidjan",
		Neighborhood:  "Cocody",
		PropertyType:  propertyDomain.PropertyTypeApartment,
	}

	// KEY: amount_due = 200,000 but amount_paid = 100 (partial payment)
	dueDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)
	cashMethod := "cash"
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 100, Currency: "XOF"},
		DueDate:       dueDate,
		PaidDate:      &paidDate,
		Status:        rentalDomain.PaymentStatusPartial,
		PaymentMethod: &cashMethod,
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 200000, Currency: "XOF"},
	}

	repos.leases[leaseID.String()] = lease
	repos.renters[renterID.String()] = renter
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment

	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"paymentID": paymentID.String(),
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)
	require.NoError(t, err)

	// amountPaid should be 100 (what was actually paid), NOT 200,000 (what was due)
	amountPaid := data["amountPaid"].(int64)
	assert.Equal(t, int64(100), amountPaid,
		"receipt amountPaid should reflect amount_paid (100), not amount_due (200,000)")

	// totalAmount and billingAmount show the BILLED amount (what's owed for the period),
	// not the paid amount. The receipt breakdown (rent + charges = totalAmount) must be consistent.
	totalAmount := data["totalAmount"].(int64)
	assert.Equal(t, int64(200000), totalAmount,
		"totalAmount should be amount_due (200,000) — the full period bill")

	billingAmount := data["billingAmount"].(int64)
	assert.Equal(t, int64(200000), billingAmount,
		"billingAmount should be amount_due (200,000)")

	// Remaining balance
	remainingBalance := data["remainingBalance"].(int64)
	assert.Equal(t, int64(199900), remainingBalance,
		"remainingBalance should be amount_due (200,000) - amount_paid (100) = 199,900")
}

// TestLeaseReceiptAssembler_Bug448_PartialPaymentWithFees reproduces bug #448:
// a partial payment of 3,000 on a 360,000 lease (350k rent + 10k fees) should show
// the full invoice breakdown (350k + 10k = 360k) with "Montant total réglé" = 3,000.
func TestLeaseReceiptAssembler_PartialPayment_WithRecurringFees(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	firstName := "Jean"
	lastName := "Kouame"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName,
		LastName:      &lastName,
		Email:         "jean.kouame@example.com",
		Phone:         "+225070000002",
		RenterType:    rentalDomain.RenterTypeIndividual,
	}

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Villa Cocody",
		City:          "Abidjan",
		Neighborhood:  "Cocody",
		PropertyType:  propertyDomain.PropertyTypeHouse,
	}

	// Lease: 350,000 base rent + 10,000 maintenance fee = 360,000 total
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 350000, Currency: "XOF"},
		RentalConditions: rentalDomain.RentalConditions{
			Fees: rentalDomain.RentalFees{
				RecurringFees: []rentalDomain.RentalFee{
					{
						Name:      "Maintenance",
						Amount:    sharedDomain.Money{Amount: 10000, Currency: "XOF"},
						FeeType:   rentalDomain.FeeTypeRecurring,
						Frequency: rentalDomain.RecurringFrequencyMonthly,
					},
				},
			},
		},
	}

	// Partial payment: 3,000 of 360,000
	dueDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)
	waveMethod := "wave"
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 360000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 3000, Currency: "XOF"},
		DueDate:       dueDate,
		PaidDate:      &paidDate,
		Status:        rentalDomain.PaymentStatusPartial,
		PaymentMethod: &waveMethod,
	}

	repos.leases[leaseID.String()] = lease
	repos.renters[renterID.String()] = renter
	repos.properties[propertyID.String()] = property
	repos.payments[paymentID.String()] = payment

	ref := services.EntityRef{
		EntityType: "lease",
		EntityID:   leaseID,
	}
	options := map[string]interface{}{
		"paymentID": paymentID.String(),
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)
	require.NoError(t, err)

	// amountPaid = what was actually paid (3,000)
	assert.Equal(t, int64(3000), data["amountPaid"].(int64),
		"amountPaid should be 3,000 (what the renter paid)")

	// billingAmount = full period amount (360,000)
	assert.Equal(t, int64(360000), data["billingAmount"].(int64),
		"billingAmount (Montant appel) should be 360,000, not 3,000")

	// monthlyRent = base rent only (350,000) — NOT paid amount minus fees
	assert.Equal(t, int64(350000), data["monthlyRent"].(int64),
		"monthlyRent (Loyer mensuel) should be 350,000, not derived from amountPaid")

	// charges = recurring fees (10,000)
	assert.Equal(t, int64(10000), data["charges"].(int64),
		"charges should be 10,000")

	// totalAmount = full period bill (360,000)
	assert.Equal(t, int64(360000), data["totalAmount"].(int64),
		"totalAmount (Total in LOYER table) should be 360,000, not 3,000")

	// Line items: rent line = 350,000, charges line = 10,000
	items := data["items"].([]map[string]interface{})
	require.Len(t, items, 2, "should have rent line + charges line")
	assert.Equal(t, int64(350000), items[0]["amount"].(int64),
		"rent line should be base rent (350,000), not amountPaid (3,000)")
	assert.Equal(t, int64(10000), items[1]["amount"].(int64),
		"charges line should be 10,000")

	// remainingBalance = 360,000 - 3,000 = 357,000
	assert.Equal(t, int64(357000), data["remainingBalance"].(int64),
		"remainingBalance should be 357,000")

	// totalAmountWords should reflect amountPaid (what was actually paid), not amountDue
	assert.Equal(t, "trois mille", data["totalAmountWords"].(string),
		"totalAmountWords should say 'trois mille' (3,000 paid)")

	// No overpayment
	assert.Equal(t, int64(0), data["overpaymentAmount"].(int64))
	assert.Equal(t, false, data["hasOverpayment"].(bool))
}

// TestLeaseReceiptAssembler_FullPayment_NoRemainingBalance verifies that a full payment
// shows zero remaining balance, zero overpayment, and correct breakdown.
func TestLeaseReceiptAssembler_FullPayment_NoRemainingBalance(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	firstName := "Awa"
	lastName := "Traore"
	repos.renters[renterID.String()] = &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName, LastName: &lastName,
		Email: "awa@example.com", Phone: "+225070000003",
		RenterType: rentalDomain.RenterTypeIndividual,
	}
	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Studio Plateau", City: "Abidjan", Neighborhood: "Plateau",
		PropertyType: propertyDomain.PropertyTypeApartment,
	}

	// Lease: 200,000 rent + 15,000 maintenance = 215,000
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID, RenterID: &renterID,
		MonthlyRent: sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		RentalConditions: rentalDomain.RentalConditions{
			Fees: rentalDomain.RentalFees{
				RecurringFees: []rentalDomain.RentalFee{
					{Name: "Maintenance", Amount: sharedDomain.Money{Amount: 15000, Currency: "XOF"},
						FeeType: rentalDomain.FeeTypeRecurring, Frequency: rentalDomain.RecurringFrequencyMonthly},
				},
			},
		},
	}

	dueDate := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)
	method := "bank_transfer"
	repos.payments[paymentID.String()] = &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 215000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 215000, Currency: "XOF"},
		DueDate:       dueDate, PaidDate: &paidDate,
		Status: rentalDomain.PaymentStatusPaid, PaymentMethod: &method,
	}

	data, err := assembler.AssembleData(ctx, services.EntityRef{EntityType: "lease", EntityID: leaseID},
		tenantID, map[string]interface{}{"paymentID": paymentID.String()})
	require.NoError(t, err)

	assert.Equal(t, int64(215000), data["amountPaid"].(int64))
	assert.Equal(t, int64(215000), data["totalAmount"].(int64))
	assert.Equal(t, int64(200000), data["monthlyRent"].(int64))
	assert.Equal(t, int64(15000), data["charges"].(int64))
	assert.Equal(t, int64(0), data["remainingBalance"].(int64))
	assert.Equal(t, false, data["hasRemainingBalance"].(bool))
	assert.Equal(t, int64(0), data["overpaymentAmount"].(int64))
	assert.Equal(t, false, data["hasOverpayment"].(bool))
}

// TestLeaseReceiptAssembler_Overpayment verifies that when a renter pays more than
// the amount due, the receipt shows the correct overpayment credit.
func TestLeaseReceiptAssembler_Overpayment(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	firstName := "Moussa"
	lastName := "Diallo"
	repos.renters[renterID.String()] = &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName, LastName: &lastName,
		Email: "moussa@example.com", Phone: "+225070000004",
		RenterType: rentalDomain.RenterTypeIndividual,
	}
	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Duplex Riviera", City: "Abidjan", Neighborhood: "Riviera",
		PropertyType: propertyDomain.PropertyTypeHouse,
	}

	// Lease: 300,000 rent, no recurring fees
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID, RenterID: &renterID,
		MonthlyRent: sharedDomain.Money{Amount: 300000, Currency: "XOF"},
	}

	// Overpayment: renter pays 350,000 on a 300,000 bill (50,000 excess)
	dueDate := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	method := "orange_money"
	repos.payments[paymentID.String()] = &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 350000, Currency: "XOF"},
		DueDate:       dueDate, PaidDate: &paidDate,
		Status: rentalDomain.PaymentStatusPaid, PaymentMethod: &method,
	}

	data, err := assembler.AssembleData(ctx, services.EntityRef{EntityType: "lease", EntityID: leaseID},
		tenantID, map[string]interface{}{"paymentID": paymentID.String()})
	require.NoError(t, err)

	// Invoice breakdown shows what was BILLED
	assert.Equal(t, int64(300000), data["totalAmount"].(int64), "totalAmount = amount due (300k)")
	assert.Equal(t, int64(300000), data["billingAmount"].(int64), "billingAmount = amount due (300k)")
	assert.Equal(t, int64(300000), data["monthlyRent"].(int64), "monthlyRent = base rent (300k)")
	assert.Equal(t, int64(300000), data["amountDue"].(int64))

	// Amount paid reflects the actual overpayment
	assert.Equal(t, int64(350000), data["amountPaid"].(int64), "amountPaid = 350k (what renter paid)")

	// No remaining balance — fully paid and then some
	assert.Equal(t, int64(0), data["remainingBalance"].(int64), "no remaining balance on overpayment")
	assert.Equal(t, false, data["hasRemainingBalance"].(bool))

	// Overpayment credit
	assert.Equal(t, int64(50000), data["overpaymentAmount"].(int64), "overpayment = 350k - 300k = 50k")
	assert.Equal(t, true, data["hasOverpayment"].(bool))

	// Only 1 line item (rent, no fees)
	items := data["items"].([]map[string]interface{})
	assert.Len(t, items, 1)
	assert.Equal(t, int64(300000), items[0]["amount"].(int64))
}

// TestLeaseReceiptAssembler_Overpayment_WithFees verifies overpayment on a lease
// with recurring fees — the breakdown should still show the correct base rent and fees.
func TestLeaseReceiptAssembler_Overpayment_WithFees(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	firstName := "Fatou"
	lastName := "Sow"
	repos.renters[renterID.String()] = &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName, LastName: &lastName,
		Email: "fatou@example.com", Phone: "+225070000005",
		RenterType: rentalDomain.RenterTypeIndividual,
	}
	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Apt Marcory", City: "Abidjan", Neighborhood: "Marcory",
		PropertyType: propertyDomain.PropertyTypeApartment,
	}

	// Lease: 250,000 rent + 25,000 gardening = 275,000 total
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID, RenterID: &renterID,
		MonthlyRent: sharedDomain.Money{Amount: 250000, Currency: "XOF"},
		RentalConditions: rentalDomain.RentalConditions{
			Fees: rentalDomain.RentalFees{
				RecurringFees: []rentalDomain.RentalFee{
					{Name: "Gardening", Amount: sharedDomain.Money{Amount: 25000, Currency: "XOF"},
						FeeType: rentalDomain.FeeTypeRecurring, Frequency: rentalDomain.RecurringFrequencyMonthly},
				},
			},
		},
	}

	// Overpayment: 300,000 on a 275,000 bill (25,000 excess)
	dueDate := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	method := "wave"
	repos.payments[paymentID.String()] = &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 275000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		DueDate:       dueDate, PaidDate: &paidDate,
		Status: rentalDomain.PaymentStatusPaid, PaymentMethod: &method,
	}

	data, err := assembler.AssembleData(ctx, services.EntityRef{EntityType: "lease", EntityID: leaseID},
		tenantID, map[string]interface{}{"paymentID": paymentID.String()})
	require.NoError(t, err)

	// Invoice breakdown shows full billed amounts
	assert.Equal(t, int64(275000), data["totalAmount"].(int64), "totalAmount = 275k (full bill)")
	assert.Equal(t, int64(250000), data["monthlyRent"].(int64), "base rent = 250k")
	assert.Equal(t, int64(25000), data["charges"].(int64), "charges = 25k")

	// Paid amount
	assert.Equal(t, int64(300000), data["amountPaid"].(int64), "paid 300k")

	// Line items: rent 250k + gardening 25k
	items := data["items"].([]map[string]interface{})
	require.Len(t, items, 2)
	assert.Equal(t, int64(250000), items[0]["amount"].(int64), "rent line = 250k")
	assert.Equal(t, int64(25000), items[1]["amount"].(int64), "charges line = 25k")

	// Overpayment
	assert.Equal(t, int64(0), data["remainingBalance"].(int64))
	assert.Equal(t, int64(25000), data["overpaymentAmount"].(int64), "overpayment = 300k - 275k = 25k")
	assert.Equal(t, true, data["hasOverpayment"].(bool))
}

// TestLeaseReceiptAssembler_ExactPayment_NoOverpayment verifies that paying exactly
// the amount due produces zero remaining and zero overpayment.
func TestLeaseReceiptAssembler_ExactPayment_NoOverpayment(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	firstName := "Ibrahim"
	lastName := "Kone"
	repos.renters[renterID.String()] = &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &firstName, LastName: &lastName,
		Email: "ibrahim@example.com", Phone: "+225070000006",
		RenterType: rentalDomain.RenterTypeIndividual,
	}
	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Villa Yopougon", City: "Abidjan",
		PropertyType: propertyDomain.PropertyTypeHouse,
	}

	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID, RenterID: &renterID,
		MonthlyRent: sharedDomain.Money{Amount: 150000, Currency: "XOF"},
	}

	dueDate := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	method := "cash"
	repos.payments[paymentID.String()] = &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		DueDate:       dueDate, PaidDate: &paidDate,
		Status: rentalDomain.PaymentStatusPaid, PaymentMethod: &method,
	}

	data, err := assembler.AssembleData(ctx, services.EntityRef{EntityType: "lease", EntityID: leaseID},
		tenantID, map[string]interface{}{"paymentID": paymentID.String()})
	require.NoError(t, err)

	assert.Equal(t, int64(150000), data["amountPaid"].(int64))
	assert.Equal(t, int64(150000), data["totalAmount"].(int64))
	assert.Equal(t, int64(0), data["remainingBalance"].(int64))
	assert.Equal(t, false, data["hasRemainingBalance"].(bool))
	assert.Equal(t, int64(0), data["overpaymentAmount"].(int64))
	assert.Equal(t, false, data["hasOverpayment"].(bool))
}

// ---------------------------------------------------------------------------
// Phase 1D: formatPaymentMethod catalog-backed tests
//
// These tests exercise the assembler's formatPaymentMethod method directly
// using a real PaymentMethodCatalog loaded from the embedded YAML. They
// verify that:
//   - Catalog-known codes resolve to their localised labels.
//   - Unknown/legacy codes fall through to the raw code value (graceful).
//   - The empty-code sentinel returns "N/A".
//   - The default language (when lang is empty) is French.
// ---------------------------------------------------------------------------

// TestReceiptAssembler_FormatsKnownMethod_French verifies bank_transfer resolves
// to "Virement Bancaire" when the language is French.
func TestReceiptAssembler_FormatsKnownMethod_French(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)

	result := assembler.formatPaymentMethod("bank_transfer", "fr")
	assert.Equal(t, "Virement Bancaire", result)
}

// TestReceiptAssembler_FormatsBankDeposit_French verifies bank_deposit (new in Phase 1)
// resolves to "Versement Bancaire" in French.
func TestReceiptAssembler_FormatsBankDeposit_French(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)

	result := assembler.formatPaymentMethod("bank_deposit", "fr")
	assert.Equal(t, "Versement Bancaire", result)
}

// TestReceiptAssembler_FormatsBankDeposit_English verifies bank_deposit resolves
// to "Bank Deposit" when the language is English.
func TestReceiptAssembler_FormatsBankDeposit_English(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)

	result := assembler.formatPaymentMethod("bank_deposit", "en")
	assert.Equal(t, "Bank Deposit", result)
}

// TestReceiptAssembler_FormatsMoovMoney_BothLocales verifies moov_money (new in Phase 1)
// returns "Moov Money" in both French and English (brand name, identical across locales).
func TestReceiptAssembler_FormatsMoovMoney_BothLocales(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)

	assert.Equal(t, "Moov Money", assembler.formatPaymentMethod("moov_money", "fr"))
	assert.Equal(t, "Moov Money", assembler.formatPaymentMethod("moov_money", "en"))
}

// TestReceiptAssembler_UnknownCode_FallsBackToRawValue verifies that a code not
// present in the catalog (e.g. a legacy code) is returned as-is rather than panicking.
func TestReceiptAssembler_UnknownCode_FallsBackToRawValue(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)

	result := assembler.formatPaymentMethod("widget_money", "fr")
	assert.Equal(t, "widget_money", result)
}

// TestReceiptAssembler_EmptyCode_ReturnsNA verifies that an empty code string
// returns the sentinel "N/A" value.
func TestReceiptAssembler_EmptyCode_ReturnsNA(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: make(map[string]*rentalDomain.Lease)},
		&leaseReceiptMockRenterRepo{renters: make(map[string]*rentalDomain.Renter)},
		&leaseReceiptMockPropertyRepo{properties: make(map[string]*propertyDomain.Property)},
		&leaseReceiptMockPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment), byLease: make(map[string][]*rentalDomain.RentPayment)},
		&leaseReceiptMockLogger{},
		catalog,
	)

	result := assembler.formatPaymentMethod("", "fr")
	assert.Equal(t, "N/A", result)
}

// TestReceiptAssembler_NoLocalization_DefaultsToFrench verifies that when the
// caller passes lang="" (tenant has no PrimaryLanguage configured), the receipt
// assembler falls back to French — preserving the pre-catalog behaviour for
// tenants that have not yet configured their localization settings.
// This tests the call-site defaulting logic in buildTemplateData, not inside
// formatPaymentMethod itself.
func TestReceiptAssembler_NoLocalization_DefaultsToFrench(t *testing.T) {
	catalog := newTestCatalog(t)
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	// Override with catalog-backed assembler
	assembler = NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: repos.leases},
		&leaseReceiptMockRenterRepo{renters: repos.renters},
		&leaseReceiptMockPropertyRepo{properties: repos.properties},
		&leaseReceiptMockPaymentRepo{payments: repos.payments, byLease: repos.paymentsByLease},
		&leaseReceiptMockLogger{},
		catalog,
	)

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Test Property",
		City:          "Abidjan",
		PropertyType:  propertyDomain.PropertyTypeApartment,
	}
	method := "bank_transfer"
	repos.payments[paymentID.String()] = &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		DueDate:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Status:        rentalDomain.PaymentStatusPaid,
		PaymentMethod: &method,
	}
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
	}

	// No "language" key in options → defaults to "fr" inside buildTemplateData.
	data, err := assembler.AssembleData(ctx,
		services.EntityRef{EntityType: "lease", EntityID: leaseID},
		tenantID,
		map[string]interface{}{"paymentID": paymentID.String()},
	)
	require.NoError(t, err)
	// French label expected because lang defaulted to "fr".
	assert.Equal(t, "Virement Bancaire", data["paymentMethod"])
}

// TestReceiptAssembler_UsesLanguageOption_End2End verifies that when the
// caller passes options["language"] = "en", the rendered paymentMethod
// label uses the English catalog label. This is the option-key contract
// that the document generation service relies on (Phase 1I — the rename
// from "lang" to "language" so the existing convention used by
// document_generation_service.go:1147 actually flows through).
func TestReceiptAssembler_UsesLanguageOption_End2End(t *testing.T) {
	ctx := context.Background()
	catalog := newTestCatalog(t)
	repos := struct {
		leases          map[string]*rentalDomain.Lease
		renters         map[string]*rentalDomain.Renter
		properties      map[string]*propertyDomain.Property
		payments        map[string]*rentalDomain.RentPayment
		paymentsByLease map[string][]*rentalDomain.RentPayment
	}{
		leases:          make(map[string]*rentalDomain.Lease),
		renters:         make(map[string]*rentalDomain.Renter),
		properties:      make(map[string]*propertyDomain.Property),
		payments:        make(map[string]*rentalDomain.RentPayment),
		paymentsByLease: make(map[string][]*rentalDomain.RentPayment),
	}
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	method := "bank_deposit"

	assembler := NewLeaseReceiptAssembler(
		&leaseReceiptMockLeaseRepo{leases: repos.leases},
		&leaseReceiptMockRenterRepo{renters: repos.renters},
		&leaseReceiptMockPropertyRepo{properties: repos.properties},
		&leaseReceiptMockPaymentRepo{payments: repos.payments, byLease: repos.paymentsByLease},
		&leaseReceiptMockLogger{},
		catalog,
	)

	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Test Property",
		City:          "Abidjan",
		PropertyType:  propertyDomain.PropertyTypeApartment,
	}
	repos.payments[paymentID.String()] = &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(paymentID, tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		DueDate:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Status:        rentalDomain.PaymentStatusPaid,
		PaymentMethod: &method,
	}
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
	}

	data, err := assembler.AssembleData(ctx,
		services.EntityRef{EntityType: "lease", EntityID: leaseID},
		tenantID,
		map[string]interface{}{
			"paymentID": paymentID.String(),
			"language":  "en",
		},
	)
	require.NoError(t, err)
	assert.Equal(t, "Bank Deposit", data["paymentMethod"],
		"language=en option must produce the English catalog label")
}

// ---------------------------------------------------------------------------
// IF-11 G9 — invoice-mode receipts sourced from the invoice, not lease template
// ---------------------------------------------------------------------------

// stubInvoiceReceiptReader is a test double for the IF-11 G9 invoice-native
// receipt source.
type stubInvoiceReceiptReader struct {
	byMonth   *rentalDomain.RentPayment
	byID      *rentalDomain.RentPayment
	monthCall bool
	idCall    bool
}

func (s *stubInvoiceReceiptReader) SyntheticPaymentByInvoiceID(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	s.idCall = true
	return s.byID, nil
}

func (s *stubInvoiceReceiptReader) SyntheticPaymentByLeaseMonth(_ context.Context, _, _ sharedDomain.ID, _ time.Time) (*rentalDomain.RentPayment, error) {
	s.monthCall = true
	return s.byMonth, nil
}

// An invoice-mode lease with billingMonth uses the invoice figures (real
// billed/paid), not the lease-template fallback.
func TestLeaseReceiptAssembler_InvoiceMode_BillingMonth_UsesInvoice(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Test Property",
		City:          "Dakar",
	}
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		BillingMode:   rentalDomain.BillingModeInvoice,
	}
	repos.paymentsByLease[leaseID.String()] = []*rentalDomain.RentPayment{} // no rent_payments

	// The invoice shows a partial payment (150k of 200k) — distinct from the
	// lease-template fallback (which would report 200k fully paid).
	stub := &stubInvoiceReceiptReader{byMonth: &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		LeaseID:         leaseID,
		AmountDue:       sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		DueDate:         time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC),
		Status:          rentalDomain.PaymentStatusPartial,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared,
	}}
	assembler.WithInvoiceReceiptReader(stub)

	data, err := assembler.AssembleData(ctx, services.EntityRef{EntityType: "lease", EntityID: leaseID}, tenantID, map[string]interface{}{
		"billingMonth": "2025-10",
	})

	require.NoError(t, err)
	assert.True(t, stub.monthCall, "invoice reader should be used for an invoice-mode lease")
	assert.Equal(t, int64(150000), data["amountPaid"], "amountPaid must come from the invoice, not the lease template")
	assert.Equal(t, int64(50000), data["remainingBalance"], "remaining balance reflects the real invoice outstanding")
}

// A schedule-mode lease ignores the invoice reader (keeps the rent_payments path).
func TestLeaseReceiptAssembler_ScheduleMode_BillingMonth_IgnoresInvoiceReader(t *testing.T) {
	assembler, repos := createLeaseReceiptTestAssemblerWithRepos()
	ctx := context.Background()

	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	repos.properties[propertyID.String()] = &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Test Property",
		City:          "Dakar",
	}
	repos.leases[leaseID.String()] = &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		MonthlyRent:   sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		BillingMode:   rentalDomain.BillingModeSchedule,
	}
	repos.paymentsByLease[leaseID.String()] = []*rentalDomain.RentPayment{}

	stub := &stubInvoiceReceiptReader{}
	assembler.WithInvoiceReceiptReader(stub)

	data, err := assembler.AssembleData(ctx, services.EntityRef{EntityType: "lease", EntityID: leaseID}, tenantID, map[string]interface{}{
		"billingMonth": "2025-10",
	})

	require.NoError(t, err)
	assert.False(t, stub.monthCall, "invoice reader must not be used for a schedule-mode lease")
	assert.Equal(t, int64(200000), data["amountPaid"], "schedule-mode falls back to lease template")
}
