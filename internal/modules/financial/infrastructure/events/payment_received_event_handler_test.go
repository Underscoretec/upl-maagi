package events

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Minimal mock for financialDomain.PaymentRepository
// ---------------------------------------------------------------------------

type mockFinancialPaymentRepo struct {
	created   []*financialDomain.Payment
	createErr error
}

func (m *mockFinancialPaymentRepo) Create(ctx context.Context, p *financialDomain.Payment) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.created = append(m.created, p)
	return nil
}
func (m *mockFinancialPaymentRepo) GetByID(ctx context.Context, id sharedDomain.ID) (*financialDomain.Payment, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFinancialPaymentRepo) Update(ctx context.Context, p *financialDomain.Payment) error {
	return nil
}
func (m *mockFinancialPaymentRepo) UpdateCtx(ctx context.Context, p *financialDomain.Payment) error {
	return nil
}
func (m *mockFinancialPaymentRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockFinancialPaymentRepo) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*financialDomain.Payment, int64, error) {
	return nil, 0, nil
}
func (m *mockFinancialPaymentRepo) GetByExternalReference(ctx context.Context, ref string) (*financialDomain.Payment, error) {
	return nil, errors.New("not found")
}
func (m *mockFinancialPaymentRepo) GetByPayer(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*financialDomain.Payment, int64, error) {
	return nil, 0, nil
}
func (m *mockFinancialPaymentRepo) GetByPayee(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*financialDomain.Payment, int64, error) {
	return nil, 0, nil
}
func (m *mockFinancialPaymentRepo) GetByStatus(ctx context.Context, status financialDomain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*financialDomain.Payment, int64, error) {
	return nil, 0, nil
}
func (m *mockFinancialPaymentRepo) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, start, end time.Time, limit, offset int) ([]*financialDomain.Payment, int64, error) {
	return nil, 0, nil
}
func (m *mockFinancialPaymentRepo) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetByContract(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetPendingPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetFailedPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetRetryablePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetExpiredPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*financialDomain.PaymentStats, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetPaymentVolumeByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*financialDomain.PaymentVolume, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) GetCommissionPayments(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*financialDomain.Payment, error) {
	return nil, nil
}
func (m *mockFinancialPaymentRepo) BulkUpdateStatus(ctx context.Context, ids []sharedDomain.ID, status financialDomain.PaymentStatus, reason string) error {
	return nil
}
func (m *mockFinancialPaymentRepo) BulkCancel(ctx context.Context, ids []sharedDomain.ID, reason string, cancelledBy sharedDomain.ID) error {
	return nil
}
func (m *mockFinancialPaymentRepo) DeleteOldPayments(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	return 0, nil
}

// mockDomainEvent wraps a PaymentReceivedEvent as a DomainEvent for test purposes.
type mockDomainEvent struct {
	event rentalDomain.PaymentReceivedEvent
}

func (m mockDomainEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (m mockDomainEvent) GetEventType() string            { return "rental.payment.received" }
func (m mockDomainEvent) GetAggregateID() sharedDomain.ID { return m.event.PaymentID }
func (m mockDomainEvent) GetAggregateType() string        { return "payment" }
func (m mockDomainEvent) GetOccurredAt() time.Time        { return m.event.PaidAt }
func (m mockDomainEvent) GetUserID() sharedDomain.ID      { return m.event.ProcessedBy }
func (m mockDomainEvent) GetTenantID() sharedDomain.ID    { return m.event.TenantID }
func (m mockDomainEvent) GetPayload() interface{}         { return m.event }

// ---------------------------------------------------------------------------
// Tests for extractPayload
// ---------------------------------------------------------------------------

func TestPaymentReceivedEventHandler_ExtractPayload_BasicFields(t *testing.T) {
	handler := &PaymentReceivedEventHandler{}

	paymentID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	processedBy := sharedDomain.NewID()
	paidAt := time.Now().UTC().Truncate(time.Second)
	amount := sharedDomain.NewMoneyFromMinorUnits(500000, "XOF")

	event := rentalDomain.PaymentReceivedEvent{
		PaymentID:     paymentID,
		LeaseID:       leaseID,
		TenantID:      tenantID,
		ProcessedBy:   processedBy,
		AmountPaid:    amount,
		PaymentMethod: "cash",
		PaidAt:        paidAt,
	}

	data, err := handler.extractPayload(mockDomainEvent{event: event})
	require.NoError(t, err)

	assert.Equal(t, paymentID, data.PaymentID)
	assert.Equal(t, leaseID, data.LeaseID)
	assert.Equal(t, tenantID, data.TenantID)
	assert.Equal(t, processedBy, data.ProcessedBy)
	assert.Equal(t, "cash", data.PaymentMethod)
	assert.Equal(t, int64(500000), data.AmountPaid.Amount)
	assert.Equal(t, "XOF", data.AmountPaid.Currency)
	assert.Empty(t, data.ChequeBank)
	assert.Empty(t, data.ChequeNumber)
}

func TestPaymentReceivedEventHandler_ExtractPayload_ChequeFields(t *testing.T) {
	handler := &PaymentReceivedEventHandler{}

	paymentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	processedBy := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	amount := sharedDomain.NewMoneyFromMinorUnits(250000, "XOF")

	event := rentalDomain.PaymentReceivedEvent{
		PaymentID:     paymentID,
		LeaseID:       leaseID,
		TenantID:      tenantID,
		ProcessedBy:   processedBy,
		AmountPaid:    amount,
		PaymentMethod: "check",
		PaidAt:        time.Now().UTC(),
		ChequeBank:    "BNI",
		ChequeNumber:  "0073141",
		ChequeScanID:  "scan-file-uuid",
	}

	data, err := handler.extractPayload(mockDomainEvent{event: event})
	require.NoError(t, err)

	assert.Equal(t, "check", data.PaymentMethod)
	assert.Equal(t, "BNI", data.ChequeBank)
	assert.Equal(t, "0073141", data.ChequeNumber)
	assert.Equal(t, "scan-file-uuid", data.ChequeScanID)
}

// ---------------------------------------------------------------------------
// Tests for createFinancialPaymentRecord
// ---------------------------------------------------------------------------

func TestPaymentReceivedEventHandler_CreateFinancialPaymentRecord_CashPayment(t *testing.T) {
	repo := &mockFinancialPaymentRepo{}
	handler := &PaymentReceivedEventHandler{paymentRepo: repo}

	data := &paymentReceivedPayload{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		TenantID:      sharedDomain.NewID(),
		ProcessedBy:   sharedDomain.NewID(),
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(300000, "XOF"),
		PaymentMethod: "cash",
		PaidAt:        time.Now().UTC(),
	}

	handler.createFinancialPaymentRecord(context.Background(), nil, data)

	require.Len(t, repo.created, 1)
	fp := repo.created[0]
	assert.Equal(t, financialDomain.PaymentMethodCash, fp.PaymentMethod)
	assert.Equal(t, financialDomain.PaymentStatusCompleted, fp.Status)
	assert.Equal(t, financialDomain.PaymentTypeRent, fp.PaymentType)
	assert.Equal(t, "rent_payment", fp.Category)
	assert.Equal(t, data.AmountPaid, fp.Amount)
	// No cheque details
	assert.Nil(t, fp.GetChequeDetails())
}

func TestPaymentReceivedEventHandler_CreateFinancialPaymentRecord_ChequePayment(t *testing.T) {
	repo := &mockFinancialPaymentRepo{}
	handler := &PaymentReceivedEventHandler{paymentRepo: repo}

	data := &paymentReceivedPayload{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		TenantID:      sharedDomain.NewID(),
		ProcessedBy:   sharedDomain.NewID(),
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(500000, "XOF"),
		PaymentMethod: "check",
		PaidAt:        time.Now().UTC(),
		ChequeBank:    "SIB",
		ChequeNumber:  "1234567",
	}

	handler.createFinancialPaymentRecord(context.Background(), nil, data)

	require.Len(t, repo.created, 1)
	fp := repo.created[0]
	assert.Equal(t, financialDomain.PaymentMethodCheck, fp.PaymentMethod)

	cd := fp.GetChequeDetails()
	require.NotNil(t, cd, "cheque details should be set on the financial payment")
	assert.Equal(t, "SIB", cd.Bank)
	assert.Equal(t, "1234567", cd.Number)
	assert.Nil(t, cd.ScanFileID)
}

func TestPaymentReceivedEventHandler_CreateFinancialPaymentRecord_ChequeWithScan(t *testing.T) {
	repo := &mockFinancialPaymentRepo{}
	handler := &PaymentReceivedEventHandler{paymentRepo: repo}

	scanID := sharedDomain.NewID().String()
	data := &paymentReceivedPayload{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		TenantID:      sharedDomain.NewID(),
		ProcessedBy:   sharedDomain.NewID(),
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(400000, "XOF"),
		PaymentMethod: "check",
		PaidAt:        time.Now().UTC(),
		ChequeBank:    "BNI",
		ChequeNumber:  "0073141",
		ChequeScanID:  scanID,
	}

	handler.createFinancialPaymentRecord(context.Background(), nil, data)

	require.Len(t, repo.created, 1)
	cd := repo.created[0].GetChequeDetails()
	require.NotNil(t, cd)
	require.NotNil(t, cd.ScanFileID)
	assert.Equal(t, scanID, *cd.ScanFileID)
}

func TestPaymentReceivedEventHandler_CreateFinancialPaymentRecord_RepoNil_NoOp(t *testing.T) {
	// When paymentRepo is nil, createFinancialPaymentRecord should be a no-op and not panic.
	handler := &PaymentReceivedEventHandler{paymentRepo: nil}
	data := &paymentReceivedPayload{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		TenantID:      sharedDomain.NewID(),
		ProcessedBy:   sharedDomain.NewID(),
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		PaymentMethod: "cash",
		PaidAt:        time.Now().UTC(),
	}
	// Must not panic
	assert.NotPanics(t, func() {
		handler.createFinancialPaymentRecord(context.Background(), nil, data)
	})
}

func TestPaymentReceivedEventHandler_CreateFinancialPaymentRecord_RepoError_NonFatal(t *testing.T) {
	// A repo failure should NOT propagate — the function returns void and only logs.
	repo := &mockFinancialPaymentRepo{createErr: errors.New("db connection lost")}
	handler := &PaymentReceivedEventHandler{paymentRepo: repo}

	data := &paymentReceivedPayload{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		TenantID:      sharedDomain.NewID(),
		ProcessedBy:   sharedDomain.NewID(),
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		PaymentMethod: "cash",
		PaidAt:        time.Now().UTC(),
	}

	// Must not panic, must not return an error (function is void).
	assert.NotPanics(t, func() {
		handler.createFinancialPaymentRecord(context.Background(), nil, data)
	})
	assert.Empty(t, repo.created)
}

func TestPaymentReceivedEventHandler_CreateFinancialPaymentRecord_PaymentMethodMapping(t *testing.T) {
	tests := []struct {
		input    string
		expected financialDomain.PaymentMethod
	}{
		{"cash", financialDomain.PaymentMethodCash},
		{"check", financialDomain.PaymentMethodCheck},
		{"cheque", financialDomain.PaymentMethodCheck},
		{"chèque", financialDomain.PaymentMethodCheck},
		{"bank_transfer", financialDomain.PaymentMethodBankTransfer},
		{"orange_money", financialDomain.PaymentMethodOrangeMoney},
		{"wave", financialDomain.PaymentMethodWave},
		{"card", financialDomain.PaymentMethodCard},
		{"unknown_method", financialDomain.PaymentMethodCash}, // default
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			repo := &mockFinancialPaymentRepo{}
			handler := &PaymentReceivedEventHandler{paymentRepo: repo}

			data := &paymentReceivedPayload{
				PaymentID:     sharedDomain.NewID(),
				LeaseID:       sharedDomain.NewID(),
				TenantID:      sharedDomain.NewID(),
				ProcessedBy:   sharedDomain.NewID(),
				AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
				PaymentMethod: tt.input,
				PaidAt:        time.Now().UTC(),
			}

			handler.createFinancialPaymentRecord(context.Background(), nil, data)
			require.Len(t, repo.created, 1)
			assert.Equal(t, tt.expected, repo.created[0].PaymentMethod)
		})
	}
}

// ---------------------------------------------------------------------------
// Tests for the RentPayment cheque metadata helpers
// ---------------------------------------------------------------------------

func TestRentPayment_SetAndGetChequeDetails(t *testing.T) {
	rp := &rentalDomain.RentPayment{}

	err := rp.SetChequeDetails("BNI", "0073141", nil)
	require.NoError(t, err)

	cd := rp.GetChequeDetails()
	require.NotNil(t, cd)
	assert.Equal(t, "BNI", cd.Bank)
	assert.Equal(t, "0073141", cd.Number)
	assert.Nil(t, cd.ScanFileID)
}

func TestRentPayment_SetChequeDetails_WithScanID(t *testing.T) {
	rp := &rentalDomain.RentPayment{}
	scanID := "file-uuid-001"

	require.NoError(t, rp.SetChequeDetails("SIB", "9876543", &scanID))

	cd := rp.GetChequeDetails()
	require.NotNil(t, cd)
	require.NotNil(t, cd.ScanFileID)
	assert.Equal(t, scanID, *cd.ScanFileID)
}

func TestRentPayment_GetChequeDetails_NoMetadata(t *testing.T) {
	rp := &rentalDomain.RentPayment{}
	assert.Nil(t, rp.GetChequeDetails())
}

func TestRentPayment_GetChequeDetails_EmptyBankAndNumber(t *testing.T) {
	rp := &rentalDomain.RentPayment{}
	// Metadata exists but cheque keys are empty strings — should return nil.
	b, _ := json.Marshal(map[string]string{"cheque_bank": "", "cheque_number": ""})
	rp.Metadata = json.RawMessage(b)
	assert.Nil(t, rp.GetChequeDetails())
}

func TestRentPayment_SetChequeDetails_PreservesExistingMetadata(t *testing.T) {
	rp := &rentalDomain.RentPayment{}
	// Pre-populate metadata with an unrelated key.
	b, _ := json.Marshal(map[string]interface{}{"some_key": "some_value"})
	rp.Metadata = json.RawMessage(b)

	require.NoError(t, rp.SetChequeDetails("GTB", "1111111", nil))

	var m map[string]interface{}
	require.NoError(t, json.Unmarshal(rp.Metadata, &m))
	assert.Equal(t, "some_value", m["some_key"])
	assert.Equal(t, "GTB", m["cheque_bank"])
}

// ---------------------------------------------------------------------------
// Tests for financial.Payment ChequeDetails helpers
// ---------------------------------------------------------------------------

func TestFinancialPayment_SetAndGetChequeDetails(t *testing.T) {
	p := &financialDomain.Payment{}

	err := p.SetChequeDetails("BCI", "4444444", nil)
	require.NoError(t, err)

	cd := p.GetChequeDetails()
	require.NotNil(t, cd)
	assert.Equal(t, "BCI", cd.Bank)
	assert.Equal(t, "4444444", cd.Number)
	assert.Nil(t, cd.ScanFileID)
}

func TestFinancialPayment_GetChequeDetails_NilWhenEmpty(t *testing.T) {
	p := &financialDomain.Payment{}
	assert.Nil(t, p.GetChequeDetails())
}

func TestFinancialPayment_GetChequeDetails_NilWhenEmptyFields(t *testing.T) {
	p := &financialDomain.Payment{}
	b, _ := json.Marshal(financialDomain.ChequeDetails{Bank: "", Number: ""})
	p.PaymentMethodDetails = sharedDomain.JSONRaw(b)
	assert.Nil(t, p.GetChequeDetails())
}

// ---------------------------------------------------------------------------
// Tests for PaymentReceivedEvent cheque fields round-trip through JSON
// ---------------------------------------------------------------------------

func TestPaymentReceivedEvent_ChequeFields_JSONRoundTrip(t *testing.T) {
	paymentID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	processedBy := sharedDomain.NewID()

	event := rentalDomain.PaymentReceivedEvent{
		PaymentID:     paymentID,
		LeaseID:       leaseID,
		TenantID:      tenantID,
		ProcessedBy:   processedBy,
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(600000, "XOF"),
		PaymentMethod: "check",
		PaidAt:        time.Now().UTC(),
		ChequeBank:    "ECOBANK",
		ChequeNumber:  "2024001",
		ChequeScanID:  "scan-001",
	}

	// Marshal then unmarshal as payload to simulate NATS transport.
	b, err := json.Marshal(event)
	require.NoError(t, err)

	var decoded rentalDomain.PaymentReceivedEvent
	require.NoError(t, json.Unmarshal(b, &decoded))

	assert.Equal(t, "ECOBANK", decoded.ChequeBank)
	assert.Equal(t, "2024001", decoded.ChequeNumber)
	assert.Equal(t, "scan-001", decoded.ChequeScanID)
}
