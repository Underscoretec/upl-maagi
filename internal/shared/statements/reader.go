package statements

import (
	"context"
	"fmt"
	"sort"

	sharedDomain "maagi/internal/shared/domain"
)

// Filter narrows a statement listing.
type Filter struct {
	// PartyType, when set, restricts the listing to one party type. When nil,
	// the reader merges across all registered sources.
	PartyType *PartyType
	// PartyID, when set, restricts to one party (e.g. a single owner/renter).
	PartyID *sharedDomain.ID
	// Search, when set, narrows the listing to statements whose party name
	// (and, where available, party code) contains this text — case-
	// insensitive substring match. Applied by each Source IN-ADAPTER, before
	// paging, so TotalCount reflects the filtered set. A SQL push-down is a
	// later optimization; filtering in-process on the already-resolved rows
	// is the correct minimal step for now.
	Search string
	Limit  int
	Offset int
}

// Source lists/gets statements for exactly one party type. Each module
// implements this over its existing store and registers it with the Reader, so
// the shared package never imports the modules.
type Source interface {
	PartyType() PartyType
	List(ctx context.Context, tenantID sharedDomain.ID, f Filter) (Page, error)
	Get(ctx context.Context, tenantID, statementID sharedDomain.ID) (*Statement, error)
}

// Reader aggregates registered per-party Sources behind one read API.
type Reader struct {
	sources map[PartyType]Source
}

// NewReader builds a Reader from the given sources. A nil source, or two
// sources claiming the same party type, is a programming error and panics at
// wiring time (bootstrap), never at request time.
func NewReader(sources ...Source) *Reader {
	m := make(map[PartyType]Source, len(sources))
	for _, s := range sources {
		if s == nil {
			panic("statements: nil Source passed to NewReader")
		}
		pt := s.PartyType()
		if _, dup := m[pt]; dup {
			panic(fmt.Sprintf("statements: duplicate Source for party type %q", pt))
		}
		m[pt] = s
	}
	return &Reader{sources: m}
}

// List returns statements matching the filter. With a PartyType it delegates to
// that one source; without, it merges every source (newest period first) and
// applies limit/offset across the merged set.
func (r *Reader) List(ctx context.Context, tenantID sharedDomain.ID, f Filter) (Page, error) {
	if f.PartyType != nil {
		src, ok := r.sources[*f.PartyType]
		if !ok {
			return Page{}, fmt.Errorf("statements: no source for party type %q", *f.PartyType)
		}
		return src.List(ctx, tenantID, f)
	}

	// Merge across all sources. Each source applies the party/paging filter to
	// its own store; we concatenate, sort, then page the merged result so the
	// caller's limit/offset spans the whole set.
	inner := f
	inner.Limit = 0
	inner.Offset = 0

	merged := make([]Statement, 0)
	var total int64
	for _, src := range r.sources {
		page, err := src.List(ctx, tenantID, inner)
		if err != nil {
			return Page{}, fmt.Errorf("statements: list %s: %w", src.PartyType(), err)
		}
		merged = append(merged, page.Statements...)
		total += page.TotalCount
	}

	sort.SliceStable(merged, func(i, j int) bool {
		return periodKey(merged[i]) > periodKey(merged[j]) // newest first
	})

	merged = applyPaging(merged, f.Limit, f.Offset)
	return Page{Statements: merged, TotalCount: total}, nil
}

// Get fetches one statement by party type + id.
func (r *Reader) Get(ctx context.Context, tenantID sharedDomain.ID, partyType PartyType, statementID sharedDomain.ID) (*Statement, error) {
	src, ok := r.sources[partyType]
	if !ok {
		return nil, fmt.Errorf("statements: no source for party type %q", partyType)
	}
	return src.Get(ctx, tenantID, statementID)
}

// periodKey yields a sortable key (Unix nanos) from the statement's period end,
// falling back to period start, else 0.
func periodKey(s Statement) int64 {
	switch {
	case s.PeriodEnd != nil:
		return s.PeriodEnd.UnixNano()
	case s.PeriodStart != nil:
		return s.PeriodStart.UnixNano()
	default:
		return 0
	}
}

func applyPaging(items []Statement, limit, offset int) []Statement {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []Statement{}
	}
	items = items[offset:]
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}
