package extractors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/infrastructure/ocr/extractors"
)

func TestToReceiptResult_HappyPath(t *testing.T) {
	fields := extractors.FieldMap{
		"vendor_name":    "ACME Supplies",
		"vendor_tax_id":  "TF-12345",
		"invoice_number": "INV-2026-001",
		"date":           "15/04/2026",
		"total_amount":   "150000",
		"tax_amount":     "27000",
		"currency":       "XOF",
	}

	result := extractors.ToReceiptResult(fields, map[string]float64{"vendor_name": 0.95})
	assert.Equal(t, "ACME Supplies", result.VendorName)
	assert.Equal(t, "TF-12345", result.VendorTaxID)
	assert.Equal(t, "INV-2026-001", result.InvoiceNumber)
	assert.Equal(t, "XOF", result.Currency)
	assert.Equal(t, int64(150000), result.TotalAmount)
	assert.Equal(t, int64(27000), result.TaxAmount)
	assert.False(t, result.Date.IsZero())
}

func TestToReceiptResult_EURConversion(t *testing.T) {
	fields := extractors.FieldMap{
		"total_amount": "1250.50",
		"currency":     "EUR",
	}

	result := extractors.ToReceiptResult(fields, nil)
	// EUR: minor unit = centimes (×100)
	assert.Equal(t, int64(125050), result.TotalAmount)
}

func TestToReceiptResult_FrenchLocaleAmount(t *testing.T) {
	fields := extractors.FieldMap{
		// French receipt: dot as thousands separator, comma as decimal
		"total_amount": "1.250,00",
		"currency":     "EUR",
	}

	result := extractors.ToReceiptResult(fields, nil)
	assert.Equal(t, int64(125000), result.TotalAmount)
}

func TestToReceiptResult_MissingFields(t *testing.T) {
	// All fields missing — should return zero values without panicking.
	result := extractors.ToReceiptResult(extractors.FieldMap{}, nil)
	assert.Equal(t, "XOF", result.Currency) // default
	assert.Equal(t, int64(0), result.TotalAmount)
	assert.True(t, result.Date.IsZero())
}

func TestToReceiptResult_XOFWithFCFASuffix(t *testing.T) {
	fields := extractors.FieldMap{
		"total_amount": "150000 FCFA",
		"currency":     "XOF",
	}

	result := extractors.ToReceiptResult(fields, nil)
	assert.Equal(t, int64(150000), result.TotalAmount)
}
