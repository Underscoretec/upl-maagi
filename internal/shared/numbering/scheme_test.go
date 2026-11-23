package numbering

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// fakeRepo implements Repository with an in-memory counter for generator tests.
type fakeRepo struct {
	counters map[string]int64 // scopeKey -> next value
}

func newFakeRepo() *fakeRepo { return &fakeRepo{counters: map[string]int64{}} }

func (f *fakeRepo) NextSequenceValue(_ context.Context, _ domain.ID, _ DocumentType, scopeKey string) (int64, error) {
	if _, ok := f.counters[scopeKey]; !ok {
		f.counters[scopeKey] = 1
	}
	v := f.counters[scopeKey]
	f.counters[scopeKey] = v + 1
	return v, nil
}
func (f *fakeRepo) SetSequenceValue(context.Context, domain.ID, DocumentType, string, int64) error {
	return nil
}
func (f *fakeRepo) GetActiveScheme(context.Context, domain.ID, DocumentType) (*NumberingScheme, error) {
	return nil, nil
}
func (f *fakeRepo) SaveScheme(context.Context, *NumberingScheme) error                { return nil }
func (f *fakeRepo) ArchiveScheme(context.Context, domain.ID) error                    { return nil }
func (f *fakeRepo) SetConfirmed(context.Context, domain.ID, DocumentType, bool) error { return nil }
func (f *fakeRepo) ListSchemeHistory(context.Context, domain.ID, DocumentType) ([]*NumberingScheme, error) {
	return nil, nil
}

func TestNumberingScheme_Validate(t *testing.T) {
	base := func() *NumberingScheme {
		return &NumberingScheme{
			DocumentType: DocumentTypeInvoice,
			Template:     "INV-{YYYY}{MM}-{SEQ}",
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	}
	require.NoError(t, base().Validate(), "baseline should be valid")

	cases := []struct {
		name   string
		mutate func(*NumberingScheme)
		errSub string
	}{
		{"missing document_type", func(s *NumberingScheme) { s.DocumentType = "" }, "document_type"},
		{"missing template", func(s *NumberingScheme) { s.Template = "" }, "template is required"},
		{"padding too low", func(s *NumberingScheme) { s.SeqPadding = 0 }, "seq_padding"},
		{"padding too high", func(s *NumberingScheme) { s.SeqPadding = 11 }, "seq_padding"},
		{"bad reset mode", func(s *NumberingScheme) { s.SeqResetMode = "weekly" }, "seq_reset_mode"},
		{"no uniqueness token", func(s *NumberingScheme) { s.Template = "INV-{YYYY}{MM}" }, "uniqueness token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := base()
			tc.mutate(s)
			err := s.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.errSub)
		})
	}

	// {RAND} alone satisfies the uniqueness requirement.
	s := base()
	s.Template = "INV-{YYYY}-{RAND}"
	require.NoError(t, s.Validate())
}

func TestNumberingScheme_ScopeKey(t *testing.T) {
	at := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)
	assert.Equal(t, "2026", (&NumberingScheme{SeqResetMode: ResetYearly}).ScopeKey(at))
	assert.Equal(t, "202604", (&NumberingScheme{SeqResetMode: ResetMonthly}).ScopeKey(at))
	assert.Equal(t, "global", (&NumberingScheme{SeqResetMode: ResetNever}).ScopeKey(at))
}

func TestDefaultScheme_Invoice(t *testing.T) {
	s := DefaultScheme(DocumentTypeInvoice)
	assert.Equal(t, DocumentTypeInvoice, s.DocumentType)
	assert.Equal(t, "INV-{RENTER_CODE}-{YYYY}-{SEQ}", s.Template)
	assert.Equal(t, ResetYearly, s.SeqResetMode)
	assert.Equal(t, 4, s.SeqPadding)
	require.NoError(t, s.Validate())
}

func TestDefaultScheme_Statement(t *testing.T) {
	s := DefaultScheme(DocumentTypeStatement)
	assert.Equal(t, DocumentTypeStatement, s.DocumentType)
	assert.Equal(t, "AV-{RENTER_CODE}-{YYYY}-{SEQ}", s.Template)
	assert.Equal(t, "AV", s.Prefix)
	assert.Equal(t, ResetYearly, s.SeqResetMode)
	assert.Equal(t, 4, s.SeqPadding)
	require.NoError(t, s.Validate())
}

func TestDefaultScheme_OwnerStatement(t *testing.T) {
	s := DefaultScheme(DocumentTypeOwnerStatement)
	assert.Equal(t, DocumentTypeOwnerStatement, s.DocumentType)
	assert.Equal(t, "STMT-{OWNER_CODE}-{YYYY}-{SEQ}", s.Template)
	assert.Equal(t, "STMT", s.Prefix)
	assert.Equal(t, ResetYearly, s.SeqResetMode)
	assert.Equal(t, 4, s.SeqPadding)
	require.NoError(t, s.Validate())
}

func TestIsManagedDocumentType(t *testing.T) {
	assert.True(t, IsManagedDocumentType(DocumentTypeInvoice))
	assert.True(t, IsManagedDocumentType(DocumentTypeStatement),
		"renter_statement must be managed so the generic numbering settings API accepts it")
	assert.True(t, IsManagedDocumentType(DocumentTypeOwnerStatement),
		"owner_statement must be managed so the generic numbering settings API accepts it (GAP A)")
	assert.False(t, IsManagedDocumentType(DocumentType("not_a_real_type")))
}

func TestTemplateGenerator_Generate(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	now := time.Now()
	yyyy, mm := now.Format("2006"), now.Format("01")

	t.Run("sequence padded, monotonic", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		s := &NumberingScheme{DocumentType: DocumentTypeInvoice, Template: "INV-{YYYY}{MM}-{SEQ}", SeqResetMode: ResetYearly, SeqPadding: 4}
		n1, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		assert.Equal(t, "INV-"+yyyy+mm+"-0001", n1)
		n2, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		assert.Equal(t, "INV-"+yyyy+mm+"-0002", n2)
	})

	t.Run("entity token resolved + unresolved-token stripped", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		s := DefaultScheme(DocumentTypeInvoice) // INV-{RENTER_CODE}-{YYYY}-{SEQ}
		// With the code supplied, it renders.
		n, err := g.Generate(ctx, s, tenantID, map[string]string{"RENTER_CODE": "R-JJ99Z"})
		require.NoError(t, err)
		assert.Equal(t, "INV-R-JJ99Z-"+yyyy+"-0001", n)
		// Without it, the token is stripped (no literal braces leak).
		n2, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		assert.Equal(t, "INV--"+yyyy+"-0002", n2)
		assert.NotContains(t, n2, "{")
	})

	t.Run("owner statement: OWNER_CODE token resolved, sequence sequential/gap-free", func(t *testing.T) {
		// GAP A: the owner statement's default scheme, exercised through the
		// same doc-type-agnostic TemplateGenerator the invoice/renter-statement
		// cases above use — reservation is gap-free by construction (one
		// NextSequenceValue call per Generate, monotonically increasing per scope).
		g := NewTemplateGenerator(newFakeRepo())
		s := DefaultScheme(DocumentTypeOwnerStatement) // STMT-{OWNER_CODE}-{YYYY}-{SEQ}
		n1, err := g.Generate(ctx, s, tenantID, map[string]string{"OWNER_CODE": "P-XXXXX"})
		require.NoError(t, err)
		assert.Equal(t, "STMT-P-XXXXX-"+yyyy+"-0001", n1)
		n2, err := g.Generate(ctx, s, tenantID, map[string]string{"OWNER_CODE": "P-XXXXX"})
		require.NoError(t, err)
		assert.Equal(t, "STMT-P-XXXXX-"+yyyy+"-0002", n2, "sequence advances by exactly 1 — no gaps")
		// Without the code, the unresolved token is stripped (no literal braces leak).
		n3, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		assert.Equal(t, "STMT--"+yyyy+"-0003", n3)
		assert.NotContains(t, n3, "{")
	})

	t.Run("SEQ:N overrides padding", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		s := &NumberingScheme{DocumentType: DocumentTypeInvoice, Template: "F-{SEQ:6}", SeqResetMode: ResetYearly, SeqPadding: 4}
		n, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		assert.Equal(t, "F-000001", n)
	})

	t.Run("PREFIX + date tokens", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		s := &NumberingScheme{DocumentType: DocumentTypeInvoice, Template: "{PREFIX}/{YYYY}/{SEQ}", Prefix: "AG", SeqResetMode: ResetYearly, SeqPadding: 3}
		n, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		assert.Equal(t, "AG/"+yyyy+"/001", n)
	})

	t.Run("RAND is 8 hex chars", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		s := &NumberingScheme{DocumentType: DocumentTypeInvoice, Template: "INV-{RAND}", SeqResetMode: ResetYearly, SeqPadding: 4}
		n, err := g.Generate(ctx, s, tenantID, nil)
		require.NoError(t, err)
		hex := strings.TrimPrefix(n, "INV-")
		assert.Len(t, hex, 8)
		assert.Regexp(t, `^[0-9a-f]{8}$`, hex)
	})

	t.Run("extra tokens", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		s := &NumberingScheme{DocumentType: DocumentTypeInvoice, Template: "{LEASE_CODE}-{SEQ}", SeqResetMode: ResetNever, SeqPadding: 2}
		n, err := g.Generate(ctx, s, tenantID, map[string]string{"LEASE_CODE": "L42"})
		require.NoError(t, err)
		assert.Equal(t, "L42-01", n)
	})

	t.Run("nil scheme errors", func(t *testing.T) {
		g := NewTemplateGenerator(newFakeRepo())
		_, err := g.Generate(ctx, nil, tenantID, nil)
		require.Error(t, err)
	})
}
