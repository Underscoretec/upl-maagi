package services

import (
	"context"
	"fmt"
	"strings"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// ReceiptNumberer assigns payment-receipt numbers from the tenant's configured
// numbering scheme (document_type = receipt), falling back to the built-in
// default (REC-{RENTER_CODE}-{YYYY}-{SEQ}) when no scheme is configured. It is
// the receipt-side twin of StatementNumberer: the receipt is an official
// numbered document, so its number is gap-free and reserved atomically inside
// the same transaction that persists the receipt row.
type ReceiptNumberer struct {
	codeResolver ClientCodeResolver // optional; reused from the invoice/statement side
}

// NewReceiptNumberer wires the numberer. Numbering is pgx-only: Next builds its
// own tx-bound numbering repository/generator from the pgx transaction carried
// by ctx.
func NewReceiptNumberer() *ReceiptNumberer {
	return &ReceiptNumberer{}
}

// WithClientCodeResolver wires the optional client-code resolver (for
// entity-aware templates like REC-{RENTER_CODE}-{YYYY}-{SEQ}). Mutates in place
// and returns the receiver so it can be attached after construction.
func (n *ReceiptNumberer) WithClientCodeResolver(r ClientCodeResolver) *ReceiptNumberer {
	n.codeResolver = r
	return n
}

// ResolveCode resolves the readable code for entity-aware templates from
// whichever id best identifies the receipt: the invoice's billing party
// (ClientID) when known, or the payment id itself as a stable fallback for a
// receipt with no resolvable renter (a "basic" receipt — see ReceiptIssuer). It
// is a READ, so the sqlc pilot write path resolves it BEFORE opening the write
// transaction and passes the result to Next.
func (n *ReceiptNumberer) ResolveCode(ctx context.Context, tenantID, id sharedDomain.ID) string {
	if n.codeResolver != nil {
		if c, err := n.codeResolver.ResolveClientCode(ctx, tenantID, id); err == nil && c != "" {
			return c
		}
	}
	raw := strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))
	if len(raw) > 6 {
		raw = raw[:6]
	}
	return raw
}

// Next reserves and returns the next receipt number, enlisting in the pgx
// transaction carried by ctx (set by TxManager.WithinTenantTx) — resolved via
// database.PgxTxFromContext, so the application layer holds no driver type. The
// active-scheme read and the gap-free {SEQ} counter reservation both run on
// that ambient tx (via numbering.NewPgxRepository), so a rollback releases the
// reserved sequence value (no gaps). code must be pre-resolved with
// ResolveCode (a read done outside the tx) and passed in.
//
// The ambient tx MUST be one produced by database.RunInTenantTx (it carries SET
// LOCAL ROLE + app.current_tenant_id, so the tenant-scoped RLS on the numbering
// tables applies).
func (n *ReceiptNumberer) Next(ctx context.Context, tenantID sharedDomain.ID, code string, ref ...numbering.DocumentRef) (string, error) {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return "", fmt.Errorf("receipt numberer: no transaction in context (call within WithinTenantTx)")
	}
	pgxRepo := numbering.NewPgxRepository(tx)
	scheme, err := pgxRepo.GetActiveScheme(ctx, tenantID, numbering.DocumentTypeReceipt)
	if err != nil {
		return "", err
	}
	if scheme == nil {
		scheme = numbering.DefaultScheme(numbering.DocumentTypeReceipt)
	}
	tokens, err := n.tokens(ctx, tx, tenantID, code, ref)
	if err != nil {
		return "", err
	}
	// The pure TemplateGenerator formats the number; the pgx repo reserves the
	// {SEQ} counter on the ambient tx.
	return numbering.NewTemplateGenerator(pgxRepo).Generate(ctx, scheme, tenantID, tokens)
}

// tokens builds the full token map: the entity code plus the agency/lease/
// property/owner context tokens resolved from ref (TENANT_CODE is always set).
func (n *ReceiptNumberer) tokens(ctx context.Context, q numbering.RowQuerier, tenantID sharedDomain.ID, code string, ref []numbering.DocumentRef) (map[string]string, error) {
	return numbering.BuildTokens(ctx, q, tenantID, map[string]string{"RENTER_CODE": code, "CLIENT_CODE": code}, ref)
}
