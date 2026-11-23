package domain

import "errors"

// ErrQuotaExceeded is returned by OwnerService.CreateOwner when the tenant is at
// its subscription-plan owner cap (config.plan_quotas "owners"). The presentation
// layer maps it to HTTP 409.
var ErrQuotaExceeded = errors.New("owner: plan quota exceeded")
