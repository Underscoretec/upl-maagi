// Package statements adapts the owner module's existing FinancialRepository
// statement reads into the shared, party-agnostic statements.Source seam
// (internal/shared/statements). It is a pure read adapter: no new storage, no
// new compute — see docs/proposals/agency/renter-statements-and-document-culture.md §6
// (build order step 1 — owner side).
package statements

import (
	"context"
	"errors"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/statements"
)

// OwnerStatementSource implements statements.Source over the owner module's
// FinancialRepository (the persisted, reviewable owner statement aggregate).
type OwnerStatementSource struct {
	repo ownerDomain.FinancialRepository
}

// NewOwnerStatementSource builds the owner Source adapter.
func NewOwnerStatementSource(repo ownerDomain.FinancialRepository) *OwnerStatementSource {
	return &OwnerStatementSource{repo: repo}
}

// PartyType identifies this source as the owner party type.
func (s *OwnerStatementSource) PartyType() statements.PartyType {
	return statements.PartyOwner
}

// List returns owner statements for the tenant, optionally scoped to one owner
// (f.PartyID). The shared Filter's Limit/Offset are translated into the owner
// module's page-based StatementFilters.
//
// Without a search term this is a thin pass-through to the repo's own
// SQL-level page/limit. With one (#1 — server-side search), the repo has no
// name filter of its own, so this fetches every row for the tenant/owner in
// bulk pages, filters in-adapter on PartyName (owner has no code — see
// mapOwnerStatement), and THEN pages the filtered set itself so TotalCount
// and limit/offset reflect the search. SQL push-down is a later
// optimization; this in-adapter pass is the correct minimal step given the
// repo's existing page-based API.
func (s *OwnerStatementSource) List(ctx context.Context, tenantID sharedDomain.ID, f statements.Filter) (statements.Page, error) {
	search := strings.TrimSpace(f.Search)
	if search == "" {
		filters := ownerDomain.StatementFilters{
			Page:  1,
			Limit: f.Limit,
		}
		if f.Limit > 0 {
			filters.Page = f.Offset/f.Limit + 1
		}

		paginated, err := s.fetchStatements(ctx, tenantID, f.PartyID, filters)
		if err != nil {
			return statements.Page{}, err
		}
		if paginated == nil {
			return statements.Page{}, nil
		}

		out := make([]statements.Statement, 0, len(paginated.Statements))
		for _, stmt := range paginated.Statements {
			out = append(out, mapOwnerStatement(stmt))
		}
		return statements.Page{Statements: out, TotalCount: paginated.Total}, nil
	}

	all, err := s.fetchAllStatements(ctx, tenantID, f.PartyID)
	if err != nil {
		return statements.Page{}, err
	}

	out := make([]statements.Statement, 0, len(all))
	for _, stmt := range all {
		out = append(out, mapOwnerStatement(stmt))
	}
	out = filterOwnerStatementsBySearch(out, search)

	total := int64(len(out))
	out = applyOwnerPaging(out, f.Limit, f.Offset)
	return statements.Page{Statements: out, TotalCount: total}, nil
}

// fetchStatements routes to the owner-scoped or tenant-wide repo read
// depending on whether partyID is set.
func (s *OwnerStatementSource) fetchStatements(
	ctx context.Context,
	tenantID sharedDomain.ID,
	partyID *sharedDomain.ID,
	filters ownerDomain.StatementFilters,
) (*ownerDomain.PaginatedStatements, error) {
	if partyID != nil {
		return s.repo.GetStatementsByOwner(ctx, tenantID, *partyID, filters)
	}
	return s.repo.GetStatementsByTenant(ctx, tenantID, filters)
}

// ownerStatementFetchPageSize is the repo's own page-size ceiling
// (owner_financial_repository.go clamps StatementFilters.Limit to 100), used
// when bulk-fetching every row for an in-adapter search.
const ownerStatementFetchPageSize = 100

// fetchAllStatements pages through the repo (ownerStatementFetchPageSize per
// call) until every row for the tenant/owner has been collected, for the
// search path where filtering must happen before paging.
func (s *OwnerStatementSource) fetchAllStatements(
	ctx context.Context,
	tenantID sharedDomain.ID,
	partyID *sharedDomain.ID,
) ([]ownerDomain.OwnerStatement, error) {
	all := make([]ownerDomain.OwnerStatement, 0)
	for page := 1; ; page++ {
		paginated, err := s.fetchStatements(ctx, tenantID, partyID, ownerDomain.StatementFilters{
			Page:  page,
			Limit: ownerStatementFetchPageSize,
		})
		if err != nil {
			return nil, err
		}
		if paginated == nil || len(paginated.Statements) == 0 {
			break
		}
		all = append(all, paginated.Statements...)
		if int64(len(all)) >= paginated.Total || len(paginated.Statements) < ownerStatementFetchPageSize {
			break
		}
	}
	return all, nil
}

// filterOwnerStatementsBySearch keeps only statements whose PartyName
// contains search, case-insensitively. Owner statements carry no party
// code (see mapOwnerStatement), so unlike the renter source this only
// matches on name.
func filterOwnerStatementsBySearch(items []statements.Statement, search string) []statements.Statement {
	if search == "" {
		return items
	}
	needle := strings.ToLower(search)
	out := make([]statements.Statement, 0, len(items))
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.PartyName), needle) {
			out = append(out, item)
		}
	}
	return out
}

// applyOwnerPaging mirrors the shared Reader's own unexported applyPaging
// (and the renter adapter's applyRenterPaging) — duplicated here (small,
// pure) so this adapter package doesn't need an exported paging helper from
// internal/shared/statements.
func applyOwnerPaging(items []statements.Statement, limit, offset int) []statements.Statement {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []statements.Statement{}
	}
	items = items[offset:]
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}

// Get fetches one owner statement by ID. Returns nil, nil when the statement
// does not exist (translating the repository's "statement_not_found" domain
// error), so callers (the shared Reader, the HTTP handler) can treat "no
// source has it" and "not found in this source" the same way.
func (s *OwnerStatementSource) Get(ctx context.Context, tenantID, statementID sharedDomain.ID) (*statements.Statement, error) {
	stmt, err := s.repo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		var domainErr *sharedDomain.DomainError
		if errors.As(err, &domainErr) && domainErr.Type == "statement_not_found" {
			return nil, nil
		}
		return nil, err
	}
	if stmt == nil {
		return nil, nil
	}
	mapped := mapOwnerStatement(*stmt)
	return &mapped, nil
}

// mapOwnerStatement maps an owner domain.OwnerStatement onto the shared,
// party-agnostic Statement read model.
//
// PartyCode is intentionally left empty: OwnerStatement carries OwnerName/
// OwnerEmail but no owner code, and populating it would require an extra
// lookup against the owner profile — out of scope here (renter is the
// priority per #3; see renter_statement_source.go's buildStatement for the
// populated case).
func mapOwnerStatement(stmt ownerDomain.OwnerStatement) statements.Statement {
	periodStart := stmt.Period.StartDate
	periodEnd := stmt.Period.EndDate
	return statements.Statement{
		ID:              stmt.ID.String(),
		StatementNumber: stmt.StatementNumber,
		PartyType:       statements.PartyOwner,
		PartyID:         stmt.OwnerID.String(),
		PartyName:       stmt.OwnerName,
		PeriodStart:     &periodStart,
		PeriodEnd:       &periodEnd,
		Status:          normalizeOwnerStatementStatus(stmt.Status),
		RawStatus:       string(stmt.Status),
		AmountDue:       stmt.AmountDue.Amount,
		Currency:        stmt.AmountDue.Currency,
		HasPDF:          stmt.DocumentPath != "",
	}
}

// normalizeOwnerStatementStatus maps the owner statement's rich
// review/finalize/supersede lifecycle status onto the shared, small Status
// set. Switches on the raw string (not the named constants) because several
// OwnerStatementStatus constants share the same underlying value (e.g.
// StatementStatusDraft == OwnerStatementStatusDraft == "draft"), which would
// make them duplicate switch cases.
func normalizeOwnerStatementStatus(status ownerDomain.OwnerStatementStatus) string {
	switch string(status) {
	case "draft", "pending_review", "reopened":
		return statements.StatusDraft
	case "issued", "finalized":
		return statements.StatusIssued
	case "sent", "viewed", "paid":
		return statements.StatusSent
	case "superseded":
		return statements.StatusSuperseded
	case "discarded", "cancelled":
		return statements.StatusVoid
	default:
		return statements.StatusDraft
	}
}
