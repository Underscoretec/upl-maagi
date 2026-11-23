package services

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/customizations"
)

// CatalogFeeInput is a resolved fee-catalog entry, in a neutral shape so this
// resolver stays free of the tenant module (bootstrap maps
// tenantDomain.CatalogFee → CatalogFeeInput). Mirrors the widened CatalogFee.
type CatalogFeeInput struct {
	Code               string
	DefaultKind        string // calc kind (feecalc/domain.CalcKind)
	DefaultAmount      string // decimal string: minor-unit amount (fixed / fixed_per_unit unit price) OR basis points (percent kinds)
	Currency           string
	Base               string
	DefaultQuantity    float64
	CommissionEligible bool
	Taxable            bool
	Refundable         bool
	DisplayOrder       int
	Translations       map[string]string
	AppliesWhen        json.RawMessage
}

// FeeCompositionContext is the lease/invoice facts fees are composed + gated
// against.
type FeeCompositionContext struct {
	LeaseType         string
	MonthlyRent       int64 // minor units
	LeaseMonths       int
	PrepaidMonths     int    // advance-rent months — quantity for fixed_per_prepaid_month (charges locatives)
	BillingRole       string // "first" | "recurring" | ...
	CompositionChoice string // first_payment_composition_choice
	Locale            string // "fr" | "en"

	// Per-lease (or unsaved-preview) overrides by fee code. QuantityByCode replaces
	// a fee's unit quantity (e.g. stamp-duty page count); AmountByCode replaces its
	// fixed unit amount in minor units and, for an operator_input fee (key money),
	// supplies the negotiated amount that makes the fee compose at all.
	QuantityByCode map[string]float64
	AmountByCode   map[string]int64
}

const defaultFeeDisplayOrder = 300

// ComposeFees turns the resolved fee catalog into the ordered []FeeSpec for an
// invoice, keeping only the fees whose applies_when predicate matches ctx.
// operator_input fees (e.g. key money) carry no catalog amount: they compose
// only when ctx.AmountByCode supplies a positive amount for their code.
func ComposeFees(catalog []CatalogFeeInput, ctx FeeCompositionContext) ([]domain.FeeSpec, error) {
	pctx := customizations.PredicateContext{
		LeaseType:         ctx.LeaseType,
		MonthlyRent:       ctx.MonthlyRent,
		BillingRole:       ctx.BillingRole,
		CompositionChoice: ctx.CompositionChoice,
	}

	var out []domain.FeeSpec
	for _, cf := range catalog {
		// applies_when gate.
		if len(cf.AppliesWhen) > 0 {
			var pred customizations.Predicate
			if err := json.Unmarshal(cf.AppliesWhen, &pred); err != nil {
				return nil, fmt.Errorf("fee %q: invalid applies_when: %w", cf.Code, err)
			}
			if !pred.Matches(pctx) {
				continue
			}
		}

		// operator_input fees have no catalog amount — composed only with a per-lease amount.
		if domain.CalcKind(cf.DefaultKind) == domain.CalcKindOperatorInput {
			amt, ok := ctx.AmountByCode[cf.Code]
			if !ok || amt <= 0 {
				continue
			}
			out = append(out, operatorFeeSpec(cf, ctx, amt))
			continue
		}

		spec, err := feeSpecFromCatalog(cf, ctx)
		if err != nil {
			return nil, err
		}
		applyFeeOverrides(&spec, ctx)
		// A fixed-amount fee whose amount resolves to 0 (e.g. rental charges with no amount entered for
		// this lease) is not billed: no "0" line on the first invoice or the proforma.
		if isFixedAmountKind(spec.CalcKind) && spec.FixedAmount == 0 {
			continue
		}
		out = append(out, spec)
	}
	return out, nil
}

// applyFeeOverrides applies the per-code quantity / amount overrides to a composed spec. Quantity
// applies to the per-unit kinds; amount replaces the fixed unit amount. Percent kinds have no fixed
// amount, so an amount override does not apply to them.
func applyFeeOverrides(spec *domain.FeeSpec, ctx FeeCompositionContext) {
	if q, ok := ctx.QuantityByCode[spec.Code]; ok && q > 0 {
		spec.Quantity = q
	}
	if a, ok := ctx.AmountByCode[spec.Code]; ok && a >= 0 {
		switch spec.CalcKind {
		case domain.CalcKindFixed, domain.CalcKindFixedPerUnit, domain.CalcKindFixedPerPrepaidMonth:
			spec.FixedAmount = a
		}
	}
}

// isFixedAmountKind reports whether a calc kind is priced from a fixed (unit) amount.
func isFixedAmountKind(k domain.CalcKind) bool {
	switch k {
	case domain.CalcKindFixed, domain.CalcKindFixedPerUnit, domain.CalcKindFixedPerPrepaidMonth:
		return true
	}
	return false
}

// operatorFeeSpec builds the spec for an operator_input fee with its negotiated amount.
func operatorFeeSpec(cf CatalogFeeInput, ctx FeeCompositionContext, amount int64) domain.FeeSpec {
	order := cf.DisplayOrder
	if order == 0 {
		order = defaultFeeDisplayOrder
	}
	kind := domain.LineKindFee
	if cf.Code == "key_money" {
		kind = domain.LineKindKeyMoney
	}
	return domain.FeeSpec{
		Code:               cf.Code,
		Kind:               kind,
		CalcKind:           domain.CalcKindOperatorInput,
		Description:        feeLabel(cf, ctx.Locale),
		OperatorAmount:     amount,
		DisplayOrder:       order,
		Taxable:            cf.Taxable,
		CommissionEligible: cf.CommissionEligible,
		Refundable:         cf.Refundable,
		AppliesFirstPeriod: true,
	}
}

func feeSpecFromCatalog(cf CatalogFeeInput, ctx FeeCompositionContext) (domain.FeeSpec, error) {
	amount, err := parseMinorUnits(cf.DefaultAmount)
	if err != nil {
		return domain.FeeSpec{}, fmt.Errorf("fee %q: %w", cf.Code, err)
	}

	order := cf.DisplayOrder
	if order == 0 {
		order = defaultFeeDisplayOrder
	}

	spec := domain.FeeSpec{
		Code:               cf.Code,
		Kind:               domain.LineKindFee,
		CalcKind:           domain.CalcKind(cf.DefaultKind),
		Description:        feeLabel(cf, ctx.Locale),
		DisplayOrder:       order,
		Taxable:            cf.Taxable,
		CommissionEligible: cf.CommissionEligible,
		Refundable:         cf.Refundable,
		AppliesFirstPeriod: true,
	}

	switch domain.CalcKind(cf.DefaultKind) {
	case domain.CalcKindFixed:
		spec.FixedAmount = amount
	case domain.CalcKindPercentOfMonthlyRent:
		spec.RateBP = int(amount) // DefaultAmount holds the bp value
	case domain.CalcKindPercentOfBase:
		spec.RateBP = int(amount)
		spec.Base = cf.Base
		spec.LeaseMonths = ctx.LeaseMonths
	case domain.CalcKindFixedPerUnit:
		spec.FixedAmount = amount // unit price
		qty := cf.DefaultQuantity
		if qty == 0 {
			qty = 1
		}
		spec.Quantity = qty
	case domain.CalcKindFixedPerPrepaidMonth:
		// Recurring monthly charge billed for each prepaid month (charges locatives).
		spec.FixedAmount = amount // per-month unit price
		months := ctx.PrepaidMonths
		if months <= 0 {
			months = 1
		}
		spec.Quantity = float64(months)
	default:
		return domain.FeeSpec{}, fmt.Errorf("fee %q: unsupported calc kind %q", cf.Code, cf.DefaultKind)
	}
	return spec, nil
}

// parseMinorUnits parses a decimal amount string to int64 minor units (or a bp
// value). Accepts integer strings and trailing-zero decimals ("25000.00");
// truncates any fractional minor unit.
func parseMinorUnits(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	return int64(f), nil
}

func feeLabel(cf CatalogFeeInput, locale string) string {
	if locale != "" {
		if v, ok := cf.Translations[locale]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	for _, l := range []string{"fr", "en"} {
		if v, ok := cf.Translations[l]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return cf.Code
}
