package services

import (
	"context"
	"fmt"
	"strings"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// ClientCodeResolver resolves an invoice's client (ClientID) to a human-readable
// code (e.g. a renter code "R-JJ99Z") used by entity-aware numbering templates
// via the {RENTER_CODE}/{CLIENT_CODE} tokens. Optional; implemented in bootstrap
// against the renter (and later owner) repositories.
type ClientCodeResolver interface {
	ResolveClientCode(ctx context.Context, tenantID, clientID sharedDomain.ID) (string, error)
}

// InvoiceNumberer assigns invoice numbers from the tenant's configured numbering
// scheme (document_type = invoice), falling back to the built-in default when no
// scheme is configured. It replaces the timestamp+random generateInvoiceNumber()
// placeholder on the real persist paths.
//
// Numbering runs on the pgx write path (Next): the scheme read + gap-free
// {SEQ} counter reservation happen inside the invoice's persist transaction, so a
// rollback also releases the reserved sequence value (no gaps on failure). The
// client code is resolved BEFORE the tx (a cross-module read) via
// ResolveClientCode.
type InvoiceNumberer struct {
	codeResolver ClientCodeResolver // optional
}

// NewInvoiceNumberer wires the numberer. Numbering is pgx-only (Phase 0 —
// §5.5a): Next builds its own tx-bound numbering repository/generator from the
// pgx transaction carried by ctx.
func NewInvoiceNumberer() *InvoiceNumberer {
	return &InvoiceNumberer{}
}

// WithClientCodeResolver wires the optional client-code resolver (for entity-aware
// templates like INV-{RENTER_CODE}-{YYYY}-{SEQ}). Mutates in place and returns the
// receiver so it can be attached after construction to a shared numberer.
func (n *InvoiceNumberer) WithClientCodeResolver(r ClientCodeResolver) *InvoiceNumberer {
	n.codeResolver = r
	return n
}

// ResolveClientCode resolves the invoice's client code as a plain read, for the
// pgx write path: the code (a cross-module GORM/RLS read) is resolved BEFORE the
// write tx is opened, then passed to Next so only the scheme read + counter
// reservation happen in-tx. Mirrors StatementNumberer.ResolveRenterCode.
func (n *InvoiceNumberer) ResolveClientCode(ctx context.Context, tenantID, clientID sharedDomain.ID) string {
	return n.clientCode(ctx, tenantID, clientID)
}

// Next reserves the next invoice number, enlisting in the transaction carried by
// ctx (set by TxManager.WithinTenantTx) — resolved via database.PgxTxFromContext,
// so the application layer holds no driver type. The scheme read + {SEQ} counter
// reservation run on that ambient tx (gap-free on rollback); the pure
// TemplateGenerator formats the number. The client code must be pre-resolved with
// ResolveClientCode (a cross-module read done outside the tx) and passed in.
func (n *InvoiceNumberer) Next(ctx context.Context, tenantID sharedDomain.ID, code string, ref ...numbering.DocumentRef) (string, error) {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return "", fmt.Errorf("invoice numberer: no transaction in context (call within WithinTenantTx)")
	}
	pgxRepo := numbering.NewPgxRepository(tx)
	scheme, err := pgxRepo.GetActiveScheme(ctx, tenantID, numbering.DocumentTypeInvoice)
	if err != nil {
		return "", err
	}
	if scheme == nil {
		scheme = numbering.DefaultScheme(numbering.DocumentTypeInvoice)
	}
	tokens, err := n.tokens(ctx, tx, tenantID, code, ref)
	if err != nil {
		return "", err
	}
	return numbering.NewTemplateGenerator(pgxRepo).Generate(ctx, scheme, tenantID, tokens)
}

// clientCode resolves the readable code for the invoice's client, with a stable
// fallback (a short, dashless upper-case slice of the client UUID) so an
// entity-aware template never renders an empty segment.
func (n *InvoiceNumberer) clientCode(ctx context.Context, tenantID, clientID sharedDomain.ID) string {
	if n.codeResolver != nil {
		if c, err := n.codeResolver.ResolveClientCode(ctx, tenantID, clientID); err == nil && c != "" {
			return c
		}
	}
	raw := strings.ToUpper(strings.ReplaceAll(clientID.String(), "-", ""))
	if len(raw) > 6 {
		raw = raw[:6]
	}
	return raw
}

// tokens builds the full token map: the entity code plus the agency/lease/
// property/owner context tokens resolved from ref (TENANT_CODE is always set).
func (n *InvoiceNumberer) tokens(ctx context.Context, q numbering.RowQuerier, tenantID sharedDomain.ID, code string, ref []numbering.DocumentRef) (map[string]string, error) {
	return numbering.BuildTokens(ctx, q, tenantID, map[string]string{"RENTER_CODE": code, "CLIENT_CODE": code}, ref)
}

// docRef builds the numbering context reference from optional ids (nil/zero ids
// are simply unknown): lease, property, owner.
func docRef(lease, property, owner *sharedDomain.ID) numbering.DocumentRef {
	var ref numbering.DocumentRef
	if lease != nil {
		ref.LeaseID = *lease
	}
	if property != nil {
		ref.PropertyID = *property
	}
	if owner != nil {
		ref.OwnerID = *owner
	}
	return ref
}
