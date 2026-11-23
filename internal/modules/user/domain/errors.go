package domain

import "errors"

// ErrUserQuotaExceeded is returned when creating an agency-staff user would exceed
// the tenant's subscription-plan "users" quota (config.plan_quotas "users"). The
// agency owner seat is excluded from the count. The presentation layer maps it to
// HTTP 409.
var ErrUserQuotaExceeded = errors.New("user: plan quota exceeded")

// ErrCustomRoleQuotaExceeded is returned when creating a custom role would exceed the tenant's
// subscription-plan "custom_roles" quota (config.plan_quotas "custom_roles"; starter = 0). The
// presentation layer maps it to HTTP 409.
var ErrCustomRoleQuotaExceeded = errors.New("role: custom_roles plan quota exceeded")

// ErrPermissionOutsidePlanModules is returned when a custom role requests a permission whose module
// (permissions.category) is not enabled for the tenant's plan (config.plan_modules). The presentation
// layer maps it to HTTP 403.
var ErrPermissionOutsidePlanModules = errors.New("role: permission outside the plan's enabled modules")
