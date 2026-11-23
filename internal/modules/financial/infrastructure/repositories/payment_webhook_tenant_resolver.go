package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_webhook_tenant_resolver.go — resolves the owning tenant + payment id for
// a payment reference (mobile-money Phase 0, P0-2). Webhooks are UNAUTHENTICATED
// and arrive with no tenant context, so this runs in a SYSTEM tx (no
// app.current_tenant_id) and relies on the SECURITY DEFINER function
// financial.lookup_payment_tenant_by_reference to bypass RLS for that one narrow
// read — mirroring the other cross-tenant lookup-function callers
// (e.g. rental.lookup_invitation_tenant). It satisfies
// services.WebhookTenantResolver structurally; bootstrap performs the assignment,
// so this package does not import application/services (no import cycle).
type PaymentWebhookTenantResolver struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentWebhookTenantResolver binds the resolver to the sqlc pilot pool.
func NewPaymentWebhookTenantResolver(pool *pgxpool.Pool) *PaymentWebhookTenantResolver {
	return &PaymentWebhookTenantResolver{pilotPool: pool}
}

// TenantForPaymentReference returns the tenant_id and payment id for a payment
// whose payment_number equals reference. Returns an error when no payment matches.
func (r *PaymentWebhookTenantResolver) TenantForPaymentReference(ctx context.Context, reference string) (sharedDomain.ID, sharedDomain.ID, error) {
	var tenantID, paymentID sharedDomain.ID
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		var t, p pgtype.UUID
		row := tx.QueryRow(ctx,
			"SELECT tenant_id, payment_id FROM financial.lookup_payment_tenant_by_reference($1)", reference)
		if scanErr := row.Scan(&t, &p); scanErr != nil {
			return scanErr
		}
		tenantID = pgUUIDToID(t)
		paymentID = pgUUIDToID(p)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("no payment for reference %q", reference)
	}
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("resolve tenant for payment reference (pgx): %w", err)
	}
	return tenantID, paymentID, nil
}
