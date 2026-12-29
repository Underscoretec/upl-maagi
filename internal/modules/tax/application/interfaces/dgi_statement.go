package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// dgi_statement.go — persistence port of property tax increment P0.4f: DGI account statements, and the lookups
// that match a statement row to a tax file. Every method joins the caller's transaction when there is one.

// StatementFilter selects statements.
type StatementFilter struct {
	OwnerID           *domain.ID
	TaxpayerProfileID *domain.ID
	Status            string
	// FileMissing, when set, keeps the statements without (true) or with (false) their file.
	FileMissing *bool
	Offset      int
	Limit       int
}

// StatementListItem is a statement without its rows, as the list shows it.
type StatementListItem struct {
	taxDomain.DgiAccountStatement
	OwnerName       string
	RowCount        int64
	DifferenceCount int64
	// OpenDifferenceRows counts the rows whose differences are not resolved yet.
	OpenDifferenceRows int64
}

// DossierHit is a tax file a statement row may belong to.
type DossierHit struct {
	DossierID         domain.ID
	TaxpayerProfileID *domain.ID
	TaxpayerOwnerID   domain.ID
	AssetID           domain.ID
	FiscalYear        int
}

// AssetHit is a taxable asset carrying a cadastral reference, with how it relates to a statement's taxpayer.
type AssetHit struct {
	AssetID domain.ID
	// OwnerMatch: a property of the asset belongs to the statement's owner. ProfileMatch: the asset has a tax
	// file of the statement's taxpayer profile. OtherOwner: a property of the asset belongs to another owner.
	OwnerMatch, ProfileMatch, OtherOwner bool
}

// AppliedWithholding is one Part 3 line of a recorded statement: renter withholding the DGI applied to a notice, with
// the notice's fiscal year (P0.5d2).
type AppliedWithholding struct {
	OwnerID            domain.ID
	StatementID        domain.ID
	StatementAt        time.Time
	PayerAccountNumber string
	ReceiptNumber      string
	AppliedAmount      int64
	DatedOn            *time.Time
	FiscalYear         int
}

// DgiStatementRepository stores DGI account statements.
type DgiStatementRepository interface {
	// Insert stores a draft with its rows.
	Insert(ctx context.Context, s *taxDomain.DgiAccountStatement) error
	// Get returns the statement with its rows, or nil when not found.
	Get(ctx context.Context, tenantID, id domain.ID) (*taxDomain.DgiAccountStatement, error)
	// GetForUpdate is Get with the statement row locked until the transaction ends.
	GetForUpdate(ctx context.Context, tenantID, id domain.ID) (*taxDomain.DgiAccountStatement, error)
	// ReplaceDraft replaces a draft's header, total row and rows; a statement recorded meanwhile is refused
	// (tax.statement.already_recorded).
	ReplaceDraft(ctx context.Context, s *taxDomain.DgiAccountStatement) error
	// SaveRecorded marks the statement recorded and stores each row's outcome.
	SaveRecorded(ctx context.Context, s *taxDomain.DgiAccountStatement) error
	// SetFile stores the statement's file, whatever its status (tax.statement.not_found when there is none).
	SetFile(ctx context.Context, s *taxDomain.DgiAccountStatement) error
	// SetRowResolution stores the resolution of a row's differences (tax.statement.difference_resolved when the row
	// was resolved meanwhile).
	SetRowResolution(ctx context.Context, row *taxDomain.DgiStatementRow) error
	// ReceiptNumbersOnDossier returns the receipt numbers MAAGI holds for a tax file's payments (upper case, no spaces)
	// with the amount each covers on the file (P0.5d).
	ReceiptNumbersOnDossier(ctx context.Context, tenantID, dossierID domain.ID) (map[string]int64, error)
	List(ctx context.Context, tenantID domain.ID, f StatementFilter) ([]StatementListItem, int64, error)

	// FindDossiersByArticle returns the tax files whose notice (not cancelled) carries the article number.
	FindDossiersByArticle(ctx context.Context, tenantID domain.ID, article string) ([]DossierHit, error)
	// FindDossiersByYearAndCadastre returns the tax files of a fiscal year whose asset carries the cadastral
	// reference (in its normalised form).
	FindDossiersByYearAndCadastre(ctx context.Context, tenantID domain.ID, countryCode string, year int, cadastral string) ([]DossierHit, error)
	// FindAssetsByCadastre returns the assets carrying the cadastral reference (normalised) and how each
	// relates to the taxpayer.
	FindAssetsByCadastre(ctx context.Context, tenantID, ownerID, profileID domain.ID, cadastral string) ([]AssetHit, error)
	// SumWithholdingAwaiting is the renter withholding of an owner and a fiscal year, on properties of the asset,
	// whose proof is still awaited.
	SumWithholdingAwaiting(ctx context.Context, tenantID, ownerID domain.ID, fiscalYear int, assetID domain.ID) (int64, error)
}
