package countrypack

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxdomain "maagi/internal/modules/tax/domain"
)

// Every value below is invented. The layout is the one of the DGI's official receipt as a PDF text extractor
// returns it in layout mode.
var ciReceiptLayout = mustReadFixture()

func mustReadFixture() string {
	b, err := os.ReadFile("testdata/ci_receipt_layout.txt")
	if err != nil {
		panic(err)
	}
	return string(b)
}

const ciReceiptCompact = `QUITTANCE DE PAIEMENT
DATE DU JOUR PERIODE COMPTABLE NUMERO DE QUITTANCE
14/01/2025 Q01 QUIT25010012345
CODE DU POSTE COMPTABLE
908
APPELLATION DU POSTE COMPTABLE
Impôts fonciers Exemple SIGICI
02 PARTIE VERSANTE
RAISON SOCIALE : KOFFI EXEMPLE AMANI
NCC : 1234567X
MODE DE PAIEMENT : Mobile money MONTANT DU PAIEMENT : 150 000
REFERENCE : MM25010012345 DATE OPERATION : 14/01/2025
04 IMPOTS ET TAXES PRIS EN CHARGE PAR CE PAIEMENT
# Impôt Période Référence Déclaration Désignation du montant payé Montant payé
1 IFON 2025 2025000000011 Avis de versement Impôt Foncier 100 000
2 IFON 2025 2025000000022 Avis de versement Impôt Foncier 50 000
Document signé et horodaté électroniquement
`

func TestParseLinkAcceptsOnlyTheAuthorityLink(t *testing.T) {
	lookup, ok := ReceiptLookupFor("ci")
	require.True(t, ok)
	base := "https://e-impots.gouv.ci/services/index/document-qrcode/id1/AbC123xyz/id2/QUIT25010012345/id3/9f8e7d"

	link, ok := lookup.ParseLink(base)
	require.True(t, ok)
	assert.Equal(t, "QUIT25010012345", link.Number)
	assert.Equal(t, base, link.Canonical)
	assert.Equal(t, base+"/direct/1", lookup.OfficialDocumentURL(link))
	assert.Equal(t, "e-impots.gouv.ci", lookup.AllowedHost())

	encoded := "  https://e-impots.gouv.ci/services/index/document-qrcode/id1/Ab%2BC%3D/id2/QUIT25010012345/id3/9F8E7D \n"
	link, ok = lookup.ParseLink(encoded)
	require.True(t, ok)
	assert.Equal(t, "https://e-impots.gouv.ci/services/index/document-qrcode/id1/Ab%2BC%3D/id2/QUIT25010012345/id3/9F8E7D", link.Canonical)

	for name, raw := range map[string]string{
		"empty":           "",
		"wrong host":      "https://e-impots.gouv.example/services/index/document-qrcode/id1/A/id2/Q1/id3/ab",
		"look-alike host": "https://e-impots.gouv.ci.example.net/services/index/document-qrcode/id1/A/id2/Q1/id3/ab",
		"user info":       "https://e-impots.gouv.ci@example.net/services/index/document-qrcode/id1/A/id2/Q1/id3/ab",
		"http":            "http://e-impots.gouv.ci/services/index/document-qrcode/id1/A/id2/Q1/id3/ab",
		"port":            "https://e-impots.gouv.ci:8443/services/index/document-qrcode/id1/A/id2/Q1/id3/ab",
		"extra path":      base + "/direct/1",
		"query":           base + "?x=1",
		"fragment":        base + "#x",
		"missing id2":     "https://e-impots.gouv.ci/services/index/document-qrcode/id1/A/id3/ab",
		"empty id2":       "https://e-impots.gouv.ci/services/index/document-qrcode/id1/A/id2//id3/ab",
		"non hex id3":     "https://e-impots.gouv.ci/services/index/document-qrcode/id1/A/id2/Q1/id3/zz",
		"other path":      "https://e-impots.gouv.ci/services/index/other/id1/A/id2/Q1/id3/ab",
		"traversal":       "https://e-impots.gouv.ci/services/index/document-qrcode/id1/../id2/Q1/id3/ab",
		"not a link":      "QUIT25010012345",
	} {
		_, ok := lookup.ParseLink(raw)
		assert.False(t, ok, name)
	}

	_, ok = ReceiptLookupFor("FR")
	assert.False(t, ok)
}

func TestParseReceiptLayout(t *testing.T) {
	lookup, _ := ReceiptLookupFor("CI")
	r, err := lookup.ParseReceipt(ciReceiptLayout)
	require.NoError(t, err)
	assert.Equal(t, "QUIT25010012345", r.Number)
	assert.Equal(t, "2025-01-14", r.Date.Format("2006-01-02"))
	assert.Equal(t, "Q01", r.AccountingPeriod)
	assert.Equal(t, "908", r.PostCode)
	assert.Equal(t, "Impôts fonciers Exemple", r.PostName)
	assert.Equal(t, "1234567X", r.PayerID)
	assert.Equal(t, "KOFFI EXEMPLE AMANI", r.PayerName)
	assert.Equal(t, "Espèces", r.PaymentMode)
	assert.Equal(t, "ESP25010012345", r.Reference)
	assert.Equal(t, int64(150000), r.Amount)
	require.NotNil(t, r.OperationDate)
	assert.Equal(t, "2025-01-14", r.OperationDate.Format("2006-01-02"))
	require.Len(t, r.Rows, 2)
	assert.Equal(t, taxdomain.ParsedReceiptRow{Tax: "IFON", Period: "2025", ArticleNumber: "2025000000011",
		Designation: "Avis de versement Impôt Foncier", Amount: 100000}, r.Rows[0])
	assert.Equal(t, int64(50000), r.Rows[1].Amount)
}

func TestParseReceiptCompactSingleSpaced(t *testing.T) {
	lookup, _ := ReceiptLookupFor("CI")
	r, err := lookup.ParseReceipt(ciReceiptCompact)
	require.NoError(t, err)
	assert.Equal(t, "QUIT25010012345", r.Number)
	assert.Equal(t, "908", r.PostCode)
	assert.Equal(t, "Impôts fonciers Exemple", r.PostName)
	assert.Equal(t, "KOFFI EXEMPLE AMANI", r.PayerName)
	assert.Equal(t, "Mobile money", r.PaymentMode)
	assert.Equal(t, "MM25010012345", r.Reference)
	assert.Equal(t, int64(150000), r.Amount)
	assert.Len(t, r.Rows, 2)
}

func TestParseReceiptAcceptsNonBreakingThousandSeparators(t *testing.T) {
	lookup, _ := ReceiptLookupFor("CI")
	text := strings.ReplaceAll(ciReceiptCompact, "150 000", "150 000")
	text = strings.ReplaceAll(text, "100 000", "100 000")
	r, err := lookup.ParseReceipt(text)
	require.NoError(t, err)
	assert.Equal(t, int64(150000), r.Amount)
}

func TestParseReceiptRefusesWhatItDoesNotKnow(t *testing.T) {
	lookup, _ := ReceiptLookupFor("CI")
	cases := map[string]string{
		"rows do not add up": strings.Replace(ciReceiptCompact, "50 000", "40 000", 1),
		"no rows section":    strings.Replace(ciReceiptCompact, "04 IMPOTS ET TAXES PRIS EN CHARGE PAR CE PAIEMENT", "04 AUTRE", 1),
		"no rows":            ciReceiptCompact[:strings.Index(ciReceiptCompact, "1 IFON")],
		"no title":           strings.Replace(ciReceiptCompact, "QUITTANCE DE PAIEMENT", "AVIS", 1),
		"no amount":          strings.Replace(ciReceiptCompact, "MONTANT DU PAIEMENT : 150 000", "", 1),
		"no post":            strings.Replace(ciReceiptCompact, "CODE DU POSTE COMPTABLE", "CODE", 1),
		"no date":            strings.Replace(ciReceiptCompact, "14/01/2025 Q01", "Q01", 1),
		"other text":         "Lorem ipsum",
		"empty":              "",
	}
	for name, text := range cases {
		_, err := lookup.ParseReceipt(text)
		require.Error(t, err, name)
		var fe *taxdomain.FiscalError
		require.True(t, errors.As(err, &fe), name)
		assert.Equal(t, taxdomain.ErrCodeReceiptUnreadable, fe.Code, name)
	}
}
