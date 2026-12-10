package numbering

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"maagi/internal/shared/domain"
)

// Token names (bare, without braces). The catalog below is the SINGLE source of
// truth for which tokens each document type may use: scheme validation, the
// settings API (available_tokens) and the preview all read it.
const (
	TokenPrefix     = "PREFIX"
	TokenYYYY       = "YYYY"
	TokenYY         = "YY"
	TokenMM         = "MM"
	TokenDD         = "DD"
	TokenSeq        = "SEQ" // also {SEQ:N}
	TokenRand       = "RAND"
	TokenRenterCode = "RENTER_CODE"
	TokenClientCode = "CLIENT_CODE"
	TokenTenantCode = "TENANT_CODE"
	TokenOwnerCode  = "OWNER_CODE"
	TokenLeaseCode  = "LEASE_CODE"
	TokenPropCode   = "PROP_CODE"
	TokenProp       = "PROP" // legacy alias of PROP_CODE (lease numbering)
	TokenUnit       = "UNIT"
)

// CodeTokenNotAvailable is the stable error code returned to clients when a
// template uses a token that is not available for its document type.
const CodeTokenNotAvailable = "NUMBERING_TOKEN_NOT_AVAILABLE"

// baseTokens are available to every document type.
var baseTokens = []string{TokenPrefix, TokenYYYY, TokenYY, TokenMM, TokenDD, TokenSeq, TokenRand}

// contextTokens lists, per document type, the context tokens a generator fills.
var contextTokens = map[DocumentType][]string{
	DocumentTypeInvoice:        {TokenRenterCode, TokenClientCode, TokenTenantCode, TokenLeaseCode, TokenPropCode, TokenOwnerCode},
	DocumentTypeStatement:      {TokenRenterCode, TokenClientCode, TokenTenantCode, TokenLeaseCode, TokenPropCode, TokenOwnerCode},
	DocumentTypeReceipt:        {TokenRenterCode, TokenClientCode, TokenTenantCode, TokenLeaseCode, TokenPropCode, TokenOwnerCode},
	DocumentTypeOwnerStatement: {TokenOwnerCode, TokenTenantCode},
	DocumentTypeEngagement:     {TokenTenantCode, TokenPropCode, TokenOwnerCode},
	DocumentTypeLease:          {TokenProp, TokenPropCode, TokenUnit, TokenTenantCode, TokenOwnerCode},
}

// TokenInfo describes one token as exposed to the settings UI.
type TokenInfo struct {
	Token     string   `json:"token"`
	Context   bool     `json:"context"`    // false = base token (date/prefix/sequence)
	AppliesTo []string `json:"applies_to"` // every document type that supports it
}

// AvailableTokens returns the tokens usable in a template of the given type,
// base tokens first, each annotated with every document type that supports it.
func AvailableTokens(dt DocumentType) []TokenInfo {
	out := make([]TokenInfo, 0, len(baseTokens)+len(contextTokens[dt]))
	for _, t := range baseTokens {
		out = append(out, TokenInfo{Token: t, AppliesTo: allDocumentTypes()})
	}
	for _, t := range contextTokens[dt] {
		out = append(out, TokenInfo{Token: t, Context: true, AppliesTo: documentTypesWithToken(t)})
	}
	return out
}

func allDocumentTypes() []string {
	out := make([]string, 0, len(managedDocumentTypes))
	for dt := range managedDocumentTypes {
		out = append(out, string(dt))
	}
	sort.Strings(out)
	return out
}

func documentTypesWithToken(token string) []string {
	var out []string
	for dt, toks := range contextTokens {
		for _, t := range toks {
			if t == token {
				out = append(out, string(dt))
			}
		}
	}
	sort.Strings(out)
	return out
}

// IsTokenAvailable reports whether token (bare name) may be used for dt.
func IsTokenAvailable(dt DocumentType, token string) bool {
	for _, t := range baseTokens {
		if t == token {
			return true
		}
	}
	for _, t := range contextTokens[dt] {
		if t == token {
			return true
		}
	}
	return false
}

// TokenNotAvailableError is returned by validation when a template references a
// token the document type does not provide.
type TokenNotAvailableError struct {
	Token        string
	DocumentType DocumentType
}

func (e *TokenNotAvailableError) Error() string {
	return fmt.Sprintf("token {%s} is not available for document type %s", e.Token, e.DocumentType)
}

// Code is the stable, client-translatable error code.
func (e *TokenNotAvailableError) Code() string { return CodeTokenNotAvailable }

var templateTokenRegex = regexp.MustCompile(`\{([A-Z0-9_]+)(?::\d+)?\}`)

// ValidateTemplateTokens rejects the first token in template that is not
// available for dt.
func ValidateTemplateTokens(dt DocumentType, template string) error {
	for _, m := range templateTokenRegex.FindAllStringSubmatch(template, -1) {
		if !IsTokenAvailable(dt, m[1]) {
			return &TokenNotAvailableError{Token: m[1], DocumentType: dt}
		}
	}
	return nil
}

// --- Agency code ({TENANT_CODE}) ---

// CodeAgencyShortCodeInvalid is the error code for a malformed agency short code.
const CodeAgencyShortCodeInvalid = "AGENCY_SHORT_CODE_INVALID"

const agencyCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no I, O, 0, 1

var agencyShortCodeRegex = regexp.MustCompile(`^[A-Z0-9](?:[A-Z0-9-]{0,8}[A-Z0-9])?$`)

// NormalizeAgencyShortCode trims and upper-cases a candidate short code.
func NormalizeAgencyShortCode(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// ValidateAgencyShortCode checks a (normalized) short code: 2-10 characters,
// A-Z 0-9 and "-", not starting or ending with "-".
func ValidateAgencyShortCode(s string) bool {
	return len(s) >= 2 && len(s) <= 10 && agencyShortCodeRegex.MatchString(s)
}

// DefaultAgencyCode derives a stable 5-character agency code from the tenant id.
// Used when the agency has not set company_info.short_code. Deterministic: no
// time or randomness, so the same tenant always gets the same code.
func DefaultAgencyCode(tenantID domain.ID) string {
	sum := sha256.Sum256([]byte(tenantID.String()))
	b := make([]byte, 5)
	for i := range b {
		b[i] = agencyCodeAlphabet[int(sum[i])%len(agencyCodeAlphabet)]
	}
	return string(b)
}
