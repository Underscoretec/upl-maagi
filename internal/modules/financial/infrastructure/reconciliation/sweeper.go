// Package reconciliation contains the mobile-money payment reconciliation sweeper
// (mobile-money Phase 0, P0-4). The sweeper periodically discovers payments stuck in
// pending/processing and drives each to a terminal state by polling the provider —
// the backstop for lost or never-delivered webhooks.
package reconciliation

import (
	"context"
	"time"

	"maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// Lister discovers stuck-pending payments across tenants. Implemented by
// *repositories.PaymentReconciliationReader.
type Lister interface {
	ListStuckPending(ctx context.Context, before time.Time, limit int) ([]repositories.StuckPayment, error)
}

// Reconciler drives one stuck payment to a terminal state. Implemented by
// *services.PaymentService.ReconcileStuckPayment.
type Reconciler interface {
	ReconcileStuckPayment(ctx context.Context, paymentID, tenantID sharedDomain.ID, provider string, expireBefore time.Time) error
}

// Config tunes the sweep. MinAge is how old a pending payment must be before the
// sweeper touches it (avoid racing the webhook); MaxAge is when a still-unresolved
// pending payment is expired; BatchSize caps rows per sweep.
type Config struct {
	BatchSize int
	MinAge    time.Duration
	MaxAge    time.Duration
}

func (c Config) withDefaults() Config {
	if c.BatchSize <= 0 {
		c.BatchSize = 100
	}
	if c.MinAge <= 0 {
		c.MinAge = 15 * time.Minute
	}
	if c.MaxAge <= 0 {
		c.MaxAge = 24 * time.Hour
	}
	return c
}

// Sweeper is the reconciliation job.
type Sweeper struct {
	lister     Lister
	reconciler Reconciler
	cfg        Config
	logger     sharedDomain.Logger
	now        func() time.Time // injectable for tests
}

// NewSweeper builds the sweeper.
func NewSweeper(lister Lister, reconciler Reconciler, cfg Config, logger sharedDomain.Logger) *Sweeper {
	return &Sweeper{
		lister:     lister,
		reconciler: reconciler,
		cfg:        cfg.withDefaults(),
		logger:     logger,
		now:        time.Now,
	}
}

// SweepOnce discovers stuck payments older than MinAge and reconciles each. A
// per-payment error is logged and skipped so one bad payment can't stall the sweep.
// Returns the number of payments reconciled without error.
func (s *Sweeper) SweepOnce(ctx context.Context) (int, error) {
	now := s.now()
	before := now.Add(-s.cfg.MinAge)
	expireBefore := now.Add(-s.cfg.MaxAge)

	stuck, err := s.lister.ListStuckPending(ctx, before, s.cfg.BatchSize)
	if err != nil {
		return 0, err
	}
	if len(stuck) == 0 {
		return 0, nil
	}

	processed := 0
	for _, p := range stuck {
		if err := s.reconciler.ReconcileStuckPayment(ctx, p.ID, p.TenantID, p.Provider, expireBefore); err != nil {
			if s.logger != nil {
				s.logger.Warn("Reconciliation failed for payment — skipping",
					sharedDomain.Field{Key: "payment_id", Value: p.ID.String()},
					sharedDomain.Field{Key: "tenant_id", Value: p.TenantID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
			}
			continue
		}
		processed++
	}
	if s.logger != nil {
		s.logger.Info("Payment reconciliation sweep complete",
			sharedDomain.Field{Key: "found", Value: len(stuck)},
			sharedDomain.Field{Key: "reconciled", Value: processed},
		)
	}
	return processed, nil
}
