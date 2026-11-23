package gateways

import "sync"

// mock_pending_confirmation.go — dev-only deferred settlement for the mock
// redirect providers (Wave / Orange Money).
//
// Real Wave/Orange fire their settlement webhook only AFTER the payer completes
// payment on the hosted checkout page — an abandoned/cancelled checkout never
// settles. The mocks previously POSTed the settling webhook eagerly at
// initiation, so a renter who cancelled still had the payment settle (and the
// return page showed a false "payment received"). To match real provider
// behaviour, the mock gateways now ARM the settlement callback at initiation,
// keyed by the checkout session token, and the mock hosted-checkout page FIRES it
// only when the renter clicks "Pay" — and DROPS it on "Cancel".
//
// In-memory + best-effort: a process restart between initiation and confirmation
// loses the armed callback. That is a safe failure mode — the payment simply
// stays pending (never falsely completed); the renter re-initiates. Mock
// providers only; these paths never exist in prod.

var mockPendingConfirmations = struct {
	sync.Mutex
	m map[string]func()
}{m: make(map[string]func())}

// ArmMockConfirmation registers the settlement callback for a checkout session
// token (called by the mock gateway at initiation instead of emitting eagerly).
func ArmMockConfirmation(token string, fire func()) {
	if token == "" || fire == nil {
		return
	}
	mockPendingConfirmations.Lock()
	mockPendingConfirmations.m[token] = fire
	mockPendingConfirmations.Unlock()
}

// FireMockConfirmation runs and removes the armed callback for a token (the
// renter clicked "Pay"). Returns true when a callback was armed and fired.
func FireMockConfirmation(token string) bool {
	mockPendingConfirmations.Lock()
	fire := mockPendingConfirmations.m[token]
	delete(mockPendingConfirmations.m, token)
	mockPendingConfirmations.Unlock()
	if fire == nil {
		return false
	}
	fire()
	return true
}

// DropMockConfirmation discards the armed callback for a token (the renter
// cancelled) so it can never settle later.
func DropMockConfirmation(token string) {
	mockPendingConfirmations.Lock()
	delete(mockPendingConfirmations.m, token)
	mockPendingConfirmations.Unlock()
}
