package interfaces

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// tax_payment_record.go — persistence port of property tax increment P0.4f: payments to the tax authority written
// outside the Payment Center (a payment by the owner, a statement's opening payment, the migration's paid to
// date). Every method joins the caller's transaction when there is one.

// TaxPaymentRecord is one row of tax.tax_payments written by P0.4f: a payment of one instalment, or a mobile
// payment in progress (no instalment, never counted as paid).
type TaxPaymentRecord struct {
	ID        domain.ID
	TenantID  domain.ID
	ProfileID domain.ID // the taxpayer profile (tax_account_id)
	DossierID domain.ID
	// InstallmentID is the instalment paid; nil for a payment in progress.
	InstallmentID *domain.ID
	// GroupID ties the rows of one payment by the owner together.
	GroupID     *domain.ID
	StatementID *domain.ID
	Source      string
	Status      string
	Number      string
	Amount      int64
	Currency    string
	PaidOn      time.Time
	PaidBy      string
	// AccountingPost is where the payment was made, kept with the payment.
	AccountingPost string
	ReceiptNumber  string
	ReceiptStatus  string
	// ReceiptID is the receipt record that proves the payment; ReceiptRecordNumber its number.
	ReceiptID           *domain.ID
	ReceiptRecordNumber string
	TaxYear             int
	Quarter             *int
	Notes               string
	// ReplacedBy maps what replaced part of an opening payment (F2) to its amount.
	ReplacedBy map[string]int64
	CreatedBy  domain.ID
	CreatedAt  time.Time
}

// TaxPaymentRecordView is a payment as the tax file lists it, with the instalment it pays.
type TaxPaymentRecordView struct {
	TaxPaymentRecord
	InstallmentNumber int
	InstallmentDue    *time.Time
	// FiscalYear is the year of the tax file the payment belongs to.
	FiscalYear int
}

// PayableInstalment is an instalment still to pay, in the order a payment by the owner takes them.
type PayableInstalment struct {
	ID         domain.ID
	DossierID  domain.ID
	FiscalYear int
	Number     int
	DueDate    time.Time
	Room       int64
}

// TaxPaymentRecordRepository stores the payments written outside the Payment Center.
type TaxPaymentRecordRepository interface {
	// Insert stores the payments (a replay of the same id inserts nothing) and returns how many it inserted.
	Insert(ctx context.Context, records []*TaxPaymentRecord) (int, error)
	// ListForDossier returns the tax file's payments outside the Payment Center, newest first.
	ListForDossier(ctx context.Context, tenantID, dossierID domain.ID) ([]TaxPaymentRecordView, error)
	// ListGroup returns the rows of one payment, locked.
	ListGroup(ctx context.Context, tenantID, groupID domain.ID) ([]*TaxPaymentRecord, error)
	// Cancel cancels the payments (they stop counting as paid) and returns the instalments to recompute.
	Cancel(ctx context.Context, tenantID domain.ID, ids []domain.ID, by domain.ID) ([]domain.ID, error)
	// ListInProgress returns the payments in progress a statement wrote for the tax file, locked.
	ListInProgress(ctx context.Context, tenantID, dossierID domain.ID) ([]*TaxPaymentRecord, error)
	// RecomputeInstallments locks the instalments (id order) and recomputes their paid amount and status.
	RecomputeInstallments(ctx context.Context, tenantID domain.ID, ids []domain.ID) error
	// ReplaceOpeningPayments lowers the tax file's opening payments (written by statements) by up to amount, in
	// the order they were applied, for a payment recorded later (F2). The key says which payment replaces them: the
	// same key replaces nothing twice. It returns what it replaced and the instalments to recompute.
	ReplaceOpeningPayments(ctx context.Context, tenantID, dossierID domain.ID, key string, amount int64) (int64, []domain.ID, error)
	// ListPayableInstalments returns the instalments of the owner's asset still to pay, of a fiscal year and the
	// years before it, oldest first.
	ListPayableInstalments(ctx context.Context, tenantID, ownerID, assetID domain.ID, countryCode string, maxFiscalYear int) ([]PayableInstalment, error)
	// ListDossiersForCredit returns the tax files a credit of an owner, for a property and a fiscal year, applies to.
	ListDossiersForCredit(ctx context.Context, tenantID, ownerID, propertyID domain.ID, fiscalYear int) ([]domain.ID, error)
}

// OpeningPaymentReplacer lowers the opening payments of the tax files a verified renter withholding credit applies
// to (F2): the credit stands for what the DGI showed as paid. Implemented by the tax payments service.
type OpeningPaymentReplacer interface {
	ReplaceForCredit(ctx context.Context, tenantID, ownerID, propertyID domain.ID, fiscalYear int, key string, amount int64) error
}
