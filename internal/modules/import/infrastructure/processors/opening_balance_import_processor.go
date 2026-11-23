package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// OpeningBalanceParty is the party a pre-window balance applies to, resolved from
// a row's identifiers.
type OpeningBalanceParty struct {
	ID          domain.ID
	DisplayName string
	Email       string
	LeaseID     *domain.ID // optional (renter has one; owner/expense may not)
}

// OpeningBalanceSeed is the resolved, sign-normalised input handed to a strategy's
// SeedObligation/SeedCredit. Amount is always the ABSOLUTE value (> 0); the sign
// was already consumed by the generic core to pick the handler.
type OpeningBalanceSeed struct {
	TenantID domain.ID
	UserID   domain.ID
	Party    OpeningBalanceParty
	Amount   int64
	Currency string
	AsOf     time.Time
	Ref      string // deterministic correlation ref (for idempotency keys / legacy ids)
	Record   map[string]string
	Options  importDomain.ProcessOptions
}

// PartyOpeningBalanceStrategy adapts the generic opening-balance import to one
// party kind (renter / owner / …). The generic core owns the invariant skeleton
// — validate the balance + as-of date, parse, skip zero, route by sign, count —
// and delegates the party-specific pieces here. The sign contract is universal:
//
//	balance > 0  → the party owes us        → SeedObligation
//	balance < 0  → we owe the party         → SeedCredit (an on-ledger liability)
//	balance == 0 → skip
//
// (Owners invert the economic meaning vs renters — an owner balance is the
// agency's payable, not a receivable — but the strategy captures that; the core
// stays sign-generic.)
type PartyOpeningBalanceStrategy interface {
	EntityType() importDomain.EntityType
	DisplayName() string
	Description() string
	// PartyFields are the identification + legacy-correlation template fields
	// (e.g. renter_code / lease_id / legacy_renter_id). The generic balance /
	// currency / as_of_date / notes fields are appended by the core.
	PartyFields() []importDomain.TemplateField
	// ValidatePartyRef returns validation errors for the identification columns.
	ValidatePartyRef(record map[string]string) []importDomain.ValidationError
	// ResolveParty maps the row's identifiers to the party.
	ResolveParty(ctx context.Context, tenantID domain.ID, record map[string]string) (OpeningBalanceParty, error)
	// CorrelationRef is a stable per-row ref (from the legacy ids) used to build
	// idempotency keys / synthesized legacy ids. Falls back to the party id.
	CorrelationRef(record map[string]string, party OpeningBalanceParty) string
	// SeedObligation handles a positive balance (party owes us).
	SeedObligation(ctx context.Context, in OpeningBalanceSeed) (*importDomain.ProcessResult, error)
	// SeedCredit handles a negative balance (we owe the party).
	SeedCredit(ctx context.Context, in OpeningBalanceSeed) (*importDomain.ProcessResult, error)
	// ReadOptions lets a strategy pick up per-job options (e.g. id mode). nil-safe.
	ReadOptions(job *importDomain.ImportJob)
}

// OpeningBalanceImportProcessor is the generic, party-agnostic opening-balance
// importer. Construct one per party kind by passing a PartyOpeningBalanceStrategy
// (see NewRenterOpeningBalanceImportProcessor). Run opening-balance imports AFTER
// the parties + their invoices exist and BEFORE in-window payments, so credits
// are on-ledger before anything reads them and arrears exist before statements.
type OpeningBalanceImportProcessor struct {
	strategy PartyOpeningBalanceStrategy

	obligations int
	credits     int
	zeroSkipped int
}

// NewOpeningBalanceImportProcessor wires the generic processor around a strategy.
func NewOpeningBalanceImportProcessor(strategy PartyOpeningBalanceStrategy) *OpeningBalanceImportProcessor {
	return &OpeningBalanceImportProcessor{strategy: strategy}
}

var _ importDomain.ImportProcessor = (*OpeningBalanceImportProcessor)(nil)

func (p *OpeningBalanceImportProcessor) GetEntityType() importDomain.EntityType {
	return p.strategy.EntityType()
}

func (p *OpeningBalanceImportProcessor) SupportsOperation(op importDomain.Operation) bool {
	return op == importDomain.OperationCreate || op == importDomain.OperationUpsert
}

func (p *OpeningBalanceImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	fields := append([]importDomain.TemplateField{}, p.strategy.PartyFields()...)
	fields = append(fields,
		importDomain.TemplateField{Name: "balance", DisplayName: "Net Balance", Required: true, DataType: "number", Description: "Signed net balance as of the opening date (whole units). Positive = party owes us; negative = we owe the party; 0 = skipped.", Example: "-150000"},
		importDomain.TemplateField{Name: "currency", DisplayName: "Currency", Required: false, DataType: "string", Description: "ISO 4217 code. Defaults to XOF.", Example: "XOF"},
		importDomain.TemplateField{Name: "as_of_date", DisplayName: "As-of Date", Required: true, DataType: "date", Description: "Opening-position date — just before the import window (YYYY-MM-DD).", Example: "2025-12-31"},
		importDomain.TemplateField{Name: "notes", DisplayName: "Notes", Required: false, DataType: "string", Description: "Free text.", Example: "Dec 2025 opening balance"},
	)
	return &importDomain.ProcessorTemplate{
		EntityType:       p.strategy.EntityType(),
		DisplayName:      p.strategy.DisplayName(),
		Description:      p.strategy.Description(),
		SupportedFormats: []string{"csv"},
		Fields:           fields,
	}
}

// legacyResolverSettableStrategy is the optional interface a strategy implements to receive the
// server-side legacy-id resolver; legacyPrefetchStrategy is the optional per-job prefetch hook. Both
// are optional so a strategy that doesn't resolve legacy ids (e.g. a future owner strategy) needn't
// implement them.
type legacyResolverSettableStrategy interface {
	setLegacyResolver(r legacyEntityPrefetcher)
}
type legacyPrefetchStrategy interface {
	prefetchLegacy(ctx context.Context, job *importDomain.ImportJob) error
}

// WithLegacyResolver wires server-side legacy-id resolution into the strategy when it supports it.
// Nil-safe; returns the receiver.
func (p *OpeningBalanceImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *OpeningBalanceImportProcessor {
	if s, ok := p.strategy.(legacyResolverSettableStrategy); ok {
		s.setLegacyResolver(r)
	}
	return p
}

func (p *OpeningBalanceImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	p.obligations, p.credits, p.zeroSkipped = 0, 0, 0
	p.strategy.ReadOptions(job)
	if lp, ok := p.strategy.(legacyPrefetchStrategy); ok {
		if err := lp.prefetchLegacy(ctx, job); err != nil {
			return err
		}
	}
	return nil
}

func (p *OpeningBalanceImportProcessor) PostProcess(_ context.Context, _ *importDomain.ImportJob, _ *importDomain.BatchResults) error {
	fmt.Printf("[OpeningBalanceImport:%s] obligations=%d credits=%d zero_skipped=%d\n",
		p.strategy.EntityType(), p.obligations, p.credits, p.zeroSkipped)
	return nil
}

func (p *OpeningBalanceImportProcessor) ValidateRecord(_ context.Context, record map[string]string) []importDomain.ValidationError {
	errs := p.strategy.ValidatePartyRef(record)
	if strings.TrimSpace(record["balance"]) == "" {
		errs = append(errs, importDomain.ValidationError{Column: "balance", Message: "balance is required"})
	} else if _, err := parseAmount(record["balance"]); err != nil {
		errs = append(errs, importDomain.ValidationError{Column: "balance", Value: record["balance"], Message: fmt.Sprintf("invalid balance: %v", err)})
	}
	if strings.TrimSpace(record["as_of_date"]) == "" {
		errs = append(errs, importDomain.ValidationError{Column: "as_of_date", Message: "as_of_date is required"})
	} else if _, err := parseDate(record["as_of_date"]); err != nil {
		errs = append(errs, importDomain.ValidationError{Column: "as_of_date", Value: record["as_of_date"], Message: "invalid as_of_date format"})
	}
	return errs
}

// ProcessRecord validates, resolves the party, and routes the row by the sign of
// its balance to the strategy's obligation/credit seeders.
func (p *OpeningBalanceImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}

	if verrs := p.ValidateRecord(ctx, record); len(verrs) > 0 {
		result.ValidationErrors = verrs
		return result, nil
	}
	if options.ValidateOnly {
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		return result, nil
	}

	balance, _ := parseAmount(record["balance"]) // validated above
	if balance == 0 {
		p.zeroSkipped++
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		result.Metadata = map[string]interface{}{"skip_reason": "zero opening balance"}
		return result, nil
	}

	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}
	asOf, _ := parseDate(record["as_of_date"])

	party, err := p.strategy.ResolveParty(ctx, tenantID, record)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("failed to resolve party: %v", err)),
		}
		return result, nil
	}

	amount := balance
	if amount < 0 {
		amount = -amount
	}
	seed := OpeningBalanceSeed{
		TenantID: tenantID, UserID: userID, Party: party,
		Amount: amount, Currency: currency, AsOf: asOf,
		Ref:    p.strategy.CorrelationRef(record, party),
		Record: record, Options: options,
	}

	if balance > 0 {
		res, perr := p.strategy.SeedObligation(ctx, seed)
		if perr == nil && res != nil && res.Success && res.Action == importDomain.ImportActionCreated {
			p.obligations++
		}
		return res, perr
	}
	res, perr := p.strategy.SeedCredit(ctx, seed)
	if perr == nil && res != nil && res.Success && res.Action == importDomain.ImportActionCreated {
		p.credits++
	}
	return res, perr
}
