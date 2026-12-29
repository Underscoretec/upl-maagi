package interfaces

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// tax_register.go — the tax status register's read (property tax redesign P0.5a): one row per tax file of a fiscal
// year, amounts in minor units of the tax file's currency.

// RegisterFilter narrows the register at the database: one owner, a search on owner, property, asset and article.
type RegisterFilter struct {
	FiscalYearID domain.ID
	OwnerID      *domain.ID
	Search       string
}

// RegisterRow is one tax file of the register as read.
type RegisterRow struct {
	DossierID               domain.ID
	TaxableAssetID          domain.ID
	TaxpayerProfileID       *domain.ID
	OwnerID                 domain.ID
	OwnerName               string
	OwnerSalutation         string
	OwnerCode               string
	TaxpayerType            string
	AccountNumberMissing    bool
	Currency                string
	Status                  string
	Origin                  string
	AssetLabel              string
	AssetAuthorityReference string
	Properties              []DossierProperty
	ArticleNumber           string
	AccountingPost          string
	OwnerNote               string
	OwnerNoteUpdatedAt      *time.Time

	Assessed        int64
	NoticeCount     int64
	LinesToComplete int64
	// NoticesImported counts the notices imported and not yet checked against the paper notice.
	NoticesImported   int64
	PreviousAssessed  int64
	PreviousHasNotice bool
	// PreviousYearTotal is last year's tax the opening position gave when last year has no tax file; EstimatedTotal
	// the amount communicated to the owner before the notice (P0.4e).
	PreviousYearTotal *int64
	EstimatedTotal    *int64

	ObligationsTotal int64
	PaidTotal        int64
	CarriedForward   int64
	NextDueDate      *time.Time
	NextDueAmount    int64
	OverdueAmount    int64
	OverdueCount     int64
	PlannedAmount    int64

	PaidFromReserve    int64
	PaidByAdvance      int64
	PaidByOwner        int64
	PaidOpening        int64
	CreditsWithholding int64
	CreditsRelief      int64
	CreditsApplied     int64
	CreditsHeld        int64

	ReceiptsMissing       int64
	OwnerReceiptsMissing  int64
	LastStatementAt       *time.Time
	StatementFilesMissing int64
	OpenDifferenceRows    int64
	PaidNotBooked         bool
	HasActivePlan         bool
	HasProposedPlan       bool
}

// TaxRegisterRepository reads the register.
type TaxRegisterRepository interface {
	ListRegisterRows(ctx context.Context, tenantID domain.ID, f RegisterFilter) ([]RegisterRow, error)
}
