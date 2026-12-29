package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// tax_payment_allocation.go — persistence port of property tax increment P0.4b: instalments paid by payments to
// the tax authority. Every method joins the caller's transaction when there is one.

// InstallmentForAllocation is an instalment locked while a payment allocates it.
type InstallmentForAllocation struct {
	ID         domain.ID
	DossierID  domain.ID
	Number     int
	DueDate    time.Time
	Status     string
	Amount     int64
	Paid       int64
	Currency   string
	OwnerID    domain.ID
	AssetID    domain.ID
	FiscalYear int
	// AccountingPost is the post the taxpayer profile names (normalized), not yet checked against the pack.
	AccountingPost string
	// PropertyID is the first property the asset covers (the ledger leg's property).
	PropertyID *domain.ID
}

// TaxPaymentAllocationView is an allocation with the owner, asset and instalment it pays.
type TaxPaymentAllocationView struct {
	ID                domain.ID
	DisbursementID    domain.ID
	DossierID         domain.ID
	InstallmentID     domain.ID
	OwnerID           domain.ID
	OwnerName         string
	OwnerSalutation   string
	AssetLabel        string
	FiscalYear        int
	InstallmentNumber int
	DueDate           time.Time
	AccountingPost    string
	Amount            int64
	FromReserve       int64
	Advance           int64
	Currency          string
	Status            string
	ReceiptStatus     string
	// ReceiptID and ReceiptNumber name the receipt that proves the payment, when there is one.
	ReceiptID     *domain.ID
	ReceiptNumber string
	SentAt        *time.Time
	ReleasedAt    *time.Time
	CreatedAt     time.Time
}

// TaxPaymentAllocationViewFilter selects allocations of some payments or of one tax file.
type TaxPaymentAllocationViewFilter struct {
	DisbursementIDs []domain.ID
	DossierID       *domain.ID
}

// TaxPaymentAllocationRepository stores tax payment allocations.
type TaxPaymentAllocationRepository interface {
	// LockInstallmentsForAllocation locks the instalments (id order) and returns those that belong to a tax file.
	LockInstallmentsForAllocation(ctx context.Context, tenantID domain.ID, ids []domain.ID) ([]InstallmentForAllocation, error)
	// PlannedForInstallments is what payments not yet sent hold on each instalment.
	PlannedForInstallments(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[domain.ID]int64, error)
	// FindPlanForAsset returns the owner's funding plan and version covering the asset, or nils.
	FindPlanForAsset(ctx context.Context, tenantID, ownerID, assetID domain.ID) (planID, versionID *domain.ID, err error)
	// Insert saves planned allocations (a replay of the same id inserts nothing).
	Insert(ctx context.Context, allocations []*taxDomain.TaxPaymentAllocation) error
	// ListByDisbursement returns a payment's allocations, of one status when status is not empty.
	ListByDisbursement(ctx context.Context, tenantID, disbursementID domain.ID, status taxDomain.TaxPaymentAllocationStatus) ([]*taxDomain.TaxPaymentAllocation, error)
	// MarkSent marks a planned allocation sent; false when it was not planned any more (a replay).
	MarkSent(ctx context.Context, tenantID, id domain.ID, ledgerTransactionID *domain.ID, at time.Time) (bool, error)
	// ReleaseByDisbursement releases a payment's planned allocations and returns how many.
	ReleaseByDisbursement(ctx context.Context, tenantID, disbursementID domain.ID, at time.Time) (int64, error)
	// RecomputeInstallmentPaid recomputes an instalment's paid amount and status from its payments and sent
	// allocations.
	RecomputeInstallmentPaid(ctx context.Context, tenantID, installmentID domain.ID) error
	// PlannedFromReserve is each owner's reserve part held by payments not yet sent, other than exclude.
	PlannedFromReserve(ctx context.Context, tenantID domain.ID, exclude *domain.ID, ownerIDs []domain.ID) (map[domain.ID]int64, error)
	ListViews(ctx context.Context, tenantID domain.ID, filter TaxPaymentAllocationViewFilter) ([]TaxPaymentAllocationView, error)
}
