package domain

import (
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// TaxableAssetKind is what the tax authority taxes.
type TaxableAssetKind string

const (
	TaxableAssetKindParcel   TaxableAssetKind = "parcel"
	TaxableAssetKindBuilding TaxableAssetKind = "building"
	TaxableAssetKindUnit     TaxableAssetKind = "unit"
)

// IsValid reports whether the kind is a known value.
func (k TaxableAssetKind) IsValid() bool {
	return k == TaxableAssetKindParcel || k == TaxableAssetKindBuilding || k == TaxableAssetKindUnit
}

// TaxableAssetStatus is the lifecycle state of a taxable asset.
type TaxableAssetStatus string

const (
	TaxableAssetStatusActive   TaxableAssetStatus = "active"
	TaxableAssetStatusInactive TaxableAssetStatus = "inactive"
)

// IsValid reports whether the status is a known value.
func (s TaxableAssetStatus) IsValid() bool {
	return s == TaxableAssetStatusActive || s == TaxableAssetStatusInactive
}

// TaxableAssetProperty links a taxable asset to a MAAGI property, or to one unit of a property.
type TaxableAssetProperty struct {
	ID         domain.ID
	TenantID   domain.ID
	AssetID    domain.ID
	PropertyID domain.ID
	UnitID     *domain.ID
	CreatedBy  domain.ID
	CreatedAt  time.Time
}

// NewTaxableAssetProperty builds a link between an asset and a property (or unit).
func NewTaxableAssetProperty(tenantID, assetID, propertyID domain.ID, unitID *domain.ID, createdBy domain.ID) (*TaxableAssetProperty, error) {
	if propertyID.IsEmpty() {
		return nil, NewFiscalError(ErrCodePropertyRequired, "property ID is required")
	}
	if unitID != nil && unitID.IsEmpty() {
		unitID = nil
	}
	return &TaxableAssetProperty{
		ID:         domain.NewID(),
		TenantID:   tenantID,
		AssetID:    assetID,
		PropertyID: propertyID,
		UnitID:     unitID,
		CreatedBy:  createdBy,
		CreatedAt:  time.Now().UTC(),
	}, nil
}

// TaxableAsset is what the tax authority taxes: a parcel, a building or a unit. One asset can cover
// several MAAGI properties or units, and a unit can belong to a larger asset.
type TaxableAsset struct {
	ID                 domain.ID
	TenantID           domain.ID
	Kind               TaxableAssetKind
	Label              string
	AuthorityReference string
	Status             TaxableAssetStatus
	CreatedBy          domain.ID
	CreatedAt          time.Time
	UpdatedBy          domain.ID
	UpdatedAt          time.Time

	// Properties is filled by readers that load the links.
	Properties []TaxableAssetProperty
}

// NewTaxableAsset creates an active taxable asset.
func NewTaxableAsset(tenantID domain.ID, kind TaxableAssetKind, label, authorityReference string, createdBy domain.ID) (*TaxableAsset, error) {
	if tenantID.IsEmpty() {
		return nil, NewFiscalError(ErrCodePropertyRequired, "tenant ID is required")
	}
	a := &TaxableAsset{
		ID:                 domain.NewID(),
		TenantID:           tenantID,
		Kind:               kind,
		Label:              strings.TrimSpace(label),
		AuthorityReference: strings.TrimSpace(authorityReference),
		Status:             TaxableAssetStatusActive,
		CreatedBy:          createdBy,
		UpdatedBy:          createdBy,
	}
	now := time.Now().UTC()
	a.CreatedAt, a.UpdatedAt = now, now
	if err := a.Validate(); err != nil {
		return nil, err
	}
	return a, nil
}

// Validate checks the asset's business rules.
func (a *TaxableAsset) Validate() error {
	if !a.Kind.IsValid() {
		return NewFiscalError(ErrCodeInvalidAssetKind, "kind must be parcel, building or unit")
	}
	if a.Label == "" {
		return NewFiscalError(ErrCodeAssetLabelRequired, "label is required")
	}
	if !a.Status.IsValid() {
		return NewFiscalError(ErrCodeInvalidAssetStatus, "status must be active or inactive")
	}
	return nil
}

// Update changes the asset's descriptive fields; nil arguments leave a field unchanged.
func (a *TaxableAsset) Update(kind *TaxableAssetKind, label, authorityReference *string, status *TaxableAssetStatus, updatedBy domain.ID) error {
	if kind != nil {
		a.Kind = *kind
	}
	if label != nil {
		a.Label = strings.TrimSpace(*label)
	}
	if authorityReference != nil {
		a.AuthorityReference = strings.TrimSpace(*authorityReference)
	}
	if status != nil {
		a.Status = *status
	}
	a.UpdatedBy = updatedBy
	a.UpdatedAt = time.Now().UTC()
	return a.Validate()
}
