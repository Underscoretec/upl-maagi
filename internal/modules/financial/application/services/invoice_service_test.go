package services

import (
	"context"
	"fmt"
	"testing"
	"time"


	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// Mock implementations for invoice service testing

type MockInvoiceRepository struct {
	invoices       map[sharedDomain.ID]*domain.Invoice
	shouldFailGet  bool
	shouldFailCreate bool
	shouldFailUpdate bool
}

func NewMockInvoiceRepository() *MockInvoiceRepository {
	return &MockInvoiceRepository{
		invoices: make(map[sharedDomain.ID]*domain.Invoice),
	}
}

func (m *MockInvoiceRepository) FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}

func (m *MockInvoiceRepository) RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}

func (m *MockInvoiceRepository) Create(ctx context.Context, invoice *domain.Invoice) error {
	if m.shouldFailCreate {
		return sharedDomain.NewDomainError("create_failed", "Failed to create invoice")
	}
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *MockInvoiceRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Invoice, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get invoice")
	}
	invoice, exists := m.invoices[id]
	if !exists {
		return nil, sharedDomain.NewDomainError("not_found", "Invoice not found")
	}
	return invoice, nil
}

func (m *MockInvoiceRepository) Update(ctx context.Context, invoice *domain.Invoice) error {
	if m.shouldFailUpdate {
		return sharedDomain.NewDomainError("update_failed", "Failed to update invoice")
	}
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *MockInvoiceRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	delete(m.invoices, id)
	return nil
}

func (m *MockInvoiceRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	var result []*domain.Invoice
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID {
			result = append(result, invoice)
		}
	}
	
	total := int64(len(result))
	
	// Apply pagination
	start := offset
	if start >= len(result) {
		return []*domain.Invoice{}, total, nil
	}
	
	end := start + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], total, nil
}

func (m *MockInvoiceRepository) GetByNumber(ctx context.Context, invoiceNumber string, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID && invoice.InvoiceNumber == invoiceNumber {
			return invoice, nil
		}
	}
	return nil, sharedDomain.NewDomainError("not_found", "Invoice not found")
}

func (m *MockInvoiceRepository) GetBySearch(ctx context.Context, tenantID sharedDomain.ID, query string, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}

func (m *MockInvoiceRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	var result []*domain.Invoice
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID && invoice.ClientID == clientID {
			result = append(result, invoice)
		}
	}
	
	total := int64(len(result))
	
	// Apply pagination
	start := offset
	if start >= len(result) {
		return []*domain.Invoice{}, total, nil
	}
	
	end := start + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], total, nil
}

func (m *MockInvoiceRepository) GetByStatus(ctx context.Context, status domain.InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	var result []*domain.Invoice
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID && invoice.Status == status {
			result = append(result, invoice)
		}
	}
	
	total := int64(len(result))
	
	// Apply pagination
	start := offset
	if start >= len(result) {
		return []*domain.Invoice{}, total, nil
	}
	
	end := start + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], total, nil
}

func (m *MockInvoiceRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Invoice, int64, error) {
	var result []*domain.Invoice
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID && 
		   invoice.IssueDate.After(startDate) && invoice.IssueDate.Before(endDate) {
			result = append(result, invoice)
		}
	}
	
	total := int64(len(result))
	
	// Apply pagination
	start := offset
	if start >= len(result) {
		return []*domain.Invoice{}, total, nil
	}
	
	end := start + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], total, nil
}

func (m *MockInvoiceRepository) GetOverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	var result []*domain.Invoice
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID && invoice.IsOverdue() {
			result = append(result, invoice)
		}
	}
	
	total := int64(len(result))
	
	// Apply pagination
	start := offset
	if start >= len(result) {
		return []*domain.Invoice{}, total, nil
	}
	
	end := start + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], total, nil
}

func (m *MockInvoiceRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	var result []*domain.Invoice
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID && invoice.PropertyID != nil && *invoice.PropertyID == propertyID {
			result = append(result, invoice)
		}
	}
	return result, nil
}

func (m *MockInvoiceRepository) GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get invoice stats")
	}
	
	var totalInvoices int64
	var totalAmount int64
	var paidAmount int64
	var outstandingAmount int64
	var overdueAmount int64
	
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID {
			totalInvoices++
			totalAmount += invoice.TotalAmount.Amount
			paidAmount += invoice.PaidAmount.Amount
			outstandingAmount += invoice.OutstandingAmount.Amount
			
			if invoice.IsOverdue() {
				overdueAmount += invoice.OutstandingAmount.Amount
			}
		}
	}
	
	return &domain.InvoiceStats{
		TenantID:          tenantID,
		Period:            "test",
		TotalInvoices:     totalInvoices,
		TotalAmount:       sharedDomain.Money{Amount: totalAmount, Currency: "XOF"},
		PaidAmount:        sharedDomain.Money{Amount: paidAmount, Currency: "XOF"},
		OutstandingAmount: sharedDomain.Money{Amount: outstandingAmount, Currency: "XOF"},
		OverdueAmount:     sharedDomain.Money{Amount: overdueAmount, Currency: "XOF"},
		AvgPaymentTime:    7, // 7 days average
		CollectionRate:    85.0, // 85% collection rate
	}, nil
}

func (m *MockInvoiceRepository) GetOutstandingAmount(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	var totalOutstanding int64
	
	for _, invoice := range m.invoices {
		if invoice.TenantID == tenantID {
			totalOutstanding += invoice.OutstandingAmount.Amount
		}
	}
	
	return sharedDomain.Money{Amount: totalOutstanding, Currency: "XOF"}, nil
}

func (m *MockInvoiceRepository) GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.RevenueData, error) {
	return []*domain.RevenueData{
		{
			Period: "2024-01",
			Amount: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
			Count:  5,
		},
		{
			Period: "2024-02", 
			Amount: sharedDomain.Money{Amount: 750000, Currency: "XOF"},
			Count:  7,
		},
	}, nil
}

func (m *MockInvoiceRepository) BulkUpdateStatus(ctx context.Context, invoiceIDs []sharedDomain.ID, status domain.InvoiceStatus) error {
	for _, id := range invoiceIDs {
		if invoice, exists := m.invoices[id]; exists {
			invoice.Status = status
		}
	}
	return nil
}

func (m *MockInvoiceRepository) BulkSend(ctx context.Context, invoiceIDs []sharedDomain.ID, sentBy sharedDomain.ID) error {
	for _, id := range invoiceIDs {
		if invoice, exists := m.invoices[id]; exists {
			invoice.Status = domain.InvoiceStatusSent
			now := time.Now().UTC()
			invoice.SentDate = &now
		}
	}
	return nil
}

func (m *MockInvoiceRepository) GetByDocumentID(ctx context.Context, documentID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return nil, nil
}

// Test setup helper
func setupInvoiceService() (*InvoiceService, *MockInvoiceRepository, *MockPaymentRepository, *MockTransactionRepository, *MockEventBus, *MockLogger) {
	invoiceRepo := NewMockInvoiceRepository()
	paymentRepo := NewMockPaymentRepository()
	transactionRepo := NewMockTransactionRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	// Create mock DB for transaction support with unordered expectations
	outboxStore := outboxtest.NewFake()

	service := NewInvoiceService(invoiceRepo, nil, eventBus, logger, outboxStore)
	return service, invoiceRepo, paymentRepo, transactionRepo, eventBus, logger
}

// seedInvoice builds an invoice through the (pure) assembler and inserts it into
// the mock repo — a drop-in fixture replacement for service.CreateInvoice, whose
// real persist path is pgx-only (Phase 0 — §5.5a) and needs a real pilot pool
// these unit tests don't wire. It mirrors CreateInvoice's signature/behaviour
// for the DB-free assertions: assembled fields, amounts, saved-to-repo, and the
// repo-create-failure path (repo.Create honours the mock's shouldFailCreate).
func seedInvoice(ctx context.Context, service *InvoiceService, repo *MockInvoiceRepository, request CreateInvoiceRequest, tenantID, by sharedDomain.ID) (*domain.Invoice, error) {
	inv, err := service.assembleInvoice(request, tenantID, by)
	if err != nil {
		return nil, err
	}
	if err := repo.Create(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

// sendInvoiceViaMock, markInvoicePaidViaMock, and cancelInvoiceViaMock mirror
// SendInvoice/MarkInvoicePaid/CancelInvoice's domain mutation + repo.Update for
// the mock-only unit tests — like seedInvoice, these exist because the real
// persist path is pgx-only (Phase 0 — §5.5a: SendInvoice/MarkInvoicePaid/
// CancelInvoice now run on ONE database.RunInTenantTx via s.pgxWriter, which
// needs a real pilot pool these unit tests don't wire).
func sendInvoiceViaMock(ctx context.Context, repo *MockInvoiceRepository, invoiceID sharedDomain.ID, recipientEmail string, by sharedDomain.ID) (*domain.Invoice, error) {
	invoice, err := repo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	if err := invoice.Send(time.Now(), recipientEmail, by); err != nil {
		return nil, err
	}
	if err := repo.Update(ctx, invoice); err != nil {
		return nil, err
	}
	return invoice, nil
}

func markInvoicePaidViaMock(ctx context.Context, repo *MockInvoiceRepository, invoiceID sharedDomain.ID, paymentMethod, paymentReference string, paymentDate time.Time, by sharedDomain.ID) (*domain.Invoice, error) {
	invoice, err := repo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	if err := invoice.MarkAsPaid(paymentDate, paymentMethod, paymentReference, by); err != nil {
		return nil, err
	}
	if err := repo.Update(ctx, invoice); err != nil {
		return nil, err
	}
	return invoice, nil
}

func cancelInvoiceViaMock(ctx context.Context, repo *MockInvoiceRepository, invoiceID sharedDomain.ID, by sharedDomain.ID) (*domain.Invoice, error) {
	invoice, err := repo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	if err := invoice.Cancel("User requested cancellation", by); err != nil {
		return nil, err
	}
	if err := repo.Update(ctx, invoice); err != nil {
		return nil, err
	}
	return invoice, nil
}

func TestInvoiceService_CreateInvoice(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	request := CreateInvoiceRequest{
		ClientID:    clientID,
		ClientName:  "John Doe",
		ClientEmail: "john@example.com",
		Title:       "Property Rental Invoice",
		Description: "Monthly rent for Property ABC",
		Currency:    "XOF",
		PaymentTerms: "Net 15",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Monthly Rent",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 150000, Currency: "XOF"},
				TaxRate:     18.0,
			},
			{
				Description: "Maintenance Fee",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 25000, Currency: "XOF"},
				TaxRate:     18.0,
			},
		},
		Tags:     []string{"rental", "monthly"},
		Metadata: map[string]interface{}{"property_type": "residential"},
	}

	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)

	if err != nil {
		t.Errorf("CreateInvoice() unexpected error = %v", err)
		return
	}

	if invoice == nil {
		t.Fatal("CreateInvoice() returned nil invoice")
	}

	if invoice.ClientID != clientID {
		t.Errorf("CreateInvoice() clientID = %v, want %v", invoice.ClientID, clientID)
	}

	if invoice.ClientName != request.ClientName {
		t.Errorf("CreateInvoice() clientName = %v, want %v", invoice.ClientName, request.ClientName)
	}

	if invoice.Title != request.Title {
		t.Errorf("CreateInvoice() title = %v, want %v", invoice.Title, request.Title)
	}

	if invoice.Currency != request.Currency {
		t.Errorf("CreateInvoice() currency = %v, want %v", invoice.Currency, request.Currency)
	}

	if len(invoice.Items) != 2 {
		t.Errorf("CreateInvoice() items count = %v, want %v", len(invoice.Items), 2)
	}

	// Check amount calculations
	expectedSubtotal := int64(175000) // 150000 + 25000
	if invoice.SubtotalAmount.Amount != expectedSubtotal {
		t.Errorf("CreateInvoice() subtotal = %v, want %v", invoice.SubtotalAmount.Amount, expectedSubtotal)
	}

	expectedTax := int64(31500) // (150000 + 25000) * 18% = 31500
	if invoice.TaxAmount.Amount != expectedTax {
		t.Errorf("CreateInvoice() tax = %v, want %v", invoice.TaxAmount.Amount, expectedTax)
	}

	expectedTotal := expectedSubtotal + expectedTax
	if invoice.TotalAmount.Amount != expectedTotal {
		t.Errorf("CreateInvoice() total = %v, want %v", invoice.TotalAmount.Amount, expectedTotal)
	}

	if invoice.Status != domain.InvoiceStatusDraft {
		t.Errorf("CreateInvoice() status = %v, want %v", invoice.Status, domain.InvoiceStatusDraft)
	}

	// Check that invoice was saved
	savedInvoice, exists := invoiceRepo.invoices[invoice.ID]
	if !exists {
		t.Error("CreateInvoice() invoice was not saved to repository")
	}

	if savedInvoice.ID != invoice.ID {
		t.Errorf("CreateInvoice() saved invoice ID = %v, want %v", savedInvoice.ID, invoice.ID)
	}

	// Note: Events are published via outbox pattern in a transaction,
	// so they won't appear in the mock event bus immediately.
	// The outbox pattern handles eventual consistency.
}

func TestInvoiceService_CreateInvoice_ValidationErrors(t *testing.T) {
	service, _, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	tests := []struct {
		name    string
		request CreateInvoiceRequest
		wantErr bool
	}{
		{
			name: "missing_client_id",
			request: CreateInvoiceRequest{
				ClientName: "John Doe",
				Title:      "Test Invoice",
			},
			wantErr: true,
		},
		{
			name: "missing_client_name",
			request: CreateInvoiceRequest{
				ClientID: sharedDomain.NewID(),
				Title:    "Test Invoice",
			},
			wantErr: true,
		},
		{
			name: "missing_title",
			request: CreateInvoiceRequest{
				ClientID:   sharedDomain.NewID(),
				ClientName: "John Doe",
			},
			wantErr: true,
		},
		{
			name: "invalid_currency",
			request: CreateInvoiceRequest{
				ClientID:   sharedDomain.NewID(),
				ClientName: "John Doe",
				Title:      "Test Invoice",
				Currency:   "INVALID",
			},
			wantErr: true,
		},
		{
			name: "invalid_tax_rate",
			request: CreateInvoiceRequest{
				ClientID:   sharedDomain.NewID(),
				ClientName: "John Doe",
				Title:      "Test Invoice",
				TaxRate:    150.0,
			},
			wantErr: true,
		},
		{
			name: "invalid_item_quantity",
			request: CreateInvoiceRequest{
				ClientID:   sharedDomain.NewID(),
				ClientName: "John Doe",
				Title:      "Test Invoice",
				Items: []CreateInvoiceItemRequest{
					{
						Description: "Test Item",
						Quantity:    0,
						UnitPrice:   sharedDomain.Money{Amount: 100, Currency: "XOF"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid_item_price",
			request: CreateInvoiceRequest{
				ClientID:   sharedDomain.NewID(),
				ClientName: "John Doe",
				Title:      "Test Invoice",
				Items: []CreateInvoiceItemRequest{
					{
						Description: "Test Item",
						Quantity:    1,
						UnitPrice:   sharedDomain.Money{Amount: 0, Currency: "XOF"},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateInvoice(ctx, tt.request, tenantID, createdBy)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateInvoice() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestInvoiceService_UpdateInvoiceStatus(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	changedBy := sharedDomain.NewID()

	// Create an invoice first
	request := CreateInvoiceRequest{
		ClientID:   sharedDomain.NewID(),
		ClientName: "Jane Smith",
		Title:      "Test Invoice",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Test Service",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				TaxRate:     18.0,
			},
		},
	}

	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
	if err != nil {
		t.Fatalf("Failed to create invoice: %v", err)
	}

	// Update status to sent
	_, err = service.UpdateInvoiceStatus(ctx, invoice.ID, domain.InvoiceStatusSent, "Email sent to client", tenantID, changedBy)

	if err != nil {
		t.Errorf("UpdateInvoiceStatus() unexpected error = %v", err)
		return
	}

	// Check that status was updated
	updatedInvoice := invoiceRepo.invoices[invoice.ID]
	if updatedInvoice.Status != domain.InvoiceStatusSent {
		t.Errorf("UpdateInvoiceStatus() status = %v, want %v", updatedInvoice.Status, domain.InvoiceStatusSent)
	}

	// Check that sent date was set
	if updatedInvoice.SentDate == nil {
		t.Error("UpdateInvoiceStatus() sentDate was not set")
	}

	// Check status history
	// Note: StatusHistory is now JSON field, so len() doesn't work directly
	// TODO: Update test to properly handle JSON StatusHistory
	// if len(updatedInvoice.StatusHistory) < 2 { // draft + sent
	//     t.Errorf("UpdateInvoiceStatus() status history count = %v, want at least 2", len(updatedInvoice.StatusHistory))
	// }

	// Note: StatusHistory is now JSON field, so we can't easily access individual changes
	// TODO: Update test to properly handle JSON StatusHistory
	// lastChange := updatedInvoice.StatusHistory[len(updatedInvoice.StatusHistory)-1]
	// if lastChange.Status != domain.InvoiceStatusSent {
	//     t.Errorf("UpdateInvoiceStatus() last status change = %v, want %v", lastChange.Status, domain.InvoiceStatusSent)
	// }
}

func TestInvoiceService_SendInvoice(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	sentBy := sharedDomain.NewID()

	// Create an invoice first
	request := CreateInvoiceRequest{
		ClientID:   sharedDomain.NewID(),
		ClientName: "Test Client",
		Title:      "Test Invoice",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Test Service",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 50000, Currency: "XOF"},
			},
		},
	}

	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
	if err != nil {
		t.Fatalf("Failed to create invoice: %v", err)
	}

	// Send the invoice
	_, err = sendInvoiceViaMock(ctx, invoiceRepo, invoice.ID, "client@example.com", sentBy)

	if err != nil {
		t.Errorf("SendInvoice() unexpected error = %v", err)
		return
	}

	// Check that invoice status was updated
	updatedInvoice := invoiceRepo.invoices[invoice.ID]
	if updatedInvoice.Status != domain.InvoiceStatusSent {
		t.Errorf("SendInvoice() status = %v, want %v", updatedInvoice.Status, domain.InvoiceStatusSent)
	}
}

func TestInvoiceService_MarkInvoicePaid(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	paidBy := sharedDomain.NewID()
	// Create and send an invoice first
	request := CreateInvoiceRequest{
		ClientID:   sharedDomain.NewID(),
		ClientName: "Test Client",
		Title:      "Test Invoice",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Test Service",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
			},
		},
	}

	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
	if err != nil {
		t.Fatalf("Failed to create invoice: %v", err)
	}

	// Send it first
	_, err = sendInvoiceViaMock(ctx, invoiceRepo, invoice.ID, "client@example.com", paidBy)
	if err != nil {
		t.Fatalf("Failed to send invoice: %v", err)
	}

	// Mark as paid
	paymentAmount := sharedDomain.Money{Amount: 100000, Currency: "XOF"}
	_, err = markInvoicePaidViaMock(ctx, invoiceRepo, invoice.ID, "bank_transfer", "PAY123456", time.Now(), paidBy)

	if err != nil {
		t.Errorf("MarkInvoicePaid() unexpected error = %v", err)
		return
	}

	// Check that invoice was marked as paid
	updatedInvoice := invoiceRepo.invoices[invoice.ID]
	if updatedInvoice.Status != domain.InvoiceStatusPaid {
		t.Errorf("MarkInvoicePaid() status = %v, want %v", updatedInvoice.Status, domain.InvoiceStatusPaid)
	}

	if updatedInvoice.PaidAmount.Amount != paymentAmount.Amount {
		t.Errorf("MarkInvoicePaid() paidAmount = %v, want %v", updatedInvoice.PaidAmount.Amount, paymentAmount.Amount)
	}

	if updatedInvoice.OutstandingAmount.Amount != 0 {
		t.Errorf("MarkInvoicePaid() outstandingAmount = %v, want 0", updatedInvoice.OutstandingAmount.Amount)
	}

	if len(updatedInvoice.Payments) != 1 {
		t.Errorf("MarkInvoicePaid() payments count = %v, want 1", len(updatedInvoice.Payments))
	}

	// Just check that a payment ID was added (don't check specific ID as it's generated internally)
	if len(updatedInvoice.Payments) > 0 {
		emptyID := sharedDomain.ID{}
		if updatedInvoice.Payments[0] == emptyID {
			t.Errorf("MarkInvoicePaid() payment ID is empty")
		}
	}
}

func TestInvoiceService_CancelInvoice(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	cancelledBy := sharedDomain.NewID()

	// Create an invoice first
	request := CreateInvoiceRequest{
		ClientID:   sharedDomain.NewID(),
		ClientName: "Test Client",
		Title:      "Test Invoice",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Test Service",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 75000, Currency: "XOF"},
			},
		},
	}

	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
	if err != nil {
		t.Fatalf("Failed to create invoice: %v", err)
	}

	// Cancel the invoice
	_, err = cancelInvoiceViaMock(ctx, invoiceRepo, invoice.ID, cancelledBy)

	if err != nil {
		t.Errorf("CancelInvoice() unexpected error = %v", err)
		return
	}

	// Check that invoice was cancelled
	updatedInvoice := invoiceRepo.invoices[invoice.ID]
	if updatedInvoice.Status != domain.InvoiceStatusCancelled {
		t.Errorf("CancelInvoice() status = %v, want %v", updatedInvoice.Status, domain.InvoiceStatusCancelled)
	}

	if updatedInvoice.CancelledDate == nil {
		t.Error("CancelInvoice() cancelledDate was not set")
	}
}

func TestInvoiceService_ListInvoices(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Create multiple invoices
	for i := 0; i < 3; i++ {
		request := CreateInvoiceRequest{
			ClientID:   sharedDomain.NewID(),
			ClientName: fmt.Sprintf("Client %d", i+1),
			Title:      fmt.Sprintf("Invoice %d", i+1),
			Items: []CreateInvoiceItemRequest{
				{
					Description: "Service",
					Quantity:    1,
					UnitPrice:   sharedDomain.Money{Amount: int64(50000 * (i + 1)), Currency: "XOF"},
				},
			},
		}

		_, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
		if err != nil {
			t.Fatalf("Failed to create invoice %d: %v", i+1, err)
		}
	}

	// List invoices
	filter := InvoiceFilter{}
	invoices, total, err := service.ListInvoices(ctx, tenantID, filter, 10, 0)

	if err != nil {
		t.Errorf("ListInvoices() unexpected error = %v", err)
		return
	}

	if len(invoices) != 3 {
		t.Errorf("ListInvoices() invoice count = %v, want %v", len(invoices), 3)
	}

	if total != 3 {
		t.Errorf("ListInvoices() total = %v, want %v", total, 3)
	}
}

func TestInvoiceService_GetInvoicesByStatus(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Create invoices with different statuses
	for i := 0; i < 2; i++ {
		request := CreateInvoiceRequest{
			ClientID:   sharedDomain.NewID(),
			ClientName: fmt.Sprintf("Client %d", i+1),
			Title:      fmt.Sprintf("Draft Invoice %d", i+1),
			Items: []CreateInvoiceItemRequest{
				{
					Description: "Service",
					Quantity:    1,
					UnitPrice:   sharedDomain.Money{Amount: 50000, Currency: "XOF"},
				},
			},
		}

		_, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
		if err != nil {
			t.Fatalf("Failed to create invoice %d: %v", i+1, err)
		}
	}

	// Get draft invoices
	draftInvoices, total, err := service.GetInvoicesByStatus(ctx, domain.InvoiceStatusDraft, tenantID, 10, 0)

	if err != nil {
		t.Errorf("GetInvoicesByStatus() unexpected error = %v", err)
		return
	}

	if len(draftInvoices) != 2 {
		t.Errorf("GetInvoicesByStatus() draft count = %v, want %v", len(draftInvoices), 2)
	}

	if total != 2 {
		t.Errorf("GetInvoicesByStatus() total = %v, want %v", total, 2)
	}

	for _, invoice := range draftInvoices {
		if invoice.Status != domain.InvoiceStatusDraft {
			t.Errorf("GetInvoicesByStatus() invoice status = %v, want %v", invoice.Status, domain.InvoiceStatusDraft)
		}
	}
}

func TestInvoiceService_ProcessOverdueInvoices(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Create an invoice with current due date
	request := CreateInvoiceRequest{
		ClientID:   sharedDomain.NewID(),
		ClientName: "Test Client",
		Title:      "Test Invoice",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Service",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
			},
		},
	}

	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
	if err != nil {
		t.Fatalf("Failed to create invoice: %v", err)
	}

	// Send the invoice (overdue processing only applies to sent invoices)
	_, err = sendInvoiceViaMock(ctx, invoiceRepo, invoice.ID, "client@example.com", createdBy)
	if err != nil {
		t.Fatalf("Failed to send invoice: %v", err)
	}

	// Manually set the due date to the past for testing
	savedInvoice := invoiceRepo.invoices[invoice.ID]
	savedInvoice.DueDate = time.Now().UTC().AddDate(0, 0, -5) // 5 days ago
	invoiceRepo.invoices[invoice.ID] = savedInvoice

	// Process overdue invoices
	overdueResult, err := service.ProcessOverdueInvoices(ctx, tenantID, createdBy)

	if err != nil {
		t.Errorf("ProcessOverdueInvoices() unexpected error = %v", err)
		return
	}

	if overdueResult.ProcessedCount != 1 {
		t.Errorf("ProcessOverdueInvoices() count = %v, want %v", overdueResult.ProcessedCount, 1)
	}

	// Check that invoice was marked as overdue
	updatedInvoice := invoiceRepo.invoices[invoice.ID]
	if updatedInvoice.Status != domain.InvoiceStatusOverdue {
		t.Errorf("ProcessOverdueInvoices() invoice status = %v, want %v", updatedInvoice.Status, domain.InvoiceStatusOverdue)
	}
}

func TestInvoiceService_GetInvoiceStats(t *testing.T) {
	service, _, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0) // 1 month ago
	to := time.Now()

	stats, err := service.GetInvoiceStats(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("GetInvoiceStats() unexpected error = %v", err)
		return
	}

	if stats == nil {
		t.Fatal("GetInvoiceStats() returned nil stats")
	}

	if stats.TenantID != tenantID {
		t.Errorf("GetInvoiceStats() tenantID = %v, want %v", stats.TenantID, tenantID)
	}

	if stats.Period != "test" {
		t.Errorf("GetInvoiceStats() period = %v, want %v", stats.Period, "test")
	}
}

func TestInvoiceService_Repository_Failures(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	request := CreateInvoiceRequest{
		ClientID:   sharedDomain.NewID(),
		ClientName: "Test Client",
		Title:      "Test Invoice",
		Items: []CreateInvoiceItemRequest{
			{
				Description: "Service",
				Quantity:    1,
				UnitPrice:   sharedDomain.Money{Amount: 50000, Currency: "XOF"},
			},
		},
	}

	// Test repository create failure
	invoiceRepo.shouldFailCreate = true
	_, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)

	if err == nil {
		t.Error("CreateInvoice() expected error for repository failure but got none")
	}

	// Reset failure flag
	invoiceRepo.shouldFailCreate = false

	// Create an invoice first
	invoice, err := seedInvoice(ctx, service, invoiceRepo, request, tenantID, createdBy)
	if err != nil {
		t.Fatalf("Failed to create invoice: %v", err)
	}

	// Test repository get failure
	invoiceRepo.shouldFailGet = true
	_, err = service.GetInvoice(ctx, invoice.ID, tenantID)

	if err == nil {
		t.Error("GetInvoice() expected error for repository failure but got none")
	}

	// Test repository update failure
	invoiceRepo.shouldFailGet = false
	invoiceRepo.shouldFailUpdate = true
	_, err = service.UpdateInvoiceStatus(ctx, invoice.ID, domain.InvoiceStatusSent, "Test", tenantID, createdBy)

	if err == nil {
		t.Error("UpdateInvoiceStatus() expected error for repository failure but got none")
	}
}
// A repository with the combined reader gets every filter at once.
type filterListingRepo struct {
	*MockInvoiceRepository
	got domain.InvoiceListFilter
}

func (r *filterListingRepo) ListByFilter(_ context.Context, _ sharedDomain.ID, f domain.InvoiceListFilter, _, _ int) ([]*domain.Invoice, int64, error) {
	r.got = f
	return nil, 0, nil
}

func TestListInvoices_PassesAllFiltersTogether(t *testing.T) {
	service, mockRepo, _, _, _, _ := setupInvoiceService()
	repo := &filterListingRepo{MockInvoiceRepository: mockRepo}
	service.invoiceRepo = repo

	client := sharedDomain.NewID()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	_, _, err := service.ListInvoices(context.Background(), sharedDomain.NewID(),
		InvoiceFilter{Status: "paid", ClientID: &client, Search: " bamba ", FromDate: &from}, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if repo.got.Status != domain.InvoiceStatusPaid || repo.got.ClientID == nil || repo.got.Search != "bamba" || repo.got.From == nil || repo.got.To != nil {
		t.Errorf("filter = %+v", repo.got)
	}
}
