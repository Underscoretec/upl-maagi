// Package persistence holds the driver-agnostic persistence ports that the
// application layer depends on. Nothing here may import a database driver
// (gorm, pgx, database/sql) — that is the whole point: application services
// depend on these interfaces, and infrastructure supplies the implementation.
package persistence

import "context"

// TxManager is the unit-of-work boundary the application layer uses to run a set
// of repository writes atomically, without knowing which persistence technology
// backs it. The concrete implementation (see infrastructure/database) opens the
// transaction, applies tenant/RLS scoping, stashes the tx in the ctx it passes
// to fn, and commits or rolls back.
//
// Repositories invoked inside fn must be "ctx-only" — they resolve the active
// transaction from the ctx (never take a *gorm.DB or pgx.Tx parameter), so the
// service that calls WithinTenantTx contains no driver types at all:
//
//	func (s *FooService) DoThing(ctx context.Context, req Req) error {
//	    return s.tx.WithinTenantTx(ctx, req.TenantID.String(), func(ctx context.Context) error {
//	        if err := s.fooRepo.Save(ctx, foo); err != nil { return err }
//	        return s.barRepo.Save(ctx, bar)
//	    })
//	}
//
// Swapping the persistence driver becomes a matter of supplying a different
// TxManager + repository implementations; domain and application code are
// untouched.
type TxManager interface {
	// WithinTenantTx runs fn inside a single tenant-scoped transaction. tenantID
	// must be non-empty (the transaction is RLS-fenced to that tenant). If fn
	// returns an error the transaction is rolled back; otherwise it is committed.
	WithinTenantTx(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error
}
