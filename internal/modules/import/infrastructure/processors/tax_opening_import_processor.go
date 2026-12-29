package processors

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/domain"
)

// tax_opening_import_processor.go — the tax opening position import (property tax redesign P0.4e). It replaces the
// old tax_records import, which wrote the old model outside the tax files, and keeps its entity type so the import
// screens, including the column-mapping step, carry over: an agency maps its own sheet onto this template. One row
// is one taxable asset of an owner in one fiscal year; the tax module creates what is missing and records what the
// row carries (TaxOpeningService). It is the fallback for agencies migrating from sheets; reading the notices
// themselves is the preferred route. Amounts are in the agency currency's main unit, as written in sheets
// ("150 000", "150 000 FCFA").

// TaxOpeningApplier applies one opening position row (*taxServices.TaxOpeningService).
type TaxOpeningApplier interface {
	ApplyRow(ctx context.Context, tenantID domain.ID, row taxServices.OpeningRow, userID domain.ID) (*taxServices.OpeningResult, error)
	// Currency is the agency's configured currency, in which the amounts are read.
	Currency(ctx context.Context, tenantID domain.ID) string
}

// TaxOpeningLookups resolves the row's owner and property by code, and the agency's country.
type TaxOpeningLookups struct {
	OwnerByCode    func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error)
	PropertyByCode func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error)
	Country        func(ctx context.Context, tenantID domain.ID) string
}

// TaxOpeningImportProcessor imports the tax opening position.
type TaxOpeningImportProcessor struct {
	applier        TaxOpeningApplier
	lookups        TaxOpeningLookups
	legacyResolver legacyEntityPrefetcher
	legacyMaps     *resolvers.LegacyEntityMaps
}

// NewTaxOpeningImportProcessor builds the processor.
func NewTaxOpeningImportProcessor(applier TaxOpeningApplier, lookups TaxOpeningLookups) *TaxOpeningImportProcessor {
	return &TaxOpeningImportProcessor{applier: applier, lookups: lookups}
}

// WithLegacyResolver resolves legacy_owner_id and legacy_property_id server-side. Nil-safe; returns the receiver.
func (p *TaxOpeningImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *TaxOpeningImportProcessor {
	p.legacyResolver = r
	return p
}

func (p *TaxOpeningImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeTaxRecords
}

func field(name, display string, required bool, dataType, description, example string) importDomain.TemplateField {
	return importDomain.TemplateField{Name: name, DisplayName: display, Required: required, DataType: dataType, Description: description, Example: example}
}

// GetTemplate is the opening position template: one row per taxable asset of an owner and fiscal year.
func (p *TaxOpeningImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeTaxRecords,
		DisplayName: "Tax opening position",
		Description: "The opening position of the tax files: one row per taxable asset of an owner and fiscal year (the year must be open). Creates the taxpayer profile, taxable asset and tax file when missing, and records the notice by its total, the estimate, last year's tax, arrears, penalties, what was paid to date and an internal note. Amounts in the agency currency.",
		Fields: []importDomain.TemplateField{
			field("owner_code", "Owner code", false, "string", "The owner's code; owner_code or legacy_owner_id is required.", "P-A3B5C"),
			field("legacy_owner_id", "Legacy owner ID", false, "string", "The owner's id in the previous system.", "56"),
			field("property_code", "Property code", false, "string", "The property's code; optional when the owner has a single property.", "PR-A1B2C3"),
			field("legacy_property_id", "Legacy property ID", false, "string", "The property's id in the previous system.", "1042"),
			field("fiscal_year", "Fiscal year", true, "number", "The fiscal year; it must be open.", "2026"),
			field("taxpayer_account", "Taxpayer account", false, "string", "The tax office's account number as printed on the notice, without spaces.", "1234567A"),
			field("taxpayer_type", "Taxpayer type", false, "string", "individual, individual_enterprise or legal_entity (default: the owner's category).", "individual"),
			field("accounting_post", "Accounting post", false, "string", "The accounting post the notice is paid at (number).", "908"),
			field("cadastral_reference", "Cadastral reference", false, "string", "The parcel or lot reference; tells several lots of one property apart.", "Lot 51 Ilot 5"),
			field("article_number", "Article number", false, "string", "The tax office's key printed on the notice, receipts and account statement.", "2026012345678"),
			field("notice_number", "Notice number", false, "string", "The notice number as printed.", "AV-2026-001"),
			field("notice_date", "Notice date", false, "date", "The notice's issue date (YYYY-MM-DD).", "2026-03-01"),
			field("notice_total", "Notice total", false, "number", "The tax assessed on the notice; records the notice by its total, with its instalments.", "288000"),
			field("instalment_terms", "Instalment terms", false, "string", "The terms printed on the notice: individual (4) or legal_entity (2); default from the taxpayer type.", "individual"),
			field("estimated_total", "Estimated total", false, "number", "The amount communicated to the owner before the notice.", "250000"),
			field("previous_year_total", "Previous year total", false, "number", "Last year's tax, for the comparison.", "240000"),
			field("arrears", "Arrears", false, "number", "What the taxpayer owed for earlier years at the start of the year.", "60000"),
			field("penalties", "Penalties", false, "number", "Penalties of the year.", "0"),
			field("paid_to_date", "Paid to date", false, "number", "What was paid towards the arrears and the year (the arrears first).", "80000"),
			field("paid_to_date_on", "Paid to date on", false, "date", "The date the paid amount is known at (YYYY-MM-DD).", "2026-08-24"),
			field("balance", "Balance", false, "number", "Check: arrears + notice + penalties - paid to date.", "268000"),
			field("internal_notes", "Internal notes", false, "string", "The agency's internal note (not shown to the owner).", "Notice requested from the tax office"),
		},
	}
}

// openingAmount reads an amount in the currency's main unit and returns it in minor units; empty is not given.
func openingAmount(raw, currency string) (*int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	s = strings.NewReplacer(" ", "", " ", "", " ", "", "FCFA", "", "CFA", "", "XOF", "", "F", "").Replace(s)
	if strings.Count(s, ",") == 1 && !strings.Contains(s, ".") {
		s = strings.Replace(s, ",", ".", 1)
	}
	s = strings.ReplaceAll(s, ",", "")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil, fmt.Errorf("not an amount")
	}
	minor := int64(math.Round(f * math.Pow10(domain.GetCurrencyExponent(currency))))
	return &minor, nil
}

func openingDate(raw string) (*time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("not a date (YYYY-MM-DD)")
}

var openingAmountColumns = []string{"notice_total", "estimated_total", "previous_year_total", "arrears", "penalties", "paid_to_date", "balance"}

func (p *TaxOpeningImportProcessor) ValidateRecord(_ context.Context, record map[string]string) []importDomain.ValidationError {
	var errs []importDomain.ValidationError
	if strings.TrimSpace(record["owner_code"]) == "" && strings.TrimSpace(record["legacy_owner_id"]) == "" {
		errs = append(errs, importDomain.ValidationError{Column: "owner_code", Message: "owner_code or legacy_owner_id is required"})
	}
	if y, err := strconv.Atoi(strings.TrimSpace(record["fiscal_year"])); err != nil || y < 2000 || y > 2100 {
		errs = append(errs, importDomain.ValidationError{Column: "fiscal_year", Value: record["fiscal_year"], Message: "a fiscal year is required (e.g. 2026)"})
	}
	for _, c := range openingAmountColumns {
		if _, err := openingAmount(record[c], "XOF"); err != nil {
			errs = append(errs, importDomain.ValidationError{Column: c, Value: record[c], Message: "not an amount"})
		}
	}
	for _, c := range []string{"notice_date", "paid_to_date_on"} {
		if _, err := openingDate(record[c]); err != nil {
			errs = append(errs, importDomain.ValidationError{Column: c, Value: record[c], Message: "not a date (YYYY-MM-DD)"})
		}
	}
	return errs
}

func failed(result *importDomain.ProcessResult, code importDomain.ProcessingErrorCode, msg string, details map[string]interface{}) (*importDomain.ProcessResult, error) {
	result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{Code: code, Message: msg, Details: details})
	return result, nil
}

func (p *TaxOpeningImportProcessor) resolveOwner(ctx context.Context, tenantID domain.ID, record map[string]string) (*domain.ID, string) {
	if legacy := strings.TrimSpace(record["legacy_owner_id"]); legacy != "" && p.legacyMaps != nil {
		if id, ok := p.legacyMaps.ResolveOwner(legacy); ok {
			return &id, ""
		}
		return nil, fmt.Sprintf("legacy_owner_id %q is not a known owner", legacy)
	}
	if code := strings.TrimSpace(record["owner_code"]); code != "" && p.lookups.OwnerByCode != nil {
		if id, err := p.lookups.OwnerByCode(ctx, tenantID, code); err == nil && id != nil {
			return id, ""
		}
		return nil, fmt.Sprintf("owner_code %q is not a known owner", code)
	}
	return nil, "the owner could not be found"
}

func (p *TaxOpeningImportProcessor) resolveProperty(ctx context.Context, tenantID domain.ID, record map[string]string) (*domain.ID, string) {
	if legacy := strings.TrimSpace(record["legacy_property_id"]); legacy != "" && p.legacyMaps != nil {
		if id, ok := p.legacyMaps.ResolveProperty(legacy); ok {
			return &id, ""
		}
		return nil, fmt.Sprintf("legacy_property_id %q is not a known property", legacy)
	}
	if code := strings.TrimSpace(record["property_code"]); code != "" && p.lookups.PropertyByCode != nil {
		if id, err := p.lookups.PropertyByCode(ctx, tenantID, code); err == nil && id != nil {
			return id, ""
		}
		return nil, fmt.Sprintf("property_code %q is not a known property", code)
	}
	return nil, ""
}

func (p *TaxOpeningImportProcessor) ProcessRecord(ctx context.Context, record map[string]string, tenantID, userID domain.ID,
	options importDomain.ProcessOptions) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Action: importDomain.ImportActionFailed, Metadata: map[string]interface{}{}}
	if errs := p.ValidateRecord(ctx, record); len(errs) > 0 {
		result.ValidationErrors = errs
		return result, nil
	}
	owner, msg := p.resolveOwner(ctx, tenantID, record)
	if owner == nil {
		return failed(result, importDomain.ProcessingErrorNotFound, msg, nil)
	}
	property, msg := p.resolveProperty(ctx, tenantID, record)
	if msg != "" {
		return failed(result, importDomain.ProcessingErrorNotFound, msg, nil)
	}
	if options.ValidateOnly || options.DryRun {
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		return result, nil
	}
	country := ""
	if p.lookups.Country != nil {
		country = p.lookups.Country(ctx, tenantID)
	}
	currency := p.applier.Currency(ctx, tenantID)
	year, _ := strconv.Atoi(strings.TrimSpace(record["fiscal_year"]))
	row := taxServices.OpeningRow{
		OwnerID: *owner, PropertyID: property, Country: country, FiscalYear: year,
		TaxpayerAccount: record["taxpayer_account"], TaxpayerType: strings.TrimSpace(record["taxpayer_type"]),
		AccountingPost: strings.TrimSpace(record["accounting_post"]), CadastralReference: strings.TrimSpace(record["cadastral_reference"]),
		ArticleNumber: strings.TrimSpace(record["article_number"]), NoticeNumber: strings.TrimSpace(record["notice_number"]),
		InstalmentTerms: strings.TrimSpace(record["instalment_terms"]), InternalNotes: strings.TrimSpace(record["internal_notes"]),
	}
	amounts := map[string]**int64{"notice_total": &row.NoticeTotal, "estimated_total": &row.EstimatedTotal, "previous_year_total": &row.PreviousYearTotal,
		"arrears": &row.Arrears, "penalties": &row.Penalties, "paid_to_date": &row.PaidToDate, "balance": &row.Balance}
	for c, dst := range amounts {
		*dst, _ = openingAmount(record[c], currency)
	}
	row.NoticeDate, _ = openingDate(record["notice_date"])
	row.PaidToDateOn, _ = openingDate(record["paid_to_date_on"])

	res, err := p.applier.ApplyRow(ctx, tenantID, row, userID)
	if err != nil {
		if code, message, data, ok := taxServices.OpeningErrorDetails(err); ok {
			data["code"] = code
			return failed(result, importDomain.ProcessingErrorValidation, message, data)
		}
		return failed(result, importDomain.ProcessingErrorDatabase, err.Error(), nil)
	}
	result.Success, result.EntityID = true, &res.DossierID
	result.Action = importDomain.ImportActionUpdated
	if len(res.Created) > 0 {
		result.Action = importDomain.ImportActionCreated
	}
	result.Metadata["tax_file_id"] = res.DossierID.String()
	result.Metadata["created"] = res.Created
	if len(res.Warnings) > 0 {
		result.Metadata["warnings"] = res.Warnings
	}
	return result, nil
}

func (p *TaxOpeningImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	if p.legacyResolver != nil && job != nil {
		maps, err := p.legacyResolver.Prefetch(ctx, job.TenantID)
		if err != nil {
			return fmt.Errorf("prefetch legacy entity maps: %w", err)
		}
		p.legacyMaps = maps
	}
	return nil
}

func (p *TaxOpeningImportProcessor) PostProcess(context.Context, *importDomain.ImportJob, *importDomain.BatchResults) error {
	return nil
}

func (p *TaxOpeningImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	return operation == importDomain.OperationCreate || operation == importDomain.OperationValidate
}
