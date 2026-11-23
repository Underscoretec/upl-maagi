package services

// PaymentPromiseEvaluator is the River-free core of the daily promise sweep
// (decision P1). Once per run it enumerates tenants with open promises, and for
// each open promise recomputes its status (domain.Resolve) against the renter's
// current scoped outstanding — flipping pending → kept / partially_kept / broken.
// Only changed promises are persisted. Per-tenant/per-promise failures are
// recorded and skipped so one bad row never starves the rest.

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// promiseEvaluatorRepo is the persistence port the sweep needs
// (implemented by *repositories.PaymentPromiseRepository).
type promiseEvaluatorRepo interface {
	ListTenantsWithOpenPromises(ctx context.Context) ([]sharedDomain.ID, error)
	ListNonTerminal(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentPromise, error)
	Update(ctx context.Context, promise *domain.PaymentPromise) error
}

// PromiseEvaluationResult summarises a sweep run for logging/metrics.
type PromiseEvaluationResult struct {
	TenantsSwept int
	Evaluated    int // promises inspected
	Resolved     int // promises whose status changed (persisted)
	Errored      int
}

// PaymentPromiseEvaluator runs one evaluation pass.
type PaymentPromiseEvaluator struct {
	repo        promiseEvaluatorRepo
	outstanding scopedOutstandingReader
	clock       func() time.Time
}

// NewPaymentPromiseEvaluator wires the evaluator.
func NewPaymentPromiseEvaluator(repo promiseEvaluatorRepo, outstanding scopedOutstandingReader) *PaymentPromiseEvaluator {
	return &PaymentPromiseEvaluator{repo: repo, outstanding: outstanding, clock: time.Now}
}

// WithClock overrides the clock (tests).
func (e *PaymentPromiseEvaluator) WithClock(now func() time.Time) *PaymentPromiseEvaluator {
	e.clock = now
	return e
}

// Evaluate runs one pass. The returned error is non-nil only for a fatal failure
// (tenant enumeration); per-tenant/per-promise failures are counted in Errored.
func (e *PaymentPromiseEvaluator) Evaluate(ctx context.Context) (PromiseEvaluationResult, error) {
	var res PromiseEvaluationResult
	now := e.clock()

	tenantIDs, err := e.repo.ListTenantsWithOpenPromises(ctx)
	if err != nil {
		return res, err
	}

	for _, tenantID := range tenantIDs {
		res.TenantsSwept++

		promises, err := e.repo.ListNonTerminal(ctx, tenantID)
		if err != nil {
			res.Errored++ // per-tenant isolation; move on
			continue
		}

		for _, p := range promises {
			res.Evaluated++
			outstanding, _, err := e.outstanding.GetScopedOutstanding(ctx, tenantID, p.RenterID, p.LeaseID, p.InvoiceID)
			if err != nil {
				res.Errored++
				continue
			}
			if p.Resolve(outstanding, now) {
				if err := e.repo.Update(ctx, p); err != nil {
					res.Errored++
					continue
				}
				res.Resolved++
			}
		}
	}

	return res, nil
}
