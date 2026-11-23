package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// OwnerStatementTxWriter owns the statement-persist unit-of-work: persist a
// statement and flush its pending domain events to the outbox atomically. It runs
// on the pgx pilot pool (owner GORM-exit Phase 3): each method opens a tenant-scoped
// pgx transaction via database.InTenantTx, writes the statement through the pgx
// primitives in owner_statement_pgx_writer.go, and flushes events through
// outbox.SaveEventCtx (which enlists in the ambient pgx tx). Statement events are
// cleared on success.
type OwnerStatementTxWriter struct {
	pilotPool   *pgxpool.Pool
	repo        *OwnerFinancialRepository
	outboxStore outbox.Writer
}

// NewOwnerStatementTxWriter builds the writer over the pgx pilot pool, the
// (concrete) owner financial repository, and the outbox store.
func NewOwnerStatementTxWriter(pilotPool *pgxpool.Pool, repo *OwnerFinancialRepository, outboxStore outbox.Writer) *OwnerStatementTxWriter {
	return &OwnerStatementTxWriter{pilotPool: pilotPool, repo: repo, outboxStore: outboxStore}
}

func (w *OwnerStatementTxWriter) tx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return database.InTenantTx(ctx, w.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), fn)
}

// UpdateStatementWithEvents persists statement and flushes its pending domain
// events to the outbox in a single pgx transaction. Events are cleared on success.
func (w *OwnerStatementTxWriter) UpdateStatementWithEvents(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	err := w.tx(ctx, statement.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		if err := w.repo.UpdateStatementOnTx(ctx, tx, statement); err != nil {
			return fmt.Errorf("failed to persist statement: %w", err)
		}
		for _, event := range statement.GetEvents() {
			if err := w.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	statement.ClearEvents()
	return nil
}

// FlushEvents persists a statement's pending domain events to the outbox in a
// single pgx transaction and clears them on success (no accompanying statement write).
func (w *OwnerStatementTxWriter) FlushEvents(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	err := w.tx(ctx, statement.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		for _, event := range statement.GetEvents() {
			if err := w.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event %s to outbox: %w", event.GetEventType(), err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	statement.ClearEvents()
	return nil
}

// UpdateDocumentPathBackground persists a generated document's path onto the
// statement from a detached background goroutine, in its own tenant-scoped pgx
// transaction (the request tx is long committed by the time async PDF generation runs).
func (w *OwnerStatementTxWriter) UpdateDocumentPathBackground(ctx context.Context, tenantID, statementID sharedDomain.ID, documentPath string) error {
	return database.RunInTenantTx(ctx, w.pilotPool, tenantID.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return w.repo.UpdateStatementDocumentPathOnTx(ctx, tx, statementID, documentPath)
		})
}

// PersistSupersede writes the supersede unit-of-work atomically: it persists the
// now-superseded original (transition + forward link already applied in memory),
// flushes the original's pending domain events to the outbox, and creates the
// corrected revision (already transitioned in memory). The original's events are
// cleared on success. Only the original's events are flushed (matching prior behaviour).
func (w *OwnerStatementTxWriter) PersistSupersede(ctx context.Context, original, revision *ownerDomain.OwnerStatement) error {
	err := w.tx(ctx, original.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		if err := w.repo.UpdateStatementOnTx(ctx, tx, original); err != nil {
			return fmt.Errorf("failed to persist superseded original: %w", err)
		}
		for _, event := range original.GetEvents() {
			if err := w.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save supersede event to outbox: %w", err)
			}
		}
		if err := w.repo.CreateStatementOnTx(ctx, tx, revision); err != nil {
			return fmt.Errorf("failed to persist revision statement: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	original.ClearEvents()
	return nil
}
