package interfaces

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// tax_tasks.go — the records that need a task (property tax redesign P0.5a): the reads the tax tasks sync makes.

// StatementNeedingFile is a recorded statement whose file is not attached.
type StatementNeedingFile struct {
	StatementID       domain.ID
	OwnerID           domain.ID
	TaxpayerProfileID domain.ID
	OwnerName         string
	OwnerSalutation   string
	OwnerCode         string
	StatementAt       time.Time
}

// OpenStatementDifference is a recorded statement row whose differences are not resolved.
type OpenStatementDifference struct {
	RowID           domain.ID
	StatementID     domain.ID
	Position        int
	FiscalYear      int
	ArticleNumber   string
	DossierID       *domain.ID
	Codes           []string
	OwnerID         domain.ID
	OwnerName       string
	OwnerSalutation string
	OwnerCode       string
	StatementAt     time.Time
	FileMissing     bool
}

// PaymentAwaitingReceipt is one payment to the tax authority that counts and has no receipt: a Payment Center
// payment (one disbursement at one accounting post) or a payment the owner made.
type PaymentAwaitingReceipt struct {
	// Kind is "payment_center" (Key is the disbursement) or "owner" (Key is the payment or its group).
	Kind            string
	Key             domain.ID
	PaidAt          time.Time
	PaymentCount    int64
	Amount          int64
	Currency        string
	AccountingPost  string
	OwnerCount      int64
	OwnerID         *domain.ID
	OwnerName       string
	OwnerSalutation string
	DossierID       *domain.ID
}

// TaxpayerWithoutAccountNumber is a taxpayer profile with a tax file in the year and no taxpayer account number.
type TaxpayerWithoutAccountNumber struct {
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	OwnerName         string
	OwnerSalutation   string
	OwnerCode         string
	DossierCount      int64
}

// TaxTaskRecordRepository reads the records that need a task.
type TaxTaskRecordRepository interface {
	StatementsWithoutFile(ctx context.Context, tenantID domain.ID) ([]StatementNeedingFile, error)
	OpenStatementDifferences(ctx context.Context, tenantID domain.ID) ([]OpenStatementDifference, error)
	PaymentsWithoutReceipt(ctx context.Context, tenantID domain.ID) ([]PaymentAwaitingReceipt, error)
	TaxpayersWithoutAccountNumber(ctx context.Context, tenantID domain.ID, fiscalYear int) ([]TaxpayerWithoutAccountNumber, error)
}
