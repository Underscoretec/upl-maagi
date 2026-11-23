package domain

import "errors"

// ErrVendorQuotaExceeded is returned by VendorService.Create when the tenant is at
// its subscription-plan vendor cap (config.plan_quotas "vendors"). The presentation
// layer maps it to HTTP 409.
var ErrVendorQuotaExceeded = errors.New("vendor: plan quota exceeded")
