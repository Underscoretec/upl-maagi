package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Owner funds before disbursement ──────────────────────────────────────────
//
// Read model behind the Payment Center "Funds" tab and the owner funds sheet
// (docs/proposals/agency/payments/owner-funds-before-payout.md). Everything is
// derived from the owner legs of financial.ledger_entries; nothing is written.
//
// The ledger only holds cleared money (a cheque still waiting for settlement is
// staged and posts nothing), so:
//
//	available   = balance + deferred − in_progress − tax_reserved
//	not_cleared = renter payments recorded but not yet cleared (information only)
//
// The period starts just after the owner's last disbursement posted to the
// ledger, or at the start of the as-of month when there is none.

// Owner funds statuses, in the order the Funds tab explains them.
const (
	OwnerFundsStatusReady            = "ready"
	OwnerFundsStatusInProgress       = "in_progress"
	OwnerFundsStatusWaitingClearance = "waiting_clearance"
	OwnerFundsStatusOwesAgency       = "owes_agency"
	OwnerFundsStatusNothingToPay     = "nothing_to_pay"
)

// Owner funds line kinds.
const (
	OwnerFundsLineCollection      = "collection"
	OwnerFundsLineExpense         = "expense"
	OwnerFundsLineAdvanceRecovery = "advance_recovery"
	OwnerFundsLineDisbursement    = "disbursement"
	OwnerFundsLineAdjustment      = "adjustment"
	// OwnerFundsLineTaxReserve is a set-aside for, or a release from, the owner's tax reserve.
	OwnerFundsLineTaxReserve = "tax_reserve"
)

// OwnerFundsSummary is one owner's position. Amounts are minor units of Currency.
type OwnerFundsSummary struct {
	OwnerID         string    `json:"owner_id"`
	AccountID       string    `json:"account_id"`
	OwnerName       string    `json:"owner_name"`
	OwnerSalutation string    `json:"owner_salutation,omitempty"`
	OwnerCode       string    `json:"owner_code"`
	Currency        string    `json:"currency"`
	HasPrimaryBank  bool      `json:"has_primary_bank"`
	PeriodStart     time.Time `json:"period_start"`
	BroughtForward  int64     `json:"brought_forward"`
	Collected       int64     `json:"collected"`   // gross: owner share + agency commission, and rent paid from renter credit
	Commission      int64     `json:"commission"`  // agency commission on this period's collections
	Deductions      int64     `json:"deductions"`  // taken off in the period: commission, expenses, advances recovered, disbursements
	Adjustments     int64     `json:"adjustments"` // credits in the period other than rent: manual credits and corrections
	PropertyCount   int       `json:"property_count"`
	Balance         int64     `json:"balance"`
	InProgress      int64     `json:"in_progress"` // disbursements created, not yet sent (net of partial payments)
	NotCleared      int64     `json:"not_cleared"` // renter payments waiting to clear; not in the balance
	// Deferred is what the owner owes under an approved recovery plan, in instalments not yet due:
	// owed, but not now. Available = Balance + Deferred − InProgress.
	Deferred int64 `json:"deferred"`
	// TaxReserved is money set aside for the owner's property tax (the owner's tax_reserve ledger bucket). It is
	// part of Balance but ring-fenced: it cannot fund a payout or a vendor payment.
	// Available = Balance + Deferred − InProgress − TaxReserved.
	TaxReserved int64  `json:"tax_reserved"`
	Available   int64  `json:"available"`
	Status      string `json:"status"`
}

// OwnerFundsRawSummary is what the reader returns for one owner account.
type OwnerFundsRawSummary struct {
	OwnerID         string
	AccountID       string
	OwnerName       string
	OwnerSalutation string
	OwnerCode       string
	Currency        string
	HasPrimaryBank  bool
	PeriodStart     time.Time
	BroughtForward  int64
	CollectedNet    int64
	Commission      int64
	Adjustments     int64
	PropertyCount   int
	Debits          int64 // magnitude of every negative leg in the period
	Balance         int64
	InProgress      int64
	NotCleared      int64
	Deferred        int64
	TaxReserved     int64 // owner legs in the tax_reserve bucket
}

// OwnerFundsLine is one movement on the owner's account in the period.
type OwnerFundsLine struct {
	ID               string     `json:"id"`
	Kind             string     `json:"kind"`
	OccurredAt       time.Time  `json:"occurred_at"`
	Category         string     `json:"category"`
	Description      string     `json:"description"`
	Amount           int64      `json:"amount"`     // signed effect on the owner's balance
	Gross            int64      `json:"gross"`      // collections: amount paid by the renter
	Commission       int64      `json:"commission"` // collections: agency commission
	RentPeriodStart  *time.Time `json:"rent_period_start,omitempty"`
	RenterName       string     `json:"renter_name,omitempty"`
	RenterSalutation string     `json:"renter_salutation,omitempty"`
	PropertyTitle    string     `json:"property_title,omitempty"`
	UnitNumber       string     `json:"unit_number,omitempty"`
	Method           string     `json:"method,omitempty"`
	ReceivedOn       *time.Time `json:"received_on,omitempty"`
}

// OwnerFundsOpenDisbursement is a disbursement created but not yet sent.
type OwnerFundsOpenDisbursement struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
	Method    string    `json:"method"`
	Remaining int64     `json:"remaining"`
}

// OwnerFundsUnclearedPayment is a renter payment waiting to clear.
type OwnerFundsUnclearedPayment struct {
	ID               string     `json:"id"`
	PaymentDate      *time.Time `json:"payment_date,omitempty"`
	Method           string     `json:"method"`
	Amount           int64      `json:"amount"`
	RenterName       string     `json:"renter_name"`
	RenterSalutation string     `json:"renter_salutation,omitempty"`
	PropertyTitle    string     `json:"property_title"`
	UnitNumber       string     `json:"unit_number"`
	RentPeriodStart  *time.Time `json:"rent_period_start,omitempty"`
}

// OwnerFundsSheet is the full funds sheet for one owner.
type OwnerFundsSheet struct {
	AsOf              time.Time                    `json:"as_of"`
	Summary           OwnerFundsSummary            `json:"summary"`
	Lines             []OwnerFundsLine             `json:"lines"`
	OpenDisbursements []OwnerFundsOpenDisbursement `json:"open_disbursements"`
	UnclearedPayments []OwnerFundsUnclearedPayment `json:"uncleared_payments"`
	Unexplained       int64                        `json:"unexplained"` // balance − (brought forward + lines); 0 when the sheet adds up
}

// OwnerFundsTotals sums the Funds tab figures across owners.
type OwnerFundsTotals struct {
	Currency       string `json:"currency"`
	Available      int64  `json:"available"`        // Σ positive Available
	OwnersReady    int    `json:"owners_ready"`     // owners with Available > 0
	InProgress     int64  `json:"in_progress"`      // Σ disbursements in progress
	OwnersInFlight int    `json:"owners_in_flight"` // owners with a disbursement in progress
	NotCleared     int64  `json:"not_cleared"`
	OwedByOwners   int64  `json:"owed_by_owners"` // Σ |balance| of owners whose balance is negative
	OwnersOwing    int    `json:"owners_owing"`
	TaxReserved    int64  `json:"tax_reserved"` // Σ money set aside for property tax
}

// OwnerFundsList is the Funds tab payload.
type OwnerFundsList struct {
	AsOf   time.Time           `json:"as_of"`
	Totals OwnerFundsTotals    `json:"totals"`
	Owners []OwnerFundsSummary `json:"owners"`
}

// OwnerFundsReader is the driver-free port onto the ledger read model.
type OwnerFundsReader interface {
	ListOwnerFundsSummaries(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, asOf time.Time) ([]OwnerFundsRawSummary, error)
	ListOwnerFundsLines(ctx context.Context, tenantID, accountID sharedDomain.ID, periodStart, asOf time.Time) ([]OwnerFundsLine, error)
	ListOwnerOpenDisbursements(ctx context.Context, tenantID, ownerID sharedDomain.ID, asOf time.Time) ([]OwnerFundsOpenDisbursement, error)
	ListOwnerUnclearedPayments(ctx context.Context, tenantID, ownerID sharedDomain.ID, asOf time.Time) ([]OwnerFundsUnclearedPayment, error)
}

// ErrOwnerFundsNotFound is returned when the owner has no open account.
var ErrOwnerFundsNotFound = fmt.Errorf("owner funds: no open account for this owner")

// OwnerFundsService computes the Funds tab and the owner funds sheet.
type OwnerFundsService struct {
	reader OwnerFundsReader
	now    func() time.Time
}

// NewOwnerFundsService builds the service.
func NewOwnerFundsService(reader OwnerFundsReader) *OwnerFundsService {
	return &OwnerFundsService{reader: reader, now: time.Now}
}

// asOfOrNow returns the end of the as-of day (UTC), or now when none is given.
func (s *OwnerFundsService) asOfOrNow(asOf *time.Time) time.Time {
	if asOf == nil {
		return s.now().UTC()
	}
	d := asOf.UTC()
	return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, time.UTC)
}

// List returns every open owner account's funds position and the totals.
func (s *OwnerFundsService) List(ctx context.Context, tenantID sharedDomain.ID, asOf *time.Time) (*OwnerFundsList, error) {
	at := s.asOfOrNow(asOf)
	raws, err := s.reader.ListOwnerFundsSummaries(ctx, tenantID, nil, at)
	if err != nil {
		return nil, fmt.Errorf("list owner funds: %w", err)
	}
	out := &OwnerFundsList{AsOf: at, Owners: make([]OwnerFundsSummary, 0, len(raws))}
	for _, raw := range raws {
		row := BuildOwnerFundsSummary(raw)
		out.Owners = append(out.Owners, row)
		addOwnerFundsTotals(&out.Totals, row)
	}
	return out, nil
}

// AvailableForOwner returns what the owner has available to disburse now (balance less
// disbursements in progress). An owner without an open account has nothing available.
func (s *OwnerFundsService) AvailableForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (sharedDomain.Money, error) {
	raws, err := s.reader.ListOwnerFundsSummaries(ctx, tenantID, &ownerID, time.Now().UTC())
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("owner funds summary: %w", err)
	}
	if len(raws) == 0 {
		return sharedDomain.NewMoneyFromMinorUnits(0, ""), nil
	}
	row := BuildOwnerFundsSummary(raws[0])
	return sharedDomain.NewMoneyFromMinorUnits(row.Available, row.Currency), nil
}

// SummaryForOwner returns the owner's funds position now, or nil when the owner has no open account.
func (s *OwnerFundsService) SummaryForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*OwnerFundsSummary, error) {
	raws, err := s.reader.ListOwnerFundsSummaries(ctx, tenantID, &ownerID, s.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("owner funds summary: %w", err)
	}
	if len(raws) == 0 {
		return nil, nil
	}
	row := BuildOwnerFundsSummary(raws[0])
	return &row, nil
}

// Sheet returns the full funds sheet for one owner.
func (s *OwnerFundsService) Sheet(ctx context.Context, tenantID, ownerID sharedDomain.ID, asOf *time.Time) (*OwnerFundsSheet, error) {
	at := s.asOfOrNow(asOf)
	raws, err := s.reader.ListOwnerFundsSummaries(ctx, tenantID, &ownerID, at)
	if err != nil {
		return nil, fmt.Errorf("owner funds summary: %w", err)
	}
	if len(raws) == 0 {
		return nil, ErrOwnerFundsNotFound
	}
	raw := raws[0]
	accountID, err := sharedDomain.ParseID(raw.AccountID)
	if err != nil {
		return nil, fmt.Errorf("owner funds account id: %w", err)
	}
	lines, err := s.reader.ListOwnerFundsLines(ctx, tenantID, accountID, raw.PeriodStart, at)
	if err != nil {
		return nil, fmt.Errorf("owner funds lines: %w", err)
	}
	open, err := s.reader.ListOwnerOpenDisbursements(ctx, tenantID, ownerID, at)
	if err != nil {
		return nil, fmt.Errorf("owner open disbursements: %w", err)
	}
	uncleared, err := s.reader.ListOwnerUnclearedPayments(ctx, tenantID, ownerID, at)
	if err != nil {
		return nil, fmt.Errorf("owner uncleared payments: %w", err)
	}

	total := raw.BroughtForward
	for i := range lines {
		lines[i].Kind = OwnerFundsLineKind(lines[i].Category)
		if lines[i].Kind == OwnerFundsLineCollection {
			lines[i].Gross = lines[i].Amount + lines[i].Commission
		}
		total += lines[i].Amount
	}

	return &OwnerFundsSheet{
		AsOf:              at,
		Summary:           BuildOwnerFundsSummary(raw),
		Lines:             lines,
		OpenDisbursements: open,
		UnclearedPayments: uncleared,
		Unexplained:       raw.Balance - total,
	}, nil
}

// BuildOwnerFundsSummary derives the displayed figures and status from the raw sums.
func BuildOwnerFundsSummary(raw OwnerFundsRawSummary) OwnerFundsSummary {
	collected := raw.CollectedNet + raw.Commission
	available := raw.Balance + raw.Deferred - raw.InProgress - raw.TaxReserved
	return OwnerFundsSummary{
		OwnerID:         raw.OwnerID,
		AccountID:       raw.AccountID,
		OwnerName:       raw.OwnerName,
		OwnerSalutation: raw.OwnerSalutation,
		OwnerCode:       raw.OwnerCode,
		Currency:        raw.Currency,
		HasPrimaryBank:  raw.HasPrimaryBank,
		PeriodStart:     raw.PeriodStart,
		BroughtForward:  raw.BroughtForward,
		Collected:       collected,
		Commission:      raw.Commission,
		Deductions:      raw.Commission + raw.Debits,
		Adjustments:     raw.Adjustments,
		PropertyCount:   raw.PropertyCount,
		Balance:         raw.Balance,
		InProgress:      raw.InProgress,
		NotCleared:      raw.NotCleared,
		Deferred:        raw.Deferred,
		TaxReserved:     raw.TaxReserved,
		Available:       available,
		Status:          ownerFundsStatus(raw.Balance+raw.Deferred-raw.TaxReserved, available, raw.InProgress, raw.NotCleared),
	}
}

// ownerFundsStatus: owed is the balance plus any instalments deferred by a recovery plan, so an
// owner whose debt is on a plan only owes the agency what has fallen due.
func ownerFundsStatus(owed, available, inProgress, notCleared int64) string {
	switch {
	case available > 0:
		return OwnerFundsStatusReady
	case owed < 0:
		return OwnerFundsStatusOwesAgency
	case inProgress > 0:
		return OwnerFundsStatusInProgress
	case notCleared > 0:
		return OwnerFundsStatusWaitingClearance
	default:
		return OwnerFundsStatusNothingToPay
	}
}

func addOwnerFundsTotals(t *OwnerFundsTotals, row OwnerFundsSummary) {
	if t.Currency == "" {
		t.Currency = row.Currency
	}
	if row.Available > 0 {
		t.Available += row.Available
		t.OwnersReady++
	}
	if row.InProgress > 0 {
		t.InProgress += row.InProgress
		t.OwnersInFlight++
	}
	t.NotCleared += row.NotCleared
	t.TaxReserved += row.TaxReserved
	// An owner owes the agency when the funds outside the tax reserve are negative.
	if free := row.Balance - row.TaxReserved; free < 0 {
		t.OwedByOwners += -free
		t.OwnersOwing++
	}
}

// OwnerFundsLineKind groups a ledger category into the sheet's line kinds.
func OwnerFundsLineKind(category string) string {
	switch category {
	case "rent_income", "rent_collection", "credit_application":
		return OwnerFundsLineCollection
	case "owner_period_payout":
		return OwnerFundsLineDisbursement
	case "owner_advance_recoupment":
		return OwnerFundsLineAdvanceRecovery
	case "vendor_payment", "agency_fee", domain.CategoryOwnerTaxReservePayment:
		// Property tax paid from the tax reserve is money paid on the owner's behalf, like a bill.
		return OwnerFundsLineExpense
	case domain.CategoryOwnerTaxReserve, domain.CategoryOwnerTaxReserveRelease:
		return OwnerFundsLineTaxReserve
	}
	return OwnerFundsLineAdjustment
}
