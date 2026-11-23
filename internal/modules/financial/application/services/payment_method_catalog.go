// Package services contains financial application services.
package services

import (
	"context"
	_ "embed"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"gopkg.in/yaml.v3"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// paymentMethodCatalogCacheHits / paymentMethodCatalogCacheMisses are
// package-level (not per-instance) so they survive the many
// NewPaymentMethodCatalog() calls scattered across tests and callers without
// triggering promauto's "duplicate metrics collector registration" panic —
// they're registered exactly once at package init, regardless of how many
// *PaymentMethodCatalog instances exist. No tenant_id label: that would be
// unbounded cardinality for a Prometheus counter; the cache key itself is
// per-tenant (see cacheGet/cacheSet), the metric is just a global rate.
var (
	paymentMethodCatalogCacheHits = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "maagi",
		Subsystem: "financial",
		Name:      "payment_method_catalog_cache_hits_total",
		Help:      "ListForTenant calls served from the in-memory per-tenant resolver cache.",
	})
	paymentMethodCatalogCacheMisses = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "maagi",
		Subsystem: "financial",
		Name:      "payment_method_catalog_cache_misses_total",
		Help:      "ListForTenant calls that resolved fresh (cache miss or expired entry).",
	})
)

// PaymentMethodsYAML holds the embedded catalog YAML at binary compile time.
// The canonical human-readable copy lives at configs/financial/payment-methods.yaml;
// this asset copy is kept in sync and embedded so the binary is self-contained.
//
//go:embed assets/payment-methods.yaml
var paymentMethodsYAML []byte

// RequiredField describes a supplementary data field that must be captured
// when the payment method is used (e.g. bank name and cheque number for
// the "check" method). Phase 1 is descriptive only; Phase 4 will make
// capture driven by this descriptor.
type RequiredField struct {
	Name     string `yaml:"name"     json:"name"`
	Type     string `yaml:"type"     json:"type"`
	Required bool   `yaml:"required" json:"required"`
}

// PaymentMethodDescriptor is the catalog record for a single payment method.
// Codes are stable machine values (snake_case); labels are localised display
// strings. Regions is empty for universal methods and contains
// tenant.Settings.RegulatoryProfile values for regional ones.
type PaymentMethodDescriptor struct {
	Code           string          `yaml:"code"            json:"code"`
	LabelEN        string          `yaml:"label_en"        json:"label_en"`
	LabelFR        string          `yaml:"label_fr"        json:"label_fr"`
	SortOrder      int             `yaml:"sort_order"      json:"sort_order"`
	Regions        []string        `yaml:"regions"         json:"regions"`
	RequiresFields []RequiredField `yaml:"requires_fields" json:"requires_fields"`
	// SettlesAsync indicates that funds are NOT immediately available when the
	// payment is recorded. Async methods (cheque, bank_transfer, bank_deposit)
	// go through a pending_clearance intermediate state before the invoice,
	// ledger, and owner statement are updated.
	//
	// The field uses an inverted name so the Go zero value (false) means
	// synchronous — i.e. any method not explicitly tagged as async is treated
	// as synchronous by default. This means new methods added to the YAML
	// catalog are synchronous unless explicitly opted in.
	SettlesAsync bool `yaml:"settles_async" json:"settles_async"`
}

// IsSynchronous returns true when funds are considered immediately available
// at the moment the payment is recorded (cash, mobile money, card payments).
// Returns false for async methods that require a bank confirmation step
// (cheque, bank transfer, bank deposit).
func (d PaymentMethodDescriptor) IsSynchronous() bool {
	return !d.SettlesAsync
}

// isUniversal returns true when the method has no regional restriction.
func (d PaymentMethodDescriptor) isUniversal() bool {
	return len(d.Regions) == 0
}

// isAvailableFor returns true when the method is available for the given
// regulatoryProfile. A universal method (empty Regions) is always available.
// A regional method requires a non-empty, matching profile.
func (d PaymentMethodDescriptor) isAvailableFor(regulatoryProfile string) bool {
	if d.isUniversal() {
		return true
	}
	if regulatoryProfile == "" {
		// Safe default: regional methods are NOT shown to tenants without a
		// known regulatory profile, to avoid exposing market-specific options.
		return false
	}
	for _, r := range d.Regions {
		if r == regulatoryProfile {
			return true
		}
	}
	return false
}

// catalogYAMLShape is the top-level YAML document shape.
type catalogYAMLShape struct {
	PaymentMethods []PaymentMethodDescriptor `yaml:"payment_methods"`
}

// PaymentMethodPackReader is the narrow L1 port the payment-method resolver
// needs: the country pack's payment-method contributions for a tenant.
// Defined here (not imported from the tenant module) so the financial module
// has zero compile-time dependency on internal/modules/tenant/... — the
// composition root (cmd/api/bootstrap/modules/financial.go) adapts the
// tenant module's CountryPackReader (which already exposes
// GetPaymentMethodsForTenant with this exact signature) to this port. See
// docs/proposals/customizations/01-framework-proposal.md
// §"Payment Method Catalog Phase 2 alignment".
type PaymentMethodPackReader interface {
	GetPaymentMethodsForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error)
}

// PaymentMethodTenantOverrideReader is the narrow L2 port: the tenant's own
// payment-method catalog override (TenantSettings.PaymentMethodCatalog).
// Adapted at the composition root from tenantDomain.TenantRepository so this
// package never imports tenant/domain either.
type PaymentMethodTenantOverrideReader interface {
	GetPaymentMethodOverrides(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error)
}

// defaultPaymentMethodCatalogCacheTTL bounds how long a resolved
// ListForTenant result is served from cache before the resolver ports are
// consulted again. Matches the framework's documented TTL-cache convention
// (proposal §"Payment Method Catalog Phase 2 alignment"); Stage C adds
// explicit invalidation on write (InvalidateCacheForTenant is the seam).
const defaultPaymentMethodCatalogCacheTTL = 5 * time.Minute

// cachedPaymentMethods is one entry in the per-tenant resolver cache.
type cachedPaymentMethods struct {
	result    []PaymentMethodDescriptor
	expiresAt time.Time
}

// PaymentMethodCatalog is the in-memory catalog of all platform-default payment
// methods (L0), extended by Payment Method Catalog Phase 2 Stage B with an
// optional resolver chain: L1 (country pack, via PaymentMethodPackReader) and
// L2 (tenant override, via PaymentMethodTenantOverrideReader). Both ports are
// nil-safe — a catalog built via NewPaymentMethodCatalog() and never wired
// with SetResolverPorts behaves exactly as it did pre-Stage-B (L0 only,
// region-filtered), which is what most callers (tests, the receipt
// assembler, the CSV import processor) still do.
type PaymentMethodCatalog struct {
	// index maps code → descriptor for O(1) lookups.
	index  []PaymentMethodDescriptor
	byCode map[string]PaymentMethodDescriptor

	// Resolver ports (Stage B). See SetResolverPorts.
	packReader      PaymentMethodPackReader
	tenantOverrides PaymentMethodTenantOverrideReader

	// l0 sources the L0 default method set from config.platform_configs (CFG.1c),
	// keyed per region; nil = the code/region-filtered defaults.
	l0 *customizations.PlatformConfigProvider

	cacheMu  sync.Mutex
	cache    map[string]cachedPaymentMethods
	cacheTTL time.Duration
}

// NewPaymentMethodCatalog creates a new catalog loaded from the embedded YAML.
// Returns an error if the YAML is malformed or the catalog contains no methods.
func NewPaymentMethodCatalog() (*PaymentMethodCatalog, error) {
	c := &PaymentMethodCatalog{
		cache:    make(map[string]cachedPaymentMethods),
		cacheTTL: defaultPaymentMethodCatalogCacheTTL,
	}
	if err := c.LoadFromYAML(paymentMethodsYAML); err != nil {
		return nil, fmt.Errorf("payment method catalog: %w", err)
	}
	return c, nil
}

// SetResolverPorts wires the L1 (country pack) and L2 (tenant override) ports
// consulted by ListForTenant to resolve the customizations framework's
// 4-layer chain (L0 platform default -> L1 country pack -> L2 tenant
// override). Called once at bootstrap (cmd/api/bootstrap/modules/financial.go)
// after the tenant module's CountryPackReader + TenantRepository are
// available. Either argument may be nil — a nil port simply contributes
// nothing to the resolve, which is also what happens if this method is never
// called at all.
func (c *PaymentMethodCatalog) SetResolverPorts(pack PaymentMethodPackReader, tenantOverrides PaymentMethodTenantOverrideReader) {
	c.packReader = pack
	c.tenantOverrides = tenantOverrides
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (c *PaymentMethodCatalog) SetL0Provider(p *customizations.PlatformConfigProvider) { c.l0 = p }

// LoadFromYAML parses raw YAML bytes into the catalog. It is public so that
// unit tests can inject arbitrary payloads without touching the embedded file.
// It replaces any previously loaded data on success.
func (c *PaymentMethodCatalog) LoadFromYAML(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("YAML data is empty")
	}

	var shape catalogYAMLShape
	if err := yaml.Unmarshal(data, &shape); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	if len(shape.PaymentMethods) == 0 {
		return fmt.Errorf("catalog contains no payment methods")
	}

	byCode := make(map[string]PaymentMethodDescriptor, len(shape.PaymentMethods))
	for _, d := range shape.PaymentMethods {
		byCode[d.Code] = d
	}

	c.index = shape.PaymentMethods
	c.byCode = byCode
	return nil
}

// Lookup returns the descriptor for the given code and true, or a zero value
// and false if the code is not in the catalog. The lookup is case-sensitive.
//
// Stage B limitation: Lookup consults ONLY the L0 platform-default catalog
// (the embedded YAML) — it does NOT consult L1 (country pack) or L2 (tenant
// override), and so cannot see a tenant's relabeled/disabled entry. This is
// safe today because Stage B intentionally keeps ALL methods in L0 (the
// `regions:` field retirement / L0 slim to the universal set is deferred to
// Stage B1 — see the implementation plan's DEFERRAL note), so every code any
// tenant could ever see via ListForTenant already exists here with its L0
// definition. Callers that need the tenant-resolved view (receipt rendering,
// validation) get away with this because they only need to know the method
// EXISTS and its display label/required fields, not whether a specific
// tenant re-labelled or hid it. Once Stage B1 ships (L0 slimmed) or Stage C
// ships (tenant relabeling), Lookup/IsValid MUST gain tenant/ctx awareness —
// tracked as a follow-up.
func (c *PaymentMethodCatalog) Lookup(code string) (PaymentMethodDescriptor, bool) {
	d, ok := c.byCode[code]
	return d, ok
}

// IsValid returns true when the code is present in the catalog AND the method
// is available for the given regulatoryProfile. A universal method (empty
// Regions) is valid for any profile, including the empty string. A regional
// method requires a matching non-empty profile.
//
// Stage B limitation: same as Lookup — consults only L0 (region-filtered),
// not L1/L2. See the Lookup doc comment for why that's safe under Stage B's
// deferred L0 slim.
func (c *PaymentMethodCatalog) IsValid(code string, regulatoryProfile string) bool {
	d, ok := c.byCode[code]
	if !ok {
		return false
	}
	return d.isAvailableFor(regulatoryProfile)
}

// IsSynchronousMethod returns true when the given payment-method code settles
// synchronously (cash, mobile money, card). Returns true for unknown codes so
// that callers default to the safe synchronous path when the catalog does not
// recognise the method. This method satisfies the
// rental/application/services.PaymentMethodCatalogLookup interface.
//
// Stage B limitation: same as Lookup — consults only L0. See its doc comment.
func (c *PaymentMethodCatalog) IsSynchronousMethod(code string) bool {
	d, ok := c.byCode[code]
	if !ok {
		// Unknown code → treat as synchronous (safe default, preserves existing
		// behaviour for payment methods that pre-date the YAML catalog).
		return true
	}
	return d.IsSynchronous()
}

// ListForTenant returns all descriptors visible to a tenant, resolved through
// the customizations framework's 4-layer chain and sorted ascending by
// SortOrder:
//
//   - L0 platform default — the embedded YAML, filtered to the methods
//     available for regulatoryProfile (the exact Phase 1 filtering logic,
//     preserved so a tenant with no country pack and no L2 override sees a
//     byte-identical response to before Stage B).
//   - L1 country pack — tenant.regulatory_profiles.config.defaults.payment_methods,
//     via PaymentMethodPackReader. Contributes nothing when the port is nil
//     or the tenant has no country / no pack in scope.
//   - L2 tenant override — tenant.organizations.settings.payment_method_catalog,
//     via PaymentMethodTenantOverrideReader. Contributes nothing when the
//     port is nil or the tenant has no override.
//
// Merge is by Code (MergePaymentMethodsByCode): a later layer's entry with
// the same code REPLACES the earlier one in full (including its Enabled
// flag); a new code is APPENDED. An entry whose merged Enabled resolves to
// explicit false is dropped from the result — this is how a later layer
// hides an earlier method.
//
// Results are cached per (tenantID, regulatoryProfile) for cacheTTL so hot
// paths (payment initiation, receipt rendering call sites that go through
// this method indirectly) don't re-run the resolver on every request.
func (c *PaymentMethodCatalog) ListForTenant(ctx context.Context, tenantID sharedDomain.ID, regulatoryProfile string) ([]PaymentMethodDescriptor, error) {
	cacheKey := tenantID.String() + "|" + regulatoryProfile
	if cached, ok := c.cacheGet(cacheKey); ok {
		paymentMethodCatalogCacheHits.Inc()
		return cached, nil
	}
	paymentMethodCatalogCacheMisses.Inc()

	initial := descriptorsToSet(c.regionFiltered(regulatoryProfile))
	// L0 override from config.platform_configs (per region) else the region-filtered
	// defaults — behaviour-neutral when unseeded.
	initial, _ = customizations.ResolveL0(ctx, c.l0, "payments.methods.available", initial)

	merged, err := customizations.Resolve(ctx, customizations.Spec[customizations.PaymentMethodSet]{
		Initial: initial,
		Layers: []customizations.LayerFunc[customizations.PaymentMethodSet]{
			c.l1FromPack(tenantID),
			c.l2FromTenantOverride(tenantID),
		},
		Merge: MergePaymentMethodsByCode,
		Name:  "payments.methods.available",
	})
	if err != nil {
		return nil, fmt.Errorf("payment method catalog: resolve for tenant: %w", err)
	}

	result := setToDescriptors(merged)
	sort.Slice(result, func(i, j int) bool {
		return result[i].SortOrder < result[j].SortOrder
	})

	c.cacheSet(cacheKey, result)
	return result, nil
}

// IsValidForTenant is the tenant-aware counterpart to IsValid. Stage B's
// IsValid consults ONLY the L0 platform-default catalog (see its doc comment
// for why that was safe under Stage B). Stage C breaks that assumption:
// decision #2 lets a tenant add a brand-new method code that exists ONLY at
// L2 (tenant.organizations.settings.payment_method_catalog) — such a code is
// legitimately absent from L0 and IsValid would wrongly reject it.
//
// IsValidForTenant resolves the FULL L0->L1->L2 chain via ListForTenant (so
// it also honours a tenant's explicit disable of an L0/L1 method — a
// disabled code is NOT valid for that tenant) and checks membership by code.
// On a resolve error it falls back to the L0-only IsValid check rather than
// failing validation open or closed unpredictably.
//
// Use this wherever a payment_method value is validated against a SPECIFIC
// tenant's catalog (e.g. CSV import processors). Use IsValid only where no
// tenant is in scope.
func (c *PaymentMethodCatalog) IsValidForTenant(ctx context.Context, code string, tenantID sharedDomain.ID, regulatoryProfile string) bool {
	if strings.TrimSpace(code) == "" {
		return false
	}
	descriptors, err := c.ListForTenant(ctx, tenantID, regulatoryProfile)
	if err != nil {
		return c.IsValid(code, regulatoryProfile)
	}
	for _, d := range descriptors {
		if d.Code == code {
			return true
		}
	}
	return false
}

// ResolveWithProvenance returns the tenant's FULL inherited baseline (L0 +
// L1), INCLUDING methods the tenant has disabled at L2, each tagged with a
// Source describing where it came from. This is the read model for the
// Stage C admin editor (GET /tenants/current/payment-method-catalog) and is
// intentionally distinct from ListForTenant, which drops disabled entries
// and carries no provenance — the shape GET /payments/methods keeps
// unchanged by Stage C.
//
// Provenance rules:
//   - A code present in L0/L1 with NO L2 entry -> "default", Enabled=true
//     (an L0/L1 layer disabling its own entry is not a Stage C concept —
//     Enabled only ever resolves false via an explicit L2 override).
//   - A code present in L0/L1 AND overridden at L2 -> "override"; the L2
//     entry's fields (including Enabled) win in full, matching
//     MergePaymentMethodsByCode's full-record-replace semantics.
//   - A code present ONLY at L2 (not in L0/L1) -> "custom".
//
// Results are sorted ascending by SortOrder, mirroring ListForTenant. Not
// cached — this is an admin-editor read, not a hot path.
func (c *PaymentMethodCatalog) ResolveWithProvenance(ctx context.Context, tenantID sharedDomain.ID, regulatoryProfile string) ([]customizations.PaymentMethodWithProvenance, error) {
	l0 := descriptorsToSet(c.regionFiltered(regulatoryProfile))

	baseline := l0
	if l1Set, err := c.l1FromPack(tenantID)(ctx); err != nil {
		return nil, fmt.Errorf("payment method catalog: resolve L1 for provenance: %w", err)
	} else if l1Set != nil {
		baseline = MergePaymentMethodsByCode(l0, *l1Set)
	}

	var l2Set customizations.PaymentMethodSet
	if set, err := c.l2FromTenantOverride(tenantID)(ctx); err != nil {
		return nil, fmt.Errorf("payment method catalog: resolve L2 for provenance: %w", err)
	} else if set != nil {
		l2Set = *set
	}
	l2ByCode := make(map[string]customizations.PaymentMethodDef, len(l2Set))
	for _, d := range l2Set {
		l2ByCode[d.Code] = d
	}

	result := make([]customizations.PaymentMethodWithProvenance, 0, len(baseline)+len(l2Set))
	seen := make(map[string]bool, len(baseline))
	for _, d := range baseline {
		seen[d.Code] = true
		if ov, ok := l2ByCode[d.Code]; ok {
			result = append(result, defToProvenance(ov, customizations.PaymentMethodSourceOverride))
			continue
		}
		result = append(result, defToProvenance(d, customizations.PaymentMethodSourceDefault))
	}
	for _, ov := range l2Set {
		if seen[ov.Code] {
			continue
		}
		result = append(result, defToProvenance(ov, customizations.PaymentMethodSourceCustom))
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].SortOrder < result[j].SortOrder
	})
	return result, nil
}

// defToProvenance converts a shared PaymentMethodDef (tri-state Enabled) into
// the resolved PaymentMethodWithProvenance wire shape (concrete bool),
// collapsing a nil Enabled to true (no opinion == implicitly enabled, same
// rule setToDescriptors applies for the ListForTenant path).
func defToProvenance(d customizations.PaymentMethodDef, source string) customizations.PaymentMethodWithProvenance {
	enabled := true
	if d.Enabled != nil {
		enabled = *d.Enabled
	}
	return customizations.PaymentMethodWithProvenance{
		Code:           d.Code,
		LabelEN:        d.LabelEN,
		LabelFR:        d.LabelFR,
		SortOrder:      d.SortOrder,
		SettlesAsync:   d.SettlesAsync,
		RequiresFields: d.RequiresFields,
		Enabled:        enabled,
		Source:         source,
	}
}

// regionFiltered returns the L0 platform-default descriptors available for
// regulatoryProfile — the exact filtering ListForTenant used pre-Stage-B
// (isAvailableFor), now used as the resolver's Initial value rather than the
// final answer.
func (c *PaymentMethodCatalog) regionFiltered(regulatoryProfile string) []PaymentMethodDescriptor {
	var result []PaymentMethodDescriptor
	for _, d := range c.index {
		if d.isAvailableFor(regulatoryProfile) {
			result = append(result, d)
		}
	}
	return result
}

// l1FromPack returns a LayerFunc that reads the L1 country-pack payment
// methods. Returns nil + nil error when packReader is unset or contributes
// nothing, telling the generic resolver to skip this layer cleanly.
func (c *PaymentMethodCatalog) l1FromPack(tenantID sharedDomain.ID) customizations.LayerFunc[customizations.PaymentMethodSet] {
	return func(ctx context.Context) (*customizations.PaymentMethodSet, error) {
		if c.packReader == nil {
			return nil, nil
		}
		methods, err := c.packReader.GetPaymentMethodsForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(methods) == 0 {
			return nil, nil
		}
		return &methods, nil
	}
}

// l2FromTenantOverride returns a LayerFunc that reads the tenant's L2
// override. Returns nil + nil error when tenantOverrides is unset or the
// tenant has no override, letting earlier layers stand.
func (c *PaymentMethodCatalog) l2FromTenantOverride(tenantID sharedDomain.ID) customizations.LayerFunc[customizations.PaymentMethodSet] {
	return func(ctx context.Context) (*customizations.PaymentMethodSet, error) {
		if c.tenantOverrides == nil {
			return nil, nil
		}
		overrides, err := c.tenantOverrides.GetPaymentMethodOverrides(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(overrides) == 0 {
			return nil, nil
		}
		return &overrides, nil
	}
}

// ─── Merge function ─────────────────────────────────────────────────────────

// MergePaymentMethodsByCode merges two payment-method sets by Code, mirroring
// tenant/application/resolvers.MergeFeeCatalogByCode:
//   - An entry in override with the same Code as one in base REPLACES it in
//     full (not a field-by-field merge) — the later layer's view of that
//     code is canonical, including its Enabled flag.
//   - An entry in override with a new Code is APPENDED.
//   - Entries in base not present in override are preserved as-is.
//
// Hiding a method: because merge is full-record replacement, a layer that
// wants to hide an earlier method only needs to submit
// {code: "...", enabled: false} — the other zero-valued fields are never
// rendered because setToDescriptors drops disabled entries before mapping to
// the DTO.
//
// Exported so tests (and any future sibling resolver) can exercise the merge
// directly without going through the full Resolve path.
func MergePaymentMethodsByCode(base, override customizations.PaymentMethodSet) customizations.PaymentMethodSet {
	if len(override) == 0 {
		return cloneMethodSet(base)
	}

	baseIdx := make(map[string]int, len(base))
	for i, m := range base {
		baseIdx[m.Code] = i
	}

	result := cloneMethodSet(base)
	for _, ov := range override {
		if i, found := baseIdx[ov.Code]; found {
			result[i] = ov
			continue
		}
		result = append(result, ov)
	}
	return result
}

func cloneMethodSet(in customizations.PaymentMethodSet) customizations.PaymentMethodSet {
	if len(in) == 0 {
		return customizations.PaymentMethodSet{}
	}
	out := make(customizations.PaymentMethodSet, len(in))
	copy(out, in)
	return out
}

// ─── Conversions between the financial descriptor and the shared wire type ──

// descriptorsToSet maps L0 descriptors to the shared customizations type so
// they can seed the resolver's Initial value. Enabled is left nil — L0 never
// explicitly disables a method.
func descriptorsToSet(in []PaymentMethodDescriptor) customizations.PaymentMethodSet {
	out := make(customizations.PaymentMethodSet, len(in))
	for i, d := range in {
		out[i] = customizations.PaymentMethodDef{
			Code:           d.Code,
			LabelEN:        d.LabelEN,
			LabelFR:        d.LabelFR,
			SortOrder:      d.SortOrder,
			SettlesAsync:   d.SettlesAsync,
			RequiresFields: requiredFieldsToShared(d.RequiresFields),
		}
	}
	return out
}

// setToDescriptors maps the resolved shared set back to financial's
// PaymentMethodDescriptor for the DTO boundary, dropping any entry whose
// merged Enabled resolved to explicit false.
func setToDescriptors(in customizations.PaymentMethodSet) []PaymentMethodDescriptor {
	out := make([]PaymentMethodDescriptor, 0, len(in))
	for _, d := range in {
		if d.Enabled != nil && !*d.Enabled {
			continue
		}
		out = append(out, PaymentMethodDescriptor{
			Code:           d.Code,
			LabelEN:        d.LabelEN,
			LabelFR:        d.LabelFR,
			SortOrder:      d.SortOrder,
			SettlesAsync:   d.SettlesAsync,
			RequiresFields: sharedFieldsToRequired(d.RequiresFields),
		})
	}
	return out
}

func requiredFieldsToShared(in []RequiredField) []customizations.PaymentMethodRequiredField {
	if len(in) == 0 {
		return nil
	}
	out := make([]customizations.PaymentMethodRequiredField, len(in))
	for i, f := range in {
		out[i] = customizations.PaymentMethodRequiredField{Name: f.Name, Type: f.Type, Required: f.Required}
	}
	return out
}

func sharedFieldsToRequired(in []customizations.PaymentMethodRequiredField) []RequiredField {
	if len(in) == 0 {
		return nil
	}
	out := make([]RequiredField, len(in))
	for i, f := range in {
		out[i] = RequiredField{Name: f.Name, Type: f.Type, Required: f.Required}
	}
	return out
}

// ─── Cache ───────────────────────────────────────────────────────────────────

// cacheGet returns a defensive copy of the cached result for key, or
// (nil, false) on a miss or expired entry.
func (c *PaymentMethodCatalog) cacheGet(key string) ([]PaymentMethodDescriptor, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if c.cache == nil {
		return nil, false
	}
	entry, ok := c.cache[key]
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	out := make([]PaymentMethodDescriptor, len(entry.result))
	copy(out, entry.result)
	return out, true
}

// cacheSet stores a defensive copy of result under key with the catalog's
// cacheTTL. A catalog constructed as &PaymentMethodCatalog{} (bypassing
// NewPaymentMethodCatalog, as some unit tests do) has cacheTTL == 0, which
// makes every entry expire immediately on the next read — correctness is
// unaffected, caching is just a no-op for those instances.
func (c *PaymentMethodCatalog) cacheSet(key string, result []PaymentMethodDescriptor) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if c.cache == nil {
		c.cache = make(map[string]cachedPaymentMethods)
	}
	stored := make([]PaymentMethodDescriptor, len(result))
	copy(stored, result)
	c.cache[key] = cachedPaymentMethods{result: stored, expiresAt: time.Now().Add(c.cacheTTL)}
}

// InvalidateCacheForTenant drops every cached ListForTenant entry for
// tenantID (across all regulatoryProfile cache keys). Exposed as a seam for
// Stage C: once tenants can write an L2 override, the write path should call
// this (or subscribe to the framework's customizations.cache.invalidate.
// payment_methods convention) so the next read reflects the change instead
// of waiting out cacheTTL.
func (c *PaymentMethodCatalog) InvalidateCacheForTenant(tenantID sharedDomain.ID) {
	prefix := tenantID.String() + "|"
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	for key := range c.cache {
		if strings.HasPrefix(key, prefix) {
			delete(c.cache, key)
		}
	}
}
