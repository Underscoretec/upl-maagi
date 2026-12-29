package domain

import "errors"

// ErrQuotaExceeded is returned by OwnerService.CreateOwner when the tenant is at
// its subscription-plan owner cap (config.plan_quotas "owners"). The presentation
// layer maps it to HTTP 409.
var ErrQuotaExceeded = errors.New("owner: plan quota exceeded")

// ErrInvalidOwner marks an owner the domain rules refuse (missing names for its category, unknown type,
// missing email); the API answers 400 with code owner.validation_failed.
var ErrInvalidOwner = errors.New("owner: invalid")

// ErrOwnerNotFound: no owner with this id in the caller's agency (row-level
// security hides other agencies' owners, so it is also what they get).
var ErrOwnerNotFound = errors.New("owner not found")
