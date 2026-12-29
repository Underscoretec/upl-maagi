package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// PropertyHeaderReader is the narrow read-only port this service needs from
// the property module — just the lease/property header fields the account
// statement needs (a pre-formatted location label + the raw property type).
// Satisfied by an adapter over propertyDomain.PropertyRepository
// (internal/modules/rental/infrastructure/adapters), so this package stays
// free of a property domain import — see the cross-module coupling ratchet
// (internal/architecture/cross_module_coupling_test.go).
type PropertyHeaderReader interface {
	PropertyHeader(ctx context.Context, propertyID domain.ID) (*PropertyHeader, error)
}

// PropertyHeader is the small projection of a property this service needs.
type PropertyHeader struct {
	// Location is the pre-formatted display label (Title + Neighborhood,
	// falling back to Title + City — the owner-statement site-name
	// convention), computed by the adapter.
	Location string
	// Type is the raw property type enum string (e.g. "apartment"); the
	// frontend localizes it, the PDF assembler maps it to a French label.
	Type string
}

// RenterAccountStatementRenter is the §4 data-contract renter block.
type RenterAccountStatementRenter struct {
	Name string `json:"name"`
	// DisplayName is the name with its salutation in the statement's language
	// ("Mme Affoué Kouamé"; a company: "SCI Kncig, représentée par M. Kouassi").
	// Salutation is the structured code (mr, mrs, ...), null when none.
	DisplayName string  `json:"display_name"`
	Salutation  *string `json:"salutation"`
	Code        string  `json:"code"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email"`
}

// RenterAccountStatementLease is the §4 data-contract lease/property block.
type RenterAccountStatementLease struct {
	PropertyLocation string    `json:"property_location"`
	PropertyType     string    `json:"property_type"`
	ContractCode     string    `json:"contract_code"`
	MonthlyRent      int64     `json:"monthly_rent"`
	Charges          int64     `json:"charges"`
	StartDate        time.Time `json:"start_date"`
}

// RenterAccountStatementTxn is the §4 data-contract transaction row.
type RenterAccountStatementTxn struct {
	Date      time.Time `json:"date"`
	DocType   string    `json:"doc_type"`
	Reference string    `json:"reference"`
	Label     string    `json:"label"`
	Debit     int64     `json:"debit"`
	Credit    int64     `json:"credit"`
	Balance   int64     `json:"balance"`
}

// RenterAccountStatementView is the full §4 data contract returned by both
// the agency and renter-portal account-statement endpoints.
type RenterAccountStatementView struct {
	Renter         RenterAccountStatementRenter `json:"renter"`
	Lease          RenterAccountStatementLease  `json:"lease"`
	OpeningBalance int64                        `json:"opening_balance"`
	Transactions   []RenterAccountStatementTxn  `json:"transactions"`
	TotalCharged   int64                        `json:"total_charged"`
	TotalPaid      int64                        `json:"total_paid"`
	ClosingBalance int64                        `json:"closing_balance"`
	// CreditAvailable is the renter's standing (client-wide) credit balance
	// — INFORMATIONAL only, clamped >= 0, NOT part of the balance-due
	// arithmetic above (opening + total_charged − total_paid = closing_balance
	// holds without it). Mirrors the avis's own standing-credit display.
	CreditAvailable int64     `json:"credit_available"`
	Currency        string    `json:"currency"`
	Period          string    `json:"period"`
	StatementDate   time.Time `json:"statement_date"`
	// PeriodStartISO/PeriodEndISO/AsOfISO are structured ISO companions to the
	// French Period/StatementDate strings above (kept as-is for the PDF/
	// assembler — see formatStatementPeriod). The FE uses these three to
	// build a locale-aware header phrase instead of parsing the French
	// prose. PeriodStartISO is the lease start when no explicit `from` was
	// given (mirrors formatStatementPeriod's own fallback), else `from`.
	// PeriodEndISO and AsOfISO are both the resolved statementDate (the
	// range end and the "as of" date coincide for this statement).
	PeriodStartISO time.Time `json:"period_start_iso"`
	PeriodEndISO   time.Time `json:"period_end_iso"`
	AsOfISO        time.Time `json:"as_of_iso"`
	// MultiLeaseNote is a short machine-readable code (not localized prose —
	// see the backend-error-codes convention), set when the renter has more
	// than one active lease and none was specified: the statement covers the
	// most recently started one. Empty when not applicable.
	MultiLeaseNote string `json:"multi_lease_note,omitempty"`
}

// RenterAccountStatementService composes the computed ledger (via the
// cross-module RenterAccountLedgerReader port) with the renter/lease/property
// header into the full §4 data contract. Shared by the agency endpoint
// (GET /renters/:id/account-statement) and the renter-portal endpoint
// (GET /renters/me/account-statement) so the resolution logic lives once.
type RenterAccountStatementService struct {
	renters    rentalDomain.RenterProfileRepository
	leases     rentalDomain.LeaseRepository
	properties PropertyHeaderReader
	ledger     RenterAccountLedgerReader
}

// NewRenterAccountStatementService wires the service's dependencies.
func NewRenterAccountStatementService(
	renters rentalDomain.RenterProfileRepository,
	leases rentalDomain.LeaseRepository,
	properties PropertyHeaderReader,
	ledger RenterAccountLedgerReader,
) *RenterAccountStatementService {
	return &RenterAccountStatementService{
		renters:    renters,
		leases:     leases,
		properties: properties,
		ledger:     ledger,
	}
}

// GetStatement resolves the renter + lease + property header, computes the
// ledger over [from, to], and projects both into the §4 data contract.
// leaseID is optional: nil picks the renter's single active lease, or the
// most recently started one when there are several (MultiLeaseNote flags the
// latter case).
func (s *RenterAccountStatementService) GetStatement(
	ctx context.Context,
	tenantID, renterID domain.ID,
	leaseID *domain.ID,
	from, to *time.Time,
) (*RenterAccountStatementView, error) {
	renter, err := s.renters.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("renter account statement: renter: %w", err)
	}
	if renter == nil {
		return nil, fmt.Errorf("renter account statement: renter %s not found", renterID)
	}

	lease, multiLeaseNote, err := s.resolveLease(ctx, tenantID, renterID, leaseID)
	if err != nil {
		return nil, err
	}

	var property *PropertyHeader
	if !lease.PropertyID.IsEmpty() && s.properties != nil {
		property, err = s.properties.PropertyHeader(ctx, lease.PropertyID)
		if err != nil {
			return nil, fmt.Errorf("renter account statement: property: %w", err)
		}
	}

	ledger, err := s.ledger.ComputeLedger(ctx, tenantID, lease.ID, renterID, LedgerOptions{From: from, To: to})
	if err != nil {
		return nil, fmt.Errorf("renter account statement: ledger: %w", err)
	}

	statementDate := time.Now()
	if to != nil {
		statementDate = *to
	}
	periodStart := lease.StartDate
	if from != nil {
		periodStart = *from
	}

	view := &RenterAccountStatementView{
		Renter:          buildRenterBlock(renter, statementLanguage(ctx), domain.PartyTitlesShown(ctx, tenantID)),
		Lease:           buildLeaseBlock(lease, property),
		OpeningBalance:  ledger.OpeningBalance,
		TotalCharged:    ledger.TotalCharged,
		TotalPaid:       ledger.TotalPaid,
		ClosingBalance:  ledger.ClosingBalance,
		CreditAvailable: ledger.CreditAvailable,
		Currency:        ledger.Currency,
		Period:          formatStatementPeriod(from, statementDate, lease.StartDate),
		StatementDate:   statementDate,
		PeriodStartISO:  periodStart,
		PeriodEndISO:    statementDate,
		AsOfISO:         statementDate,
		MultiLeaseNote:  multiLeaseNote,
	}
	view.Transactions = make([]RenterAccountStatementTxn, 0, len(ledger.Transactions))
	for _, t := range ledger.Transactions {
		view.Transactions = append(view.Transactions, RenterAccountStatementTxn{
			Date:      t.Date,
			DocType:   t.DocType,
			Reference: t.Reference,
			Label:     t.Label,
			Debit:     t.Debit,
			Credit:    t.Credit,
			Balance:   t.Balance,
		})
	}
	return view, nil
}

// ErrRenterHasNoActiveLease means the renter has no active lease to draw a statement from: every lease is
// still a draft, pending or not started, or has ended. The caller passes lease_id to choose one.
var ErrRenterHasNoActiveLease = errors.New("the renter has no active lease")

// resolveLease picks the lease for the statement: the explicit leaseID when
// given (tenant-scoped lookup), else the renter's single active lease, or the
// most recently started one when there are several — multi-lease selection by
// the caller is a documented refinement (the proposal's §6 build order), not
// solved here.
func (s *RenterAccountStatementService) resolveLease(
	ctx context.Context,
	tenantID, renterID domain.ID,
	leaseID *domain.ID,
) (*rentalDomain.Lease, string, error) {
	if leaseID != nil {
		lease, err := s.leases.GetByIDWithTenant(ctx, *leaseID, tenantID)
		if err != nil {
			return nil, "", fmt.Errorf("renter account statement: lease: %w", err)
		}
		if lease == nil {
			return nil, "", fmt.Errorf("renter account statement: lease %s not found", *leaseID)
		}
		return lease, "", nil
	}

	leases, err := s.leases.FindActiveByRenterID(ctx, renterID, tenantID)
	if err != nil {
		return nil, "", fmt.Errorf("renter account statement: active leases: %w", err)
	}
	if len(leases) == 0 {
		return nil, "", fmt.Errorf("renter account statement: renter %s: %w", renterID, ErrRenterHasNoActiveLease)
	}

	best := leases[0]
	for _, l := range leases[1:] {
		if l != nil && l.StartDate.After(best.StartDate) {
			best = l
		}
	}

	note := ""
	if len(leases) > 1 {
		note = "multiple_active_leases"
	}
	return best, note, nil
}

// buildRenterBlock projects the renter header.
// titles is the agency's choice of naming people with their title.
func buildRenterBlock(renter *rentalDomain.Renter, lang string, titles bool) RenterAccountStatementRenter {
	name := renter.GetFullName()
	representative := ""
	if renter.ContactPersonName != nil {
		representative = *renter.ContactPersonName
	}
	salutation := ""
	if renter.Salutation != nil {
		salutation = *renter.Salutation
	}
	code := ""
	if renter.RenterCode != nil {
		code = *renter.RenterCode
	}
	return RenterAccountStatementRenter{
		Name:        name,
		DisplayName: domain.PartyDisplayName(name, titleWhenShown(salutation, titles), representative, lang, renter.RenterType.IsCompanyType()),
		Salutation:  domain.SalutationPtr(salutation),
		Code:        code,
		Phone:       renter.Phone,
		Email:       renter.Email,
	}
}

// statementLanguage is the language the statement is rendered in: the request
// locale (WithLocale, from Accept-Language) when set, else French, the agencies'
// document language (the statement's period and labels are French by default).
func statementLanguage(ctx context.Context) string {
	if ctx != nil {
		if v, ok := ctx.Value(localeContextKey{}).(string); ok && len(v) >= 2 {
			if strings.EqualFold(v[:2], "en") {
				return "en"
			}
			return "fr"
		}
	}
	return "fr"
}

// buildLeaseBlock projects the lease/property header. property may be nil
// (lease without a resolvable property, or no PropertyHeaderReader wired) —
// fields default to empty/zero.
func buildLeaseBlock(lease *rentalDomain.Lease, property *PropertyHeader) RenterAccountStatementLease {
	block := RenterAccountStatementLease{
		ContractCode: lease.LeaseNumber,
		MonthlyRent:  lease.MonthlyRent.Amount,
		StartDate:    lease.StartDate,
	}
	if lease.TotalMonthlyCharges != nil {
		block.Charges = lease.TotalMonthlyCharges.Amount - lease.MonthlyRent.Amount
		if block.Charges < 0 {
			block.Charges = 0
		}
	}
	if property != nil {
		block.PropertyLocation = property.Location
		block.PropertyType = property.Type
	}
	return block
}

// formatStatementPeriod renders the §4 `period` field: "Depuis le début du
// bail au DD/MM/YYYY" for a lease-to-date statement (no explicit From), or
// "Du DD/MM/YYYY au DD/MM/YYYY" for a custom range.
func formatStatementPeriod(from *time.Time, to, leaseStart time.Time) string {
	const layout = "02/01/2006"
	if from == nil {
		return fmt.Sprintf("Depuis le début du bail (%s) au %s", leaseStart.Format(layout), to.Format(layout))
	}
	return fmt.Sprintf("Du %s au %s", from.Format(layout), to.Format(layout))
}

// titleWhenShown is the title code when the agency shows titles, else "".
func titleWhenShown(code string, titles bool) string {
	if !titles {
		return ""
	}
	return code
}
