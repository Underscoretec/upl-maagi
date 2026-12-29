package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// tax_documents.go — the reads and writes behind a taxpayer's documents (property tax redesign P0.5b).

// DossierDocumentFact is a tax file of the taxpayer with its notice.
type DossierDocumentFact struct {
	DossierID  domain.ID
	FiscalYear int
	AssetLabel string
	// AssetReference is the asset's reference at the tax authority (the cadastral or land title reference).
	AssetReference string
	Properties     string
	NoticeID       *domain.ID
	ArticleNumber  string
	NoticeFile     bool
	AccountingPost string
}

// ReceiptDocumentFact is a payment of the taxpayer that needs a receipt.
type ReceiptDocumentFact struct {
	PaymentKind    string // payment_center or owner
	PaymentKey     domain.ID
	PaidOn         *time.Time
	Amount         int64
	Currency       string
	FiscalYear     int
	AccountingPost string
	Held           bool
	ReceiptID      *domain.ID
}

// StatementDocumentFact is a recorded statement of the taxpayer.
type StatementDocumentFact struct {
	ID          domain.ID
	StatementAt time.Time
	HasFile     bool
}

// TaxpayerDocumentFacts is everything a taxpayer's documents are read from.
type TaxpayerDocumentFacts struct {
	ProfileID       domain.ID
	OwnerID         domain.ID
	CountryCode     string
	AccountingPost  string
	OwnerName       string
	OwnerSalutation string
	OwnerCode       string
	// UnpaidDue is what is overdue on the taxpayer's tax files (any year).
	UnpaidDue    int64
	FirstYear    int
	Dossiers     []DossierDocumentFact
	Receipts     []ReceiptDocumentFact
	Statements   []StatementDocumentFact
	Certificates []taxDomain.TaxCertificate
	Items        []taxDomain.DocumentItem
}

// DocumentRequest is one request to the owner or the tax office.
type DocumentRequest struct {
	ID                domain.ID
	TenantID          domain.ID
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	RequestedFrom     string
	Note              string
	SentAt            *time.Time
	CreatedBy         domain.ID
	CreatedAt         time.Time
}

// OfficeDocumentItem is a document requested at the tax office, with its taxpayer's owner.
type OfficeDocumentItem struct {
	taxDomain.DocumentItem
	OwnerName       string
	OwnerSalutation string
	CreatedAt       time.Time
}

// TaxDocumentRepository stores document items, requests and certificates and reads the facts.
type TaxDocumentRepository interface {
	// TaxpayerDocumentFacts returns the facts of a taxpayer profile, nil when it does not exist.
	TaxpayerDocumentFacts(ctx context.Context, tenantID, profileID domain.ID) (*TaxpayerDocumentFacts, error)
	UpsertItems(ctx context.Context, items []taxDomain.DocumentItem) error
	DeleteItem(ctx context.Context, tenantID, profileID domain.ID, key string) error
	InsertRequest(ctx context.Context, r DocumentRequest) error
	OfficeItems(ctx context.Context, tenantID domain.ID) ([]OfficeDocumentItem, error)
	TaxpayersMissingYearStatement(ctx context.Context, tenantID domain.ID, year int) ([]TaxpayerWithoutAccountNumber, error)
	GetCertificate(ctx context.Context, tenantID, id domain.ID) (*taxDomain.TaxCertificate, error)
	InsertCertificate(ctx context.Context, c *taxDomain.TaxCertificate) error
	UpdateCertificate(ctx context.Context, c *taxDomain.TaxCertificate) error
	DeleteCertificate(ctx context.Context, tenantID, id domain.ID) error

	// Requests to the owner (P0.5b2).
	// OwnerItems returns the documents asked of owners, not answered or answered with a file to check.
	OwnerItems(ctx context.Context, tenantID domain.ID) ([]OfficeDocumentItem, error)
	// SetOwnerAnswer stores the owner's answer to a document asked of them; false when no such request is open.
	SetOwnerAnswer(ctx context.Context, tenantID, profileID, ownerID domain.ID, key, status string, fileID *domain.ID, note string, at time.Time) (bool, error)
	// OwnerRequestsToRemind returns the requests to owners sent before cutoff, not reminded, with documents unanswered.
	OwnerRequestsToRemind(ctx context.Context, tenantID domain.ID, cutoff time.Time) ([]DocumentRequest, error)
	RequestItems(ctx context.Context, tenantID, requestID domain.ID) ([]taxDomain.DocumentItem, error)
	// GetRequest returns a request, nil when not found.
	GetRequest(ctx context.Context, tenantID, requestID domain.ID) (*DocumentRequest, error)
	SetRequestReminded(ctx context.Context, tenantID, requestID domain.ID, at time.Time) error
	// HeldFile returns the stored file of a held document (kind and the record that holds it), nil when it has none.
	HeldFile(ctx context.Context, tenantID, profileID domain.ID, kind string, recordID domain.ID) (*domain.ID, error)
	// OwnerProfiles returns an owner's taxpayer profiles.
	OwnerProfiles(ctx context.Context, tenantID, ownerID domain.ID) ([]domain.ID, error)
}

// TaxAuthorizationRepository stores the owners' tax authorizations (P0.5b2).
type TaxAuthorizationRepository interface {
	Insert(ctx context.Context, a *taxDomain.TaxAuthorization) error
	Get(ctx context.Context, tenantID, id domain.ID) (*taxDomain.TaxAuthorization, error)
	// Live returns the taxpayer's proposed or approved authorization, nil when none.
	Live(ctx context.Context, tenantID, profileID domain.ID) (*taxDomain.TaxAuthorization, error)
	List(ctx context.Context, tenantID domain.ID, profileID, ownerID *domain.ID) ([]taxDomain.TaxAuthorization, error)
	UpdateStatus(ctx context.Context, a *taxDomain.TaxAuthorization) error
}
