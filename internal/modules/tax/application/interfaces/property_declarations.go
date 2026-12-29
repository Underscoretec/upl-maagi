package interfaces

import (
	"context"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// property_declarations.go — the ports of the property declarations on the tax files (property tax redesign P1.3).

// DeclarationListFilter narrows the declarations list; empty fields do not filter.
type DeclarationListFilter struct {
	FiscalYear       *int
	Status           string
	Kind             string
	Category         string
	Search           string
	OwnerID          *sharedDomain.ID
	DossierID        *sharedDomain.ID
	IncludeCancelled bool
	// DeadlineState (on_track, past_internal_target, legally_overdue) is applied by the service, not the query.
	DeadlineState string
}

// DeclarationListItem is a declaration with the taxpayer and parcel the list shows.
type DeclarationListItem struct {
	Declaration             *domain.PropertyDeclaration
	OwnerName               string
	OwnerSalutation         string
	OwnerCode               string
	AssetLabel              string
	AssetAuthorityReference string
}

// DeclarationDossier is a tax file with what a declaration needs.
type DeclarationDossier struct {
	ID                  sharedDomain.ID
	AssetID             sharedDomain.ID
	AssetLabel          string
	AssetReference      string
	ProfileID           *sharedDomain.ID
	OwnerID             sharedDomain.ID
	Status              string
	Currency            string
	FiscalYear          int
	CountryCode         string
	RuleSetID           string
	TaxpayerType        string
	TaxpayerSubcategory string
	HasAnnual           bool
}

// PropertyDeclarationRepository stores the declarations and reads what their forms print.
type PropertyDeclarationRepository interface {
	Create(ctx context.Context, d *domain.PropertyDeclaration) error
	Save(ctx context.Context, d *domain.PropertyDeclaration) error
	// Get returns nil when the declaration is not found.
	Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.PropertyDeclaration, error)
	List(ctx context.Context, tenantID sharedDomain.ID, f DeclarationListFilter) ([]DeclarationListItem, error)
	// Dossier returns nil when the tax file is not found.
	Dossier(ctx context.Context, tenantID, id sharedDomain.ID) (*DeclarationDossier, error)
	CampaignDossiers(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int) ([]DeclarationDossier, error)
	// FiscalYearRuleSet returns the country and rule set of the agency's fiscal year; empty when the year is not open.
	FiscalYearRuleSet(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int) (country, ruleSetID string, err error)
	FormTaxpayer(ctx context.Context, tenantID, ownerID sharedDomain.ID) (domain.DeclarationFormTaxpayer, error)
	FormProperties(ctx context.Context, tenantID, assetID sharedDomain.ID) ([]domain.DeclarationFormProperty, error)
	FormLeases(ctx context.Context, tenantID, assetID sharedDomain.ID, year int, currency string) ([]domain.DeclarationFormLease, error)
}

// DeclarationFeeCharge is a declaration fee to charge to the owner once the declaration is filed.
type DeclarationFeeCharge struct {
	DeclarationID sharedDomain.ID
	OwnerID       sharedDomain.ID
	PropertyID    *sharedDomain.ID
	FiscalYear    int
	AssetLabel    string
	Total         int64
	Currency      string
	On            time.Time
}

// DeclarationFeePoster charges a declaration fee to the owner (an agency fee on the owner's account), once per
// declaration.
type DeclarationFeePoster interface {
	PostDeclarationFee(ctx context.Context, tenantID sharedDomain.ID, c DeclarationFeeCharge) error
}
