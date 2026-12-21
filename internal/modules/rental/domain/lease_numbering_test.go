package domain

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
)

// --- Validation Tests ---

func TestLeaseNumberingScheme_Validate_Valid(t *testing.T) {
	tests := []struct {
		name     string
		template string
	}{
		{"random token", "LSE-{YYYY}{MM}{DD}-{RAND}"},
		{"seq token", "BAIL-{YYYY}-{SEQ}"},
		{"seq with padding", "CTR-{YY}/{MM}/{SEQ:5}"},
		{"both tokens", "{PREFIX}-{SEQ}-{RAND}"},
		{"minimal seq", "{SEQ}"},
		{"minimal rand", "{RAND}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &LeaseNumberingScheme{
				Template:     tt.template,
				Prefix:       "LSE",
				SeqResetMode: SeqResetYearly,
				SeqPadding:   4,
			}
			assert.NoError(t, s.Validate())
		})
	}
}

func TestLeaseNumberingScheme_Validate_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		scheme   LeaseNumberingScheme
		errorMsg string
	}{
		{
			"empty template",
			LeaseNumberingScheme{Template: "", SeqResetMode: SeqResetYearly, SeqPadding: 4},
			"template is required",
		},
		{
			"template too long",
			LeaseNumberingScheme{Template: strings.Repeat("X", 201), SeqResetMode: SeqResetYearly, SeqPadding: 4},
			"template must be at most 200 characters",
		},
		{
			"prefix too long",
			LeaseNumberingScheme{Template: "{RAND}", Prefix: strings.Repeat("X", 21), SeqResetMode: SeqResetYearly, SeqPadding: 4},
			"prefix must be at most 20 characters",
		},
		{
			"padding too low",
			LeaseNumberingScheme{Template: "{RAND}", SeqResetMode: SeqResetYearly, SeqPadding: 0},
			"seq_padding must be between 1 and 10",
		},
		{
			"padding too high",
			LeaseNumberingScheme{Template: "{RAND}", SeqResetMode: SeqResetYearly, SeqPadding: 11},
			"seq_padding must be between 1 and 10",
		},
		{
			"invalid reset mode",
			LeaseNumberingScheme{Template: "{RAND}", SeqResetMode: "daily", SeqPadding: 4},
			"seq_reset_mode must be yearly, monthly, or never",
		},
		{
			"no uniqueness token",
			LeaseNumberingScheme{Template: "{PREFIX}-{YYYY}-{MM}", SeqResetMode: SeqResetYearly, SeqPadding: 4},
			"template must contain at least one uniqueness token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.scheme.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errorMsg)
		})
	}
}

func TestLeaseNumberingScheme_ScopeKey(t *testing.T) {
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		mode     SequenceResetMode
		expected string
	}{
		{SeqResetYearly, "2026"},
		{SeqResetMonthly, "202604"},
		{SeqResetNever, "global"},
	}

	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			s := &LeaseNumberingScheme{SeqResetMode: tt.mode}
			assert.Equal(t, tt.expected, s.ScopeKey(now))
		})
	}
}

func TestLeaseNumberingScheme_IsActive(t *testing.T) {
	s := &LeaseNumberingScheme{}
	assert.True(t, s.IsActive())

	now := time.Now()
	s.ReplacedAt = &now
	assert.False(t, s.IsActive())
}

func TestDefaultLeaseNumberingScheme(t *testing.T) {
	d := DefaultLeaseNumberingScheme()
	assert.Equal(t, "LSE-{YYYY}{MM}{DD}-{RAND}", d.Template)
	assert.Equal(t, "LSE", d.Prefix)
	assert.Equal(t, SeqResetYearly, d.SeqResetMode)
	assert.Equal(t, 4, d.SeqPadding)
	assert.NoError(t, d.Validate())
}

func TestGenerateDefaultLeaseNumber(t *testing.T) {
	num := GenerateDefaultLeaseNumber()
	// Format: LSE-YYYYMMDD-XXXXXXXX
	assert.True(t, strings.HasPrefix(num, "LSE-"))
	assert.Len(t, num, 21) // LSE-20260417-a3f8b2c1 = 4 + 8 + 1 + 8 = 21
	matched, _ := regexp.MatchString(`^LSE-\d{8}-[0-9a-f]{8}$`, num)
	assert.True(t, matched, "unexpected format: %s", num)
}

// --- Generator Tests ---

// mockSequenceRepo is a simple mock for testing the generator without a DB.
type mockSequenceRepo struct {
	nextVal    int64
	conflicts  []string
	calledWith struct {
		tenantID domain.ID
		scopeKey string
	}
}

func (m *mockSequenceRepo) GetActiveScheme(ctx context.Context, tenantID domain.ID) (*LeaseNumberingScheme, error) {
	return nil, nil
}
func (m *mockSequenceRepo) SaveScheme(ctx context.Context, scheme *LeaseNumberingScheme) error {
	return nil
}
func (m *mockSequenceRepo) ArchiveScheme(ctx context.Context, schemeID domain.ID) error { return nil }
func (m *mockSequenceRepo) ListSchemeHistory(ctx context.Context, tenantID domain.ID) ([]*LeaseNumberingScheme, error) {
	return nil, nil
}
func (m *mockSequenceRepo) NextSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string) (int64, error) {
	m.calledWith.tenantID = tenantID
	m.calledWith.scopeKey = scopeKey
	val := m.nextVal
	m.nextVal++
	return val, nil
}
func (m *mockSequenceRepo) SetSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string, value int64) error {
	m.nextVal = value
	return nil
}
func (m *mockSequenceRepo) FindLeaseNumberConflicts(ctx context.Context, tenantID domain.ID, numbers []string) ([]string, error) {
	return m.conflicts, nil
}

func TestTemplateGenerator_StaticTokens(t *testing.T) {
	repo := &mockSequenceRepo{nextVal: 1}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := &LeaseNumberingScheme{
		Template:     "{PREFIX}-{YYYY}/{YY}/{MM}/{DD}-{SEQ}",
		Prefix:       "BAIL",
		SeqResetMode: SeqResetYearly,
		SeqPadding:   3,
	}

	result, err := gen.Generate(context.Background(), scheme, domain.ID{}, "", "")
	require.NoError(t, err)

	now := time.Now()
	assert.True(t, strings.HasPrefix(result, fmt.Sprintf("BAIL-%s/%s/%s/%s-",
		now.Format("2006"), now.Format("06"), now.Format("01"), now.Format("02"))))
	// SEQ should be 001 (3-padded, value 1)
	assert.True(t, strings.HasSuffix(result, "001"), "got: %s", result)
}

func TestTemplateGenerator_RandToken(t *testing.T) {
	repo := &mockSequenceRepo{}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := DefaultLeaseNumberingScheme()

	result, err := gen.Generate(context.Background(), scheme, domain.ID{}, "", "")
	require.NoError(t, err)

	matched, _ := regexp.MatchString(`^LSE-\d{8}-[0-9a-f]{8}$`, result)
	assert.True(t, matched, "unexpected format: %s", result)
}

func TestTemplateGenerator_SeqPaddingOverride(t *testing.T) {
	repo := &mockSequenceRepo{nextVal: 42}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := &LeaseNumberingScheme{
		Template:     "L-{SEQ:6}",
		Prefix:       "",
		SeqResetMode: SeqResetNever,
		SeqPadding:   4, // default padding, overridden by {SEQ:6}
	}

	result, err := gen.Generate(context.Background(), scheme, domain.ID{}, "", "")
	require.NoError(t, err)
	assert.Equal(t, "L-000042", result)
}

func TestTemplateGenerator_SeqDefaultPadding(t *testing.T) {
	repo := &mockSequenceRepo{nextVal: 7}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := &LeaseNumberingScheme{
		Template:     "X-{SEQ}",
		Prefix:       "",
		SeqResetMode: SeqResetYearly,
		SeqPadding:   5,
	}

	result, err := gen.Generate(context.Background(), scheme, domain.ID{}, "", "")
	require.NoError(t, err)
	assert.Equal(t, "X-00007", result)
}

func TestTemplateGenerator_PropertyAndUnitTokens(t *testing.T) {
	repo := &mockSequenceRepo{nextVal: 1}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := &LeaseNumberingScheme{
		Template:     "{PREFIX}-{PROP}-{UNIT}-{SEQ:3}",
		Prefix:       "LOC",
		SeqResetMode: SeqResetYearly,
		SeqPadding:   3,
	}

	result, err := gen.Generate(context.Background(), scheme, domain.ID{}, "IMPALA", "A3")
	require.NoError(t, err)
	assert.Equal(t, "LOC-IMPALA-A3-001", result)
}

func TestTemplateGenerator_NilScheme_FallsBackToDefault(t *testing.T) {
	repo := &mockSequenceRepo{}
	gen := NewTemplateLeaseNumberGenerator(repo)

	result, err := gen.Generate(context.Background(), nil, domain.ID{}, "", "")
	require.NoError(t, err)

	// Should produce default format
	matched, _ := regexp.MatchString(`^LSE-\d{8}-[0-9a-f]{8}$`, result)
	assert.True(t, matched, "unexpected format: %s", result)
}

func TestTemplateGenerator_ScopeKeyPassedToRepo(t *testing.T) {
	tenantID := domain.NewID()
	repo := &mockSequenceRepo{nextVal: 1}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := &LeaseNumberingScheme{
		Template:     "{SEQ}",
		SeqResetMode: SeqResetMonthly,
		SeqPadding:   1,
	}

	_, err := gen.Generate(context.Background(), scheme, tenantID, "", "")
	require.NoError(t, err)

	assert.Equal(t, tenantID, repo.calledWith.tenantID)
	assert.Equal(t, time.Now().Format("200601"), repo.calledWith.scopeKey)
}

func TestTemplateGenerator_EmptyPrefix(t *testing.T) {
	repo := &mockSequenceRepo{nextVal: 1}
	gen := NewTemplateLeaseNumberGenerator(repo)

	scheme := &LeaseNumberingScheme{
		Template:     "{PREFIX}{YYYY}-{SEQ:4}",
		Prefix:       "",
		SeqResetMode: SeqResetYearly,
		SeqPadding:   4,
	}

	result, err := gen.Generate(context.Background(), scheme, domain.ID{}, "", "")
	require.NoError(t, err)

	now := time.Now()
	assert.Equal(t, fmt.Sprintf("%s-0001", now.Format("2006")), result)
}

func TestTemplateGenerator_ContextTokens(t *testing.T) {
	tid := domain.NewID()
	gen := NewTemplateLeaseNumberGenerator(&mockSequenceRepo{nextVal: 7})
	scheme := &LeaseNumberingScheme{
		Template: "{TENANT_CODE}/{PROP_CODE}/{PROP}/{UNIT}/{OWNER_CODE}-{SEQ:3}", Prefix: "LSE",
		SeqResetMode: SeqResetNever, SeqPadding: 4,
	}
	got, err := gen.GenerateWithContext(context.Background(), scheme, tid, LeaseNumberContext{
		PropertyCode: "Y5CW4-2PR5N-J", UnitCode: "A12", TenantCode: "Y5CW4", OwnerCode: "P-36RGB",
	})
	require.NoError(t, err)
	assert.Equal(t, "Y5CW4/Y5CW4-2PR5N-J/Y5CW4-2PR5N-J/A12/P-36RGB-007", got)

	// The legacy Generate signature still fills {PROP} and {UNIT}.
	got, err = NewTemplateLeaseNumberGenerator(&mockSequenceRepo{nextVal: 1}).Generate(context.Background(), &LeaseNumberingScheme{
		Template: "{PROP}-{UNIT}-{SEQ}", SeqResetMode: SeqResetNever, SeqPadding: 2,
	}, tid, "PC", "U1")
	require.NoError(t, err)
	assert.Equal(t, "PC-U1-01", got)
}

func TestTemplateGenerator_TenantCodeFallsBackToDerivedAndNoLiteralTokens(t *testing.T) {
	tid := domain.NewID()
	gen := NewTemplateLeaseNumberGenerator(&mockSequenceRepo{nextVal: 1})
	got, err := gen.GenerateWithContext(context.Background(), &LeaseNumberingScheme{
		Template: "{TENANT_CODE}-{OWNER_CODE}-{SEQ}", SeqResetMode: SeqResetNever, SeqPadding: 2,
	}, tid, LeaseNumberContext{})
	require.NoError(t, err)
	assert.Equal(t, numbering.DefaultAgencyCode(tid)+"--01", got)
	assert.NotContains(t, got, "{")
}

func TestLeaseNumberingScheme_Validate_RejectsUnavailableToken(t *testing.T) {
	s := &LeaseNumberingScheme{Template: "LSE-{RENTER_CODE}-{SEQ}", SeqResetMode: SeqResetYearly, SeqPadding: 4}
	assert.Error(t, s.Validate())
	s.Template = "LSE-{PROP_CODE}-{UNIT}-{TENANT_CODE}-{SEQ}"
	assert.NoError(t, s.Validate())
}

func TestNewLease_UsesContextualGenerator(t *testing.T) {
	gen := NewTemplateLeaseNumberGenerator(&mockSequenceRepo{nextVal: 3})
	scheme := &LeaseNumberingScheme{Template: "{PROP_CODE}-{UNIT}-{SEQ}", SeqResetMode: SeqResetNever, SeqPadding: 3}
	start := time.Now()
	l, err := NewLease(context.Background(), domain.NewID(), nil, domain.NewID(), domain.NewID(),
		domain.Money{Amount: 1000, Currency: "XOF"}, domain.Money{Amount: 0, Currency: "XOF"},
		start, start.AddDate(1, 0, 0), nil, gen, scheme,
		LeaseNumberContext{PropertyCode: "Y5CW4-AAAAA-1", UnitCode: "B2"})
	require.NoError(t, err)
	assert.Equal(t, "Y5CW4-AAAAA-1-B2-003", l.LeaseNumber)
}
