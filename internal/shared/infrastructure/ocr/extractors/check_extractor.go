// Package extractors — cheque extraction post-processor.
//
// ToCheckResult is a pure function: it receives the raw field map returned by the
// OCR sidecar (PaddleOCR) and applies heuristics to locate:
//   - the cheque number (N°, No, N:, or bare digit sequence)
//   - the issuing bank name (known abbreviations and "BANQUE …" phrases)
//   - the amount and date when they appear as structured fields or in raw lines
//
// The function intentionally never touches the database. Bank-name fuzzy-matching
// against financial.bank_catalog is performed by the caller (application service)
// after this function returns. This keeps the extractor unit-testable without a DB.
//
// West-African cheque formats (BNI, SIB, SGBCI, BIAO, BOA, …) typically print the
// cheque number and bank name on the first one or two lines, often in the form:
//
//	"BANQUE NATIONALE D'INVESTISSEMENT"      ← bank full name
//	"Chèque BNI N° 0073141"                 ← bank abbrev + number marker
//	"BNI 0073141"                            ← bare abbrev + number
//
// The heuristics below handle all three layouts.
package extractors

import (
	"regexp"
	"strings"
	"unicode"
)

// ---- known bank abbreviations -------------------------------------------------
// This list mirrors the short_name column of financial.bank_catalog for Côte d'Ivoire
// and neighbouring UEMOA countries. It is used as a fast first-pass matcher before
// falling back to the generic ALL-CAPS heuristic.
// Additions here require no schema changes; the canonical source remains the DB.
var knownBankAbbrevs = map[string]bool{
	// Côte d'Ivoire
	"BNI":   true,
	"SIB":   true,
	"SGBCI": true,
	"BIAO":  true,
	"BOA":   true,
	"BICICI": true,
	"NSIA":  true,
	"GTB":   true,
	"UBA":   true,
	"ECOBANK": true,
	"CORIS": true,
	"VERSUS": true,
	"BRIDGE": true,
	// Senegal / UEMOA
	"CBAO":  true,
	"BNDE":  true,
	"BHS":   true,
	"ATB":   true,
	// Generic abbreviations
	"BCI":   true,
	"BCA":   true,
	"BCB":   true,
	"BDU":   true,
	"BMS":   true,
}

// knownBankFullNames maps OCR-recognizable fragments of full bank names to their
// abbreviations. Used when the bank prints its full name on the cheque (not just
// the abbreviation). Keys are lowercased for case-insensitive matching.
var knownBankFullNames = map[string]string{
	"societe generale":                     "SGBCI",
	"societe cenerale":                     "SGBCI", // common OCR misread
	"societe ivoirienne de banque":         "SIB",
	"banque nationale d'investissement":    "BNI",
	"banque nationale d investissement":    "BNI",
	"banque atlantique":                    "BACI",
	"banque de l'habitat":                  "BHCI",
	"banque de l habitat":                  "BHCI",
	"bank of africa":                       "BOA",
	"united bank for africa":               "UBA",
	"ecobank":                              "ECOBANK",
	"orabank":                              "ORABANK",
	"nsia banque":                          "NSIA",
	"coris bank":                           "CORIS",
	"bridge bank":                          "BRIDGE",
	"versus bank":                          "VERSUS",
	"guaranty trust":                       "GTB",
	"access bank":                          "ACCESS",
	"standard chartered":                   "SCB",
}

// ---- compiled regexes ---------------------------------------------------------

var (
	// Cheque number markers — N°, No, N:, Nº followed by optional whitespace and digits.
	reChequeNumMarker = regexp.MustCompile(`(?i)N[°oOº:]\s*(\d{4,})`)

	// "Chèque BNI N° 0073141" or "Cheque SGBCI No 0023456"
	reChequeLine = regexp.MustCompile(`(?i)Ch[eè]que\s+([A-Z]{2,8})\s+N[°oOº:]\s*(\d{4,})`)

	// Inline: bank abbrev immediately followed by digit sequence (no marker).
	// e.g. "BNI 0073141" — abbrev is 2-6 upper-case letters.
	reBareAbbrevNum = regexp.MustCompile(`\b([A-Z]{2,8})\s+(\d{4,})\b`)

	// "BANQUE NATIONALE D'INVESTISSEMENT" — lines starting with BANQUE/BANK.
	reBanqueLine = regexp.MustCompile(`(?i)\b(BANQUE|BANK)\b(.{1,60})`)

	// Amount patterns: MONTANT / AMOUNT / SOMME followed by optional currency + digits.
	reAmount = regexp.MustCompile(`(?i)(?:MONTANT|AMOUNT|SOMME)[^0-9]*([0-9][0-9 .,]*)`)

	// Amount near currency: digits before/after FCFA, CFA, F CFA, XOF.
	reAmountCurrency = regexp.MustCompile(`(?i)([0-9][0-9 .,]*)\s*(?:F\s*CFA|FCFA|CFA|XOF)|(?:F\s*CFA|FCFA|CFA|XOF)\s*([0-9][0-9 .,]*)`)

	// Standalone large number (likely amount on a cheque): 3+ digits, possibly with separators.
	reLargeNumber = regexp.MustCompile(`\b([1-9][0-9 .,]{4,})\b`)

	// Date: DD/MM/YYYY or YYYY-MM-DD.
	reDate = regexp.MustCompile(`(\d{2}/\d{2}/\d{4}|\d{4}-\d{2}-\d{2})`)

	// Payer name: "TIREUR:" or "PAR:" markers.
	rePayer = regexp.MustCompile(`(?i)(?:TIREUR|PAR)\s*:\s*(.+)`)

	// Payee name: "À L'ORDRE DE" or "PAY TO" markers.
	rePayee = regexp.MustCompile(`(?i)(?:À L.ORDRE DE|PAY TO(?: THE ORDER OF)?)\s*:?\s*(.+)`)

	// Account / RIB.
	reAccount = regexp.MustCompile(`(?i)(?:RIB|COMPTE|ACCOUNT)\s*[:#]?\s*([0-9A-Z/ -]{6,30})`)

	// Routing / clearing code.
	reRouting = regexp.MustCompile(`(?i)(?:CODE\s*BANQUE|CODE\s*GUICHET|ROUTING)\s*[:#]?\s*([0-9]{4,12})`)
)

// ---- OCR line helpers ---------------------------------------------------------

// ocrLine holds the text and confidence of one raw OCR output line.
type ocrLine struct {
	text       string
	confidence float64
}

// extractLines parses the `_lines` entry in the field map.
// The sidecar serialises it as []interface{} where each element is a
// map[string]interface{} with at least "text" and optionally "confidence".
func extractLines(fields FieldMap) []ocrLine {
	raw, ok := fields["_lines"]
	if !ok {
		return nil
	}
	slice, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	lines := make([]ocrLine, 0, len(slice))
	for _, elem := range slice {
		m, ok := elem.(map[string]interface{})
		if !ok {
			continue
		}
		text := stringVal(m["text"])
		if text == "" {
			continue
		}
		conf := 1.0
		if c, ok := m["confidence"]; ok {
			switch cv := c.(type) {
			case float64:
				conf = cv
			case float32:
				conf = float64(cv)
			}
		}
		lines = append(lines, ocrLine{text: text, confidence: conf})
	}
	return lines
}

// joinedText returns all line texts concatenated with newlines, ready for regex.
func joinedText(lines []ocrLine) string {
	parts := make([]string, len(lines))
	for i, l := range lines {
		parts[i] = l.text
	}
	return strings.Join(parts, "\n")
}

// ---- cheque number extraction ------------------------------------------------

// findChequeNumber searches for a cheque number using ordered heuristics:
//  1. Explicit marker: N°, No, N: followed by ≥4 digits.
//  2. "Chèque <bank> N° <num>" inline format.
//  3. Known bank abbreviation immediately followed by ≥4 digits.
//
// Returns the digit string (without leading zeros stripped) or "".
func findChequeNumber(full string, lines []ocrLine) string {
	// 1. Marker-based match — highest confidence.
	if m := reChequeNumMarker.FindStringSubmatch(full); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	// 2. "Chèque BNI N° 0073141"
	if m := reChequeLine.FindStringSubmatch(full); len(m) >= 3 {
		return strings.TrimSpace(m[2])
	}
	// 3. Bare abbrev + number — scan each line to reduce false positives.
	for _, l := range lines {
		if m := reBareAbbrevNum.FindStringSubmatch(l.text); len(m) >= 3 {
			abbrev := m[1]
			if knownBankAbbrevs[abbrev] || isAllCapsAbbrev(abbrev) {
				return strings.TrimSpace(m[2])
			}
		}
	}
	return ""
}

// ---- bank name extraction ----------------------------------------------------

// findBankName searches for a bank name using ordered heuristics:
//  1. "Chèque <bank> N°…" inline format — abbrev immediately follows keyword.
//  2. Scan each line for a known bank abbreviation.
//  3. "BANQUE …" or "BANK …" phrase.
//  4. Generic: first ALL-CAPS word of 2–6 chars on a line that looks like a header.
//
// Returns the bank name token (abbreviation or phrase).
func findBankName(full string, lines []ocrLine) string {
	fullLower := strings.ToLower(full)

	// 1. Full bank name match — most reliable. Handles OCR misspellings.
	//    e.g., "SOCIETE CENERALE" → SGBCI, "BANQUE ATLANTIQUE" → BACI
	for fragment, abbrev := range knownBankFullNames {
		if strings.Contains(fullLower, fragment) {
			return abbrev
		}
	}

	// 2. Scan lines for known abbreviations (exact match on individual words).
	for _, l := range lines {
		words := strings.Fields(l.text)
		for _, w := range words {
			w = strings.Trim(w, ".,;:'\"")
			if knownBankAbbrevs[w] {
				return w
			}
		}
	}

	// 3. Inline "Chèque BNI N°…" — only if the captured abbrev is a known bank.
	//    Without this guard, "Série Cheque N BA 2113533" would return "BA" as bank.
	if m := reChequeLine.FindStringSubmatch(full); len(m) >= 2 {
		candidate := strings.TrimSpace(m[1])
		if knownBankAbbrevs[strings.ToUpper(candidate)] {
			return candidate
		}
	}

	// 4. "BANQUE NATIONALE D'INVESTISSEMENT" — full phrase from BANQUE/BANK keyword.
	if m := reBanqueLine.FindStringSubmatch(full); len(m) >= 1 {
		phrase := strings.TrimSpace(m[0])
		phrase = strings.Join(strings.Fields(phrase), " ")
		return phrase
	}

	// 5. Generic ALL-CAPS abbrev heuristic on the first few lines.
	for i, l := range lines {
		if i > 3 {
			break
		}
		words := strings.Fields(l.text)
		for _, w := range words {
			w = strings.Trim(w, ".,;:'\"")
			if len(w) >= 2 && len(w) <= 6 && isAllCapsAbbrev(w) && !commonNonBankCaps[w] {
				return w
			}
		}
	}
	return ""
}

// commonNonBankCaps lists ALL-CAPS tokens that appear frequently in receipts and
// cheque text but are NOT bank abbreviations. They are excluded from the generic
// "looks like an abbreviation" heuristic so they don't pollute BankName.
var commonNonBankCaps = map[string]bool{
	"FCFA": true, "XOF": true, "EUR": true, "USD": true, "GBP": true,
	"TVA":  true, "TTC": true, "HT": true, "TF": true,
	"DATE": true, "MONTANT": true, "AMOUNT": true, "TOTAL": true,
	"REF":  true, "NO":   true, "NUM": true,
	"PAR":  true, "DE":   true, "DU":  true, "AU":   true, "EN": true,
	"CI":   true, "SN":   true, "BF":  true, "GN":   true, "ML": true,
	"SA":   true, "SAS":  true, "SARL": true, "GIE": true, "ONG": true,
}

// isAllCapsAbbrev returns true when every rune is an upper-case letter and the
// token is not in the deny-list of common non-bank tokens.
func isAllCapsAbbrev(s string) bool {
	if len(s) < 2 {
		return false
	}
	if commonNonBankCaps[s] {
		return false
	}
	for _, r := range s {
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}

// ---- CheckExtractResult -------------------------------------------------------

// CheckExtractResult is the typed output of ToCheckResult.
// It mirrors the ocr.CheckResult struct from the parent package but lives here
// to avoid a circular import. The OCR HTTP handler converts it to the public type.
type CheckExtractResult struct {
	BankName      string  `json:"bank_name"`
	AccountNumber string  `json:"account_number"`
	RoutingCode   string  `json:"routing_code"`
	PayerName     string  `json:"payer_name"`
	PayeeName     string  `json:"payee_name"`
	AmountNumeric int64   `json:"amount_numeric"` // minor units (XOF scale = 1)
	AmountWords   string  `json:"amount_words"`
	ChequeNumber  string  `json:"cheque_number"`
	Date          string  `json:"date"` // ISO-8601 YYYY-MM-DD or DD/MM/YYYY as found
	Memo          string  `json:"memo"`
	Confidence    float64 `json:"confidence"` // average across extracted lines
}

// ---- public entry point -------------------------------------------------------

// ToCheckResult converts the raw OCR field map into a populated CheckExtractResult.
//
// The sidecar provides raw OCR output in fields["_lines"] as well as any
// structured fields the extraction profile managed to identify. This function
// merges both sources.
//
// Returns nil when the input contains no usable cheque data (empty lines and no
// structured fields) so the caller can fall back to manual entry without
// attempting to persist an empty result.
func ToCheckResult(fields FieldMap, confidences map[string]float64) interface{} {
	if fields == nil {
		return nil
	}

	lines := extractLines(fields)

	// If there are no lines and no structured fields at all, return nil so the
	// caller knows there is nothing to work with.
	if len(lines) == 0 && len(fields) == 0 {
		return nil
	}

	// Also return nil for a completely empty lines list with only the _lines key.
	if len(lines) == 0 {
		hasUseful := false
		for k := range fields {
			if k != "_lines" {
				hasUseful = true
				break
			}
		}
		if !hasUseful {
			return nil
		}
	}

	full := joinedText(lines)

	result := &CheckExtractResult{}

	// --- Cheque number ---
	// Prefer a structured field if the sidecar identified it directly.
	if v, ok := fields["cheque_number"]; ok {
		result.ChequeNumber = stringVal(v)
	}
	if result.ChequeNumber == "" {
		if v, ok := fields["check_number"]; ok {
			result.ChequeNumber = stringVal(v)
		}
	}
	if result.ChequeNumber == "" {
		result.ChequeNumber = findChequeNumber(full, lines)
	}

	// --- Bank name ---
	if v, ok := fields["bank_name"]; ok {
		result.BankName = stringVal(v)
	}
	if result.BankName == "" {
		result.BankName = findBankName(full, lines)
	}

	// --- Amount ---
	if v, ok := fields["amount_numeric"]; ok {
		result.AmountNumeric = parseAmount(v, "XOF")
	}
	if result.AmountNumeric == 0 {
		if m := reAmount.FindStringSubmatch(full); len(m) >= 2 {
			result.AmountNumeric = parseAmount(m[1], "XOF")
		}
	}
	// Fallback: look for digits near currency markers (FCFA, CFA, XOF)
	if result.AmountNumeric == 0 {
		if m := reAmountCurrency.FindStringSubmatch(full); len(m) >= 2 {
			amt := m[1]
			if amt == "" && len(m) >= 3 {
				amt = m[2]
			}
			if amt != "" {
				result.AmountNumeric = parseAmount(amt, "XOF")
			}
		}
	}
	// Fallback: find the largest standalone number (likely the cheque amount)
	if result.AmountNumeric == 0 {
		var maxAmt int64
		for _, m := range reLargeNumber.FindAllStringSubmatch(full, -1) {
			if amt := parseAmount(m[1], "XOF"); amt > maxAmt {
				maxAmt = amt
			}
		}
		if maxAmt >= 1000 { // cheques are typically >= 1000 XOF
			result.AmountNumeric = maxAmt
		}
	}
	if v, ok := fields["amount_words"]; ok {
		result.AmountWords = stringVal(v)
	}
	// Extract amount in words from OCR lines (French cheques have amount written out)
	if result.AmountWords == "" {
		for _, l := range lines {
			text := strings.TrimSpace(l.text)
			// French cheque amount in words typically contains currency-related words
			lw := strings.ToLower(text)
			if (strings.Contains(lw, "mille") || strings.Contains(lw, "million") ||
				strings.Contains(lw, "cent") || strings.Contains(lw, "franc")) &&
				len(text) > 5 && l.confidence > 0.5 {
				result.AmountWords = text
				break
			}
		}
	}

	// --- Date ---
	if v, ok := fields["date"]; ok {
		result.Date = stringVal(v)
	}
	if result.Date == "" {
		if m := reDate.FindStringSubmatch(full); len(m) >= 2 {
			result.Date = m[1]
		}
	}

	// --- Payer ---
	if v, ok := fields["payer_name"]; ok {
		result.PayerName = stringVal(v)
	}
	if result.PayerName == "" {
		if m := rePayer.FindStringSubmatch(full); len(m) >= 2 {
			result.PayerName = strings.TrimSpace(m[1])
		}
	}

	// --- Payee ---
	if v, ok := fields["payee_name"]; ok {
		result.PayeeName = stringVal(v)
	}
	if result.PayeeName == "" {
		if m := rePayee.FindStringSubmatch(full); len(m) >= 2 {
			result.PayeeName = strings.TrimSpace(m[1])
		}
	}

	// --- Account number ---
	if v, ok := fields["account_number"]; ok {
		result.AccountNumber = stringVal(v)
	}
	if result.AccountNumber == "" {
		if m := reAccount.FindStringSubmatch(full); len(m) >= 2 {
			result.AccountNumber = strings.TrimSpace(m[1])
		}
	}

	// --- Routing code ---
	if v, ok := fields["routing_code"]; ok {
		result.RoutingCode = stringVal(v)
	}
	if result.RoutingCode == "" {
		if m := reRouting.FindStringSubmatch(full); len(m) >= 2 {
			result.RoutingCode = strings.TrimSpace(m[1])
		}
	}

	// --- Memo ---
	if v, ok := fields["memo"]; ok {
		result.Memo = stringVal(v)
	}

	// --- Confidence: average of supplied line confidences ---
	result.Confidence = averageConfidence(lines, confidences)

	// If we extracted nothing at all, signal that to the caller.
	if result.ChequeNumber == "" && result.BankName == "" && result.AmountNumeric == 0 {
		return result // return the empty struct rather than nil; caller can inspect
	}

	return result
}

// averageConfidence computes a blended confidence score.
// It averages the per-line confidences from the raw lines, falling back to the
// structured confidence map when no lines are present.
func averageConfidence(lines []ocrLine, confidences map[string]float64) float64 {
	if len(lines) > 0 {
		var sum float64
		for _, l := range lines {
			sum += l.confidence
		}
		return sum / float64(len(lines))
	}
	if len(confidences) == 0 {
		return 0
	}
	var sum float64
	for _, v := range confidences {
		sum += v
	}
	return sum / float64(len(confidences))
}
