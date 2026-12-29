package domain

import "errors"

// ErrQuotaExceeded is returned by OwnerService.CreateOwner when the tenant is at
// its subscription-plan owner cap (config.plan_quotas "owners"). The presentation
// layer maps it to HTTP 409.
// ErrDuplicateOwner is returned when an owner with the same email and the same name (the person's
// first and last name, or the organisation's company name) already exists. The same email with a
// different name is allowed: relatives and an organisation's contacts share an address.
var ErrDuplicateOwner = errors.New("owner: an owner with this email and name already exists")

var ErrQuotaExceeded = errors.New("owner: plan quota exceeded")

// ErrInvalidOwner marks an owner the domain rules refuse (missing names for its category, unknown type,
// missing email); the API answers 400 with code owner.validation_failed.
var ErrInvalidOwner = errors.New("owner: invalid")

// ErrOwnerNotFound: no owner with this id in the caller's agency (row-level
// security hides other agencies' owners, so it is also what they get).
var ErrOwnerNotFound = errors.New("owner not found")
