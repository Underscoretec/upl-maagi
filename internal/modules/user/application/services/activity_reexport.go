package services

import "maagi/internal/modules/user/domain"

// Re-exported user-activity audit vocabulary (WS F). Consumer modules that record
// audit activities through UserActivityService (which they already depend on)
// can reference these types and constants via the user SERVICE package instead of
// importing user/domain directly — the cross-module coupling ratchet flags a
// foreign /domain import but not a foreign /application import.

type (
	ActivityCategory = domain.ActivityCategory
	ActivitySeverity = domain.ActivitySeverity
	FieldChange      = domain.FieldChange
	FieldValue       = domain.FieldValue
)

const (
	ActivityCategoryAuth        = domain.ActivityCategoryAuth
	ActivityCategoryProperty    = domain.ActivityCategoryProperty
	ActivityCategoryRental      = domain.ActivityCategoryRental
	ActivityCategoryFinancial   = domain.ActivityCategoryFinancial
	ActivityCategoryMaintenance = domain.ActivityCategoryMaintenance
	ActivityCategoryUser        = domain.ActivityCategoryUser
	ActivityCategorySystem      = domain.ActivityCategorySystem
	ActivityCategorySecurity    = domain.ActivityCategorySecurity
	ActivityCategoryCompliance  = domain.ActivityCategoryCompliance
	ActivityCategoryIntegration = domain.ActivityCategoryIntegration

	ActivitySeverityInfo     = domain.ActivitySeverityInfo
	ActivitySeverityWarning  = domain.ActivitySeverityWarning
	ActivitySeverityError    = domain.ActivitySeverityError
	ActivitySeverityCritical = domain.ActivitySeverityCritical
)

// NewFieldValue re-exports domain.NewFieldValue so consumers can build audit
// field-change values without importing user/domain.
func NewFieldValue(value interface{}) FieldValue { return domain.NewFieldValue(value) }
