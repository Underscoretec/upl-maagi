// Package extractors contains document-type-specific post-processors that convert
// the generic OCRResult.Fields map into typed result structs (ReceiptResult, etc.).
//
// The pattern: PaddleOCR returns a flat map of field name → value. Each extractor
// knows the field names for its document type and performs type coercion, currency
// normalisation, and confidence filtering before returning the typed struct.
//
// Phase 10 scope: only the receipt extractor is implemented. The others are stubs
// that return (nil, ErrNotImplemented) and will be populated in follow-up phases
// when their respective UI integration points are wired.
package extractors

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ReceiptFields are the field names PaddleOCR / the sidecar returns for receipts.
const (
	FieldVendorName    = "vendor_name"
	FieldVendorTaxID   = "vendor_tax_id"
	FieldInvoiceNumber = "invoice_number"
	FieldDate          = "date"
	FieldTotalAmount   = "total_amount"
	FieldTaxAmount     = "tax_amount"
	FieldCurrency      = "currency"
	FieldLineItems     = "line_items"
)

// ExtractedValue is the minimal interface to the OCR result field needed here.
// Using a local interface avoids a circular import with the parent package.
type ExtractedValue interface {
	GetValue() interface{}
	GetConfidence() float64
}

// FieldMap maps field name → raw interface{} value as returned by the sidecar.
type FieldMap map[string]interface{}

// ReceiptExtractResult is the typed output of ToReceiptResult.
type ReceiptExtractResult struct {
	VendorName    string
	VendorTaxID   string
	InvoiceNumber string
	Date          time.Time
	TotalAmount   int64              // minor currency units
	TaxAmount     int64              // minor currency units
	Currency      string
	Confidence    map[string]float64
}

// ToReceiptResult converts a raw field map (as returned by PaddleOCR) into a
// structured ReceiptExtractResult. Missing fields are left at zero values.
// All amounts are in minor currency units (e.g. XOF centimes = XOF × 1 because
// XOF has 0 decimal places; EUR amounts are multiplied by 100).
func ToReceiptResult(fields FieldMap, confidence map[string]float64) *ReceiptExtractResult {
	r := &ReceiptExtractResult{
		Currency:   "XOF",
		Confidence: confidence,
	}

	if v, ok := fields[FieldVendorName]; ok {
		r.VendorName = stringVal(v)
	}
	if v, ok := fields[FieldVendorTaxID]; ok {
		r.VendorTaxID = stringVal(v)
	}
	if v, ok := fields[FieldInvoiceNumber]; ok {
		r.InvoiceNumber = stringVal(v)
	}
	if v, ok := fields[FieldCurrency]; ok {
		r.Currency = strings.ToUpper(strings.TrimSpace(stringVal(v)))
	}
	if v, ok := fields[FieldDate]; ok {
		r.Date = parseDate(stringVal(v))
	}
	if v, ok := fields[FieldTotalAmount]; ok {
		r.TotalAmount = parseAmount(v, r.Currency)
	}
	if v, ok := fields[FieldTaxAmount]; ok {
		r.TaxAmount = parseAmount(v, r.Currency)
	}

	return r
}

// stringVal coerces an interface{} to string.
func stringVal(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case fmt.Stringer:
		return strings.TrimSpace(t.String())
	default:
		return fmt.Sprintf("%v", v)
	}
}

// parseAmount converts a raw value (string decimal or float) to minor units.
// XOF has 0 decimal places; EUR/USD have 2.
func parseAmount(v interface{}, currency string) int64 {
	s := strings.TrimSpace(stringVal(v))
	// Strip common noise: spaces, FCFA suffix, dots-as-thousands-separator.
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "FCFA", "")
	s = strings.ReplaceAll(s, "XOF", "")
	// French locale: comma as decimal separator, dot as thousands.
	if strings.Count(s, ",") == 1 && strings.Count(s, ".") >= 1 {
		// e.g. "1.250,00" → "1250.00"
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	} else if strings.Count(s, ",") == 1 {
		s = strings.ReplaceAll(s, ",", ".")
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}

	// Minor-unit multiplier.
	var scale float64 = 1
	switch strings.ToUpper(currency) {
	case "EUR", "USD", "GBP":
		scale = 100
	default:
		scale = 1 // XOF, etc.
	}

	return int64(math.Round(f * scale))
}

// parseDate attempts several date formats used in West African receipts.
func parseDate(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	formats := []string{
		"02/01/2006",
		"2006-01-02",
		"02-01-2006",
		"2 January 2006",
		"2 jan. 2006",
		"02/01/06",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
