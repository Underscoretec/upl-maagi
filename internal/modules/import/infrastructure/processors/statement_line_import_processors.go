package processors

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/domain"
)

// Statement-line imports (split_statement_lines.py): lines held in the review
// bucket, and historical loans with their paybacks. Owners resolve from the
// legacy owner id server-side (no export bundle).

// ReviewHoldRequest is what the import asks the review bucket to hold.
type ReviewHoldRequest struct {
	Reason       string
	ReasonDetail string
	SourceRef    string
	OwnerID      *domain.ID
	Amount       domain.Money
	OccurredOn   time.Time
	Description  string
	Proposed     domain.JSONMap
}

// ReviewHolder is the import-owned port over the review bucket (adapted at
// bootstrap). It returns review_item_exists for a line already held.
type ReviewHolder interface {
	HoldImportedLine(ctx context.Context, req ReviewHoldRequest, tenantID, actorID domain.ID) (domain.ID, error)
}

// LoanPaybackRequest is a historical loan and the statement line that paid it back.
type LoanPaybackRequest struct {
	OwnerID     domain.ID
	Amount      domain.Money
	PaidOn      *time.Time
	RecoveredOn time.Time
	Description string
	SourceRef   string
}

// LoanPaybackImporter is the import-owned port over the owner advance register.
// created is false when the line was already imported.
type LoanPaybackImporter interface {
	ImportLoanPayback(ctx context.Context, req LoanPaybackRequest, tenantID, actorID domain.ID) (advanceID domain.ID, created bool, err error)
}

var validReviewReasons = map[string]bool{
	"no_rule": true, "purpose_conflict": true, "outside_period": true,
	"statement_total_mismatch": true, "party_mismatch": true,
}

type legacyOwnerResolution struct {
	resolver legacyEntityPrefetcher
	maps     *resolvers.LegacyEntityMaps
}

func (l *legacyOwnerResolution) prefetch(ctx context.Context, job *importDomain.ImportJob) error {
	if l.resolver == nil || job == nil {
		return nil
	}
	maps, err := l.resolver.Prefetch(ctx, job.TenantID)
	if err != nil {
		return fmt.Errorf("prefetch legacy entity maps: %w", err)
	}
	l.maps = maps
	return nil
}

func (l *legacyOwnerResolution) owner(legacyID string) *domain.ID {
	legacyID = strings.TrimSpace(legacyID)
	if legacyID == "" || l.maps == nil {
		return nil
	}
	if id, ok := l.maps.ResolveOwner(legacyID); ok {
		return &id
	}
	return nil
}

func parseWholeAmount(s string) (int64, bool) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", ""), 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return int64(v + 0.5), true
}

func newResult() *importDomain.ProcessResult {
	return &importDomain.ProcessResult{Action: importDomain.ImportActionFailed, Metadata: map[string]interface{}{}}
}

func supportsCreateAndValidate(op importDomain.Operation) bool {
	return op == importDomain.OperationCreate || op == importDomain.OperationValidate
}

// ─── Review items ─────────────────────────────────────────────────────────────

// ReviewItemImportProcessor holds imported statement lines in the review
// bucket: recorded as money out of trust, charged to no one until decided.
type ReviewItemImportProcessor struct {
	holder ReviewHolder
	legacyOwnerResolution
}

// NewReviewItemImportProcessor constructs the processor.
func NewReviewItemImportProcessor(h ReviewHolder) *ReviewItemImportProcessor {
	return &ReviewItemImportProcessor{holder: h}
}

// WithLegacyResolver wires server-side legacy-id resolution.
func (p *ReviewItemImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *ReviewItemImportProcessor {
	p.resolver = r
	return p
}

func (p *ReviewItemImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeReviewItems
}

func (p *ReviewItemImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeReviewItems,
		DisplayName: "Lines under review",
		Description: "Paid statement lines the import rules can't place. Each is held in the review bucket until someone decides it.",
		Fields: []importDomain.TemplateField{
			{Name: "reason", DisplayName: "Reason", Required: true, DataType: "string",
				Description: "no_rule, purpose_conflict, outside_period, statement_total_mismatch, party_mismatch", Example: "no_rule"},
			{Name: "reason_detail", DisplayName: "Reason detail", DataType: "string", Example: "payout / repair"},
			{Name: "amount", DisplayName: "Amount", Required: true, DataType: "number", Example: "162000"},
			{Name: "currency", DisplayName: "Currency", DataType: "string", Example: "XOF"},
			{Name: "occurred_on", DisplayName: "Date of the line", Required: true, DataType: "date", Example: "2026-05-31"},
			{Name: "description", DisplayName: "Description", Required: true, DataType: "string", Example: "Provision Remboursement (44) ROSIER"},
			{Name: "source_ref", DisplayName: "Source line", Required: true, DataType: "string",
				Description: "The legacy line id; a re-import never holds the same line twice", Example: "legacy:19522"},
			{Name: "legacy_owner_id", DisplayName: "Legacy owner id", DataType: "string", Example: "72"},
			{Name: "proposed_category", DisplayName: "Proposed category", DataType: "string", Example: "repair"},
			{Name: "proposed_channel", DisplayName: "Proposed channel", DataType: "string", Example: "orange_money"},
		},
		SupportedFormats: []string{"csv"},
	}
}

func (p *ReviewItemImportProcessor) ValidateRecord(_ context.Context, record map[string]string) []importDomain.ValidationError {
	var errs []importDomain.ValidationError
	if !validReviewReasons[strings.TrimSpace(record["reason"])] {
		errs = append(errs, importDomain.ValidationError{Column: "reason", Value: record["reason"], Message: "reason is not a known review reason"})
	}
	if _, ok := parseWholeAmount(record["amount"]); !ok {
		errs = append(errs, importDomain.ValidationError{Column: "amount", Value: record["amount"], Message: "amount must be a positive number"})
	}
	if _, err := time.Parse("2006-01-02", strings.TrimSpace(record["occurred_on"])); err != nil {
		errs = append(errs, importDomain.ValidationError{Column: "occurred_on", Value: record["occurred_on"], Message: "occurred_on must be YYYY-MM-DD"})
	}
	if strings.TrimSpace(record["description"]) == "" {
		errs = append(errs, importDomain.ValidationError{Column: "description", Message: "description is required"})
	}
	if strings.TrimSpace(record["source_ref"]) == "" {
		errs = append(errs, importDomain.ValidationError{Column: "source_ref", Message: "source_ref is required"})
	}
	return errs
}

func (p *ReviewItemImportProcessor) ProcessRecord(ctx context.Context, record map[string]string, tenantID, userID domain.ID, options importDomain.ProcessOptions) (*importDomain.ProcessResult, error) {
	result := newResult()
	if errs := p.ValidateRecord(ctx, record); len(errs) > 0 {
		result.ValidationErrors = errs
		return result, nil
	}
	if options.ValidateOnly {
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		return result, nil
	}
	amount, _ := parseWholeAmount(record["amount"])
	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}
	occurred, _ := time.Parse("2006-01-02", strings.TrimSpace(record["occurred_on"]))
	proposed := domain.JSONMap{}
	for _, k := range []string{"proposed_purpose", "proposed_category", "proposed_channel"} {
		if v := strings.TrimSpace(record[k]); v != "" {
			proposed[strings.TrimPrefix(k, "proposed_")] = v
		}
	}
	in := ReviewHoldRequest{
		Reason:       strings.TrimSpace(record["reason"]),
		ReasonDetail: strings.TrimSpace(record["reason_detail"]),
		SourceRef:    strings.TrimSpace(record["source_ref"]),
		OwnerID:      p.owner(record["legacy_owner_id"]),
		Amount:       domain.NewMoneyFromMinorUnits(amount, currency),
		OccurredOn:   occurred,
		Description:  strings.TrimSpace(record["description"]),
		Proposed:     proposed,
	}
	if in.OwnerID == nil && strings.TrimSpace(record["legacy_owner_id"]) != "" {
		result.Metadata["owner_unresolved"] = record["legacy_owner_id"]
	}
	itemID, err := p.holder.HoldImportedLine(ctx, in, tenantID, userID)
	var de *domain.DomainError
	if errors.As(err, &de) && de.Type == "review_item_exists" {
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		result.Metadata["skip_reason"] = "duplicate"
		return result, nil
	}
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{{Code: importDomain.ProcessingErrorDatabase, Message: err.Error()}}
		return result, nil
	}
	result.Success, result.Action, result.EntityID = true, importDomain.ImportActionCreated, &itemID
	return result, nil
}

func (p *ReviewItemImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	return p.prefetch(ctx, job)
}

func (p *ReviewItemImportProcessor) PostProcess(context.Context, *importDomain.ImportJob, *importDomain.BatchResults) error {
	return nil
}

func (p *ReviewItemImportProcessor) SupportsOperation(op importDomain.Operation) bool {
	return supportsCreateAndValidate(op)
}

// ─── Owner advances (historical loans and their paybacks) ─────────────────────

// OwnerAdvanceImportProcessor records historical loans paid outside a
// statement and the statement lines that paid them back.
type OwnerAdvanceImportProcessor struct {
	importer LoanPaybackImporter
	legacyOwnerResolution
}

// NewOwnerAdvanceImportProcessor constructs the processor.
func NewOwnerAdvanceImportProcessor(i LoanPaybackImporter) *OwnerAdvanceImportProcessor {
	return &OwnerAdvanceImportProcessor{importer: i}
}

// WithLegacyResolver wires server-side legacy-id resolution.
func (p *OwnerAdvanceImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *OwnerAdvanceImportProcessor {
	p.resolver = r
	return p
}

func (p *OwnerAdvanceImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeOwnerAdvances
}

func (p *OwnerAdvanceImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeOwnerAdvances,
		DisplayName: "Owner advances (history)",
		Description: "Loans paid to owners outside a statement and the statement lines that paid them back. Each loan is recorded as an advance paid from trust and recovered on its payback.",
		Fields: []importDomain.TemplateField{
			{Name: "kind", DisplayName: "Kind", Required: true, DataType: "string", Example: "loan_payback"},
			{Name: "amount", DisplayName: "Amount", Required: true, DataType: "number", Example: "700000"},
			{Name: "currency", DisplayName: "Currency", DataType: "string", Example: "XOF"},
			{Name: "paid_on", DisplayName: "Loan date", DataType: "date",
				Description: "When the loan was paid, if the line says; otherwise the payback date is used", Example: "2026-06-01"},
			{Name: "recovered_on", DisplayName: "Payback date", Required: true, DataType: "date", Example: "2026-07-20"},
			{Name: "description", DisplayName: "Description", Required: true, DataType: "string", Example: "Remboursement prêt à M. KOUAME (01 Juin 2026)"},
			{Name: "source_ref", DisplayName: "Source line", Required: true, DataType: "string", Example: "legacy:19271"},
			{Name: "legacy_owner_id", DisplayName: "Legacy owner id", Required: true, DataType: "string", Example: "23"},
		},
		SupportedFormats: []string{"csv"},
	}
}

func (p *OwnerAdvanceImportProcessor) ValidateRecord(_ context.Context, record map[string]string) []importDomain.ValidationError {
	var errs []importDomain.ValidationError
	if strings.TrimSpace(record["kind"]) != "loan_payback" {
		errs = append(errs, importDomain.ValidationError{Column: "kind", Value: record["kind"], Message: "kind must be loan_payback"})
	}
	if _, ok := parseWholeAmount(record["amount"]); !ok {
		errs = append(errs, importDomain.ValidationError{Column: "amount", Value: record["amount"], Message: "amount must be a positive number"})
	}
	if _, err := time.Parse("2006-01-02", strings.TrimSpace(record["recovered_on"])); err != nil {
		errs = append(errs, importDomain.ValidationError{Column: "recovered_on", Value: record["recovered_on"], Message: "recovered_on must be YYYY-MM-DD"})
	}
	if v := strings.TrimSpace(record["paid_on"]); v != "" {
		if _, err := time.Parse("2006-01-02", v); err != nil {
			errs = append(errs, importDomain.ValidationError{Column: "paid_on", Value: v, Message: "paid_on must be YYYY-MM-DD"})
		}
	}
	for _, col := range []string{"description", "source_ref", "legacy_owner_id"} {
		if strings.TrimSpace(record[col]) == "" {
			errs = append(errs, importDomain.ValidationError{Column: col, Message: col + " is required"})
		}
	}
	return errs
}

func (p *OwnerAdvanceImportProcessor) ProcessRecord(ctx context.Context, record map[string]string, tenantID, userID domain.ID, options importDomain.ProcessOptions) (*importDomain.ProcessResult, error) {
	result := newResult()
	if errs := p.ValidateRecord(ctx, record); len(errs) > 0 {
		result.ValidationErrors = errs
		return result, nil
	}
	if options.ValidateOnly {
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		return result, nil
	}
	owner := p.owner(record["legacy_owner_id"])
	if owner == nil {
		result.ProcessingErrors = []importDomain.ProcessingError{{Code: importDomain.ProcessingErrorValidation,
			Message: fmt.Sprintf("owner %q could not be resolved", record["legacy_owner_id"])}}
		return result, nil
	}
	amount, _ := parseWholeAmount(record["amount"])
	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}
	recovered, _ := time.Parse("2006-01-02", strings.TrimSpace(record["recovered_on"]))
	in := LoanPaybackRequest{
		OwnerID: *owner, Amount: domain.NewMoneyFromMinorUnits(amount, currency),
		RecoveredOn: recovered, Description: strings.TrimSpace(record["description"]),
		SourceRef: strings.TrimSpace(record["source_ref"]),
	}
	if v := strings.TrimSpace(record["paid_on"]); v != "" {
		paid, _ := time.Parse("2006-01-02", v)
		in.PaidOn = &paid
	}
	advanceID, created, err := p.importer.ImportLoanPayback(ctx, in, tenantID, userID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{{Code: importDomain.ProcessingErrorDatabase, Message: err.Error()}}
		return result, nil
	}
	result.Success, result.EntityID = true, &advanceID
	if created {
		result.Action = importDomain.ImportActionCreated
	} else {
		result.Action = importDomain.ImportActionSkipped
		result.Metadata["skip_reason"] = "duplicate"
	}
	return result, nil
}

func (p *OwnerAdvanceImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	return p.prefetch(ctx, job)
}

func (p *OwnerAdvanceImportProcessor) PostProcess(context.Context, *importDomain.ImportJob, *importDomain.BatchResults) error {
	return nil
}

func (p *OwnerAdvanceImportProcessor) SupportsOperation(op importDomain.Operation) bool {
	return supportsCreateAndValidate(op)
}
