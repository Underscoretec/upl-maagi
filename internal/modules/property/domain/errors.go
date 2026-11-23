package domain

import "errors"

// ErrQuotaExceeded is returned by PropertyService.CreateProperty when the tenant
// is at its subscription-plan property cap (config.plan_quotas "properties"). The
// presentation layer maps it to HTTP 409.
var ErrQuotaExceeded = errors.New("property: plan quota exceeded")
