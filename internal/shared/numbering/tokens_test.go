package numbering

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestAvailableTokens_PerDocumentType(t *testing.T) {
	names := func(dt DocumentType) map[string]bool {
		m := map[string]bool{}
		for _, ti := range AvailableTokens(dt) {
			m[ti.Token] = true
		}
		return m
	}
	for _, base := range []string{"PREFIX", "YYYY", "YY", "MM", "DD", "SEQ", "RAND"} {
		for dt := range managedDocumentTypes {
			assert.True(t, names(dt)[base], "%s must be available for %s", base, dt)
		}
	}
	for _, dt := range []DocumentType{DocumentTypeInvoice, DocumentTypeStatement, DocumentTypeReceipt} {
		n := names(dt)
		for _, tok := range []string{"RENTER_CODE", "CLIENT_CODE", "TENANT_CODE", "LEASE_CODE", "PROP_CODE", "OWNER_CODE"} {
			assert.True(t, n[tok], "%s for %s", tok, dt)
		}
		assert.False(t, n["UNIT"])
	}
	os := names(DocumentTypeOwnerStatement)
	assert.True(t, os["OWNER_CODE"])
	assert.True(t, os["TENANT_CODE"])
	assert.False(t, os["PROP_CODE"])
	assert.False(t, os["RENTER_CODE"])

	eng := names(DocumentTypeEngagement)
	assert.True(t, eng["TENANT_CODE"] && eng["PROP_CODE"] && eng["OWNER_CODE"])
	assert.False(t, eng["LEASE_CODE"])

	ls := names(DocumentTypeLease)
	assert.True(t, ls["PROP"] && ls["PROP_CODE"] && ls["UNIT"] && ls["TENANT_CODE"] && ls["OWNER_CODE"])
	assert.False(t, ls["RENTER_CODE"])
}

func TestAvailableTokens_AppliesTo(t *testing.T) {
	for _, ti := range AvailableTokens(DocumentTypeEngagement) {
		if ti.Token == "TENANT_CODE" {
			assert.ElementsMatch(t, []string{"engagement", "invoice", "lease", "owner_statement", "receipt", "renter_statement"}, ti.AppliesTo)
			assert.True(t, ti.Context)
		}
		if ti.Token == "YYYY" {
			assert.False(t, ti.Context)
		}
	}
}

func TestValidateTemplateTokens(t *testing.T) {
	assert.NoError(t, ValidateTemplateTokens(DocumentTypeInvoice, "INV-{TENANT_CODE}-{LEASE_CODE}-{YYYY}-{SEQ:5}"))
	assert.NoError(t, ValidateTemplateTokens(DocumentTypeLease, "{PROP_CODE}/{UNIT}-{SEQ}"))

	err := ValidateTemplateTokens(DocumentTypeOwnerStatement, "STMT-{PROP_CODE}-{SEQ}")
	var tErr *TokenNotAvailableError
	require.True(t, errors.As(err, &tErr))
	assert.Equal(t, "PROP_CODE", tErr.Token)
	assert.Equal(t, "NUMBERING_TOKEN_NOT_AVAILABLE", tErr.Code())

	// An unknown token is rejected the same way.
	require.Error(t, ValidateTemplateTokens(DocumentTypeInvoice, "INV-{BOGUS}-{SEQ}"))
	// Lowercase braces are literal text, not tokens.
	assert.NoError(t, ValidateTemplateTokens(DocumentTypeInvoice, "INV-{seq}-{SEQ}"))
}

func TestSchemeValidate_RejectsUnavailableToken(t *testing.T) {
	s := &NumberingScheme{DocumentType: DocumentTypeEngagement, Template: "ENG-{RENTER_CODE}-{SEQ}", SeqResetMode: ResetNever, SeqPadding: 4}
	var tErr *TokenNotAvailableError
	require.True(t, errors.As(s.Validate(), &tErr))
	assert.Equal(t, "RENTER_CODE", tErr.Token)

	s.Template = "ENG-{TENANT_CODE}-{PROP_CODE}-{SEQ}"
	assert.NoError(t, s.Validate())
}

func TestDefaultSchemes_UseOnlyAvailableTokens(t *testing.T) {
	for dt := range managedDocumentTypes {
		assert.NoError(t, DefaultScheme(dt).Validate(), "default scheme for %s", dt)
	}
}

func TestDefaultAgencyCode_Deterministic(t *testing.T) {
	id := domain.NewID()
	a, b := DefaultAgencyCode(id), DefaultAgencyCode(id)
	assert.Equal(t, a, b)
	assert.Len(t, a, 5)
	assert.NotEqual(t, a, DefaultAgencyCode(domain.NewID()))
	for _, r := range a {
		assert.Contains(t, agencyCodeAlphabet, string(r))
	}
	assert.True(t, ValidateAgencyShortCode(a))
}

func TestValidateAgencyShortCode(t *testing.T) {
	for _, ok := range []string{"AB", "Y5CW4", "KCRA-HOMES", "A1"} {
		assert.True(t, ValidateAgencyShortCode(ok), ok)
	}
	for _, bad := range []string{"", "A", "ABCDEFGHIJK", "-AB", "AB-", "ab", "A B", "Y5_CW"} {
		assert.False(t, ValidateAgencyShortCode(bad), bad)
	}
	assert.Equal(t, "Y5CW4", NormalizeAgencyShortCode("  y5cw4 "))
}

// fakeRow/fakeQuerier stand in for a tenant tx in resolver unit tests.
type fakeRow struct {
	vals []string
	err  error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	for i, d := range dest {
		*(d.(*string)) = r.vals[i]
	}
	return nil
}

type fakeQuerier struct {
	row  fakeRow
	args []any
}

func (q *fakeQuerier) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	q.args = args
	return q.row
}

func TestContextTokens_ResolvedAndFallback(t *testing.T) {
	tid := domain.NewID()
	q := &fakeQuerier{row: fakeRow{vals: []string{"Y5CW4", "LSE-1", "Y5CW4-2PR5N-J", "P-36RGB"}}}
	got, err := ContextTokens(context.Background(), q, tid, DocumentRef{LeaseID: domain.NewID()})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"TENANT_CODE": "Y5CW4", "LEASE_CODE": "LSE-1", "PROP_CODE": "Y5CW4-2PR5N-J", "PROP": "Y5CW4-2PR5N-J", "OWNER_CODE": "P-36RGB",
	}, got)
	assert.NotNil(t, q.args[1], "lease id passed")
	assert.Nil(t, q.args[2], "unknown property id passed as NULL")

	// No short_code stored: deterministic default.
	q = &fakeQuerier{row: fakeRow{vals: []string{"", "", "", ""}}}
	got, err = ContextTokens(context.Background(), q, tid, DocumentRef{})
	require.NoError(t, err)
	assert.Equal(t, DefaultAgencyCode(tid), got["TENANT_CODE"])
}

func TestBuildTokens_BaseWinsOverResolved(t *testing.T) {
	tid := domain.NewID()
	q := &fakeQuerier{row: fakeRow{vals: []string{"AG", "LSE-9", "PC", "OC"}}}
	got, err := BuildTokens(context.Background(), q, tid, map[string]string{"RENTER_CODE": "R-1", "OWNER_CODE": "P-explicit"}, []DocumentRef{{LeaseID: domain.NewID()}})
	require.NoError(t, err)
	assert.Equal(t, "R-1", got["RENTER_CODE"])
	assert.Equal(t, "P-explicit", got["OWNER_CODE"])
	assert.Equal(t, "LSE-9", got["LEASE_CODE"])
	assert.Equal(t, "AG", got["TENANT_CODE"])
}

func TestGenerate_AllContextTokensRendered(t *testing.T) {
	sc := &NumberingScheme{DocumentType: DocumentTypeInvoice, Template: "{TENANT_CODE}/{OWNER_CODE}/{LEASE_CODE}/{PROP_CODE}/{SEQ}", SeqResetMode: ResetNever, SeqPadding: 3}
	tokens := map[string]string{"TENANT_CODE": "Y5CW4", "OWNER_CODE": "P-1", "LEASE_CODE": "LSE-2", "PROP_CODE": "Y5CW4-X-1"}
	got, err := NewTemplateGenerator(newFakeRepo()).Generate(context.Background(), sc, domain.NewID(), tokens)
	require.NoError(t, err)
	assert.Equal(t, "Y5CW4/P-1/LSE-2/Y5CW4-X-1/001", got)
}

func TestPreviewScheme_UsesAgencyCodeAndRealisticSamples(t *testing.T) {
	svc := NewService(&agencyRepo{trackingRepo: &trackingRepo{}, code: "Y5CW4"})
	got, err := svc.PreviewScheme(context.Background(), domain.NewID(), DocumentTypeInvoice, UpdateSchemeInput{
		Template: "INV-{TENANT_CODE}-{PROP_CODE}-{LEASE_CODE}-{SEQ}", SeqResetMode: ResetNever, SeqPadding: 4,
	}, 1)
	require.NoError(t, err)
	assert.Equal(t, "INV-Y5CW4-Y5CW4-2PR5N-J-LSE-20260101-A1B2C3D4-0001", got[0])

	// Without an agency-code reader the deterministic default is shown, never a literal token.
	tid := domain.NewID()
	svc = NewService(&trackingRepo{})
	got, err = svc.PreviewScheme(context.Background(), tid, DocumentTypeEngagement, UpdateSchemeInput{
		Template: "ENG-{TENANT_CODE}-{SEQ}", SeqResetMode: ResetNever, SeqPadding: 4,
	}, 1)
	require.NoError(t, err)
	assert.Equal(t, "ENG-"+DefaultAgencyCode(tid)+"-0001", got[0])

	_, err = svc.PreviewScheme(context.Background(), tid, DocumentTypeEngagement, UpdateSchemeInput{
		Template: "ENG-{RENTER_CODE}-{SEQ}", SeqResetMode: ResetNever, SeqPadding: 4,
	}, 1)
	var tErr *TokenNotAvailableError
	assert.True(t, errors.As(err, &tErr))
}

type agencyRepo struct {
	*trackingRepo
	code string
}

func (r *agencyRepo) AgencyCode(context.Context, domain.ID) (string, error) { return r.code, nil }
