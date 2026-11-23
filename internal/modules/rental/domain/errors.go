package domain

import "errors"

// ErrRenterQuotaExceeded is returned by RenterProfileService.CreateRenterProfile
// when the tenant is at its subscription-plan renter cap (config.plan_quotas
// "renters"). The presentation layer maps it to HTTP 409.
var ErrRenterQuotaExceeded = errors.New("renter: plan quota exceeded")

// ErrApplicationValidation wraps a prospect-application input-validation failure
// (missing date of birth, employment status, references, …). It is a client
// error — the presentation layer maps it to HTTP 400, not 500.
var ErrApplicationValidation = errors.New("invalid application data")
