package domain

import (
	"maagi/internal/shared/feecalc"
	sharedDomain "maagi/internal/shared/domain"
)

// BillingRole selects which composition an invoice carries within the lease
// billing lifecycle. It is a VALUE on the invoice, not an invoice_type — the
// type stays a simple category (rental/vendor/...). "First Invoice" =
// invoice_type=rental + billing_role=first. See 06.
type BillingRole string

const (
	BillingRoleFirst      BillingRole = "first"
	BillingRoleRecurring  BillingRole = "recurring"
	BillingRoleRenewal    BillingRole = "renewal"
	BillingRolePenalty    BillingRole = "penalty"
	BillingRoleAdjustment BillingRole = "adjustment"
	BillingRoleAdHoc      BillingRole = "ad_hoc"
	// BillingRoleOpeningBalance is the single carried-forward invoice seeded at
	// onboarding for an inherited renter's real outstanding arrears (IF-11 P4).
	// It posts a renter-AR charge like any invoice so the ledger + invoice sides
	// both reflect the arrears and reconciliation opens delta-0; it is not rent
	// MAAGI brokered, so its line is not commission-eligible (no owner/agency
	// legs). Atomic — never folded into a period invoice.
	BillingRoleOpeningBalance BillingRole = "opening_balance"
)

// IsValid reports whether r is a known billing role.
func (r BillingRole) IsValid() bool {
	switch r {
	case BillingRoleFirst, BillingRoleRecurring, BillingRoleRenewal,
		BillingRolePenalty, BillingRoleAdjustment, BillingRoleAdHoc,
		BillingRoleOpeningBalance:
		return true
	default:
		return false
	}
}

// LineKind classifies an invoice line so the UI, tax, commission, and
// allocation logic can key off it. Ported from rental's LineItem.Kind.
type LineKind string

const (
	LineKindRent        LineKind = "rent"
	LineKindDeposit     LineKind = "deposit"
	LineKindPrepaidRent LineKind = "prepaid_rent"
	LineKindKeyMoney    LineKind = "key_money"
	LineKindFee         LineKind = "fee"
	LineKindDiscount    LineKind = "discount"
	LineKindPenalty     LineKind = "penalty"
	LineKindCredit      LineKind = "credit"
	LineKindTax         LineKind = "tax"
	LineKindCommission  LineKind = "commission"
	// LineKindRentWithholding is the part of the rent the renter withholds as an instalment of the
	// owner's tax and pays to the tax authority itself (negative; property tax redesign §6.2). It is
	// rent settled for the owner without cash: it lowers what the renter pays, not the commission base.
	LineKindRentWithholding LineKind = "rent_withholding"
)

// IsValid reports whether k is a known line kind.
func (k LineKind) IsValid() bool {
	switch k {
	case LineKindRent, LineKindDeposit, LineKindPrepaidRent, LineKindKeyMoney, LineKindFee, LineKindDiscount,
		LineKindPenalty, LineKindCredit, LineKindTax, LineKindCommission, LineKindRentWithholding:
		return true
	}
	return false
}

// CalcKind records how a line's amount was derived (its provenance). The set
// grows as the feecalc engine gains calculation kinds; the two shipped-today
// kinds are fixed and percent_of_monthly_rent.
type CalcKind string

const (
	CalcKindFixed                CalcKind = "fixed"
	CalcKindPercentOfMonthlyRent CalcKind = "percent_of_monthly_rent"
	// G5 kinds — see internal/shared/feecalc.
	CalcKindPercentOfBase CalcKind = "percent_of_base"
	CalcKindFixedPerUnit  CalcKind = "fixed_per_unit"
	CalcKindOperatorInput CalcKind = "operator_input"
	// CalcKindFixedPerPrepaidMonth — fixed monthly amount × prepaid months (recurring
	// "charges locatives" collected up front with the advance rent).
	CalcKindFixedPerPrepaidMonth CalcKind = "fixed_per_prepaid_month"
)

// Base names the value a percent_of_base fee applies to (mirrors feecalc.Base).
const (
	BaseMonthlyRent                 = "monthly_rent"
	BaseMonthlyRentTimesLeaseMonths = "monthly_rent_times_lease_months"
	BaseAnnualRent                  = "annual_rent" // monthly_rent × 12
	BaseInvoiceTotal                = "invoice_total"
)

// ComposedLine is the composition/assembly engine's output for one line: the
// amount PLUS why (code, kind, calc provenance, flags). The engine produces
// these from the customization rules; AddComposedItem turns them into invoice
// items so every billing role/lease type/country yields a consistent shape.
type ComposedLine struct {
	Code        string
	Kind        LineKind
	Description string
	Quantity    float64
	UnitPrice   sharedDomain.Money
	TaxRate     float64

	// Provenance (optional — set by feecalc).
	CalcKind CalcKind
	Base     string
	RateBP   int

	DisplayOrder int

	// Flags.
	Taxable            bool
	CommissionEligible bool
	Refundable         bool
	AppliesFirstPeriod bool
}

// FeeSpec is a resolved fee ready to compute: its code/kind, the calc kind and
// its inputs (FixedAmount for fixed, RateBP for percent-of-rent), plus line
// metadata. The composition/assembly engine produces these from the resolved
// fee catalog + rules; ComposeFeeLine turns one into a ComposedLine.
type FeeSpec struct {
	Code        string
	Kind        LineKind
	CalcKind    CalcKind
	Description string
	FixedAmount int64 // minor units (CalcKindFixed / CalcKindFixedPerUnit unit price)
	RateBP      int   // basis points (percent kinds)
	Quantity    float64

	// G5 — percent_of_base inputs.
	Base        string // "" defaults to monthly_rent; else monthly_rent_times_lease_months / invoice_total
	LeaseMonths int    // base = monthly_rent_times_lease_months

	// G5 — operator_input amount (negotiated, e.g. key money).
	OperatorAmount int64

	DisplayOrder int

	Taxable            bool
	CommissionEligible bool
	Refundable         bool
	AppliesFirstPeriod bool
}

// ComposeFeeLine computes a fee's amount via the pure feecalc engine and returns
// a ComposedLine carrying the amount PLUS its provenance (calc kind, base,
// rate). This is what replaces the 0-value fee stub: real amounts, computed
// consistently for any billing role / lease type / country.
func ComposeFeeLine(spec FeeSpec, monthlyRent sharedDomain.Money) (ComposedLine, error) {
	unit, err := feecalc.Calculate(feecalc.Input{
		Kind:           feecalc.Kind(spec.CalcKind),
		Currency:       monthlyRent.Currency,
		FixedAmount:    spec.FixedAmount,
		RateBP:         spec.RateBP,
		MonthlyRent:    monthlyRent.Amount,
		Base:           feecalc.Base(spec.Base),
		LeaseMonths:    spec.LeaseMonths,
		OperatorAmount: spec.OperatorAmount,
	})
	if err != nil {
		return ComposedLine{}, err
	}

	qty := spec.Quantity
	if qty == 0 {
		qty = 1
	}

	// Record the base provenance: percent_of_monthly_rent is implicitly
	// monthly_rent; percent_of_base carries its explicit base (defaulting to
	// monthly_rent when unset).
	base := ""
	switch spec.CalcKind {
	case CalcKindPercentOfMonthlyRent:
		base = BaseMonthlyRent
	case CalcKindPercentOfBase:
		base = spec.Base
		if base == "" {
			base = BaseMonthlyRent
		}
	}

	return ComposedLine{
		Code:               spec.Code,
		Kind:               spec.Kind,
		Description:        spec.Description,
		Quantity:           qty,
		UnitPrice:          unit,
		CalcKind:           spec.CalcKind,
		Base:               base,
		RateBP:             spec.RateBP,
		DisplayOrder:       spec.DisplayOrder,
		Taxable:            spec.Taxable,
		CommissionEligible: spec.CommissionEligible,
		Refundable:         spec.Refundable,
		AppliesFirstPeriod: spec.AppliesFirstPeriod,
	}, nil
}

// AddComposedItem appends a fully-described (composed) line to a draft invoice,
// carrying its code/kind/calc-provenance/flags, and recalculates amounts. Use
// this for composition-engine output; AddItem remains for simple ad-hoc lines.
func (i *Invoice) AddComposedItem(line ComposedLine) error {
	if i.Status != InvoiceStatusDraft {
		return sharedDomain.NewDomainError("invoice_not_editable", "Cannot modify invoice that is not in draft status")
	}

	totalPrice := sharedDomain.Money{
		Amount:   int64(float64(line.UnitPrice.Amount) * line.Quantity),
		Currency: line.UnitPrice.Currency,
	}
	taxAmount := sharedDomain.Money{
		Amount:   int64(float64(totalPrice.Amount) * line.TaxRate / 100),
		Currency: line.UnitPrice.Currency,
	}

	itemType := string(line.Kind)
	if itemType == "" {
		itemType = "general"
	}

	item := InvoiceItem{
		BaseEntity:         sharedDomain.NewBaseEntity(sharedDomain.NewID(), i.TenantID, i.CreatedBy),
		InvoiceID:          i.ID,
		Description:        line.Description,
		Quantity:           line.Quantity,
		ItemType:           itemType,
		UnitPriceNumeric:   line.UnitPrice.Float64(),
		TaxRateNumeric:     line.TaxRate,
		UnitPrice:          line.UnitPrice,
		TotalPrice:         totalPrice,
		TaxAmount:          taxAmount,
		TaxRate:            line.TaxRate,
		Code:               line.Code,
		Kind:               line.Kind,
		DisplayOrder:       line.DisplayOrder,
		CalcKind:           line.CalcKind,
		Base:               line.Base,
		RateBP:             line.RateBP,
		Taxable:            line.Taxable,
		CommissionEligible: line.CommissionEligible,
		Refundable:         line.Refundable,
		AppliesFirstPeriod: line.AppliesFirstPeriod,
	}

	i.Items = append(i.Items, item)
	i.recalculateAmounts()
	i.IncrementVersion()
	return nil
}
