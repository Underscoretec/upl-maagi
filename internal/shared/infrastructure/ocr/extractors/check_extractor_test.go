package extractors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/infrastructure/ocr/extractors"
)

// line builds the []interface{} element expected by extractLines.
func line(text string, confidence float64) map[string]interface{} {
	return map[string]interface{}{
		"text":       text,
		"confidence": confidence,
	}
}

// lines wraps multiple line maps into a []interface{} for the _lines field.
func lines(items ...map[string]interface{}) []interface{} {
	out := make([]interface{}, len(items))
	for i, m := range items {
		out[i] = m
	}
	return out
}

// toCheck is a typed helper that casts the interface{} return to *CheckExtractResult.
func toCheck(t *testing.T, fields extractors.FieldMap, confs map[string]float64) *extractors.CheckExtractResult {
	t.Helper()
	raw := extractors.ToCheckResult(fields, confs)
	require.NotNil(t, raw, "expected a non-nil CheckExtractResult")
	result, ok := raw.(*extractors.CheckExtractResult)
	require.True(t, ok, "expected *CheckExtractResult, got %T", raw)
	return result
}

// ---- Test 1: Standard cheque text (multi-line, bank on its own line) ----------

func TestToCheckResult_StandardCheque(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("BANQUE NATIONALE D'INVESTISSEMENT", 0.97),
			line("N° 0073141", 0.95),
			line("Abidjan, le 28/08/2025", 0.90),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0073141", r.ChequeNumber, "cheque number must be extracted from N° marker")
	// Bank name: full name match resolves to abbreviation "BNI".
	assert.Equal(t, "BNI", r.BankName, "bank name should resolve to known abbreviation")
	assert.Equal(t, "28/08/2025", r.Date)
}

// ---- Test 2: Inline "Cheque BNI N° 0073141" format ---------------------------

func TestToCheckResult_InlineFormat(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("Cheque BNI N° 0073141", 0.98),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "BNI", r.BankName)
	assert.Equal(t, "0073141", r.ChequeNumber)
}

// ---- Test 3: Bare "BNI 0073141" (no number marker) ---------------------------

func TestToCheckResult_BareAbbrevAndNumber(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("BNI 0073141", 0.92),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "BNI", r.BankName, "bank abbrev should be recognised from known list")
	assert.Equal(t, "0073141", r.ChequeNumber, "number should be extracted even without N° marker")
}

// ---- Test 4: Date present, number near N° preferred over date digits ----------

func TestToCheckResult_DateDoesNotPolluteNumber(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("Date: 28/08/2025", 0.90),
			line("N° 0073141", 0.96),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0073141", r.ChequeNumber, "cheque number must be the one near N°, not date digits")
	assert.Equal(t, "28/08/2025", r.Date)
}

// ---- Test 5: Number found, bank name empty -----------------------------------

func TestToCheckResult_NoBank_NumberOnly(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("N° 0073141", 0.94),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0073141", r.ChequeNumber)
	assert.Empty(t, r.BankName, "bank name should be empty when not present in text")
}

// ---- Test 6: Empty input → nil -----------------------------------------------

func TestToCheckResult_EmptyInput_ReturnsNil(t *testing.T) {
	result := extractors.ToCheckResult(extractors.FieldMap{}, nil)
	assert.Nil(t, result, "empty field map with no _lines must return nil")
}

func TestToCheckResult_NilInput_ReturnsNil(t *testing.T) {
	result := extractors.ToCheckResult(nil, nil)
	assert.Nil(t, result, "nil field map must return nil")
}

func TestToCheckResult_EmptyLines_ReturnsNil(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(), // zero elements
	}
	result := extractors.ToCheckResult(fields, nil)
	assert.Nil(t, result, "field map with empty _lines and no other fields must return nil")
}

// ---- Test 7: Random receipt text — no cheque data ---------------------------

func TestToCheckResult_ReceiptText_NoUsefulData(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("SUPERMARCHÉ CARREFOUR", 0.95),
			line("Date: 13/04/2026", 0.93),
			line("Total: 15000 FCFA", 0.91),
			line("Merci de votre visite", 0.88),
		),
	}

	// The function should return a result (not nil) because there ARE lines,
	// but cheque-specific fields must be empty.
	raw := extractors.ToCheckResult(fields, nil)
	require.NotNil(t, raw, "result must not be nil when lines exist")
	r, ok := raw.(*extractors.CheckExtractResult)
	require.True(t, ok)
	assert.Empty(t, r.ChequeNumber, "no cheque number in receipt text")
	assert.Empty(t, r.BankName, "no bank name in receipt text")
}

// ---- Test 8: Structured field overrides raw-line extraction ------------------

func TestToCheckResult_StructuredFieldsPreferred(t *testing.T) {
	fields := extractors.FieldMap{
		"cheque_number": "9999999",
		"bank_name":     "SGBCI",
		"_lines": lines(
			line("BNI N° 0073141", 0.90), // these should be overridden
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "9999999", r.ChequeNumber, "structured field must take precedence")
	assert.Equal(t, "SGBCI", r.BankName, "structured field must take precedence")
}

// ---- Test 9: Amount extraction from MONTANT marker --------------------------

func TestToCheckResult_AmountFromMontantLine(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("BNI N° 0073141", 0.97),
			line("MONTANT: 500000", 0.93),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0073141", r.ChequeNumber)
	assert.Equal(t, int64(500000), r.AmountNumeric, "amount should be extracted from MONTANT line")
}

// ---- Test 10: Payer/payee extraction -----------------------------------------

func TestToCheckResult_PayerAndPayee(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("BNI N° 0073141", 0.97),
			line("TIREUR: KOUASSI YVES", 0.94),
			line("À L'ORDRE DE: MAAGI SARL", 0.92),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0073141", r.ChequeNumber)
	assert.Equal(t, "KOUASSI YVES", r.PayerName)
	assert.Equal(t, "MAAGI SARL", r.PayeeName)
}

// ---- Test 11: Accented "Chèque" variant -------------------------------------

func TestToCheckResult_AccentedChequeKeyword(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("Chèque SGBCI N° 0023456", 0.96),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "SGBCI", r.BankName)
	assert.Equal(t, "0023456", r.ChequeNumber)
}

// ---- Test 12: Confidence average is computed ---------------------------------

func TestToCheckResult_ConfidenceAverage(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("BNI N° 0073141", 1.0),
			line("MONTANT: 100000", 0.8),
		),
	}

	r := toCheck(t, fields, nil)
	// Average of 1.0 and 0.8 = 0.9
	assert.InDelta(t, 0.9, r.Confidence, 0.001)
}

// ---- Test 13: "No" marker (no accent, no degree symbol) ---------------------

func TestToCheckResult_NoMarkerVariant(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("CORIS No 0012345", 0.95),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0012345", r.ChequeNumber)
	assert.Equal(t, "CORIS", r.BankName)
}

// ---- Test 14: "N:" marker variant -------------------------------------------

func TestToCheckResult_NColonMarkerVariant(t *testing.T) {
	fields := extractors.FieldMap{
		"_lines": lines(
			line("SIB N: 0056789", 0.93),
		),
	}

	r := toCheck(t, fields, nil)
	assert.Equal(t, "0056789", r.ChequeNumber)
}
