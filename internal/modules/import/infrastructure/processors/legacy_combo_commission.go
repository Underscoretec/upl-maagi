package processors

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// commissionCellHelp is the human-readable format hint for a malformed commission cell.
const commissionCellHelp = "must be a percentage (e.g. 10 or pct:10), fixed:<amount>, " +
	"or tiered:<upto>@<pct>;...;*@<pct>"

// Commission calc types as the import understands them (mirrors the financial
// domain's values without importing it — see EngagementCommissionWriter).
const (
	commissionCalcPercentage = "percentage"
	commissionCalcFixed      = "fixed"
	commissionCalcTiered     = "tiered"
)

// CommissionInput is a parsed commission cell (rental_commission_rate /
// tax_commission_rate) expressed in import-module terms — deliberately free of any
// financial-module coupling. The EngagementCommissionWriter adapter translates it
// to a financial commission rule at the module boundary.
type CommissionInput struct {
	CalcType    string                // percentage | fixed | tiered
	RateBP      int                   // basis points when percentage (1000 = 10%)
	AmountMinor int64                 // minor units when fixed
	Currency    string                // currency for a fixed amount
	Tiers       []CommissionTierInput // when tiered
}

// CommissionTierInput is one flat-by-band tier.
type CommissionTierInput struct {
	UpTo   int64 // inclusive upper bound (minor units); 0 = open-ended top band
	RateBP int   // basis points applied within the band
}

// displayRate returns the percentage to stamp on the engagement's CommissionRate for
// display/back-compat, or nil for fixed/tiered (which have no single rate).
func (c *CommissionInput) displayRate() *float64 {
	if c == nil || c.CalcType != commissionCalcPercentage {
		return nil
	}
	r := float64(c.RateBP) / 100.0
	return &r
}

// key identifies the commission a cell describes, so the rows of one engagement
// can be compared ("do all its leases share one rate?").
func (c *CommissionInput) key() string {
	if c == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%d|%d|%s", c.CalcType, c.RateBP, c.AmountMinor, c.Currency)
	for _, t := range c.Tiers {
		fmt.Fprintf(&b, "|%d@%d", t.UpTo, t.RateBP)
	}
	return b.String()
}

// EngagementCommissionWriter authors commission rules during the legacy combo import.
// Consumer-owned port (like EngagementServiceForImport): the concrete adapter — wired
// from bootstrap — writes financial.commission_rules, enlisting in the import's
// whole-job tx, idempotently and best-effort.
//
// The rate in the file belongs to each lease row, so every imported lease gets a
// lease-scope rule. An engagement gets a rule (its default for future leases) only
// when all its rows share one rate.
type EngagementCommissionWriter interface {
	EnsureEngagementCommission(ctx context.Context, engagementID, tenantID, userID domain.ID, input CommissionInput) error
	EnsureLeaseCommission(ctx context.Context, leaseID, tenantID, userID domain.ID, input CommissionInput) error
}

// parseCommissionSpec parses a typed commission cell. Returns nil for an empty or
// unparseable cell (lenient: a malformed cell is treated as absent — the engagement
// then inherits the tenant/owner default).
func parseCommissionSpec(record map[string]string, column, currency string) *CommissionInput {
	return parseCommissionValue(record[column], currency)
}

// parseCommissionValue is the value-based core of parseCommissionSpec, shared with
// validateCommissionCell. Supported syntax:
//
//	10 | pct:10                      -> percentage 10%
//	0  | pct:0                       -> no commission on this engagement (0%)
//	fixed:40000                      -> fixed 40000 (minor units, lease_currency)
//	tiered:500000@5;1000000@3;*@2    -> flat-by-band (<=500000->5%, <=1000000->3%, above->2%)
func parseCommissionValue(value, currency string) *CommissionInput {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return nil
	}
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "fixed:"):
		amt, err := strconv.ParseInt(strings.TrimSpace(raw[len("fixed:"):]), 10, 64)
		if err != nil || amt <= 0 {
			return nil
		}
		return &CommissionInput{CalcType: commissionCalcFixed, AmountMinor: amt, Currency: currency}
	case strings.HasPrefix(lower, "tiered:"):
		tiers := parseCommissionTiers(raw[len("tiered:"):])
		if len(tiers) == 0 {
			return nil
		}
		return &CommissionInput{CalcType: commissionCalcTiered, Tiers: tiers}
	default:
		s := raw
		if strings.HasPrefix(lower, "pct:") {
			s = strings.TrimSpace(raw[len("pct:"):])
		}
		pct, err := strconv.ParseFloat(s, 64)
		if err != nil || pct < 0 {
			return nil
		}
		return &CommissionInput{CalcType: commissionCalcPercentage, RateBP: int(pct*100 + 0.5)}
	}
}

// parseCommissionTiers parses "500000@5;1000000@3;*@2" into ascending bands with one
// open-ended top band (UpTo 0, from "*"). Returns nil on any malformed segment;
// validateTiers enforces ordering + the single open top band.
func parseCommissionTiers(s string) []CommissionTierInput {
	segs := strings.Split(s, ";")
	tiers := make([]CommissionTierInput, 0, len(segs))
	for _, seg := range segs {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		at := strings.IndexByte(seg, '@')
		if at <= 0 || at == len(seg)-1 {
			return nil
		}
		boundStr := strings.TrimSpace(seg[:at])
		rate, err := strconv.ParseFloat(strings.TrimSpace(seg[at+1:]), 64)
		if err != nil || rate <= 0 {
			return nil
		}
		tier := CommissionTierInput{RateBP: int(rate*100 + 0.5)}
		if boundStr != "*" {
			upTo, err := strconv.ParseInt(boundStr, 10, 64)
			if err != nil || upTo <= 0 {
				return nil
			}
			tier.UpTo = upTo
		}
		tiers = append(tiers, tier)
	}
	return tiers
}

// validateTiers mirrors the financial domain's tiered guards (kept local to avoid
// cross-module coupling): ascending bands, exactly one open-ended top band, each
// rate in (0, 100%]. The adapter re-validates via the domain rule before persisting.
func validateTiers(tiers []CommissionTierInput) error {
	if len(tiers) == 0 {
		return fmt.Errorf("a tiered rule requires at least one band")
	}
	var prevUpTo int64
	open := 0
	for i, t := range tiers {
		if t.RateBP <= 0 || t.RateBP > 10000 {
			return fmt.Errorf("each tiered band requires a rate between 0 and 100%%")
		}
		if t.UpTo <= 0 {
			open++
			if i != len(tiers)-1 {
				return fmt.Errorf("the open-ended tiered band must be last")
			}
			continue
		}
		if t.UpTo <= prevUpTo {
			return fmt.Errorf("tiered band upper bounds must strictly ascend")
		}
		prevUpTo = t.UpTo
	}
	if open != 1 {
		return fmt.Errorf("a tiered rule needs exactly one open-ended top band")
	}
	return nil
}

// validateCommissionCell returns a ValidationError when a non-empty commission cell
// is malformed (bad format, out-of-range percentage, or tiers that fail validateTiers).
// Empty is valid — the engagement inherits the tenant/owner default.
func validateCommissionCell(column, value string) *importDomain.ValidationError {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	spec := parseCommissionValue(value, "XOF")
	if spec == nil {
		return &importDomain.ValidationError{Column: column, Value: value, Message: column + " " + commissionCellHelp}
	}
	switch spec.CalcType {
	case commissionCalcPercentage:
		if spec.RateBP > 10000 {
			return &importDomain.ValidationError{Column: column, Value: value, Message: column + " percentage cannot exceed 100%"}
		}
	case commissionCalcTiered:
		if err := validateTiers(spec.Tiers); err != nil {
			return &importDomain.ValidationError{Column: column, Value: value, Message: column + " invalid: " + err.Error()}
		}
	}
	return nil
}

// noteEngagementCommission records a row's commission cell against its engagement.
// The engagement's rule is decided once the whole file is read (see
// authorUniformEngagementCommissions). A blank cell (nil) means the lease inherits
// the engagement default, so it doesn't make the engagement "mixed".
func (p *LegacyComboImportProcessor) noteEngagementCommission(engagementID domain.ID, input *CommissionInput) {
	if input == nil {
		return
	}
	p.cacheMutex.Lock()
	defer p.cacheMutex.Unlock()
	if p.engagementCommissions == nil {
		p.engagementCommissions = make(map[domain.ID][]CommissionInput)
	}
	p.engagementCommissions[engagementID] = append(p.engagementCommissions[engagementID], *input)
}

// authorLeaseCommission persists a lease row's commission cell as a lease-scope rule
// (best-effort + idempotent in the adapter). A nil input or nil writer is a no-op.
func (p *LegacyComboImportProcessor) authorLeaseCommission(
	ctx context.Context,
	leaseID, tenantID, userID domain.ID,
	input *CommissionInput,
) {
	if input == nil || p.commissionWriter == nil {
		return
	}
	if err := p.commissionWriter.EnsureLeaseCommission(ctx, leaseID, tenantID, userID, *input); err != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to author commission for lease %s: %v\n", leaseID, err)
	}
}

// authorUniformEngagementCommissions runs once the whole file is read. An engagement
// whose rows all carry the same commission gets that as its rule, the default for
// leases created later under it. One whose rows differ gets none: there is no single
// default to infer, so it is reported for an operator to set on the engagement page.
// Returns the engagements left without a default.
func (p *LegacyComboImportProcessor) authorUniformEngagementCommissions(ctx context.Context, tenantID, userID domain.ID) []domain.ID {
	p.cacheMutex.Lock()
	byEngagement := p.engagementCommissions
	p.engagementCommissions = make(map[domain.ID][]CommissionInput)
	p.cacheMutex.Unlock()

	var mixed []domain.ID
	for engagementID, inputs := range byEngagement {
		if len(inputs) == 0 {
			continue
		}
		first := inputs[0]
		uniform := true
		for i := range inputs[1:] {
			if inputs[i+1].key() != first.key() {
				uniform = false
				break
			}
		}
		if !uniform {
			mixed = append(mixed, engagementID)
			continue
		}
		if p.commissionWriter == nil {
			continue
		}
		if err := p.commissionWriter.EnsureEngagementCommission(ctx, engagementID, tenantID, userID, first); err != nil {
			fmt.Printf("[LegacyComboImport] Warning: failed to author commission for engagement %s: %v\n", engagementID, err)
		}
	}
	sort.Slice(mixed, func(i, j int) bool { return mixed[i].String() < mixed[j].String() })
	return mixed
}
