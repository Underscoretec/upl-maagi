// Package numbering provides tenant-configurable, document-type-keyed numbering
// schemes (invoice, and later receipt/disbursement/…). It generalizes the
// lease-numbering mechanism (rental/domain/lease_numbering.go): a versioned
// template scheme per (tenant, document_type), atomic per-scope sequence
// counters, and a token-rendering generator. See
// docs/proposals/customizations/01-framework-proposal.md ("Numérotation") and
// docs/proposals/agency/financial/invoice/08-legacy-invoice-import.md §6.3.
package numbering

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// DocumentType identifies which kind of document a numbering scheme applies to.
// The consolidated table is keyed by this, so a single Settings page + one
// mechanism serves every document type.
type DocumentType string

const (
	DocumentTypeInvoice DocumentType = "invoice"
	// DocumentTypeStatement is the renter's avis d'échéance / account statement —
	// an official numbered document sent to the renter (current charge + carried
	// arrears = total to pay now). Distinct from the invoice number so a renter
	// never sees the same number carry two different totals; see
	// docs/proposals/agency/financial/invoice/22-invoice-payment-arrears-model.md §6.
	DocumentTypeStatement DocumentType = "renter_statement"
	// DocumentTypeReceipt is the numbered payment receipt issued when a payment
	// reaches `completed` (financial.receipts, see receipt_issuer.go). Distinct
	// prefix ("REC") from both the invoice and the statement numbers so a
	// receipt is never mistaken for either.
	DocumentTypeReceipt DocumentType = "receipt"
	// DocumentTypeLease is the lease agreement number. Consolidation Phase 0
	// absorbed lease numbering into this framework: the rental lease-numbering
	// repository now reads/writes tenant.numbering_schemes / _sequence_counters
	// (document_type='lease'), so lease creation and /numbering/lease share this
	// one store. The legacy tenant.lease_numbering_schemes tables are retired.
	DocumentTypeLease DocumentType = "lease"
	// DocumentTypeOwnerStatement is the property owner's financial statement
	// (rental income, expenses, commission, net payable) — GAP A. Formerly
	// numbered by a module-local generateStatementNumber (owner/domain/financial.go)
	// using a timestamp + random suffix, so it was neither gap-free nor
	// tenant-configurable. Migrated onto this shared framework, mirroring the
	// renter avis (DocumentTypeStatement): same consolidated table, same
	// Settings page, same gap-free {SEQ} reservation discipline.
	DocumentTypeOwnerStatement DocumentType = "owner_statement"
	// DocumentTypeEngagement is the agency's reference for a property engagement
	// (management mandate), e.g. ENG-0248. One continuous sequence per agency.
	DocumentTypeEngagement DocumentType = "engagement"
	// Future: DocumentTypeDisbursement, DocumentTypeContract…
)

// managedDocumentTypes are the document types whose creation is actually wired
// to this consolidated numbering system, and therefore exposed by the generic
// settings API. Accepting a type not in this set would let a caller configure a
// scheme that nothing consumes.
var managedDocumentTypes = map[DocumentType]bool{
	DocumentTypeInvoice:        true,
	DocumentTypeStatement:      true,
	DocumentTypeReceipt:        true,
	DocumentTypeLease:          true,
	DocumentTypeOwnerStatement: true,
	DocumentTypeEngagement:     true,
}

// IsManagedDocumentType reports whether dt is served by this numbering system.
func IsManagedDocumentType(dt DocumentType) bool {
	return managedDocumentTypes[dt]
}

// ResetMode controls when the sequence counter resets.
type ResetMode string

const (
	ResetYearly  ResetMode = "yearly"
	ResetMonthly ResetMode = "monthly"
	ResetNever   ResetMode = "never"
)

// NumberingScheme holds a tenant's numbering configuration for one document type.
// Schemes are versioned — updating creates a new row and archives the old one
// (active = ReplacedAt IS NULL).
type NumberingScheme struct {
	ID            domain.ID    `json:"id"`
	TenantID      domain.ID    `json:"tenant_id"`
	DocumentType  DocumentType `json:"document_type"`
	Template      string       `json:"template"`
	Prefix        string       `json:"prefix"`
	SeqResetMode  ResetMode    `json:"seq_reset_mode"`
	SeqPadding    int          `json:"seq_padding"`
	Confirmed     bool         `json:"confirmed"`
	EffectiveFrom time.Time    `json:"effective_from"`
	ReplacedAt    *time.Time   `json:"replaced_at,omitempty"`
	CreatedBy     domain.ID    `json:"created_by"`
	CreatedAt     time.Time    `json:"created_at"`
}

// TableName returns the fully-qualified table name for GORM.
func (NumberingScheme) TableName() string {
	return "tenant.numbering_schemes"
}

// IsActive returns true if this scheme has not been replaced.
func (s *NumberingScheme) IsActive() bool {
	return s.ReplacedAt == nil
}

// seqTokenRegex matches {SEQ} or {SEQ:N}.
var seqTokenRegex = regexp.MustCompile(`\{SEQ(?::(\d+))?\}`)

// leftoverTokenRegex matches any remaining {UPPER_SNAKE} token after all known
// substitutions — used to strip unresolved context tokens (e.g. {RENTER_CODE}
// when no code was supplied) so a literal "{...}" never leaks into a number.
var leftoverTokenRegex = regexp.MustCompile(`\{[A-Z0-9_]+\}`)

// Validate checks that the scheme configuration is valid.
func (s *NumberingScheme) Validate() error {
	if s.DocumentType == "" {
		return fmt.Errorf("document_type is required")
	}
	if s.Template == "" {
		return fmt.Errorf("template is required")
	}
	if len(s.Template) > 200 {
		return fmt.Errorf("template must be at most 200 characters")
	}
	if len(s.Prefix) > 20 {
		return fmt.Errorf("prefix must be at most 20 characters")
	}
	if s.SeqPadding < 1 || s.SeqPadding > 10 {
		return fmt.Errorf("seq_padding must be between 1 and 10")
	}
	if s.SeqResetMode != ResetYearly && s.SeqResetMode != ResetMonthly && s.SeqResetMode != ResetNever {
		return fmt.Errorf("seq_reset_mode must be yearly, monthly, or never")
	}

	// Template must contain at least one uniqueness token, otherwise every
	// generated number would collide.
	hasSeq := seqTokenRegex.MatchString(s.Template)
	hasRand := strings.Contains(s.Template, "{RAND}")
	if !hasSeq && !hasRand {
		return fmt.Errorf("template must contain at least one uniqueness token ({SEQ}, {SEQ:N}, or {RAND})")
	}

	// Every token must be one the document type actually fills.
	return ValidateTemplateTokens(s.DocumentType, s.Template)
}

// ScopeKey returns the sequence-counter scope key for the given time, based on
// the reset mode. This determines when the counter resets.
func (s *NumberingScheme) ScopeKey(now time.Time) string {
	switch s.SeqResetMode {
	case ResetYearly:
		return now.Format("2006")
	case ResetMonthly:
		return now.Format("200601")
	case ResetNever:
		return "global"
	default:
		return now.Format("2006")
	}
}

// DefaultScheme returns the built-in default scheme for a document type, used as
// the fallback when a tenant has no configured scheme yet.
func DefaultScheme(docType DocumentType) *NumberingScheme {
	switch docType {
	case DocumentTypeInvoice:
		// Entity-aware, but a SINGLE continuous per-year sequence (not per-renter
		// reset) — the renter code makes the number readable while the sequence
		// stays continuous/gapless, which is what tax/accounting best practice
		// wants for a legal invoice number. Per-renter-per-month numbering with a
		// regeneration counter belongs to the PDF document name, not this number.
		return &NumberingScheme{
			DocumentType: DocumentTypeInvoice,
			Template:     "INV-{RENTER_CODE}-{YYYY}-{SEQ}",
			Prefix:       "INV",
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	case DocumentTypeStatement:
		// The avis d'échéance is an official numbered document. Entity-aware so the
		// number is readable, with a SINGLE continuous per-year sequence (not
		// per-renter reset) — gapless-per-year is the same best practice the invoice
		// default documents. Distinct "AV" prefix so it reads unmistakably as an
		// account statement, never a second version of the invoice.
		return &NumberingScheme{
			DocumentType: DocumentTypeStatement,
			Template:     "AV-{RENTER_CODE}-{YYYY}-{SEQ}",
			Prefix:       "AV",
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	case DocumentTypeReceipt:
		// The payment receipt is an official numbered document, entity-aware
		// (readable) with a SINGLE continuous per-year sequence — same
		// gapless-per-year best practice as invoice/statement. Distinct "REC"
		// prefix so it never reads as an invoice or a statement number.
		return &NumberingScheme{
			DocumentType: DocumentTypeReceipt,
			Template:     "REC-{RENTER_CODE}-{YYYY}-{SEQ}",
			Prefix:       "REC",
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	case DocumentTypeOwnerStatement:
		// The owner statement is an official numbered document sent to the
		// property owner — GAP A. Entity-aware ({OWNER_CODE}, e.g. "P-XXXXX",
		// matching owner.Owner.OwnerCode) so the number stays readable, with a
		// SINGLE continuous per-year sequence (not per-owner reset) — the same
		// gapless-per-year best practice as invoice/statement/receipt. Keeps the
		// familiar "STMT" prefix the legacy module-local generator used, so
		// existing numbers stay recognizable even though new ones are now
		// gap-free and tenant-configurable.
		return &NumberingScheme{
			DocumentType: DocumentTypeOwnerStatement,
			Template:     "STMT-{OWNER_CODE}-{YYYY}-{SEQ}",
			Prefix:       "STMT",
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	case DocumentTypeLease:
		// Byte-for-byte the legacy rentalDomain.DefaultLeaseNumberingScheme so the
		// absorbed lease numbering generates identical numbers (date + random hex,
		// no sequence counter in the default) — the behaviour-parity guarantee for
		// consolidation Phase 0.
		return &NumberingScheme{
			DocumentType: DocumentTypeLease,
			Template:     "LSE-{YYYY}{MM}{DD}-{RAND}",
			Prefix:       "LSE",
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	case DocumentTypeEngagement:
		// A mandate is referred to for years, so one sequence that never resets.
		return &NumberingScheme{
			DocumentType: DocumentTypeEngagement,
			Template:     "ENG-{SEQ}",
			Prefix:       "ENG",
			SeqResetMode: ResetNever,
			SeqPadding:   4,
		}
	default:
		return &NumberingScheme{
			DocumentType: docType,
			Template:     "{PREFIX}-{YYYY}-{SEQ}",
			Prefix:       strings.ToUpper(string(docType)),
			SeqResetMode: ResetYearly,
			SeqPadding:   4,
		}
	}
}

// --- Sequence Counter ---

// SequenceCounter tracks the next value for a (tenant, document_type, scope) triple.
type SequenceCounter struct {
	TenantID     domain.ID    `json:"tenant_id"`
	DocumentType DocumentType `json:"document_type"`
	ScopeKey     string       `json:"scope_key"`
	NextValue    int64        `json:"next_value"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// TableName returns the fully-qualified table name for GORM.
func (SequenceCounter) TableName() string {
	return "tenant.numbering_sequence_counters"
}

// --- Repository Interface ---

// Repository defines persistence for numbering schemes and their counters.
type Repository interface {
	GetActiveScheme(ctx context.Context, tenantID domain.ID, docType DocumentType) (*NumberingScheme, error)
	SaveScheme(ctx context.Context, scheme *NumberingScheme) error
	ArchiveScheme(ctx context.Context, schemeID domain.ID) error
	ListSchemeHistory(ctx context.Context, tenantID domain.ID, docType DocumentType) ([]*NumberingScheme, error)
	SetConfirmed(ctx context.Context, tenantID domain.ID, docType DocumentType, confirmed bool) error

	// NextSequenceValue atomically reserves and returns the next sequence value
	// for the (tenant, document_type, scope) triple.
	NextSequenceValue(ctx context.Context, tenantID domain.ID, docType DocumentType, scopeKey string) (int64, error)
	// SetSequenceValue sets the next sequence value explicitly (e.g. a starting number).
	SetSequenceValue(ctx context.Context, tenantID domain.ID, docType DocumentType, scopeKey string, value int64) error
}

// SequenceReserver is the minimal counter-reservation capability the
// TemplateGenerator needs to render a {SEQ} token. Both the GORM Repository and
// the pgx-backed PgxRepository satisfy it, so the SAME pure TemplateGenerator
// formats numbers regardless of the driver reserving the counter — no formatting
// is duplicated per driver. It is a subset of Repository (which embeds
// NextSequenceValue), so every existing Repository value still satisfies it.
type SequenceReserver interface {
	// NextSequenceValue atomically reserves and returns the next sequence value
	// for the (tenant, document_type, scope) triple, in the caller's ambient
	// transaction (gap-free ⇔ reserved in the same tx that persists the row).
	NextSequenceValue(ctx context.Context, tenantID domain.ID, docType DocumentType, scopeKey string) (int64, error)
}

// SchemeReader is the minimal active-scheme read capability. Both the GORM
// Repository and the pgx-backed PgxRepository satisfy it, so a future pgx
// unit-of-work can read the active scheme on the SAME tx it reserves the counter
// and persists the numbered row.
type SchemeReader interface {
	// GetActiveScheme returns the active scheme for (tenant, document_type), or
	// (nil, nil) when none is configured (caller falls back to DefaultScheme).
	GetActiveScheme(ctx context.Context, tenantID domain.ID, docType DocumentType) (*NumberingScheme, error)
}

// --- Generator ---

// Generator produces a document number from a scheme.
type Generator interface {
	// Generate renders scheme.Template into a number. extraTokens supplies
	// context-specific replacements (e.g. {LEASE_CODE}, {OWNER_CODE}); keys are
	// the bare token names WITHOUT braces.
	Generate(ctx context.Context, scheme *NumberingScheme, tenantID domain.ID, extraTokens map[string]string) (string, error)
}

// TemplateGenerator renders a scheme's template into a number, reserving the
// sequence value atomically through a SequenceReserver.
type TemplateGenerator struct {
	repo SequenceReserver
}

// NewTemplateGenerator creates a generator backed by repo for counter access.
// repo need only reserve counters (SequenceReserver): both the GORM Repository
// and the pgx-backed PgxRepository satisfy it, so the same generator serves both
// drivers without duplicating the template formatting.
func NewTemplateGenerator(repo SequenceReserver) *TemplateGenerator {
	return &TemplateGenerator{repo: repo}
}

// Generate resolves the template tokens into a document number.
func (g *TemplateGenerator) Generate(
	ctx context.Context,
	scheme *NumberingScheme,
	tenantID domain.ID,
	extraTokens map[string]string,
) (string, error) {
	if scheme == nil {
		return "", fmt.Errorf("numbering scheme is required")
	}

	now := time.Now()
	result := scheme.Template

	// Static date/prefix tokens.
	result = strings.ReplaceAll(result, "{PREFIX}", scheme.Prefix)
	result = strings.ReplaceAll(result, "{YYYY}", now.Format("2006"))
	result = strings.ReplaceAll(result, "{YY}", now.Format("06"))
	result = strings.ReplaceAll(result, "{MM}", now.Format("01"))
	result = strings.ReplaceAll(result, "{DD}", now.Format("02"))

	// Context-specific tokens (e.g. {LEASE_CODE}, {OWNER_CODE}, {TENANT_CODE}).
	for k, v := range extraTokens {
		result = strings.ReplaceAll(result, "{"+k+"}", v)
	}

	// {RAND} — 8-char random hex, no DB dependency.
	if strings.Contains(result, "{RAND}") {
		randomBytes := make([]byte, 4)
		if _, err := rand.Read(randomBytes); err != nil {
			return "", fmt.Errorf("failed to generate random bytes: %w", err)
		}
		result = strings.ReplaceAll(result, "{RAND}", fmt.Sprintf("%08x", randomBytes))
	}

	// {SEQ} / {SEQ:N} — atomic counter. Reserved once; all SEQ tokens in the
	// template share the same value.
	if seqTokenRegex.MatchString(result) {
		scopeKey := scheme.ScopeKey(now)
		seqVal, err := g.repo.NextSequenceValue(ctx, tenantID, scheme.DocumentType, scopeKey)
		if err != nil {
			return "", fmt.Errorf("failed to reserve next sequence value: %w", err)
		}
		result = seqTokenRegex.ReplaceAllStringFunc(result, func(token string) string {
			padding := scheme.SeqPadding
			if m := seqTokenRegex.FindStringSubmatch(token); len(m) > 1 && m[1] != "" {
				if p, err := strconv.Atoi(m[1]); err == nil {
					padding = p
				}
			}
			return fmt.Sprintf("%0*d", padding, seqVal)
		})
	}

	// Strip any unresolved context token (e.g. {RENTER_CODE} with no code
	// supplied) so no literal "{...}" ever appears in a generated number.
	result = leftoverTokenRegex.ReplaceAllString(result, "")

	return result, nil
}
