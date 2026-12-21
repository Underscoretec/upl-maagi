package services

import (
	"context"
	"fmt"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// OwnerCodeResolver resolves an owner statement's owner (OwnerID) to a
// human-readable code (e.g. "P-XXXXX", owner.Owner.OwnerCode) used by
// entity-aware numbering templates via the {OWNER_CODE} token. Optional;
// implemented in bootstrap against the owner repository (mirrors
// financialServices.ClientCodeResolver on the renter/invoice side; see
// OwnerRepoCodeResolver below for the concrete implementation).
type OwnerCodeResolver interface {
	ResolveOwnerCode(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error)
}

// OwnerStatementNumberer assigns owner-statement numbers from the tenant's
// configured numbering scheme (document_type = owner_statement), falling back
// to the built-in default (STMT-{OWNER_CODE}-{YYYY}-{SEQ}) when no scheme is
// configured. It is the owner-side twin of the financial module's
// StatementNumberer (renter avis d'échéance): the owner statement is an
// official numbered document, so its number is now gap-free and reserved
// atomically through the shared numbering.Service — GAP A, replacing the
// module-local, timestamp+random ownerDomain.FallbackStatementNumber (formerly
// the unexported generateStatementNumber) that NewOwnerStatement used to call
// directly.
//
// Numbering runs on the pgx write path (Next): the scheme read + gap-free
// {SEQ} counter reservation happen inside the statement's persist
// transaction, so a rollback also releases the reserved sequence value (no
// gaps on failure). The owner code is resolved BEFORE the tx via
// ResolveOwnerCode (a cross-module read), mirroring
// StatementNumberer.ResolveRenterCode.
type OwnerStatementNumberer struct {
	codeResolver OwnerCodeResolver // optional
}

// NewOwnerStatementNumberer wires the numberer. Numbering is pgx-only: Next
// builds its own tx-bound numbering repository/generator from the pgx
// transaction carried by ctx (set by persistence.TxManager.WithinTenantTx /
// database.RunInTenantTx / database.InTenantTx).
func NewOwnerStatementNumberer() *OwnerStatementNumberer {
	return &OwnerStatementNumberer{}
}

// WithOwnerCodeResolver wires the optional owner-code resolver (for
// entity-aware templates like STMT-{OWNER_CODE}-{YYYY}-{SEQ}). Mutates in
// place and returns the receiver so it can be attached after construction.
func (n *OwnerStatementNumberer) WithOwnerCodeResolver(r OwnerCodeResolver) *OwnerStatementNumberer {
	n.codeResolver = r
	return n
}

// ResolveOwnerCode resolves the readable owner code for entity-aware
// templates. It is a READ, so the write path resolves it BEFORE opening the
// write transaction and passes the result to Next — only the scheme read +
// gap-free counter reservation then run inside the atomic write tx.
func (n *OwnerStatementNumberer) ResolveOwnerCode(ctx context.Context, tenantID, ownerID sharedDomain.ID) string {
	return n.ownerCode(ctx, tenantID, ownerID)
}

// Next reserves and returns the next owner-statement number, enlisting in the
// pgx transaction carried by ctx — resolved via database.PgxTxFromContext, so
// the application layer holds no driver type. The active-scheme read and the
// gap-free {SEQ} counter reservation both run on that ambient tx (via
// numbering.NewPgxRepository), so a rollback releases the reserved sequence
// value (no gaps). The owner code must be pre-resolved with ResolveOwnerCode
// (a read done outside the tx) and passed in.
//
// The ambient tx MUST be one produced inside persistence.TxManager.WithinTenantTx
// (or database.RunInTenantTx / database.InTenantTx) so it carries SET LOCAL
// ROLE + app.current_tenant_id, matching the tenant-scoped RLS on the
// numbering tables.
func (n *OwnerStatementNumberer) Next(ctx context.Context, tenantID sharedDomain.ID, ownerCode string, ref ...numbering.DocumentRef) (string, error) {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return "", fmt.Errorf("owner statement numberer: no transaction in context (call within a tenant tx)")
	}
	pgxRepo := numbering.NewPgxRepository(tx)
	scheme, err := pgxRepo.GetActiveScheme(ctx, tenantID, numbering.DocumentTypeOwnerStatement)
	if err != nil {
		return "", err
	}
	if scheme == nil {
		scheme = numbering.DefaultScheme(numbering.DocumentTypeOwnerStatement)
	}
	tokens, err := n.tokens(ctx, tx, tenantID, ownerCode, ref)
	if err != nil {
		return "", err
	}
	// The pure TemplateGenerator formats the number; the pgx repo reserves the
	// {SEQ} counter on the ambient tx.
	return numbering.NewTemplateGenerator(pgxRepo).Generate(ctx, scheme, tenantID, tokens)
}

// ownerCode resolves the readable code for the statement's owner, with a
// stable fallback (a short, dashless upper-case slice of the owner UUID) so
// an entity-aware template never renders an empty segment.
func (n *OwnerStatementNumberer) ownerCode(ctx context.Context, tenantID, ownerID sharedDomain.ID) string {
	if n.codeResolver != nil {
		if c, err := n.codeResolver.ResolveOwnerCode(ctx, tenantID, ownerID); err == nil && c != "" {
			return c
		}
	}
	raw := strings.ToUpper(strings.ReplaceAll(ownerID.String(), "-", ""))
	if len(raw) > 6 {
		raw = raw[:6]
	}
	return raw
}

// OwnerRepoCodeResolver implements OwnerCodeResolver over the owner
// repository's OwnerCode field (format "P-XXXXX", assigned by
// OwnerCodeService) — the owner aggregate's own readable code, mirroring how
// the renter/invoice side resolves {RENTER_CODE} from the renter profile.
// Wired in bootstrap: OwnerStatementNumberer.WithOwnerCodeResolver(
// NewOwnerRepoCodeResolver(ownerRepo)).
type OwnerRepoCodeResolver struct {
	ownerRepo ownerDomain.OwnerRepository
}

// NewOwnerRepoCodeResolver builds a resolver over the given owner repository.
func NewOwnerRepoCodeResolver(ownerRepo ownerDomain.OwnerRepository) *OwnerRepoCodeResolver {
	return &OwnerRepoCodeResolver{ownerRepo: ownerRepo}
}

// ResolveOwnerCode loads the owner and returns its OwnerCode, or "" when the
// owner has none set (the numberer's caller then falls back to the
// UUID-derived code).
func (r *OwnerRepoCodeResolver) ResolveOwnerCode(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error) {
	owner, err := r.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return "", err
	}
	if owner.OwnerCode != nil && *owner.OwnerCode != "" {
		return *owner.OwnerCode, nil
	}
	return "", nil
}

// tokens builds the full token map: the entity code plus the agency/lease/
// property/owner context tokens resolved from ref (TENANT_CODE is always set).
func (n *OwnerStatementNumberer) tokens(ctx context.Context, q numbering.RowQuerier, tenantID sharedDomain.ID, ownerCode string, ref []numbering.DocumentRef) (map[string]string, error) {
	return numbering.BuildTokens(ctx, q, tenantID, map[string]string{"OWNER_CODE": ownerCode}, ref)
}
