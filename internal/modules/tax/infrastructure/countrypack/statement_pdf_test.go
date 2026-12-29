package countrypack_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/infrastructure/countrypack"
	"maagi/internal/modules/tax/infrastructure/receiptreading"
)

// The PDF is built from testdata/ci_account_statement.txt (made-up data) with a text layer, like the statement the
// DGI's portal produces: text extraction, then the reader, end to end.
func TestIvoryCoastStatementReader_FromAPDF(t *testing.T) {
	data, err := os.ReadFile("testdata/ci_account_statement.pdf")
	require.NoError(t, err)
	text, err := receiptreading.ExtractPDFText(data)
	require.NoError(t, err)
	reader, _ := countrypack.StatementReaderFor("CI")
	s, err := reader.ParseStatement(text)
	require.NoError(t, err)
	assert.Equal(t, "9999999Z", s.AccountNumber)
	assert.Len(t, s.Rows, 4)
	assert.Len(t, s.Payments, 3)
	assert.Len(t, s.Withholdings, 2)
	assert.Empty(t, s.Issues)
}
