package services

// Shared test mocks for the financial application-services package.
// Extracted from the deleted workflow_service_test.go (WorkflowService was dead
// code — not wired anywhere — and was removed). These mocks
// (MockPaymentRepository / MockEventBus / MockLogger) are used by
// commission_service_test.go, financial_tracking_service_test.go,
// invoice_service_test.go and others.

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type MockPaymentRepository struct {
	payments       map[sharedDomain.ID]*domain.Payment
	shouldFailGet  bool
}

func NewMockPaymentRepository() *MockPaymentRepository {
	return &MockPaymentRepository{
		payments: make(map[sharedDomain.ID]*domain.Payment),
	}
}

func (m *MockPaymentRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Payment, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get payment")
	}
	payment, exists := m.payments[id]
	if !exists {
		return nil, sharedDomain.NewDomainError("not_found", "Payment not found")
	}
	return payment, nil
}

func (m *MockPaymentRepository) Create(ctx context.Context, payment *domain.Payment) error { return nil }
func (m *MockPaymentRepository) Update(ctx context.Context, payment *domain.Payment) error { return nil }
func (m *MockPaymentRepository) UpdateCtx(ctx context.Context, payment *domain.Payment) error {
	return nil
}
func (m *MockPaymentRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	var result []*domain.Payment
	for _, payment := range m.payments {
		if payment.TenantID == tenantID {
			result = append(result, payment)
		}
	}
	
	total := int64(len(result))
	
	// Apply pagination
	start := offset
	if start >= len(result) {
		return []*domain.Payment{}, total, nil
	}
	
	end := start + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], total, nil
}
func (m *MockPaymentRepository) GetByStatus(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) { return nil, 0, nil }
func (m *MockPaymentRepository) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get payment stats")
	}
	
	var completedCount int64
	var failedCount int64
	var pendingCount int64
	var totalAmount int64
	
	for _, payment := range m.payments {
		if payment.TenantID == tenantID {
			totalAmount += payment.Amount.Amount
			switch payment.Status {
			case domain.PaymentStatusCompleted:
				completedCount++
			case domain.PaymentStatusFailed:
				failedCount++
			case domain.PaymentStatusPending, domain.PaymentStatusProcessing:
				pendingCount++
			}
		}
	}
	
	totalCount := int64(len(m.payments))
	if totalCount == 0 {
		totalCount = 1 // Avoid division by zero
	}
	
	byMethod := make(map[string]sharedDomain.Money)
	byType := make(map[string]sharedDomain.Money)
	
	// Add some sample data for the maps
	if totalAmount > 0 {
		byMethod["card"] = sharedDomain.Money{Amount: totalAmount / 2, Currency: "XOF"}
		byMethod["orange_money"] = sharedDomain.Money{Amount: totalAmount / 2, Currency: "XOF"}
		
		byType["rent"] = sharedDomain.Money{Amount: totalAmount / 3, Currency: "XOF"}
		byType["commission"] = sharedDomain.Money{Amount: totalAmount / 3, Currency: "XOF"}
		byType["sale"] = sharedDomain.Money{Amount: totalAmount / 3, Currency: "XOF"}
	}
	
	return &domain.PaymentStats{
		TenantID:         tenantID,
		Period:           "test",
		TotalAmount:      sharedDomain.Money{Amount: totalAmount, Currency: "XOF"},
		TotalCount:       totalCount,
		CompletedAmount:  sharedDomain.Money{Amount: totalAmount * completedCount / totalCount, Currency: "XOF"},
		CompletedCount:   completedCount,
		FailedCount:      failedCount,
		PendingCount:     pendingCount,
		AvgAmount:        sharedDomain.Money{Amount: totalAmount / totalCount, Currency: "XOF"},
		ByMethod:         byMethod,
		ByType:           byType,
		SuccessRate:      float64(completedCount) / float64(totalCount) * 100,
	}, nil
}
func (m *MockPaymentRepository) BulkCancel(ctx context.Context, paymentIDs []sharedDomain.ID, reason string, cancelledBy sharedDomain.ID) error { return nil }
func (m *MockPaymentRepository) BulkUpdateStatus(ctx context.Context, paymentIDs []sharedDomain.ID, newStatus domain.PaymentStatus, reason string) error { return nil }
func (m *MockPaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }
func (m *MockPaymentRepository) GetByExternalReference(ctx context.Context, externalRef string) (*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetByPayer(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) { return nil, 0, nil }
func (m *MockPaymentRepository) GetByPayee(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) { return nil, 0, nil }
func (m *MockPaymentRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Payment, int64, error) { return nil, 0, nil }
func (m *MockPaymentRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetByContract(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetPendingPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetFailedPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetExpiredPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) DeleteOldPayments(ctx context.Context, olderThan time.Time, limit int) (int64, error) { return 0, nil }
func (m *MockPaymentRepository) GetRetryablePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) { return nil, nil }
func (m *MockPaymentRepository) GetPaymentVolumeByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.PaymentVolume, error) { return nil, nil }
func (m *MockPaymentRepository) GetCommissionPayments(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Payment, error) { return nil, nil }

type MockEventBus struct {
	publishedEvents []sharedDomain.DomainEvent
	shouldFailPublish bool
}

func NewMockEventBus() *MockEventBus {
	return &MockEventBus{
		publishedEvents: make([]sharedDomain.DomainEvent, 0),
	}
}

func (m *MockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	if m.shouldFailPublish {
		return sharedDomain.NewDomainError("publish_failed", "Failed to publish event")
	}
	m.publishedEvents = append(m.publishedEvents, event)
	return nil
}

func (m *MockEventBus) Subscribe(eventType string, handler sharedDomain.EventHandler) error { return nil }
func (m *MockEventBus) Close() error { return nil }

type MockLogger struct {
	logs []LogEntry
}

type LogEntry struct {
	Level   string
	Message string
	Fields  map[string]interface{}
}

func NewMockLogger() *MockLogger {
	return &MockLogger{
		logs: make([]LogEntry, 0),
	}
}

func (m *MockLogger) logEntry(level, msg string, fields ...sharedDomain.Field) {
	fieldMap := make(map[string]interface{})
	for _, field := range fields {
		fieldMap[field.Key] = field.Value
	}
	m.logs = append(m.logs, LogEntry{Level: level, Message: msg, Fields: fieldMap})
}

func (m *MockLogger) Info(msg string, fields ...sharedDomain.Field)  { m.logEntry("INFO", msg, fields...) }
func (m *MockLogger) Warn(msg string, fields ...sharedDomain.Field)  { m.logEntry("WARN", msg, fields...) }
func (m *MockLogger) Error(msg string, fields ...sharedDomain.Field) { m.logEntry("ERROR", msg, fields...) }
func (m *MockLogger) Debug(msg string, fields ...sharedDomain.Field) { m.logEntry("DEBUG", msg, fields...) }
func (m *MockLogger) Fatal(msg string, fields ...sharedDomain.Field) { m.logEntry("FATAL", msg, fields...) }
func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return m }
