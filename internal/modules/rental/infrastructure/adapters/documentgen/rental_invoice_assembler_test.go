package documentgen

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// rentalInvoiceMockOwnerRepo implements ownerDomain.OwnerRepository for rental invoice tests
type rentalInvoiceMockOwnerRepo struct {
	owners map[string]*ownerDomain.Owner
}

func (m *rentalInvoiceMockOwnerRepo) GetByID(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.Owner, error) {
	owner, ok := m.owners[ownerID.String()]
	if !ok {
		return nil, nil
	}
	return owner, nil
}

func (m *rentalInvoiceMockOwnerRepo) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) LinkUserByEmail(ctx context.Context, tenantID, userID sharedDomain.ID, email string) (int, error) {
	return 0, nil
}
func (m *rentalInvoiceMockOwnerRepo) GetByUserID(ctx context.Context, tenantID, userID sharedDomain.ID) (*ownerDomain.Owner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetByEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetByPhone(ctx context.Context, tenantID sharedDomain.ID, phone string) (*ownerDomain.Owner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetByEmailOrOriginalEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetByOwnerCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) OwnerCodeExists(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (bool, error) {
	return false, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) Delete(ctx context.Context, tenantID, ownerID sharedDomain.ID) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) List(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) UpdateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) DeleteBankAccount(ctx context.Context, tenantID, accountID sharedDomain.ID) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetBankAccounts(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID sharedDomain.ID) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) UpdatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID sharedDomain.ID) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.PropertyOwner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetOwnersByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]ownerDomain.Owner, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) CreateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) UpdateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) DeleteInsurance(ctx context.Context, tenantID, insuranceID sharedDomain.ID) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetInsurances(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.Insurance, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetExpiringInsurances(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Insurance, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) UpdateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) DeleteDocument(ctx context.Context, tenantID, documentID sharedDomain.ID) error {
	return fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetDocuments(ctx context.Context, tenantID, ownerID sharedDomain.ID, documentType string) ([]ownerDomain.Document, error) {
	return nil, fmt.Errorf("not implemented")
}
func (m *rentalInvoiceMockOwnerRepo) GetExpiringDocuments(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Document, error) {
	return nil, fmt.Errorf("not implemented")
}

// Helper functions to create test data

func createTestLease() *rentalDomain.Lease {
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	return &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		LeaseNumber:   "LSE-20251001-ABC123",
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent: sharedDomain.Money{
			Amount:   200000,
			Currency: "XOF",
		},
		SecurityDeposit: sharedDomain.Money{
			Amount:   400000,
			Currency: "XOF",
		},
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
	}
}

func createTestRenter() *rentalDomain.Renter {
	firstName := "Jean"
	lastName := "Dupont"
	renterCode := "R-12345"

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	return &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		RenterType:    rentalDomain.RenterTypeIndividual,
		FirstName:     &firstName,
		LastName:      &lastName,
		Email:         "jean.dupont@example.com",
		Phone:         "+225 07 12 34 56 78",
		RenterCode:    &renterCode,
	}
}

func createTestProperty() *propertyDomain.Property {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	return &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Title:         "Belle Villa",
		PropertyType:  propertyDomain.PropertyTypeHouse,
		City:          "Abidjan",
		Neighborhood:  "Cocody",
		OwnerID:       sharedDomain.NewID(),
		Address: sharedDomain.Address{
			Street: "Rue des Jardins",
		},
	}
}

func createTestOwner() *ownerDomain.Owner {
	ownerCode := "P-98765"

	return &ownerDomain.Owner{
		ID:        sharedDomain.NewID(),
		FirstName: "Marie",
		LastName:  "Martin",
		Email:     "marie.martin@example.com",
		OwnerCode: &ownerCode,
	}
}

// rentalInvoiceMockCountryReader is a stub TenantCountryReader for tests.
type rentalInvoiceMockCountryReader struct{ country string }

func (m *rentalInvoiceMockCountryReader) GetCountry(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	return m.country, nil
}

// Test cases

func TestRentalInvoiceAssembler_SupportedEntityType(t *testing.T) {
	assembler := NewRentalInvoiceAssembler(
		nil, nil, nil, nil, nil,
		&leaseReceiptMockLogger{},
	)
	assert.Equal(t, "rental_invoice", assembler.SupportedEntityType())
}

func TestRentalInvoiceAssembler_SupportedDocumentTypes(t *testing.T) {
	assembler := NewRentalInvoiceAssembler(
		nil, nil, nil, nil, nil,
		&leaseReceiptMockLogger{},
	)
	types := assembler.SupportedDocumentTypes()
	// The avis is now generated as a rent_notice; TypeInvoice is kept for
	// backward compatibility with existing invoice-typed avis documents.
	require.Len(t, types, 2)
	assert.Equal(t, domain.TypeRentNotice, types[0])
	assert.Equal(t, domain.TypeInvoice, types[1])
}

func TestRentalInvoiceAssembler_AssembleData_HappyPath(t *testing.T) {
	lease := createTestLease()
	renter := createTestRenter()
	property := createTestProperty()
	owner := createTestOwner()

	// Wire entities together: property keyed by lease.PropertyID, owner keyed by property.OwnerID
	leaseRepo := &leaseReceiptMockLeaseRepo{
		leases: map[string]*rentalDomain.Lease{
			lease.ID.String(): lease,
		},
	}
	renterRepo := &leaseReceiptMockRenterRepo{
		renters: map[string]*rentalDomain.Renter{
			lease.RenterID.String(): renter,
		},
	}
	propertyRepo := &leaseReceiptMockPropertyRepo{
		properties: map[string]*propertyDomain.Property{
			lease.PropertyID.String(): property,
		},
	}
	ownerRepo := &rentalInvoiceMockOwnerRepo{
		owners: map[string]*ownerDomain.Owner{
			property.OwnerID.String(): owner,
		},
	}
	paymentRepo := &leaseReceiptMockPaymentRepo{
		payments: map[string]*rentalDomain.RentPayment{},
		byLease:  map[string][]*rentalDomain.RentPayment{},
	}

	assembler := NewRentalInvoiceAssembler(
		leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo,
		&leaseReceiptMockLogger{},
	)
	// Côte d'Ivoire tenant → civil DD/MM/YYYY dates.
	assembler.SetTenantCountryReader(&rentalInvoiceMockCountryReader{country: "CI"})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "rental_invoice",
		EntityID:   lease.ID,
	}
	options := map[string]interface{}{
		"billingMonth": "2025-10",
	}

	data, err := assembler.AssembleData(ctx, ref, lease.TenantID, options)

	require.NoError(t, err)
	require.NotNil(t, data)

	// Check core fields
	assert.Equal(t, "", data["invoiceNumber"])
	assert.Equal(t, "Octobre 2025", data["period"])
	assert.Equal(t, "01/10/2025", data["invoiceDate"])
	assert.Equal(t, "05/10/2025", data["dueDate"])
	assert.Equal(t, "XOF", data["currency"])

	// Check tenant data (renter info for template compatibility)
	tenant := data["tenant"].(map[string]interface{})
	assert.Equal(t, "Jean Dupont", tenant["name"])
	assert.Equal(t, "+225 07 12 34 56 78", tenant["phone"])

	// Check property data
	prop := data["property"].(map[string]interface{})
	assert.Contains(t, prop["address"], "Cocody")
	assert.Equal(t, "Abidjan", prop["city"])

	// Check items (should have only current month)
	items := data["items"].([]map[string]interface{})
	require.Len(t, items, 1)
	assert.Contains(t, items[0]["label"], "Loyer Octobre 2025")
	assert.Equal(t, int64(200000), items[0]["rent"])
	assert.Equal(t, int64(200000), items[0]["total"])

	// Check totals
	assert.Equal(t, int64(200000), data["totalRent"])
	assert.Equal(t, int64(0), data["totalCharges"])
	assert.Equal(t, int64(0), data["totalPenalties"])
	assert.Equal(t, int64(200000), data["total"])
	assert.Equal(t, int64(200000), data["subtotal"])

	// No credit reader wired → no credit line.
	assert.Equal(t, false, data["hasCreditBalance"])
	assert.Equal(t, int64(0), data["creditBalance"])
}

type rentalInvoiceMockCreditReader struct{ balance int64 }

func (m *rentalInvoiceMockCreditReader) CreditBalanceForClient(_ context.Context, _, _ sharedDomain.ID) (int64, error) {
	return m.balance, nil
}

// #494: a renter holding standing credit → the avis data carries the
// "Credit carried forward" amount + net-to-pay (total − credit).
func TestRentalInvoiceAssembler_AssembleData_CreditCarriedForward(t *testing.T) {
	lease := createTestLease()
	renter := createTestRenter()
	property := createTestProperty()
	owner := createTestOwner()

	leaseRepo := &leaseReceiptMockLeaseRepo{leases: map[string]*rentalDomain.Lease{lease.ID.String(): lease}}
	renterRepo := &leaseReceiptMockRenterRepo{renters: map[string]*rentalDomain.Renter{lease.RenterID.String(): renter}}
	propertyRepo := &leaseReceiptMockPropertyRepo{properties: map[string]*propertyDomain.Property{lease.PropertyID.String(): property}}
	ownerRepo := &rentalInvoiceMockOwnerRepo{owners: map[string]*ownerDomain.Owner{property.OwnerID.String(): owner}}
	paymentRepo := &leaseReceiptMockPaymentRepo{payments: map[string]*rentalDomain.RentPayment{}, byLease: map[string][]*rentalDomain.RentPayment{}}

	assembler := NewRentalInvoiceAssembler(leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo, &leaseReceiptMockLogger{})
	assembler.SetRenterCreditBalanceReader(&rentalInvoiceMockCreditReader{balance: 50000})

	// currentPaid = 80k already settled on this invoice (cash + applied credit).
	data, err := assembler.AssembleData(context.Background(),
		services.EntityRef{EntityType: "rental_invoice", EntityID: lease.ID}, lease.TenantID,
		map[string]interface{}{"billingMonth": "2025-10", "currentPaid": int64(80000)})
	require.NoError(t, err)

	assert.Equal(t, int64(200000), data["total"])
	// Standing credit balance = informational "carried forward" line.
	assert.Equal(t, true, data["hasCreditBalance"])
	assert.Equal(t, int64(50000), data["creditBalance"])
	// Net to pay = gross total − amount already settled on this invoice.
	assert.Equal(t, true, data["hasCurrentPaid"])
	assert.Equal(t, int64(80000), data["currentPaid"])
	assert.Equal(t, int64(120000), data["netTotalDue"], "net = total − currentPaid")
}

// TestRentalInvoiceAssembler_CountryDrivenDateFormat asserts invoice/due/lease
// dates render in the tenant's civil format: US → MM/DD/YYYY, and ISO
// (YYYY-MM-DD) when no country reader is wired (the safe platform fallback).
func TestRentalInvoiceAssembler_CountryDrivenDateFormat(t *testing.T) {
	newAssembler := func() (*RentalInvoiceAssembler, *rentalDomain.Lease) {
		lease := createTestLease()
		renter := createTestRenter()
		property := createTestProperty()
		owner := createTestOwner()

		leaseRepo := &leaseReceiptMockLeaseRepo{
			leases: map[string]*rentalDomain.Lease{lease.ID.String(): lease},
		}
		renterRepo := &leaseReceiptMockRenterRepo{
			renters: map[string]*rentalDomain.Renter{lease.RenterID.String(): renter},
		}
		propertyRepo := &leaseReceiptMockPropertyRepo{
			properties: map[string]*propertyDomain.Property{lease.PropertyID.String(): property},
		}
		ownerRepo := &rentalInvoiceMockOwnerRepo{
			owners: map[string]*ownerDomain.Owner{property.OwnerID.String(): owner},
		}
		paymentRepo := &leaseReceiptMockPaymentRepo{
			payments: map[string]*rentalDomain.RentPayment{},
			byLease:  map[string][]*rentalDomain.RentPayment{},
		}
		return NewRentalInvoiceAssembler(
			leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo,
			&leaseReceiptMockLogger{},
		), lease
	}

	ctx := context.Background()
	options := map[string]interface{}{"billingMonth": "2025-10"}

	t.Run("US tenant → MM/DD/YYYY", func(t *testing.T) {
		assembler, lease := newAssembler()
		assembler.SetTenantCountryReader(&rentalInvoiceMockCountryReader{country: "US"})
		ref := services.EntityRef{EntityType: "rental_invoice", EntityID: lease.ID}

		data, err := assembler.AssembleData(ctx, ref, lease.TenantID, options)

		require.NoError(t, err)
		assert.Equal(t, "10/01/2025", data["invoiceDate"])
		assert.Equal(t, "10/05/2025", data["dueDate"])
	})

	t.Run("no country reader → ISO YYYY-MM-DD fallback", func(t *testing.T) {
		assembler, lease := newAssembler()
		// No SetTenantCountryReader → nil → "" → ISO.
		ref := services.EntityRef{EntityType: "rental_invoice", EntityID: lease.ID}

		data, err := assembler.AssembleData(ctx, ref, lease.TenantID, options)

		require.NoError(t, err)
		assert.Equal(t, "2025-10-01", data["invoiceDate"])
		assert.Equal(t, "2025-10-05", data["dueDate"])
	})
}

func TestRentalInvoiceAssembler_AssembleData_WithArrears(t *testing.T) {
	lease := createTestLease()
	renter := createTestRenter()
	property := createTestProperty()
	owner := createTestOwner()

	overduePayments := []*rentalDomain.RentPayment{
		{
			AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), lease.TenantID, sharedDomain.NewID()),
			LeaseID:       lease.ID,
			AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
			DueDate:       time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
			Status:        rentalDomain.PaymentStatusOverdue,
		},
		{
			AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), lease.TenantID, sharedDomain.NewID()),
			LeaseID:       lease.ID,
			AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
			DueDate:       time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
			Status:        rentalDomain.PaymentStatusPending,
		},
		{
			AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), lease.TenantID, sharedDomain.NewID()),
			LeaseID:       lease.ID,
			AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
			DueDate:       time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC),
			Status:        rentalDomain.PaymentStatusOverdue,
		},
	}

	leaseRepo := &leaseReceiptMockLeaseRepo{
		leases: map[string]*rentalDomain.Lease{
			lease.ID.String(): lease,
		},
	}
	renterRepo := &leaseReceiptMockRenterRepo{
		renters: map[string]*rentalDomain.Renter{
			lease.RenterID.String(): renter,
		},
	}
	propertyRepo := &leaseReceiptMockPropertyRepo{
		properties: map[string]*propertyDomain.Property{
			lease.PropertyID.String(): property,
		},
	}
	ownerRepo := &rentalInvoiceMockOwnerRepo{
		owners: map[string]*ownerDomain.Owner{
			property.OwnerID.String(): owner,
		},
	}
	paymentRepo := &leaseReceiptMockPaymentRepo{
		payments: map[string]*rentalDomain.RentPayment{},
		byLease: map[string][]*rentalDomain.RentPayment{
			lease.ID.String(): overduePayments,
		},
	}

	assembler := NewRentalInvoiceAssembler(
		leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo,
		&leaseReceiptMockLogger{},
	)

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "rental_invoice",
		EntityID:   lease.ID,
	}
	options := map[string]interface{}{
		"billingMonth": "2025-10",
	}

	data, err := assembler.AssembleData(ctx, ref, lease.TenantID, options)

	require.NoError(t, err)
	require.NotNil(t, data)

	items := data["items"].([]map[string]interface{})
	require.Len(t, items, 2)

	// First item should be arrears
	arrearsItem := items[0]
	assert.Contains(t, arrearsItem["label"], "Impayes")
	assert.Equal(t, int64(600000), arrearsItem["rent"])

	// Second item should be current month
	currentItem := items[1]
	assert.Contains(t, currentItem["label"], "Loyer Octobre 2025")
	assert.Equal(t, int64(200000), currentItem["rent"])

	// Check totals
	assert.Equal(t, int64(800000), data["totalRent"])
	assert.Equal(t, int64(800000), data["total"])
	assert.Equal(t, int64(800000), data["subtotal"])
}

func TestRentalInvoiceAssembler_AssembleData_LeaseNotFound(t *testing.T) {
	leaseRepo := &leaseReceiptMockLeaseRepo{
		leases: map[string]*rentalDomain.Lease{},
	}

	assembler := NewRentalInvoiceAssembler(
		leaseRepo, nil, nil, nil, nil,
		&leaseReceiptMockLogger{},
	)

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "rental_invoice",
		EntityID:   sharedDomain.NewID(),
	}
	options := map[string]interface{}{
		"billingMonth": "2025-10",
	}

	data, err := assembler.AssembleData(ctx, ref, sharedDomain.NewID(), options)

	assert.Error(t, err)
	assert.Nil(t, data)
	assert.Contains(t, err.Error(), "failed to fetch lease")
}

func TestRentalInvoiceAssembler_AssembleData_DefaultsToCurrentMonth(t *testing.T) {
	lease := createTestLease()
	renter := createTestRenter()
	property := createTestProperty()
	owner := createTestOwner()

	// Wire entities together: property keyed by lease.PropertyID, owner keyed by property.OwnerID
	leaseRepo := &leaseReceiptMockLeaseRepo{
		leases: map[string]*rentalDomain.Lease{
			lease.ID.String(): lease,
		},
	}
	renterRepo := &leaseReceiptMockRenterRepo{
		renters: map[string]*rentalDomain.Renter{
			lease.RenterID.String(): renter,
		},
	}
	propertyRepo := &leaseReceiptMockPropertyRepo{
		properties: map[string]*propertyDomain.Property{
			lease.PropertyID.String(): property,
		},
	}
	ownerRepo := &rentalInvoiceMockOwnerRepo{
		owners: map[string]*ownerDomain.Owner{
			property.OwnerID.String(): owner,
		},
	}
	paymentRepo := &leaseReceiptMockPaymentRepo{
		payments: map[string]*rentalDomain.RentPayment{},
		byLease:  map[string][]*rentalDomain.RentPayment{},
	}

	assembler := NewRentalInvoiceAssembler(
		leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo,
		&leaseReceiptMockLogger{},
	)

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "rental_invoice",
		EntityID:   lease.ID,
	}
	options := map[string]interface{}{}

	data, err := assembler.AssembleData(ctx, ref, lease.TenantID, options)

	require.NoError(t, err)
	require.NotNil(t, data)

	// Should use current month
	currentMonth := time.Now()
	expectedPeriod := assembler.formatPeriod(currentMonth)
	assert.Equal(t, expectedPeriod, data["period"])
}

// fakeInvoiceArrearsReader stands in for the financial invoice-ledger arrears
// port (IF-7).
type fakeInvoiceArrearsReader struct {
	amount      int64
	first, last time.Time
	count       int
	called      bool
}

func (f *fakeInvoiceArrearsReader) ArrearsBefore(_ context.Context, _, _ sharedDomain.ID, _ time.Time) (int64, time.Time, time.Time, int, error) {
	f.called = true
	return f.amount, f.first, f.last, f.count, nil
}

// An invoice-mode lease sources its arrears line from the invoice ledger, not
// from rent_payments — even when rent_payments carries a (stale) figure.
func TestRentalInvoiceAssembler_AssembleData_InvoiceModeArrearsFromLedger(t *testing.T) {
	lease := createTestLease()
	lease.BillingMode = rentalDomain.BillingModeInvoice
	renter := createTestRenter()
	property := createTestProperty()
	owner := createTestOwner()

	// Stale rent_payments arrears that MUST be ignored for an invoice-mode lease.
	staleSchedule := []*rentalDomain.RentPayment{{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), lease.TenantID, sharedDomain.NewID()),
		LeaseID:       lease.ID,
		AmountDue:     sharedDomain.Money{Amount: 999999, Currency: "XOF"},
		DueDate:       time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		Status:        rentalDomain.PaymentStatusOverdue,
	}}

	leaseRepo := &leaseReceiptMockLeaseRepo{leases: map[string]*rentalDomain.Lease{lease.ID.String(): lease}}
	renterRepo := &leaseReceiptMockRenterRepo{renters: map[string]*rentalDomain.Renter{lease.RenterID.String(): renter}}
	propertyRepo := &leaseReceiptMockPropertyRepo{properties: map[string]*propertyDomain.Property{lease.PropertyID.String(): property}}
	ownerRepo := &rentalInvoiceMockOwnerRepo{owners: map[string]*ownerDomain.Owner{property.OwnerID.String(): owner}}
	paymentRepo := &leaseReceiptMockPaymentRepo{
		payments: map[string]*rentalDomain.RentPayment{},
		byLease:  map[string][]*rentalDomain.RentPayment{lease.ID.String(): staleSchedule},
	}

	assembler := NewRentalInvoiceAssembler(leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo, &leaseReceiptMockLogger{})
	reader := &fakeInvoiceArrearsReader{
		amount: 600000,
		first:  time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		last:   time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC),
		count:  3,
	}
	assembler.SetInvoiceArrearsReader(reader)

	ctx := context.Background()
	ref := services.EntityRef{EntityType: "rental_invoice", EntityID: lease.ID}
	options := map[string]interface{}{"billingMonth": "2025-10"}

	data, err := assembler.AssembleData(ctx, ref, lease.TenantID, options)
	require.NoError(t, err)
	require.NotNil(t, data)

	items := data["items"].([]map[string]interface{})
	require.Len(t, items, 2)
	assert.Contains(t, items[0]["label"], "Impayes")
	assert.Equal(t, int64(600000), items[0]["rent"], "arrears sourced from the invoice ledger, not the stale rent_payments 999999")
	assert.Equal(t, int64(200000), items[1]["rent"], "current month rent (lease-derived, unchanged)")
	assert.Equal(t, int64(800000), data["totalRent"])
	assert.True(t, reader.called, "invoice-mode lease must read arrears from the ledger")
}
