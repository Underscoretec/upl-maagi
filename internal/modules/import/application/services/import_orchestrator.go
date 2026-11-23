package services

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

const (
	defaultCSVDelimiterSampleBytes = int64(64 * 1024) // 64KB
	maxCSVCountRowsFallback        = 2_000_000        // safety cap for counting in handler paths

	// maxJobValidationErrors caps how many per-row failures are persisted into
	// the import_jobs.validation_errors JSONB column. At ~200 bytes per error
	// entry, 10k entries is ~2 MB JSONB — well within healthy column sizes.
	// Beyond the cap the aggregate counters (failed_records) tell the operator
	// the full magnitude; the sample is what's actionable.
	maxJobValidationErrors = 10_000
)

func readSample(reader io.Reader, maxBytes int64) ([]byte, io.Reader, error) {
	if maxBytes <= 0 {
		return nil, reader, nil
	}
	buf, err := io.ReadAll(io.LimitReader(reader, maxBytes))
	if err != nil {
		return nil, reader, err
	}
	return buf, reader, nil
}

func stripBOM(buf []byte) []byte {
	// Strip UTF-8 BOM if present (0xEF 0xBB 0xBF)
	if len(buf) >= 3 && buf[0] == 0xEF && buf[1] == 0xBB && buf[2] == 0xBF {
		return buf[3:]
	}
	// UTF-16 BOM handling would require decoding; keep bytes as-is.
	return buf
}

func (o *ImportOrchestrator) newCSVReader(reader io.Reader) (*csv.Reader, []string, string, error) {
	// Read a bounded sample to detect delimiter and handle BOM without loading the full file.
	sample, remainder, err := readSample(reader, defaultCSVDelimiterSampleBytes)
	if err != nil {
		return nil, nil, "", fmt.Errorf("failed to read CSV sample: %w", err)
	}
	sample = stripBOM(sample)

	delimiter := detectCSVDelimiter(string(sample))
	combined := io.MultiReader(bytes.NewReader(sample), remainder)

	csvReader := csv.NewReader(combined)
	csvReader.Comma = delimiter
	csvReader.TrimLeadingSpace = true
	csvReader.LazyQuotes = true
	csvReader.FieldsPerRecord = -1

	// Read header row
	headers, err := csvReader.Read()
	if err != nil {
		return nil, nil, "", fmt.Errorf("failed to read CSV headers: %w", err)
	}

	// Skip metadata/preface rows and find actual header row
	maxRowsToCheck := 10
	for rowsChecked := 0; rowsChecked < maxRowsToCheck; rowsChecked++ {
		headerLower := strings.ToLower(strings.Join(headers, " "))
		if strings.Contains(headerLower, "propriétaire") ||
			strings.Contains(headerLower, "proprietaire") ||
			strings.Contains(headerLower, "owner") ||
			(strings.Contains(headerLower, "n°") && strings.Contains(headerLower, "bien")) {
			break
		}

		isMetadata := len(headers) <= 2 ||
			strings.Contains(headerLower, "màj") ||
			strings.Contains(headerLower, "detail paiements") ||
			strings.Contains(headerLower, "liste des proprietaire") ||
			(len(headers) > 0 && headers[0] == "" && countNonEmpty(headers) <= 3)

		if isMetadata {
			next, err2 := csvReader.Read()
			if err2 != nil {
				return nil, nil, "", fmt.Errorf("failed to find header row after skipping metadata: %w", err2)
			}
			headers = next
			continue
		}
		break
	}

	// Normalize headers: trim whitespace but KEEP empty headers to maintain column alignment
	normalizedHeaders := make([]string, len(headers))
	for i, h := range headers {
		normalizedHeaders[i] = strings.TrimSpace(h)
	}
	// Only trim trailing empty headers
	lastNonEmpty := -1
	for i := len(normalizedHeaders) - 1; i >= 0; i-- {
		if normalizedHeaders[i] != "" {
			lastNonEmpty = i
			break
		}
	}
	if lastNonEmpty >= 0 {
		headers = normalizedHeaders[:lastNonEmpty+1]
	} else {
		headers = normalizedHeaders
	}

	mappedHeaders, extractedTaxYear := applyHeaderMappingWithYearExtraction(headers)
	o.logger.Info("CSV header mapping applied",
		domain.Field{Key: "original_headers", Value: strings.Join(headers, ", ")},
		domain.Field{Key: "mapped_headers", Value: strings.Join(mappedHeaders, ", ")},
		domain.Field{Key: "extracted_tax_year", Value: extractedTaxYear})

	return csvReader, mappedHeaders, extractedTaxYear, nil
}

// NewStreamingCSVReader returns a configured CSV reader along with mapped headers and an optional extracted tax year.
// It uses the same delimiter detection, BOM handling, and header mapping logic as the orchestrator's internal CSV parsing.
func (o *ImportOrchestrator) NewStreamingCSVReader(reader io.Reader) (*csv.Reader, []string, string, error) {
	return o.newCSVReader(reader)
}

func (o *ImportOrchestrator) CountCSVRows(ctx context.Context, reader io.Reader) (int, error) {
	_ = ctx

	csvReader, _, _, err := o.newCSVReader(reader)
	if err != nil {
		return 0, err
	}

	rows := 0
	for {
		_, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("failed to read CSV row %d: %w", rows+1, err)
		}
		rows++
		if rows > maxCSVCountRowsFallback {
			return 0, fmt.Errorf("csv too large: exceeds %d rows", maxCSVCountRowsFallback)
		}
	}
	return rows, nil
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	Publish(ctx context.Context, event domain.DomainEvent) error
}

// LedgerPoster is the minimal interface the orchestrator needs to trigger
// automatic ledger posting at job completion. *LedgerPostingService satisfies
// this interface, and tests can supply a lightweight stub.
type LedgerPoster interface {
	PostToLedger(ctx context.Context, importJobID string, req PostToLedgerRequest, tenantID, userID domain.ID) (*PostToLedgerResult, error)
}

// FileService defines the interface for file storage operations
type FileService interface {
	SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error)
	GetFileReader(ctx context.Context, fileURL string) (io.ReadCloser, error)
}

// ImportOrchestrator coordinates the import process
type ImportOrchestrator struct {
	jobRepository        importDomain.ImportJobRepository
	processorRegistry    *ImportProcessorRegistry
	eventPublisher       EventPublisher
	fileService          FileService
	logger               domain.Logger
	ledgerPostingService LedgerPoster    // Optional; set via SetLedgerPostingService
	skippedRowStore      SkippedRowStore // Optional; set via SetSkippedRowStore
}

// NewImportOrchestrator creates a new import orchestrator
func NewImportOrchestrator(
	jobRepository importDomain.ImportJobRepository,
	processorRegistry *ImportProcessorRegistry,
	eventPublisher EventPublisher,
	fileService FileService,
	logger domain.Logger,
) *ImportOrchestrator {
	return &ImportOrchestrator{
		jobRepository:     jobRepository,
		processorRegistry: processorRegistry,
		eventPublisher:    eventPublisher,
		fileService:       fileService,
		logger:            logger,
	}
}

// SetLedgerPostingService wires the optional ledger posting service used to
// automatically post imported payments to the double-entry ledger at job
// completion when skip_ledger=false was used during the import.
// The concrete *LedgerPostingService satisfies the LedgerPoster interface.
func (o *ImportOrchestrator) SetLedgerPostingService(svc LedgerPoster) {
	o.ledgerPostingService = svc
}

// SetSkippedRowStore wires the optional pgx store that persists per-row skip
// detail so the job report can surface skipped rows (view/download) the same way
// it does failed rows. When nil, skip persistence is silently disabled (counts
// are still tracked on the job).
func (o *ImportOrchestrator) SetSkippedRowStore(store SkippedRowStore) {
	o.skippedRowStore = store
}

// ledgerEligibleJobTypes is the set of import job types that produce payment
// records with a ledger_status column. Only these types trigger auto-posting.
var ledgerEligibleJobTypes = map[importDomain.ImportJobType]struct{}{
	importDomain.ImportJobType("renter_payments"):     {},
	importDomain.ImportJobType("owner_disbursements"): {},
	importDomain.ImportJobType("expenses"):            {},
}

// CreateJobRequest represents a request to create an import job
// FieldMappingEntry represents a single source-to-target field mapping
type FieldMappingEntry struct {
	Source string `json:"source"` // Source column name from CSV
	Target string `json:"target"` // Target field name expected by processor
}

type CreateJobRequest struct {
	EntityType      importDomain.EntityType
	FileName        string
	FileSize        int64
	FileID          domain.ID
	TenantID        domain.ID
	CreatedBy       domain.ID
	TotalRows       int
	SkipDuplicates  bool
	ContinueOnError bool
	ValidateOnly    bool
	DryRun          bool                // Run in preview/dry-run mode: no entities created, preview report generated
	FieldMapping    []FieldMappingEntry // Custom field mapping from frontend
	TaxYear         *int                // Explicit tax year for tax imports (overrides header/record values)
	ZipTempPath     string              // Local temp file path for ZIP imports (avoids S3 round-trip)

	// Legacy-combo payment-schedule controls. Safely ignored by other processors.
	SkipPaymentSchedule      bool       // true = lease created without auto-generated payments
	GenerateScheduleFromDate *time.Time // nil = use lease.StartDate; non-nil bounds the lower edge of generated due dates

	// Legacy-invoice controls for invoice-creating imports (standalone invoices,
	// renter_payments inline block, legacy_combo). Empty => processor default.
	LegacyInvoiceIDMode string // "preserve" | "regenerate"
	OnNumberCollision   string // "error" | "skip" | "suffix"
}

// detectCSVDelimiter analyzes the content to detect the delimiter used
// Returns comma, semicolon, or tab based on frequency analysis
func detectCSVDelimiter(content string) rune {
	// Get first few lines for analysis
	lines := strings.SplitN(content, "\n", 5)
	if len(lines) == 0 {
		return ','
	}

	// Count occurrences of common delimiters in each line
	delimiters := []rune{',', ';', '\t'}
	scores := make(map[rune]int)

	for _, line := range lines {
		for _, d := range delimiters {
			count := strings.Count(line, string(d))
			scores[d] += count
		}
	}

	// Find the delimiter with highest score
	bestDelimiter := ','
	bestScore := 0
	for d, score := range scores {
		if score > bestScore {
			bestScore = score
			bestDelimiter = d
		}
	}

	return bestDelimiter
}

// ParseCSV parses a CSV file and returns records
// Automatically applies French-to-English field mapping for tax imports
func (o *ImportOrchestrator) ParseCSV(ctx context.Context, reader io.Reader) ([]map[string]string, error) {
	_ = ctx

	csvReader, mappedHeaders, extractedTaxYear, err := o.newCSVReader(reader)
	if err != nil {
		return nil, err
	}

	var records []map[string]string
	rowNum := 1

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV row %d: %w", rowNum, err)
		}

		// Convert row to map using mapped headers; ignore extra trailing columns without headers
		record := make(map[string]string)
		for i, header := range mappedHeaders {
			if i < len(row) {
				record[header] = row[i]
			}
		}

		// Inject extracted tax year if found from headers
		if extractedTaxYear != "" {
			record["tax_year"] = extractedTaxYear
		}

		records = append(records, record)
		rowNum++
	}

	return records, nil
}

// applyHeaderMapping maps French headers to English field names
// This enables importing Ivory Coast tax spreadsheets with French columns
func applyHeaderMapping(headers []string) []string {
	// Header mapping: French (normalized) -> English field name
	headerAliases := map[string]string{
		// Owner identification
		"propriétaire":      "owner_name",
		"proprietaire":      "owner_name",
		"nom propriétaire":  "owner_name",
		"nom proprietaire":  "owner_name",
		"code propriétaire": "owner_code",
		"code proprietaire": "owner_code",
		"code proprio":      "owner_code",

		// Property
		"bien":           "property_ref",
		"référence bien": "property_ref",
		"reference bien": "property_ref",

		// Property code (for precise property matching)
		"code propriété": "property_code",
		"code propriete": "property_code",
		"code_propriete": "property_code",
		"code bien":      "property_code",
		"code_bien":      "property_code",
		"property code":  "property_code",

		// Location
		"commune":  "municipality",
		"ville":    "municipality",
		"quartier": "neighborhood",
		"district": "neighborhood",

		// Tax account
		"ncc":                 "tax_account_number",
		"compte contribuable": "tax_account_number",
		"numéro contribuable": "tax_account_number",
		"numero contribuable": "tax_account_number",
		"centre d'imposition": "tax_center",
		"centre imposition":   "tax_center",
		"centre fiscal":       "tax_center",
		"poste comptable":     "accounting_post",

		// Financial
		"arriérés":         "previous_arrears",
		"arrieres":         "previous_arrears",
		"arriérés impôts":  "previous_arrears",
		"arrieres impots":  "previous_arrears",
		"pénalité":         "penalties",
		"penalite":         "penalties",
		"pénalités":        "penalties",
		"penalites":        "penalties",
		"montant impôt":    "annual_tax",
		"montant impot":    "annual_tax",
		"impôt annuel":     "annual_tax",
		"impot annuel":     "annual_tax",
		"total dû":         "total_due",
		"total du":         "total_due",
		"total impôts dûs": "total_due",
		"total impots dus": "total_due",
		"total impôts":     "total_due",
		"total impots":     "total_due",
		"total versé":      "total_paid",
		"total verse":      "total_paid",
		"reste à payer":    "balance",
		"reste a payer":    "balance",
		"solde":            "balance",

		// Monthly payments (French abbreviations)
		"janv.":     "month_01",
		"janv":      "month_01",
		"janvier":   "month_01",
		"fév.":      "month_02",
		"fév":       "month_02",
		"fev.":      "month_02",
		"fev":       "month_02",
		"février":   "month_02",
		"fevrier":   "month_02",
		"mars":      "month_03",
		"avr.":      "month_04",
		"avr":       "month_04",
		"avril":     "month_04",
		"mai":       "month_05",
		"juin":      "month_06",
		"juil.":     "month_07",
		"juil":      "month_07",
		"juillet":   "month_07",
		"août":      "month_08",
		"aout":      "month_08",
		"sept.":     "month_09",
		"sept":      "month_09",
		"septembre": "month_09",
		"oct.":      "month_10",
		"oct":       "month_10",
		"octobre":   "month_10",
		"nov.":      "month_11",
		"nov":       "month_11",
		"novembre":  "month_11",
		"déc.":      "month_12",
		"dec.":      "month_12",
		"déc":       "month_12",
		"dec":       "month_12",
		"décembre":  "month_12",
		"decembre":  "month_12",

		// Notes and actions (including typo in source CSV)
		"observations":    "notes",
		"obsevations":     "notes", // Common typo in source files
		"remarques":       "notes",
		"notes":           "notes",
		"actions à mener": "action_items",
		"actions a mener": "action_items",
		"actions à faire": "action_items",
		"actions a faire": "action_items",
		"actions":         "action_items",
	}

	mappedHeaders := make([]string, len(headers))
	for i, header := range headers {
		// Normalize: lowercase, trim whitespace
		normalized := strings.ToLower(strings.TrimSpace(header))

		// Check for exact match first
		if mapped, ok := headerAliases[normalized]; ok {
			mappedHeaders[i] = mapped
			continue
		}

		// Check if header looks like a standard English column name (snake_case)
		// If so, skip partial French matching to avoid false positives like "email" containing "mai"
		isEnglishColumnName := isStandardEnglishHeader(normalized)

		// Only use partial matching for headers that might be French
		matched := false
		if !isEnglishColumnName {
			// Check for partial match (e.g., "Montant Impôt 2022" contains "montant impôt")
			for alias, target := range headerAliases {
				// Only match if alias is at least 4 characters to avoid short substring matches
				if len(alias) >= 4 && strings.Contains(normalized, alias) {
					mappedHeaders[i] = target
					matched = true
					break
				}
			}
		}

		// If no match, keep original header
		if !matched {
			mappedHeaders[i] = header
		}
	}

	return mappedHeaders
}

// applyHeaderMappingWithYearExtraction maps French headers to English field names
// and also extracts the tax year from headers like "Montant Impôt 2022"
func applyHeaderMappingWithYearExtraction(headers []string) ([]string, string) {
	// Use the base header aliases from applyHeaderMapping
	headerAliases := getHeaderAliases()

	mappedHeaders := make([]string, len(headers))
	var extractedYear string

	// Pattern to extract year from headers like "Montant Impôt 2022", "Arriérés 2021", etc.
	yearPattern := regexp.MustCompile(`\b(20\d{2})\b`)

	for i, header := range headers {
		// Normalize: lowercase, trim whitespace
		normalized := strings.ToLower(strings.TrimSpace(header))

		// Try to extract year from headers containing tax-related keywords
		if strings.Contains(normalized, "impôt") || strings.Contains(normalized, "impot") ||
			strings.Contains(normalized, "montant") || strings.Contains(normalized, "arriéré") ||
			strings.Contains(normalized, "arriere") {
			if matches := yearPattern.FindStringSubmatch(header); len(matches) > 1 {
				extractedYear = matches[1]
			}
		}

		// Check for exact match first
		if mapped, ok := headerAliases[normalized]; ok {
			mappedHeaders[i] = mapped
			continue
		}

		// Check if header looks like a standard English column name (snake_case)
		// If so, skip partial French matching to avoid false positives like "email" containing "mai"
		isEnglishColumnName := isStandardEnglishHeader(normalized)

		// Only use partial matching for headers that might be French
		// (contain spaces, numbers, or don't look like snake_case)
		matched := false
		if !isEnglishColumnName {
			// Check for partial match (e.g., "Montant Impôt 2022" contains "montant impôt")
			for alias, target := range headerAliases {
				// Only match if alias is at least 4 characters to avoid short substring matches
				if len(alias) >= 4 && strings.Contains(normalized, alias) {
					mappedHeaders[i] = target
					matched = true
					break
				}
			}
		}

		// If no match, keep original header
		if !matched {
			mappedHeaders[i] = header
		}
	}

	return mappedHeaders, extractedYear
}

// getHeaderAliases returns the header alias mapping
func getHeaderAliases() map[string]string {
	return map[string]string{
		// Row identification
		"n°": "row_number",
		"no": "row_number",

		// Owner identification
		"propriétaire":      "owner_name",
		"proprietaire":      "owner_name",
		"nom propriétaire":  "owner_name",
		"nom proprietaire":  "owner_name",
		"code propriétaire": "owner_code",
		"code proprietaire": "owner_code",
		"code proprio":      "owner_code",

		// Property
		"bien":           "property_ref",
		"référence bien": "property_ref",
		"reference bien": "property_ref",

		// Property code (for precise property matching)
		"code propriété": "property_code",
		"code propriete": "property_code",
		"code_propriete": "property_code",
		"code bien":      "property_code",
		"code_bien":      "property_code",
		"property code":  "property_code",

		// Location
		"commune":  "municipality",
		"ville":    "municipality",
		"quartier": "neighborhood",
		"district": "neighborhood",

		// Tax account
		"ncc":                 "tax_account_number",
		"compte contribuable": "tax_account_number",
		"numéro contribuable": "tax_account_number",
		"numero contribuable": "tax_account_number",
		"centre d'imposition": "tax_center",
		"centre imposition":   "tax_center",
		"centre fiscal":       "tax_center",
		"poste comptable":     "accounting_post",

		// Financial
		"arriérés":         "previous_arrears",
		"arrieres":         "previous_arrears",
		"arriérés impôts":  "previous_arrears",
		"arrieres impots":  "previous_arrears",
		"pénalité":         "penalties",
		"penalite":         "penalties",
		"pénalités":        "penalties",
		"penalites":        "penalties",
		"montant impôt":    "annual_tax",
		"montant impot":    "annual_tax",
		"impôt annuel":     "annual_tax",
		"impot annuel":     "annual_tax",
		"total dû":         "total_due",
		"total du":         "total_due",
		"total impôts dûs": "total_due",
		"total impots dus": "total_due",
		"total impôts":     "total_due",
		"total impots":     "total_due",
		"total versé":      "total_paid",
		"total verse":      "total_paid",
		"reste à payer":    "balance",
		"reste a payer":    "balance",
		"solde":            "balance",

		// Monthly payments (French abbreviations)
		"janv.":     "month_01",
		"janv":      "month_01",
		"janvier":   "month_01",
		"fév.":      "month_02",
		"fév":       "month_02",
		"fev.":      "month_02",
		"fev":       "month_02",
		"février":   "month_02",
		"fevrier":   "month_02",
		"mars":      "month_03",
		"avr.":      "month_04",
		"avr":       "month_04",
		"avril":     "month_04",
		"mai":       "month_05",
		"juin":      "month_06",
		"juil.":     "month_07",
		"juil":      "month_07",
		"juillet":   "month_07",
		"août":      "month_08",
		"aout":      "month_08",
		"sept.":     "month_09",
		"sept":      "month_09",
		"septembre": "month_09",
		"oct.":      "month_10",
		"oct":       "month_10",
		"octobre":   "month_10",
		"nov.":      "month_11",
		"nov":       "month_11",
		"novembre":  "month_11",
		"déc.":      "month_12",
		"dec.":      "month_12",
		"déc":       "month_12",
		"dec":       "month_12",
		"décembre":  "month_12",
		"decembre":  "month_12",

		// Notes and actions (including typo in source CSV)
		"observations":    "notes",
		"obsevations":     "notes", // Common typo in source files
		"remarques":       "notes",
		"notes":           "notes",
		"actions à mener": "action_items",
		"actions a mener": "action_items",
		"actions à faire": "action_items",
		"actions a faire": "action_items",
		"actions":         "action_items",
	}
}

// Helper methods

// countNonEmpty counts non-empty strings in a slice
func countNonEmpty(strs []string) int {
	count := 0
	for _, s := range strs {
		if strings.TrimSpace(s) != "" {
			count++
		}
	}
	return count
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// isStandardEnglishHeader checks if a header looks like a standard English column name
// (snake_case with only lowercase ASCII letters, digits, and underscores)
// This is used to skip French partial matching for headers that are clearly English
func isStandardEnglishHeader(header string) bool {
	if header == "" {
		return false
	}
	// Must start with a letter
	if header[0] < 'a' || header[0] > 'z' {
		return false
	}
	// Must contain only lowercase letters, digits, and underscores
	for _, c := range header {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	// Should have at least one underscore to look like snake_case
	return strings.Contains(header, "_")
}
