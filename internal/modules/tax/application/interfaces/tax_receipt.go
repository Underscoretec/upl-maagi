package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// tax_receipt.go — persistence port of property tax increment P0.4d: DGI receipts and the payments they prove.
// Every method joins the caller's transaction when there is one.

// ReceiptFilter selects receipts.
type ReceiptFilter struct {
	AccountingPost    string
	Status            string
	FileMissing       *bool
	TaxpayerProfileID *domain.ID
	DateFrom, DateTo  *time.Time
	// Search matches the receipt's number.
	Search string
	Offset int
	Limit  int
}

// ReceiptCandidateFilter selects the payments a receipt may be given.
type ReceiptCandidateFilter struct {
	AccountingPost   string
	DateFrom, DateTo *time.Time
	DossierID        *domain.ID
}

// ReceiptCandidate is a payment no receipt proves yet, with what the receipt picker shows.
type ReceiptCandidate struct {
	// Kind is allocation (a sent Payment Center payment) or payment (a payment by the owner).
	Kind             string
	ID               domain.ID
	DossierID        domain.ID
	OwnerID          domain.ID
	OwnerName        string
	OwnerSalutation  string
	AssetLabel       string
	FiscalYear       int
	InstalmentNumber int
	AccountingPost   string
	Amount           int64
	Currency         string
	PaidOn           time.Time
	ArticleNumber    string
}

// ReceiptListItem is a receipt without its lines, as the list shows it.
type ReceiptListItem struct {
	taxDomain.Receipt
	LineCount  int64
	LinesTotal int64
}

// ProvablePayment is a payment a receipt may prove, locked while the receipt is written: a Payment Center
// allocation or a payment outside it.
type ProvablePayment struct {
	// AllocationID or PaymentID: the payment's id (one of them).
	AllocationID *domain.ID
	PaymentID    *domain.ID
	// GroupID is the payment group of a payment outside the Payment Center.
	GroupID *domain.ID
	// Source is payment_center for an allocation, else the source of the payment (owner_direct, ...).
	Source string
	// Counted: the payment counts as paid (a sent allocation, a completed payment).
	Counted        bool
	AccountingPost string
	Amount         int64
	Currency       string
	DossierID      domain.ID
	OwnerID        domain.ID
	// TaxpayerProfileID is the taxpayer profile of the payment's tax file, set by LockUnprovenByArticle.
	TaxpayerProfileID *domain.ID
	// ReceiptID is the receipt that already holds the payment, when it does.
	ReceiptID     *domain.ID
	ReceiptStatus string
	ArticleNumber string
}

// TaxReceiptRepository stores DGI receipts and their lines.
type TaxReceiptRepository interface {
	// Insert stores a receipt with its lines; a number already recorded at the post is refused
	// (tax.receipt.duplicate).
	Insert(ctx context.Context, r *taxDomain.Receipt) error
	// Get returns the receipt with its lines, or nil when not found.
	Get(ctx context.Context, tenantID, id domain.ID) (*taxDomain.Receipt, error)
	// GetForUpdate is Get with the receipt row locked until the transaction ends.
	GetForUpdate(ctx context.Context, tenantID, id domain.ID) (*taxDomain.Receipt, error)
	// GetByNumberForUpdate returns the receipt of a number at an accounting post, locked, or nil.
	GetByNumberForUpdate(ctx context.Context, tenantID domain.ID, post, number string) (*taxDomain.Receipt, error)
	// Save replaces the receipt's fields and lines; a number already recorded at the post is refused.
	Save(ctx context.Context, r *taxDomain.Receipt) error
	// Delete removes the receipt and its lines.
	Delete(ctx context.Context, tenantID, id domain.ID) error
	List(ctx context.Context, tenantID domain.ID, f ReceiptFilter) ([]ReceiptListItem, int64, error)
	// Candidates lists the payments no receipt proves yet (sent Payment Center payments, completed payments by the owner).
	Candidates(ctx context.Context, tenantID domain.ID, f ReceiptCandidateFilter) ([]ReceiptCandidate, error)

	// LockPayments locks the allocations and the payments named, the latter found by their id or by the group id
	// of the payment they belong to, and returns them.
	LockPayments(ctx context.Context, tenantID domain.ID, allocationIDs, paymentIDs []domain.ID) ([]ProvablePayment, error)
	// LockUnprovenByArticle locks the counted payments no receipt proves yet whose tax file's notice carries one of
	// the article numbers (sent Payment Center payments and completed payments by the owner), with their taxpayer.
	LockUnprovenByArticle(ctx context.Context, tenantID domain.ID, articles []string) ([]ProvablePayment, error)
	// SetPaymentsReceipt sets the receipt and the receipt status of the payments (a nil receipt clears it).
	SetPaymentsReceipt(ctx context.Context, tenantID domain.ID, receiptID *domain.ID, status string, allocationIDs, paymentIDs []domain.ID) error
	// SetReceiptPaymentsStatus sets the receipt status of every payment the receipt proves.
	SetReceiptPaymentsStatus(ctx context.Context, tenantID, receiptID domain.ID, status string) error
	// LineScopes returns the receipt's lines with the tax file and owner of each payment.
	LineScopes(ctx context.Context, tenantID, receiptID domain.ID) ([]taxDomain.ReceiptLineScope, error)
	// RemovePaymentLines removes the lines of payments (cancelled) and returns the receipts they were on.
	RemovePaymentLines(ctx context.Context, tenantID domain.ID, paymentIDs []domain.ID) ([]domain.ID, error)
}

// OwnerPaymentReceipts is what the tax payment record service needs of receipts: a payment by the owner typed with
// a receipt number gets its receipt at once, and a cancelled one leaves its receipt. Implemented by the receipt
// service; every method joins the caller's transaction.
type OwnerPaymentReceipts interface {
	RecordForOwnerPayment(ctx context.Context, in OwnerPaymentReceiptInput) error
	RemovePayments(ctx context.Context, tenantID domain.ID, paymentIDs []domain.ID) error
}

// OwnerPaymentReceiptRow is a row of a payment by the owner, with what the receipt line shows.
type OwnerPaymentReceiptRow struct {
	PaymentID     domain.ID
	ArticleNumber string
	Amount        int64
}

// OwnerPaymentReceiptInput is the receipt of a payment by the owner typed with a receipt number.
type OwnerPaymentReceiptInput struct {
	TenantID          domain.ID
	Number            string
	Date              time.Time
	AccountingPost    string
	TaxpayerProfileID domain.ID
	Currency          string
	Amount            int64
	Rows              []OwnerPaymentReceiptRow
	By                domain.ID
}
