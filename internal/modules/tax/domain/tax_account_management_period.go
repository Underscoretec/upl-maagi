package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// TaxAccountManagementPeriod represents a period during which a tax account was managed by a specific party
// This allows tracking the full history of management changes for a tax account
type TaxAccountManagementPeriod struct {
	domain.BaseEntity

	// Relationship to tax account
	TaxAccountID domain.ID `json:"tax_account_id"`

	// Management details
	ManagementType ManagementType `json:"management_type"`
	StartDate      time.Time      `json:"start_date"`
	EndDate        *time.Time     `json:"end_date,omitempty"` // null = current/ongoing

	// Additional context
	Reason string `json:"reason,omitempty"` // Why management changed
	Notes  string `json:"notes,omitempty"`
}

// TableName returns the table name for GORM
func (TaxAccountManagementPeriod) TableName() string {
	return "tax.tax_account_management_periods"
}

// NewTaxAccountManagementPeriod creates a new management period
func NewTaxAccountManagementPeriod(
	tenantID, taxAccountID, createdBy domain.ID,
	managementType ManagementType,
	startDate time.Time,
	reason string,
) (*TaxAccountManagementPeriod, error) {
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required")
	}
	if taxAccountID.IsEmpty() {
		return nil, errors.New("tax account ID is required")
	}
	if managementType == "" {
		return nil, errors.New("management type is required")
	}
	if startDate.IsZero() {
		return nil, errors.New("start date is required")
	}

	period := &TaxAccountManagementPeriod{
		BaseEntity:     domain.NewBaseEntity(domain.NewID(), tenantID, createdBy),
		TaxAccountID:   taxAccountID,
		ManagementType: managementType,
		StartDate:      startDate,
		Reason:         reason,
	}

	return period, nil
}

// End ends the management period
func (p *TaxAccountManagementPeriod) End(endDate time.Time, reason string, updatedBy domain.ID) error {
	if p.EndDate != nil {
		return errors.New("management period is already ended")
	}
	if endDate.Before(p.StartDate) {
		return errors.New("end date cannot be before start date")
	}

	p.EndDate = &endDate
	if reason != "" {
		p.Reason = reason
	}
	p.UpdatedBy = updatedBy
	p.UpdatedAt = time.Now()

	return nil
}

// IsActive returns true if this is the current active management period
func (p *TaxAccountManagementPeriod) IsActive() bool {
	return p.EndDate == nil
}

// Duration returns the duration of this management period
// For active periods, calculates from start date to now
func (p *TaxAccountManagementPeriod) Duration() time.Duration {
	endTime := time.Now()
	if p.EndDate != nil {
		endTime = *p.EndDate
	}
	return endTime.Sub(p.StartDate)
}

// Validate validates the management period
func (p *TaxAccountManagementPeriod) Validate() error {
	if p.TenantID.IsEmpty() {
		return errors.New("tenant ID is required")
	}
	if p.TaxAccountID.IsEmpty() {
		return errors.New("tax account ID is required")
	}
	if p.ManagementType == "" {
		return errors.New("management type is required")
	}
	if p.StartDate.IsZero() {
		return errors.New("start date is required")
	}
	if p.EndDate != nil && p.EndDate.Before(p.StartDate) {
		return errors.New("end date cannot be before start date")
	}

	// Validate management type
	switch p.ManagementType {
	case ManagementTypeAgency, ManagementTypeSelf, ManagementTypeOther:
		// Valid
	default:
		return errors.New("invalid management type")
	}

	return nil
}
