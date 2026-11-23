package modules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// approvalModeKey is the agency-owner approval policy knob.
const approvalModeKey = "approvals.lease_terms.mode"

// Approval diff sections, in display order.
const (
	diffSectionFirstPayment = "first_payment" // the proforma / first-invoice lines
	diffSectionEachPeriod   = "each_period"   // rent and recurring charges
	diffSectionCommission   = "commission"    // agency commission
)

// approvalDiffLine is one difference between the default and the proposed terms (minor units).
type approvalDiffLine struct {
	Section  string `json:"section"`
	Code     string `json:"code"`
	Label    string `json:"label"`
	Default  *int64 `json:"default"`
	Proposed *int64 `json:"proposed"`
	Detail   string `json:"detail,omitempty"`
}

// commissionOverrideReader reports a lease-scope commission rule (an override of the agency default).
type commissionOverrideReader interface {
	LeaseCommissionOverride(ctx context.Context, tenantID, leaseID sharedDomain.ID) (string, bool, error)
}

// proformaApprovalEvaluator implements rentalServices.ProformaApprovalEvaluator. It composes the lease's
// terms twice with the first-invoice engine — from the agency defaults and as proposed — and requires
// approval when the two differ in any way (approvals.lease_terms.mode = any_change). There is no
// per-line rule: the line diff only shows the approver what changed.
type proformaApprovalEvaluator struct {
	registry   *bootstrap.ServiceRegistry
	previewer  financialServices.FirstInvoicePreviewer // tests; else looked up in the registry
	leases     leaseByIDReader
	units      unitByIDReader
	configSnap configSnapshotReader
	commission commissionOverrideReader
}

// unitByIDReader reads a unit (its listing rent is the default rent).
type unitByIDReader interface {
	FindByID(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Unit, error)
}

var _ rentalServices.ProformaApprovalEvaluator = (*proformaApprovalEvaluator)(nil)

func (e *proformaApprovalEvaluator) resolvePreviewer() (financialServices.FirstInvoicePreviewer, error) {
	if e.previewer != nil {
		return e.previewer, nil
	}
	if e.registry != nil {
		if p, ok := bootstrap.GetTyped[financialServices.FirstInvoicePreviewer](e.registry, financialServices.FirstInvoicePreviewerName); ok {
			return p, nil
		}
	}
	return nil, fmt.Errorf("first-invoice previewer not registered")
}

func (e *proformaApprovalEvaluator) mode(ctx context.Context, tenantID sharedDomain.ID) string {
	if e.configSnap != nil {
		if snap, err := e.configSnap.GetConfigLayerSnapshot(ctx, tenantID); err == nil {
			if v, ok := snap.Override(approvalModeKey); ok {
				if s, ok := v.(string); ok && s != "" {
					return s
				}
			}
		}
	}
	if d, ok := customizations.Def(approvalModeKey); ok {
		if s, ok := d.Default.(string); ok {
			return s
		}
	}
	return "any_change"
}

func (e *proformaApprovalEvaluator) EvaluateApproval(ctx context.Context, tenantID, leaseID sharedDomain.ID) (rentalServices.ProformaApprovalEvaluation, error) {
	mode := e.mode(ctx, tenantID)
	if mode == "off" {
		return rentalServices.ProformaApprovalEvaluation{Mode: mode}, nil
	}
	previewer, err := e.resolvePreviewer()
	if err != nil {
		return rentalServices.ProformaApprovalEvaluation{}, err
	}
	lease, err := e.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return rentalServices.ProformaApprovalEvaluation{}, fmt.Errorf("load lease: %w", err)
	}
	proposed, err := previewer.PreviewFirstInvoice(ctx, tenantID, leaseID, 0, "", "", "")
	if err != nil {
		return rentalServices.ProformaApprovalEvaluation{}, fmt.Errorf("compose proposed terms: %w", err)
	}
	defaultRent := e.defaultRent(ctx, lease)
	defaults, err := previewer.PreviewFirstInvoice(e.defaultsContext(ctx, lease, proposed), tenantID, sharedDomain.ID{},
		defaultRent, lease.MonthlyRent.Currency, string(lease.LeaseType), lease.FirstPaymentCompositionChoice)
	if err != nil {
		return rentalServices.ProformaApprovalEvaluation{}, fmt.Errorf("compose default terms: %w", err)
	}

	diff := diffFirstPaymentLines(defaults.Lines, proposed.Lines)
	if defaultRent != lease.MonthlyRent.Amount {
		diff = append(diff, approvalDiffLine{Section: diffSectionEachPeriod, Code: "rent", Label: "Rent",
			Default: ptrI64(defaultRent), Proposed: ptrI64(lease.MonthlyRent.Amount)})
	}
	for _, f := range lease.RentalConditions.Fees.RecurringFees {
		if f.Amount.Amount == 0 {
			continue
		}
		amount := f.Amount.Amount
		if f.Discount {
			amount = -amount
		}
		diff = append(diff, approvalDiffLine{Section: diffSectionEachPeriod, Code: "recurring_fee", Label: f.Name, Proposed: ptrI64(amount)})
	}
	if e.commission != nil {
		detail, overridden, cErr := e.commission.LeaseCommissionOverride(ctx, tenantID, leaseID)
		if cErr != nil {
			return rentalServices.ProformaApprovalEvaluation{}, fmt.Errorf("read commission override: %w", cErr)
		}
		if overridden {
			diff = append(diff, approvalDiffLine{Section: diffSectionCommission, Code: "agency_commission", Label: "Agency commission", Detail: detail})
		}
	}

	out := rentalServices.ProformaApprovalEvaluation{Mode: mode, Required: len(diff) > 0}
	if len(diff) > 0 {
		raw, mErr := json.Marshal(diff)
		if mErr != nil {
			return rentalServices.ProformaApprovalEvaluation{}, mErr
		}
		out.Diff = raw
	}
	return out, nil
}

// defaultRent is the unit's listing rent when set, else the lease's own rent (rent is then not a
// deviation — a direct or migrated lease carries its actual rent).
func (e *proformaApprovalEvaluator) defaultRent(ctx context.Context, lease *rentalDomain.Lease) int64 {
	if e.units != nil && lease.UnitID != nil {
		if u, err := e.units.FindByID(ctx, *lease.UnitID); err == nil && u != nil && u.MarketRent != nil && u.MarketRent.Amount > 0 {
			return u.MarketRent.Amount
		}
	}
	return lease.MonthlyRent.Amount
}

// defaultsContext carries, onto the default composition, the inputs that have no agency default (the
// agent's values on both sides): the lease term, catalog quantities (stamp pages), and the amounts of
// fees whose catalog amount is negotiated or empty (key money, charges). Amount overrides of priced
// catalog fees are NOT carried — they are deviations.
func (e *proformaApprovalEvaluator) defaultsContext(ctx context.Context, lease *rentalDomain.Lease, proposed *financialServices.FirstInvoicePreview) context.Context {
	term := leaseTermMonths(lease.StartDate, lease.EndDate)
	inputs := leaseFirstPaymentInputs(lease)
	noDefault := map[string]bool{}
	for _, r := range proposed.FeeRules {
		if r.OperatorInput || r.Amount == "" || r.Amount == "0" {
			noDefault[r.Code] = true
		}
	}
	amounts := map[string]int64{}
	for code, a := range inputs.FeeAmounts {
		if noDefault[code] {
			amounts[code] = a
		}
	}
	return financialServices.WithFirstInvoiceOverride(ctx, &financialServices.FirstInvoicePreviewOverride{
		LeaseMonths: &term, QuantityByCode: inputs.FeeQuantities, AmountByCode: amounts,
	})
}

// diffFirstPaymentLines compares the composed lines by code (custom lines only exist on the proposed side).
func diffFirstPaymentLines(def, prop []financialServices.PreviewLine) []approvalDiffLine {
	type line struct {
		label string
		total int64
	}
	d, p := map[string]line{}, map[string]line{}
	order := []string{}
	seen := map[string]bool{}
	for _, l := range def {
		d[l.Code] = line{l.Description, l.TotalMinor}
		if !seen[l.Code] {
			seen[l.Code], order = true, append(order, l.Code)
		}
	}
	for _, l := range prop {
		p[l.Code] = line{l.Description, l.TotalMinor}
		if !seen[l.Code] {
			seen[l.Code], order = true, append(order, l.Code)
		}
	}
	out := []approvalDiffLine{}
	for _, code := range order {
		dl, inD := d[code]
		pl, inP := p[code]
		if inD && inP && dl.total == pl.total {
			continue
		}
		entry := approvalDiffLine{Section: diffSectionFirstPayment, Code: code}
		if inD {
			entry.Label, entry.Default = dl.label, ptrI64(dl.total)
		}
		if inP {
			entry.Label, entry.Proposed = pl.label, ptrI64(pl.total)
		}
		out = append(out, entry)
	}
	return out
}

func ptrI64(v int64) *int64 { return &v }

// pgxCommissionOverrideReader reads a lease-scope commission rule (financial.commission_rules, FORCE RLS)
// in a tenant tx on the pilot pool.
type pgxCommissionOverrideReader struct{ pool *pgxpool.Pool }

func (r pgxCommissionOverrideReader) LeaseCommissionOverride(ctx context.Context, tenantID, leaseID sharedDomain.ID) (string, bool, error) {
	if r.pool == nil {
		return "", false, nil
	}
	var detail string
	found := false
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		var calc string
		var rateBP *int32
		var amount []byte
		qErr := tx.QueryRow(ctx, `SELECT calc_type, rate_bp, amount_json FROM financial.commission_rules
			WHERE tenant_id = $1 AND scope = 'lease' AND scope_id = $2 AND kind = 'management'
			  AND (effective_to IS NULL OR effective_to > now())
			ORDER BY created_at DESC LIMIT 1`, tenantID.String(), leaseID.String()).Scan(&calc, &rateBP, &amount)
		if errors.Is(qErr, pgx.ErrNoRows) {
			return nil
		}
		if qErr != nil {
			return qErr
		}
		found = true
		switch {
		case calc == "percentage" && rateBP != nil:
			detail = fmt.Sprintf("%.2f%%", float64(*rateBP)/100)
		case calc == "fixed" && len(amount) > 0:
			var m sharedDomain.Money
			if json.Unmarshal(amount, &m) == nil {
				detail = fmt.Sprintf("%d %s fixed", m.Amount, m.Currency)
			}
		default:
			detail = calc
		}
		return nil
	})
	return detail, found, err
}
