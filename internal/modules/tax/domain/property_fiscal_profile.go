package domain

import (
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// DevelopmentStatus tells whether a property is built or undeveloped land (it selects the property tax
// that applies).
type DevelopmentStatus string

const (
	DevelopmentStatusBuilt       DevelopmentStatus = "built"
	DevelopmentStatusUndeveloped DevelopmentStatus = "undeveloped"
)

// IsValid reports whether the status is a known value.
func (s DevelopmentStatus) IsValid() bool {
	return s == DevelopmentStatusBuilt || s == DevelopmentStatusUndeveloped
}

// PropertyUse is how the property is used for tax purposes (rates differ per use).
type PropertyUse string

const (
	PropertyUseResidential PropertyUse = "residential"
	PropertyUseCommercial  PropertyUse = "commercial"
	PropertyUseMixed       PropertyUse = "mixed"
)

// IsValid reports whether the use is a known value.
func (u PropertyUse) IsValid() bool {
	return u == PropertyUseResidential || u == PropertyUseCommercial || u == PropertyUseMixed
}

// FiscalFacts are the facts a property fiscal profile records. A change of any fact is a new version of
// the profile, never an in-place edit.
type FiscalFacts struct {
	AuthorityFiscalReference string            `json:"authority_fiscal_reference"`
	LandTitleNumber          string            `json:"land_title_number"`
	CadastralReference       string            `json:"cadastral_reference"`
	LandAreaSqm              *float64          `json:"land_area_sqm,omitempty"`
	BuiltAreaSqm             *float64          `json:"built_area_sqm,omitempty"`
	CompletionDate           *time.Time        `json:"completion_date,omitempty"`
	DevelopmentStatus        DevelopmentStatus `json:"development_status"`
	Use                      PropertyUse       `json:"use"`
	ExemptionNotes           string            `json:"exemption_notes"`
	// AssetHolding is the property's fiscal classification: personal or enterprise asset. Empty = not set
	// (allowed unless the owner is an individual enterprise).
	AssetHolding AssetHolding `json:"asset_holding,omitempty"`
}

// Validate checks the facts and trims the text fields.
func (f *FiscalFacts) Validate() error {
	f.AuthorityFiscalReference = strings.TrimSpace(f.AuthorityFiscalReference)
	f.LandTitleNumber = strings.TrimSpace(f.LandTitleNumber)
	f.CadastralReference = strings.TrimSpace(f.CadastralReference)
	f.ExemptionNotes = strings.TrimSpace(f.ExemptionNotes)
	if !f.DevelopmentStatus.IsValid() {
		return NewFiscalError(ErrCodeInvalidDevelopmentStatus, "development status must be built or undeveloped")
	}
	if !f.Use.IsValid() {
		return NewFiscalError(ErrCodeInvalidPropertyUse, "use must be residential, commercial or mixed")
	}
	if f.AssetHolding != "" && !f.AssetHolding.IsValid() {
		return NewFiscalError(ErrCodeInvalidAssetHolding, "asset holding must be personal or enterprise")
	}
	if (f.LandAreaSqm != nil && *f.LandAreaSqm < 0) || (f.BuiltAreaSqm != nil && *f.BuiltAreaSqm < 0) {
		return NewFiscalError(ErrCodeInvalidArea, "areas cannot be negative")
	}
	return nil
}

// PropertyFiscalProfile is the effective-dated fiscal profile of a property (or of one of its units).
// At most one version is open (EffectiveTo nil) per property or unit; changing the facts closes the open
// version the day before the new one starts.
type PropertyFiscalProfile struct {
	ID            domain.ID
	TenantID      domain.ID
	PropertyID    domain.ID
	UnitID        *domain.ID
	EffectiveFrom time.Time
	EffectiveTo   *time.Time

	FiscalFacts

	// ChangeReason says why this version replaced the previous one (required after the first version).
	ChangeReason string

	CreatedBy domain.ID
	CreatedAt time.Time
	ClosedBy  *domain.ID
	ClosedAt  *time.Time
}

// NewPropertyFiscalProfile creates a new (open) version of a property fiscal profile.
func NewPropertyFiscalProfile(
	tenantID, propertyID domain.ID,
	unitID *domain.ID,
	effectiveFrom time.Time,
	facts FiscalFacts,
	changeReason string,
	createdBy domain.ID,
) (*PropertyFiscalProfile, error) {
	if tenantID.IsEmpty() {
		return nil, NewFiscalError(ErrCodePropertyRequired, "tenant ID is required")
	}
	if propertyID.IsEmpty() {
		return nil, NewFiscalError(ErrCodePropertyRequired, "property ID is required")
	}
	if effectiveFrom.IsZero() {
		return nil, NewFiscalError(ErrCodeEffectiveFromRequired, "effective_from is required")
	}
	if err := facts.Validate(); err != nil {
		return nil, err
	}
	if unitID != nil && unitID.IsEmpty() {
		unitID = nil
	}
	return &PropertyFiscalProfile{
		ID:            domain.NewID(),
		TenantID:      tenantID,
		PropertyID:    propertyID,
		UnitID:        unitID,
		EffectiveFrom: dateOnly(effectiveFrom),
		FiscalFacts:   facts,
		ChangeReason:  strings.TrimSpace(changeReason),
		CreatedBy:     createdBy,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

// RequireChangeReason enforces that a version replacing another one says why.
func (p *PropertyFiscalProfile) RequireChangeReason() error {
	if p.ChangeReason == "" {
		return NewFiscalError(ErrCodeChangeReasonRequired, "a change reason is required for every version after the first")
	}
	return nil
}

// IsOpen reports whether this is the current version (no end date).
func (p *PropertyFiscalProfile) IsOpen() bool { return p.EffectiveTo == nil }

// SupersedeWith closes this version the day before next starts. The new version must start after this one.
func (p *PropertyFiscalProfile) SupersedeWith(next *PropertyFiscalProfile, closedBy domain.ID) error {
	if !p.IsOpen() {
		return NewFiscalError(ErrCodeFiscalProfileClosed, "the fiscal profile version is already closed")
	}
	if !next.EffectiveFrom.After(p.EffectiveFrom) {
		return NewFiscalError(ErrCodeEffectiveFromNotAfter, "a new version must start after the current one")
	}
	end := next.EffectiveFrom.AddDate(0, 0, -1)
	now := time.Now().UTC()
	p.EffectiveTo = &end
	p.ClosedBy = &closedBy
	p.ClosedAt = &now
	return nil
}

// dateOnly drops the time of day and zone so effective dates compare as calendar dates.
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
