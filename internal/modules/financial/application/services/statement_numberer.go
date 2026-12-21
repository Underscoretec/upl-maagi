package services

import (
	"context"
	"fmt"
	"strings"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// StatementNumberer assigns renter-statement (avis d'échéance) numbers from the
// tenant's configured numbering scheme (document_type = renter_statement),
// falling back to the built-in default (AV-{RENTER_CODE}-{YYYY}-{SEQ}) when no
// scheme is configured. It is the statement-side twin of InvoiceNumberer: the
// avis is an official numbered document, so its number is gap-free and reserved
// atomically.
//
// Numbering runs on the pgx write path (Next): the scheme read + gap-free
// {SEQ} counter reservation happen inside the statement's persist transaction, so
// a rollback also releases the reserved sequence value (no gaps on failure). The
// renter code is resolved BEFORE the tx via ResolveRenterCode.
type StatementNumberer struct {
	codeResolver ClientCodeResolver // optional; reused from the invoice side
}

// NewStatementNumberer wires the numberer. Numbering is pgx-only (Phase 0 —
// §5.5a): Next builds its own tx-bound numbering repository/generator from the
// pgx transaction carried by ctx.
func NewStatementNumberer() *StatementNumberer {
	return &StatementNumberer{}
}

// WithClientCodeResolver wires the optional client-code resolver (for entity-aware
// templates like AV-{RENTER_CODE}-{YYYY}-{SEQ}). Mutates in place and returns the
// receiver so it can be attached after construction to a shared numberer.
func (n *StatementNumberer) WithClientCodeResolver(r ClientCodeResolver) *StatementNumberer {
	n.codeResolver = r
	return n
}

// ResolveRenterCode resolves the readable renter code for entity-aware templates.
// It is a READ, so the sqlc pilot write path resolves it BEFORE opening the write
// transaction and passes the result to Next — only the scheme read + gap-free
// counter reservation then run inside the atomic write tx.
func (n *StatementNumberer) ResolveRenterCode(ctx context.Context, tenantID, renterID sharedDomain.ID) string {
	return n.renterCode(ctx, tenantID, renterID)
}

// Next reserves and returns the next statement number, enlisting in the pgx
// transaction carried by ctx (set by TxManager.WithinTenantTx) — resolved via
// database.PgxTxFromContext, so the application layer holds no driver type. The
// active-scheme read and the gap-free {SEQ} counter reservation both run on that
// ambient tx (via numbering.NewPgxRepository), so a rollback releases the reserved
// sequence value (no gaps). The renter code must be pre-resolved with
// ResolveRenterCode (a read done outside the tx) and passed in.
//
// The ambient tx MUST be one produced by database.RunInTenantTx (it carries SET
// LOCAL ROLE + app.current_tenant_id, so the tenant-scoped RLS on the numbering
// tables applies).
func (n *StatementNumberer) Next(ctx context.Context, tenantID sharedDomain.ID, renterCode string, ref ...numbering.DocumentRef) (string, error) {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return "", fmt.Errorf("statement numberer: no transaction in context (call within WithinTenantTx)")
	}
	pgxRepo := numbering.NewPgxRepository(tx)
	scheme, err := pgxRepo.GetActiveScheme(ctx, tenantID, numbering.DocumentTypeStatement)
	if err != nil {
		return "", err
	}
	if scheme == nil {
		scheme = numbering.DefaultScheme(numbering.DocumentTypeStatement)
	}
	tokens, err := n.tokens(ctx, tx, tenantID, renterCode, ref)
	if err != nil {
		return "", err
	}
	// The pure TemplateGenerator formats the number; the pgx repo reserves the
	// {SEQ} counter on the ambient tx.
	return numbering.NewTemplateGenerator(pgxRepo).Generate(ctx, scheme, tenantID, tokens)
}

// renterCode resolves the readable code for the statement's renter, with a stable
// fallback (a short, dashless upper-case slice of the renter UUID) so an
// entity-aware template never renders an empty segment.
func (n *StatementNumberer) renterCode(ctx context.Context, tenantID, renterID sharedDomain.ID) string {
	if n.codeResolver != nil {
		if c, err := n.codeResolver.ResolveClientCode(ctx, tenantID, renterID); err == nil && c != "" {
			return c
		}
	}
	raw := strings.ToUpper(strings.ReplaceAll(renterID.String(), "-", ""))
	if len(raw) > 6 {
		raw = raw[:6]
	}
	return raw
}

// tokens builds the full token map: the entity code plus the agency/lease/
// property/owner context tokens resolved from ref (TENANT_CODE is always set).
func (n *StatementNumberer) tokens(ctx context.Context, q numbering.RowQuerier, tenantID sharedDomain.ID, renterCode string, ref []numbering.DocumentRef) (map[string]string, error) {
	return numbering.BuildTokens(ctx, q, tenantID, map[string]string{"RENTER_CODE": renterCode, "CLIENT_CODE": renterCode}, ref)
}
