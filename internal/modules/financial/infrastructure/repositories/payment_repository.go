package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PaymentRepository implements domain.PaymentRepository on pgx/sqlc.
//
// Reads run on the sqlc siblings in payment_sqlc_reader.go; writes run on the
// pgx primitives in payment_pgx_writer.go (Create/Update via CreateCtx/UpdateCtx,
// the bulk/cleanup ops via database.InTenantTx over the generated queries). GORM
// has been removed: the pilot pool is mandatory (cmd/api/main.go fatals without
// it), so the old nil-pool GORM fallback was dead code.
type PaymentRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentRepository creates a new pgx-backed PaymentRepository.
func NewPaymentRepository(pilotPool *pgxpool.Pool) domain.PaymentRepository {
	return &PaymentRepository{pilotPool: pilotPool}
}

// Create creates a new payment.
func (r *PaymentRepository) Create(ctx context.Context, payment *domain.Payment) error {
	return r.CreateCtx(ctx, payment)
}

// GetByID retrieves a payment by ID.
func (r *PaymentRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Payment, error) {
	return r.getByIDSQLC(ctx, id)
}

// Update updates an existing payment.
func (r *PaymentRepository) Update(ctx context.Context, payment *domain.Payment) error {
	return r.UpdateCtx(ctx, payment)
}

// Delete hard-deletes a payment by ID.
func (r *PaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return r.DeleteCtx(ctx, id)
}

// GetByTenant retrieves payments by tenant ID with pagination.
func (r *PaymentRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return r.getByTenantSQLC(ctx, tenantID, limit, offset)
}

// FindManualPaymentByReceiptRef returns the invoice-settlement payment carrying
// this receipt reference, or (nil, nil) when none exists (IF-11 idempotency probe).
func (r *PaymentRepository) FindManualPaymentByReceiptRef(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) (*domain.Payment, error) {
	return r.findManualPaymentByReceiptRefSQLC(ctx, tenantID, receiptRef)
}

// GetByExternalReference retrieves a payment by external reference.
func (r *PaymentRepository) GetByExternalReference(ctx context.Context, externalRef string) (*domain.Payment, error) {
	return r.getByExternalReferenceSQLC(ctx, externalRef)
}

// GetByPayer retrieves payments by payer ID with pagination.
func (r *PaymentRepository) GetByPayer(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return r.getByPayerSQLC(ctx, payerID, tenantID, limit, offset)
}

// GetByPayee retrieves payments by payee ID with pagination.
func (r *PaymentRepository) GetByPayee(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return r.getByPayeeSQLC(ctx, payeeID, tenantID, limit, offset)
}

// GetByStatus retrieves payments by status with pagination.
func (r *PaymentRepository) GetByStatus(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return r.getByStatusSQLC(ctx, status, tenantID, limit, offset)
}

// GetByDateRange retrieves payments within a date range with pagination.
func (r *PaymentRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Payment, int64, error) {
	return r.getByDateRangeSQLC(ctx, tenantID, startDate, endDate, limit, offset)
}

// GetByProperty retrieves payments by property ID.
func (r *PaymentRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return r.getByPropertySQLC(ctx, propertyID, tenantID)
}

// GetByContract retrieves payments by contract ID.
func (r *PaymentRepository) GetByContract(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return r.getByContractSQLC(ctx, contractID, tenantID)
}

// GetByInvoice retrieves payments by invoice ID.
func (r *PaymentRepository) GetByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return r.getByInvoiceSQLC(ctx, invoiceID, tenantID)
}

// GetPendingPayments retrieves pending payments.
func (r *PaymentRepository) GetPendingPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	return r.getPendingPaymentsSQLC(ctx, tenantID, limit)
}

// GetFailedPayments retrieves failed payments.
func (r *PaymentRepository) GetFailedPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	return r.getFailedPaymentsSQLC(ctx, tenantID, limit)
}

// GetRetryablePayments retrieves failed payments that still have retries left.
func (r *PaymentRepository) GetRetryablePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return r.getRetryablePaymentsSQLC(ctx, tenantID)
}

// GetExpiredPayments retrieves expired pending payments.
func (r *PaymentRepository) GetExpiredPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return r.getExpiredPaymentsSQLC(ctx, tenantID)
}

// GetPaymentStats retrieves payment statistics for a tenant.
func (r *PaymentRepository) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	return r.getPaymentStatsSQLC(ctx, tenantID, from, to)
}

// GetPaymentVolumeByPeriod retrieves payment volume grouped by period.
func (r *PaymentRepository) GetPaymentVolumeByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.PaymentVolume, error) {
	return r.getPaymentVolumeByPeriodSQLC(ctx, tenantID, period, from, to)
}

// GetCommissionPayments retrieves payments related to commissions.
func (r *PaymentRepository) GetCommissionPayments(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Payment, error) {
	return r.getCommissionPaymentsSQLC(ctx, tenantID, from, to)
}

// BulkUpdateStatus updates the status of multiple payments.
func (r *PaymentRepository) BulkUpdateStatus(ctx context.Context, paymentIDs []sharedDomain.ID, status domain.PaymentStatus, reason string) error {
	return r.BulkUpdateStatusCtx(ctx, paymentIDs, status, reason)
}

// BulkCancel cancels multiple pending/processing payments.
func (r *PaymentRepository) BulkCancel(ctx context.Context, paymentIDs []sharedDomain.ID, reason string, cancelledBy sharedDomain.ID) error {
	return r.BulkCancelCtx(ctx, paymentIDs, reason)
}

// DeleteOldPayments deletes old terminal payments (cleanup operation).
func (r *PaymentRepository) DeleteOldPayments(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	return r.DeleteOldPaymentsCtx(ctx, olderThan, limit)
}
