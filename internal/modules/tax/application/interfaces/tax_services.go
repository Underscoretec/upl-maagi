package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// tax_services.go — the reads and writes behind the expanded tax service (property tax redesign P0.5e).

// TaxServicePrice is a price of a service: the agency's default, or what an owner signed.
type TaxServicePrice struct {
	Service  string
	Amount   int64
	Currency string
	SignedOn *time.Time
}

// TaxTaskMinutes is the time spent on tax tasks of a year for one owner ("" OwnerID: tasks naming no owner).
type TaxTaskMinutes struct {
	OwnerID string
	Minutes int64
	Done    int64
}

// ServiceOwner is an owner's name and code.
type ServiceOwner struct {
	Name       string
	Code       string
	Salutation string
}

// TaxServiceRepository stores prices, owners' services and the work done.
type TaxServiceRepository interface {
	Prices(ctx context.Context, tenantID domain.ID) ([]TaxServicePrice, error)
	SetPrices(ctx context.Context, tenantID domain.ID, prices []TaxServicePrice, by domain.ID, at time.Time) error
	OwnerServices(ctx context.Context, tenantID, ownerID domain.ID) ([]TaxServicePrice, error)
	// ReplaceOwnerServices replaces what the owner signed for.
	ReplaceOwnerServices(ctx context.Context, tenantID, ownerID domain.ID, services []TaxServicePrice, by domain.ID, at time.Time) error
	// InsertItem records work done; false when the same work (owner, service, source) is recorded.
	InsertItem(ctx context.Context, it *taxDomain.TaxServiceItem) (bool, error)
	SetItemTransaction(ctx context.Context, tenantID, id, transactionID domain.ID) error
	GetItem(ctx context.Context, tenantID, id domain.ID) (*taxDomain.TaxServiceItem, error)
	// DeleteItem removes work not charged; false when it is charged or gone.
	DeleteItem(ctx context.Context, tenantID, id domain.ID) (bool, error)
	Items(ctx context.Context, tenantID domain.ID, ownerID *domain.ID, fiscalYear *int) ([]taxDomain.TaxServiceItem, error)
	TaskMinutes(ctx context.Context, tenantID domain.ID, fiscalYear int) ([]TaxTaskMinutes, error)
	OwnerNames(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[domain.ID]ServiceOwner, error)
	// OwnerTaxProperty returns a property of the owner's tax files (the taxpayer's when given), nil when none.
	OwnerTaxProperty(ctx context.Context, tenantID, ownerID domain.ID, profileID *domain.ID) (*domain.ID, error)
}
