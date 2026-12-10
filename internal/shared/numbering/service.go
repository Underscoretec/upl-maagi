package numbering

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// Service is the application service behind the numbering-settings surface:
// read the active scheme, update it (versioned), preview a template, and
// confirm. It is document-type-generic; callers pass DocumentType.
type Service struct {
	repo Repository
	gen  Generator
}

// NewService builds a numbering service over repo.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, gen: NewTemplateGenerator(repo)}
}

// GetActiveScheme returns the tenant's active scheme for docType, or the
// built-in default (with TenantID stamped) when none is configured.
func (s *Service) GetActiveScheme(ctx context.Context, tenantID domain.ID, docType DocumentType) (*NumberingScheme, error) {
	sc, err := s.repo.GetActiveScheme(ctx, tenantID, docType)
	if err != nil {
		return nil, err
	}
	if sc == nil {
		sc = DefaultScheme(docType)
		sc.TenantID = tenantID
	}
	return sc, nil
}

// UpdateSchemeInput carries a scheme edit.
type UpdateSchemeInput struct {
	Template       string
	Prefix         string
	SeqResetMode   ResetMode
	SeqPadding     int
	StartingNumber int64 // optional; when > 0 sets the current-scope counter
}

// UpdateScheme validates and versions a new scheme: it archives the current
// active one and saves the new (which starts unconfirmed). A scheme change
// therefore requires re-confirmation before the next gated use.
func (s *Service) UpdateScheme(ctx context.Context, tenantID, userID domain.ID, docType DocumentType, in UpdateSchemeInput) (*NumberingScheme, error) {
	ns := &NumberingScheme{
		TenantID:     tenantID,
		DocumentType: docType,
		Template:     in.Template,
		Prefix:       in.Prefix,
		SeqResetMode: in.SeqResetMode,
		SeqPadding:   in.SeqPadding,
		CreatedBy:    userID,
	}
	if err := ns.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetActiveScheme(ctx, tenantID, docType)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if err := s.repo.ArchiveScheme(ctx, existing.ID); err != nil {
			return nil, err
		}
	}
	if err := s.repo.SaveScheme(ctx, ns); err != nil {
		return nil, err
	}
	if in.StartingNumber > 0 {
		scope := ns.ScopeKey(time.Now())
		if err := s.repo.SetSequenceValue(ctx, tenantID, docType, scope, in.StartingNumber); err != nil {
			return nil, err
		}
	}
	return ns, nil
}

// PreviewScheme renders `count` sample numbers for a candidate template WITHOUT
// touching the persistent counters (samples start at 1).
func (s *Service) PreviewScheme(ctx context.Context, tenantID domain.ID, docType DocumentType, in UpdateSchemeInput, count int) ([]string, error) {
	sc := &NumberingScheme{
		TenantID:     tenantID,
		DocumentType: docType,
		Template:     in.Template,
		Prefix:       in.Prefix,
		SeqResetMode: in.SeqResetMode,
		SeqPadding:   in.SeqPadding,
	}
	if err := sc.Validate(); err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 3
	}
	gen := NewTemplateGenerator(&previewRepo{})
	tokens := s.previewTokens(ctx, tenantID)
	samples := make([]string, 0, count)
	for i := 0; i < count; i++ {
		n, err := gen.Generate(ctx, sc, tenantID, tokens)
		if err != nil {
			return nil, fmt.Errorf("preview generate: %w", err)
		}
		samples = append(samples, n)
	}
	return samples, nil
}

// previewSampleTokens supply placeholder values for context tokens so a preview
// of an entity-aware template (e.g. {RENTER_CODE}) renders realistically instead
// of being stripped. TENANT_CODE is overridden with the agency's real code.
var previewSampleTokens = map[string]string{
	TokenRenterCode: "R-XXXXX",
	TokenClientCode: "R-XXXXX",
	TokenOwnerCode:  "P-XXXXX",
	TokenLeaseCode:  "LSE-20260101-A1B2C3D4",
	TokenPropCode:   "Y5CW4-2PR5N-J",
	TokenProp:       "Y5CW4-2PR5N-J",
	TokenUnit:       "A12",
	TokenTenantCode: "AGENCY",
}

// agencyCodeReader is implemented by repositories that can read the agency's
// effective code (company_info.short_code) — the pgx pool repository does.
type agencyCodeReader interface {
	AgencyCode(ctx context.Context, tenantID domain.ID) (string, error)
}

// AgencyCode returns the agency's effective code: company_info.short_code, or
// the deterministic DefaultAgencyCode when unset.
func (s *Service) AgencyCode(ctx context.Context, tenantID domain.ID) string {
	if r, ok := s.repo.(agencyCodeReader); ok {
		if c, err := r.AgencyCode(ctx, tenantID); err == nil && c != "" {
			return c
		}
	}
	return DefaultAgencyCode(tenantID)
}

func (s *Service) previewTokens(ctx context.Context, tenantID domain.ID) map[string]string {
	t := make(map[string]string, len(previewSampleTokens))
	for k, v := range previewSampleTokens {
		t[k] = v
	}
	t[TokenTenantCode] = s.AgencyCode(ctx, tenantID)
	return t
}

// GetSchemeHistory returns all scheme versions for (tenant, docType), newest first.
func (s *Service) GetSchemeHistory(ctx context.Context, tenantID domain.ID, docType DocumentType) ([]*NumberingScheme, error) {
	return s.repo.ListSchemeHistory(ctx, tenantID, docType)
}

// ConfirmScheme marks the active scheme confirmed.
func (s *Service) ConfirmScheme(ctx context.Context, tenantID domain.ID, docType DocumentType) error {
	return s.repo.SetConfirmed(ctx, tenantID, docType, true)
}

// IsSchemeConfirmed reports whether the active scheme is confirmed.
func (s *Service) IsSchemeConfirmed(ctx context.Context, tenantID domain.ID, docType DocumentType) (bool, error) {
	sc, err := s.repo.GetActiveScheme(ctx, tenantID, docType)
	if err != nil {
		return false, err
	}
	if sc == nil {
		return false, nil
	}
	return sc.Confirmed, nil
}

// previewRepo is an in-memory counter used only by PreviewScheme so previews
// never touch the real sequence counters. Sequences start at 1.
type previewRepo struct {
	counters map[string]int64
}

func (p *previewRepo) NextSequenceValue(_ context.Context, _ domain.ID, _ DocumentType, scope string) (int64, error) {
	if p.counters == nil {
		p.counters = map[string]int64{}
	}
	if _, ok := p.counters[scope]; !ok {
		p.counters[scope] = 1
	}
	v := p.counters[scope]
	p.counters[scope] = v + 1
	return v, nil
}

// The remaining Repository methods are never called during preview.
func (p *previewRepo) GetActiveScheme(context.Context, domain.ID, DocumentType) (*NumberingScheme, error) {
	return nil, nil
}
func (p *previewRepo) SaveScheme(context.Context, *NumberingScheme) error { return nil }
func (p *previewRepo) ArchiveScheme(context.Context, domain.ID) error     { return nil }
func (p *previewRepo) ListSchemeHistory(context.Context, domain.ID, DocumentType) ([]*NumberingScheme, error) {
	return nil, nil
}
func (p *previewRepo) SetConfirmed(context.Context, domain.ID, DocumentType, bool) error { return nil }
func (p *previewRepo) SetSequenceValue(context.Context, domain.ID, DocumentType, string, int64) error {
	return nil
}
