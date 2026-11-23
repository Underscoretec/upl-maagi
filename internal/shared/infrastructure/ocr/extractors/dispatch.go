package extractors

// ExtractorFunc is the common signature for all document-type extractors.
// Each extractor converts the raw field map returned by the OCR provider into a
// typed result struct specific to its document type. The second argument carries
// per-field confidence scores supplied by the sidecar when available.
type ExtractorFunc func(fields FieldMap, confidences map[string]float64) interface{}

// registry maps DocumentType string values to their extractor functions.
// To register a new document type add an entry here; the rest of the call-chain
// (Apply, HTTP handler, application service) picks it up automatically.
var registry = map[string]ExtractorFunc{
	"receipt": func(f FieldMap, c map[string]float64) interface{} { return ToReceiptResult(f, c) },
	"check":   ToCheckResult,
	// Remaining document types are stubs pending their respective implementation phases.
	// They are intentionally absent so Apply returns nil for unimplemented types,
	// triggering manual-entry fallback in the UI.
}

// Apply dispatches the field map to the extractor registered for docType.
// Returns nil when:
//   - docType has no registered extractor (unimplemented type → manual-entry fallback)
//   - the extractor itself returns nil (empty / unusable document)
func Apply(docType string, fields FieldMap, confidences map[string]float64) interface{} {
	fn, ok := registry[docType]
	if !ok {
		return nil
	}
	return fn(fields, confidences)
}
