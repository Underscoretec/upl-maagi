package domain

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
)

// SequenceResetMode controls when the lease sequence counter resets.
type SequenceResetMode string

const (
	SeqResetYearly  SequenceResetMode = "yearly"
	SeqResetMonthly SequenceResetMode = "monthly"
	SeqResetNever   SequenceResetMode = "never"
)

// LeaseNumberingScheme holds a tenant's lease numbering configuration.
// Schemes are versioned — updating creates a new row and archives the old one.
type LeaseNumberingScheme struct {
	ID            domain.ID         `json:"id"`
	TenantID      domain.ID         `json:"tenant_id"`
	Template      string            `json:"template"`
	Prefix        string            `json:"prefix"`
	SeqResetMode  SequenceResetMode `json:"seq_reset_mode"`
	SeqPadding    int               `json:"seq_padding"`
	EffectiveFrom time.Time         `json:"effective_from"`
	ReplacedAt    *time.Time        `json:"replaced_at,omitempty"`
	CreatedBy     domain.ID         `json:"created_by"`
	CreatedAt     time.Time         `json:"created_at"`
}

// TableName returns the fully-qualified table name for GORM.
func (LeaseNumberingScheme) TableName() string {
	return "tenant.lease_numbering_schemes"
}

// IsActive returns true if this scheme has not been replaced.
func (s *LeaseNumberingScheme) IsActive() bool {
	return s.ReplacedAt == nil
}

// seqTokenRegex matches {SEQ} or {SEQ:N}.
var leftoverTokenRegex = regexp.MustCompile(`\{[A-Z0-9_]+\}`)

var seqTokenRegex = regexp.MustCompile(`\{SEQ(?::(\d+))?\}`)

// Validate checks that the scheme configuration is valid.
func (s *LeaseNumberingScheme) Validate() error {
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
	if s.SeqResetMode != SeqResetYearly && s.SeqResetMode != SeqResetMonthly && s.SeqResetMode != SeqResetNever {
		return fmt.Errorf("seq_reset_mode must be yearly, monthly, or never")
	}

	// Template must contain at least one uniqueness token.
	hasSeq := seqTokenRegex.MatchString(s.Template)
	hasRand := strings.Contains(s.Template, "{RAND}")
	if !hasSeq && !hasRand {
		return fmt.Errorf("template must contain at least one uniqueness token ({SEQ}, {SEQ:N}, or {RAND})")
	}

	// Every token must be one lease numbering fills (single catalog: shared numbering).
	return numbering.ValidateTemplateTokens(numbering.DocumentTypeLease, s.Template)
}

// ScopeKey returns the sequence counter scope key based on the reset mode
// and the current time. This determines when the counter resets.
func (s *LeaseNumberingScheme) ScopeKey(now time.Time) string {
	switch s.SeqResetMode {
	case SeqResetYearly:
		return now.Format("2006")
	case SeqResetMonthly:
		return now.Format("200601")
	case SeqResetNever:
		return "global"
	default:
		return now.Format("2006")
	}
}

// DefaultLeaseNumberingScheme returns the hardcoded default scheme that matches
// the current lease numbering format. This is the fallback when no DB row exists.
func DefaultLeaseNumberingScheme() *LeaseNumberingScheme {
	return &LeaseNumberingScheme{
		Template:     "LSE-{YYYY}{MM}{DD}-{RAND}",
		Prefix:       "LSE",
		SeqResetMode: SeqResetYearly,
		SeqPadding:   4,
	}
}

// --- Sequence Counter ---

// LeaseSequenceCounter tracks the next value for a tenant's lease numbering sequence.
type LeaseSequenceCounter struct {
	TenantID  domain.ID `json:"tenant_id"`
	ScopeKey  string    `json:"scope_key"`
	NextValue int64     `json:"next_value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the fully-qualified table name for GORM.
func (LeaseSequenceCounter) TableName() string {
	return "tenant.lease_sequence_counters"
}

// --- Repository Interface ---

// LeaseNumberingRepository defines persistence operations for numbering schemes and counters.
type LeaseNumberingRepository interface {
	// Scheme CRUD
	GetActiveScheme(ctx context.Context, tenantID domain.ID) (*LeaseNumberingScheme, error)
	SaveScheme(ctx context.Context, scheme *LeaseNumberingScheme) error
	ArchiveScheme(ctx context.Context, schemeID domain.ID) error
	ListSchemeHistory(ctx context.Context, tenantID domain.ID) ([]*LeaseNumberingScheme, error)

	// Sequence counter
	NextSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string) (int64, error)
	SetSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string, value int64) error

	// Collision detection
	FindLeaseNumberConflicts(ctx context.Context, tenantID domain.ID, numbers []string) ([]string, error)
}

// --- Number Generator Interface ---

// LeaseNumberGenerator produces lease numbers according to a scheme.
type LeaseNumberGenerator interface {
	Generate(ctx context.Context, scheme *LeaseNumberingScheme, tenantID domain.ID, propertyCode, unitCode string) (string, error)
}

// LeaseNumberContext carries the context-token values a lease number can use:
// {PROP}/{PROP_CODE} (property code), {UNIT} (unit number), {TENANT_CODE}
// (agency code) and {OWNER_CODE}. Any field may be empty.
type LeaseNumberContext struct {
	PropertyCode string
	UnitCode     string
	TenantCode   string
	OwnerCode    string
}

// LeaseNumberContextResolver is an optional capability of a numbering repository:
// it resolves the agency/property/owner codes for a lease about to be created
// (a zero propertyID yields only the agency code).
type LeaseNumberContextResolver interface {
	ResolveLeaseNumberContext(ctx context.Context, tenantID, propertyID domain.ID) (LeaseNumberContext, error)
}

// ContextualLeaseNumberGenerator is an optional capability of a LeaseNumberGenerator:
// generate with the full token context rather than only property/unit codes.
type ContextualLeaseNumberGenerator interface {
	GenerateWithContext(ctx context.Context, scheme *LeaseNumberingScheme, tenantID domain.ID, nc LeaseNumberContext) (string, error)
}

// --- Template-based Generator Implementation ---

// TemplateLeaseNumberGenerator resolves a template scheme into a lease number.
type TemplateLeaseNumberGenerator struct {
	repo LeaseNumberingRepository
}

// NewTemplateLeaseNumberGenerator creates a new generator backed by the given repository
// for sequence counter access.
func NewTemplateLeaseNumberGenerator(repo LeaseNumberingRepository) *TemplateLeaseNumberGenerator {
	return &TemplateLeaseNumberGenerator{repo: repo}
}

// Generate resolves the template tokens into a lease number string.
func (g *TemplateLeaseNumberGenerator) Generate(
	ctx context.Context,
	scheme *LeaseNumberingScheme,
	tenantID domain.ID,
	propertyCode, unitCode string,
) (string, error) {
	return g.GenerateWithContext(ctx, scheme, tenantID, LeaseNumberContext{PropertyCode: propertyCode, UnitCode: unitCode})
}

// GenerateWithContext resolves the template tokens, including the property,
// unit, agency and owner context tokens, into a lease number string.
func (g *TemplateLeaseNumberGenerator) GenerateWithContext(
	ctx context.Context,
	scheme *LeaseNumberingScheme,
	tenantID domain.ID,
	nc LeaseNumberContext,
) (string, error) {
	if scheme == nil {
		scheme = DefaultLeaseNumberingScheme()
	}

	now := time.Now()
	result := scheme.Template

	// Static tokens — simple string replacement.
	result = strings.ReplaceAll(result, "{PREFIX}", scheme.Prefix)
	result = strings.ReplaceAll(result, "{YYYY}", now.Format("2006"))
	result = strings.ReplaceAll(result, "{YY}", now.Format("06"))
	result = strings.ReplaceAll(result, "{MM}", now.Format("01"))
	result = strings.ReplaceAll(result, "{DD}", now.Format("02"))
	tenantCode := nc.TenantCode
	if tenantCode == "" {
		tenantCode = numbering.DefaultAgencyCode(tenantID)
	}
	result = strings.ReplaceAll(result, "{PROP_CODE}", nc.PropertyCode)
	result = strings.ReplaceAll(result, "{PROP}", nc.PropertyCode)
	result = strings.ReplaceAll(result, "{UNIT}", nc.UnitCode)
	result = strings.ReplaceAll(result, "{TENANT_CODE}", tenantCode)
	result = strings.ReplaceAll(result, "{OWNER_CODE}", nc.OwnerCode)

	// {RAND} — 8-character random hex, no DB dependency.
	if strings.Contains(result, "{RAND}") {
		randomBytes := make([]byte, 4)
		if _, err := rand.Read(randomBytes); err != nil {
			return "", fmt.Errorf("failed to generate random bytes: %w", err)
		}
		result = strings.ReplaceAll(result, "{RAND}", fmt.Sprintf("%08x", randomBytes))
	}

	// {SEQ} and {SEQ:N} — atomic counter from DB.
	if seqTokenRegex.MatchString(result) {
		scopeKey := scheme.ScopeKey(now)
		seqVal, err := g.repo.NextSequenceValue(ctx, tenantID, scopeKey)
		if err != nil {
			return "", fmt.Errorf("failed to get next sequence value: %w", err)
		}

		result = seqTokenRegex.ReplaceAllStringFunc(result, func(token string) string {
			padding := scheme.SeqPadding
			// Check for explicit padding override: {SEQ:N}
			matches := seqTokenRegex.FindStringSubmatch(token)
			if len(matches) > 1 && matches[1] != "" {
				if p, err := strconv.Atoi(matches[1]); err == nil {
					padding = p
				}
			}
			return fmt.Sprintf("%0*d", padding, seqVal)
		})
	}

	// A token left unresolved must never leak into the number as literal text.
	result = leftoverTokenRegex.ReplaceAllString(result, "")

	return result, nil
}

// GenerateDefault produces a lease number using the hardcoded default format.
// This is used as a fallback when no generator or scheme is available.
func GenerateDefaultLeaseNumber() string {
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	return fmt.Sprintf("LSE-%s-%08x", time.Now().Format("20060102"), randomBytes)
}
