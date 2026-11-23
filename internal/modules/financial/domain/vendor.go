package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// VendorKind categorises the type of supplier/vendor.
type VendorKind string

const (
	VendorKindContractor           VendorKind = "contractor"
	VendorKindUtility              VendorKind = "utility"
	VendorKindInsurer              VendorKind = "insurer"
	VendorKindTaxAuthority         VendorKind = "tax_authority"
	VendorKindSoftware             VendorKind = "software"
	VendorKindProfessionalServices VendorKind = "professional_services"
	VendorKindLandlord             VendorKind = "landlord"
	VendorKindHOA                  VendorKind = "hoa"
	VendorKindOther                VendorKind = "other"
)

var validVendorKinds = map[VendorKind]struct{}{
	VendorKindContractor:           {},
	VendorKindUtility:              {},
	VendorKindInsurer:              {},
	VendorKindTaxAuthority:         {},
	VendorKindSoftware:             {},
	VendorKindProfessionalServices: {},
	VendorKindLandlord:             {},
	VendorKindHOA:                  {},
	VendorKindOther:                {},
}

// IsValid returns true if k is a known VendorKind value.
func (k VendorKind) IsValid() bool {
	_, ok := validVendorKinds[k]
	return ok
}

// VendorStatus represents the operational status of a vendor.
type VendorStatus string

const (
	VendorStatusActive    VendorStatus = "active"
	VendorStatusSuspended VendorStatus = "suspended"
	VendorStatusClosed    VendorStatus = "closed"
)

var validVendorStatuses = map[VendorStatus]struct{}{
	VendorStatusActive:    {},
	VendorStatusSuspended: {},
	VendorStatusClosed:    {},
}

// IsValid returns true if s is a known VendorStatus value.
func (s VendorStatus) IsValid() bool {
	_, ok := validVendorStatuses[s]
	return ok
}

// validVendorStatusTransitions defines the allowed vendor status transitions.
var validVendorStatusTransitions = map[VendorStatus][]VendorStatus{
	VendorStatusActive: {
		VendorStatusSuspended,
		VendorStatusClosed,
	},
	VendorStatusSuspended: {
		VendorStatusActive,
		VendorStatusClosed,
	},
	// closed is terminal
}

// VendorBankDetails holds banking information for vendor payment settlement.
type VendorBankDetails struct {
	BankName      string `json:"bank_name,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
	AccountHolder string `json:"account_holder,omitempty"`
	SwiftCode     string `json:"swift_code,omitempty"`
	IBAN          string `json:"iban,omitempty"`
	RoutingCode   string `json:"routing_code,omitempty"`
}

// Vendor is the aggregate for a supplier, contractor, utility company, or any
// external party the agency has a financial relationship with.
//
// When VendorKind == contractor, a corresponding row exists in
// maintenance.contractors sharing the same UUID (see proposal §4.4).
// Table: financial.vendors.
type Vendor struct {
	sharedDomain.AggregateRoot

	VendorKind   VendorKind `json:"vendor_kind"`
	DisplayName  string     `json:"display_name"`
	LegalName    string     `json:"legal_name,omitempty"`
	BusinessType string     `json:"business_type,omitempty"`
	TaxID        string     `json:"tax_id,omitempty"`

	// Contact
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`

	// Address stored as JSONB for flexibility across locales
	Address sharedDomain.JSONMap `json:"address,omitempty"`

	// Banking — stored as JSONB; pointer so nil means "not set"
	BankDetails *VendorBankDetails `json:"bank_details,omitempty"`

	PaymentTerms string `json:"payment_terms,omitempty"`

	Status VendorStatus `json:"status"`

	Notes string `json:"notes,omitempty"`

	Metadata sharedDomain.JSONMap `json:"metadata,omitempty"`
}

// TableName returns the GORM table name.
func (Vendor) TableName() string {
	return "financial.vendors"
}

// NewVendor creates a new Vendor in active status.
// DisplayName is required; VendorKind must be valid.
func NewVendor(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	kind VendorKind,
	displayName string,
) (*Vendor, error) {
	if displayName == "" {
		return nil, sharedDomain.NewDomainError("invalid_display_name", "vendor display name is required")
	}
	if !kind.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_vendor_kind", "vendor kind is not valid")
	}

	vendor := &Vendor{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		VendorKind:    kind,
		DisplayName:   displayName,
		Status:        VendorStatusActive,
		Address:       make(sharedDomain.JSONMap),
		Metadata:      make(sharedDomain.JSONMap),
	}

	vendor.AddEvent(NewVendorCreatedEvent(vendor, createdBy))

	return vendor, nil
}

// UpdateIdentity updates the vendor's identity fields.
// DisplayName must remain non-empty.
func (v *Vendor) UpdateIdentity(
	displayName, legalName, businessType, taxID, email, phone string,
	paymentTerms string,
) error {
	if displayName == "" {
		return sharedDomain.NewDomainError("invalid_display_name", "vendor display name is required")
	}
	v.DisplayName = displayName
	v.LegalName = legalName
	v.BusinessType = businessType
	v.TaxID = taxID
	v.Email = email
	v.Phone = phone
	v.PaymentTerms = paymentTerms
	v.IncrementVersion()

	v.AddEvent(NewVendorUpdatedEvent(v, v.CreatedBy))

	return nil
}

// Suspend transitions the vendor from active to suspended.
// A non-empty reason is required.
func (v *Vendor) Suspend(reason string) error {
	if reason == "" {
		return sharedDomain.NewDomainError("missing_suspension_reason", "suspension reason is required")
	}
	return v.transitionStatus(VendorStatusSuspended, reason)
}

// Reactivate transitions the vendor from suspended to active.
func (v *Vendor) Reactivate() error {
	return v.transitionStatus(VendorStatusActive, "reactivated")
}

// Close permanently closes the vendor relationship. Terminal state.
func (v *Vendor) Close() error {
	return v.transitionStatus(VendorStatusClosed, "closed")
}

// transitionStatus executes a status transition with validation.
func (v *Vendor) transitionStatus(target VendorStatus, reason string) error {
	allowed, exists := validVendorStatusTransitions[v.Status]
	if !exists {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("cannot transition vendor from %s to %s", v.Status, target),
		)
	}
	valid := false
	for _, s := range allowed {
		if s == target {
			valid = true
			break
		}
	}
	if !valid {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("cannot transition vendor from %s to %s", v.Status, target),
		)
	}

	from := v.Status
	v.Status = target
	v.IncrementVersion()

	v.AddEvent(NewVendorStatusChangedEvent(v, v.CreatedBy, string(from), string(target), reason))

	return nil
}
