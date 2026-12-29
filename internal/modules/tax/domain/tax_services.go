package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// tax_services.go — the expanded tax service (property tax redesign P0.5e): the services an agency can sell on top
// of paying the tax, each with how it is counted. Prices are the agency's (zero until it sets one) and an owner is
// charged only for the services they signed for, at the price they signed.

// Services of the expanded tax service.
const (
	// ServiceReconstruction: collecting and recording the past years of a taxpayer, reconciling arrears (once per taxpayer).
	ServiceReconstruction = "history_reconstruction"
	// ServiceReconstructionYear: each year of history before the engagement, on top of the reconstruction.
	ServiceReconstructionYear = "history_year"
	// ServiceCollection: a visit to the tax office (or a session online) to obtain documents, per visit.
	ServiceCollection = "document_collection"
	// ServiceCertificate: a tax certificate obtained, per certificate.
	ServiceCertificate = "certificate"
	// ServiceRepresentation: going to the tax office for a difference, a relief or an arrears plan, per case.
	ServiceRepresentation = "representation"
)

// Units services are counted in.
const (
	UnitOnce        = "once"
	UnitYear        = "year"
	UnitVisit       = "visit"
	UnitCertificate = "certificate"
	UnitCase        = "case"
)

// TaxServiceDef is a service of the catalog.
type TaxServiceDef struct {
	Code string
	Unit string
}

// TaxServices is the catalog, in display order. The tax report and the document pack are part of the management
// service and never charged (RG7).
var TaxServices = []TaxServiceDef{
	{ServiceReconstruction, UnitOnce}, {ServiceReconstructionYear, UnitYear}, {ServiceCollection, UnitVisit},
	{ServiceCertificate, UnitCertificate}, {ServiceRepresentation, UnitCase},
}

// TaxServiceUnit returns a service's unit, ok false for a service not in the catalog.
func TaxServiceUnit(code string) (string, bool) {
	for _, s := range TaxServices {
		if s.Code == code {
			return s.Unit, true
		}
	}
	return "", false
}

// Error codes of the expanded tax service.
const (
	ErrCodeServiceUnknown      = "tax.service.unknown"
	ErrCodeServiceItemNotFound = "tax.service.item_not_found"
	ErrCodeServiceItemCharged  = "tax.service.item_charged"
	ErrCodeServiceInvalid      = "tax.service.invalid"
	// ErrCodeServiceNoProperty: a charge is booked on a property of the owner's tax files; the owner has none.
	ErrCodeServiceNoProperty = "tax.service.no_property"
)

// TaxServiceItem is work done for an owner: Amount is what it costs them (zero when they did not sign for the
// service), TransactionID the charge once posted.
type TaxServiceItem struct {
	ID                domain.ID
	TenantID          domain.ID
	OwnerID           domain.ID
	TaxpayerProfileID *domain.ID
	Service           string
	FiscalYear        int
	Quantity          int
	UnitAmount        int64
	Amount            int64
	Currency          string
	Description       string
	SourceKey         string
	PerformedOn       time.Time
	TransactionID     *domain.ID
	CreatedBy         *domain.ID
	CreatedAt         time.Time
}
