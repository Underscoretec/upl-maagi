package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RenterAccountServiceInterface defines the interface for renter account operations.
type RenterAccountServiceInterface interface {
	CreateRenterAccount(ctx context.Context, req services.CreateRenterAccountRequest, tenantID, userID sharedDomain.ID) (*services.RenterAccountResponse, error)
	GetRenterAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.RenterAccountResponse, error)
	GetRenterAccountByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*services.RenterAccountResponse, error)
	ListAllRenterAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error)
	ListRenterAccountsByStatus(ctx context.Context, status domain.RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error)
	ListRenterAccountsByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error)
	ListInArrears(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error)
	ListAwaitingRefund(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error)
	ListOverdueRefunds(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error)
	// ListRenterAccountsFiltered applies the P10b filter set (property_code, renter_code,
	// q, date range, amount range) in addition to status and property_id.
	ListRenterAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.RenterAccountFilters, limit, offset int) (*services.RenterAccountListResponse, error)
	GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.RenterAccountStatus]int64, error)
	CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
	InitiateSettlement(ctx context.Context, accountID, tenantID sharedDomain.ID, settlementDueDate time.Time) (*services.RenterAccountResponse, error)
	CompleteSettlement(ctx context.Context, accountID, tenantID sharedDomain.ID) (*services.RenterAccountResponse, error)
	WriteOffAccount(ctx context.Context, accountID, tenantID, approvedBy sharedDomain.ID, reason string) (*services.RenterAccountResponse, error)
	EscalateToCollections(ctx context.Context, accountID, tenantID sharedDomain.ID, reason string) (*services.RenterAccountResponse, error)
}

// OwnerAccountServiceInterface defines the interface for owner account operations.
type OwnerAccountServiceInterface interface {
	OpenAccount(ctx context.Context, req services.CreateOwnerAccountRequest, tenantID, userID sharedDomain.ID) (*services.OwnerAccountResponse, error)
	GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.OwnerAccountResponse, error)
	GetAccountByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*services.OwnerAccountResponse, error)
	ListAllAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error)
	ListAccountsByStatus(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error)
	ListPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error)
	// ListOwnerAccountsFiltered applies the P10b filter set (property_code, q,
	// date range, amount range) in addition to status and property_id.
	ListOwnerAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) (*services.OwnerAccountListResponse, error)
	GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error)
	CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
	GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error)
	PostCredit(ctx context.Context, req services.PostCreditRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error)
	PostDebit(ctx context.Context, req services.PostDebitRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error)
	PostPayout(ctx context.Context, req services.PostPayoutRequest, tenantID, postedBy sharedDomain.ID) (*services.OwnerAccountResponse, error)
	// HasNoManagedProperties returns true when the owner has zero property ownerships,
	// zero engagements, and zero ledger entries — used by the P7 "no portfolio" badge.
	HasNoManagedProperties(ctx context.Context, ownerID, tenantID sharedDomain.ID) (bool, error)
	GetOwnerLifecycle(ctx context.Context, ownerID, tenantID sharedDomain.ID) (domain.OwnerLifecycle, error)
}

// OwnerAccountRow enriches a domain.OwnerAccount for the list-accounts API response,
// adding the P7 "no managed properties" badge field.
type OwnerAccountRow struct {
	*domain.OwnerAccount
	HasNoManagedProperties bool `json:"has_no_managed_properties"`
	// Lifecycle is the owner relationship axis (draft/active/dormant/inactive),
	// projected from the engagement portfolio (Model B two-axis status model) —
	// distinct from the stored account_state accounting axis.
	Lifecycle domain.OwnerLifecycle `json:"lifecycle"`
}

// LedgerServiceInterface defines the interface for ledger operations.
type LedgerServiceInterface interface {
	PostChargeToRenter(ctx context.Context, req services.PostChargeToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error)
	PostPaymentToRenter(ctx context.Context, req services.PostPaymentToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error)
	PostRentPaymentDoubleEntry(ctx context.Context, req services.PostRentPaymentDoubleEntryRequest, tenantID, postedBy sharedDomain.ID) (*services.DoubleEntryResult, error)
	PostBatchRenterEntries(ctx context.Context, req services.BatchLedgerRequest, tenantID, postedBy sharedDomain.ID) (*services.BatchLedgerResponse, error)
	PostBatchOwnerEntries(ctx context.Context, req services.BatchLedgerRequest, tenantID, postedBy sharedDomain.ID) (*services.BatchLedgerResponse, error)
	GetAccountLedger(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error)
	GetAccountLedgerByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error)
	GetTransactionEntries(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error)
	// ListEntries returns paginated ledger entries with optional multi-dimensional filters
	// (P7: date range, property, entry_type, source, counterparty). All filters are optional.
	ListEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error)
}

// AgencyAccountServiceInterface defines the interface for agency account operations.
type AgencyAccountServiceInterface interface {
	GetOrCreateAccount(ctx context.Context, tenantID, userID sharedDomain.ID) (*services.AgencyAccountResponse, error)
	GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.AgencyAccountResponse, error)
	PostIncome(ctx context.Context, req services.PostIncomeRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error)
	PostExpense(ctx context.Context, req services.PostExpenseRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error)
	GetLedgerEntries(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error)
	// GetLedgerEntriesFiltered returns filtered agency ledger entries (P10).
	GetLedgerEntriesFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error)
	GetStats(ctx context.Context, tenantID sharedDomain.ID) (*services.AgencyStatsResponse, error)
}

// AccountHandler handles HTTP requests for accounts and ledger operations.
type AccountHandler struct {
	renterAccountService       RenterAccountServiceInterface
	ownerAccountService        OwnerAccountServiceInterface
	agencyAccountService       AgencyAccountServiceInterface
	ledgerService              LedgerServiceInterface
	agencyPeriodSummaryService *services.AgencyPeriodSummaryService
	disbursementService        DisbursementServiceInterface // P1 Wave 5: compat shim
	creditReader               RenterCreditReader           // optional; surfaces standing credit on the renter ledger
	ownerFunds                 OwnerFundsServiceInterface   // optional; Payment Center Funds tab and owner funds sheet
	validator                  *validator.Validate
}

// RenterCreditReader is the narrow read port the renter Account Ledger uses to
// surface a renter's standing credit (overpayments + opening-balance seeds) so
// those movements aren't invisible in the ledger. Satisfied by
// domain.RenterCreditRepository. Nil-safe: when unwired the ledger omits credit.
type RenterCreditReader interface {
	BalanceByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error)
	ListByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]domain.RenterCreditEntry, error)
}

// WithRenterCreditReader wires the standing-credit reader (nil-safe). Returns the
// receiver for chaining.
func (h *AccountHandler) WithRenterCreditReader(r RenterCreditReader) *AccountHandler {
	h.creditReader = r
	return h
}

// NewAccountHandler creates a new account handler.
func NewAccountHandler(
	renterAccountService RenterAccountServiceInterface,
	ownerAccountService OwnerAccountServiceInterface,
	agencyAccountService AgencyAccountServiceInterface,
	ledgerService LedgerServiceInterface,
) *AccountHandler {
	return &AccountHandler{
		renterAccountService: renterAccountService,
		ownerAccountService:  ownerAccountService,
		agencyAccountService: agencyAccountService,
		ledgerService:        ledgerService,
		validator:            validator.New(),
	}
}

// WithAgencyPeriodSummaryService attaches the P2 period-summary service (optional,
// nil-safe — the handler checks before calling).
func (h *AccountHandler) WithAgencyPeriodSummaryService(svc *services.AgencyPeriodSummaryService) *AccountHandler {
	h.agencyPeriodSummaryService = svc
	return h
}

// WithDisbursementService attaches the P1 Wave 5 DisbursementService for the
// compatibility shim on POST /accounts/owners/{id}/ledger/payouts.
// When nil the shim falls back to the legacy PostPayout path (no-op guard).
func (h *AccountHandler) WithDisbursementService(svc DisbursementServiceInterface) *AccountHandler {
	h.disbursementService = svc
	return h
}

// --- Request/Response DTOs ---

// CreateRenterAccountDTO is the request body for creating a renter account.
type CreateRenterAccountDTO struct {
	RenterID        string `json:"renter_id" validate:"required"`
	LeaseID         string `json:"lease_id" validate:"required"`
	PropertyID      string `json:"property_id" validate:"required"`
	OwnerID         string `json:"owner_id" validate:"required"`
	UnitID          string `json:"unit_id,omitempty"`
	SecurityDeposit int64  `json:"security_deposit"`
	Currency        string `json:"currency,omitempty"`
	RenterName      string `json:"renter_name,omitempty"`
	RenterEmail     string `json:"renter_email,omitempty"`
	RenterPhone     string `json:"renter_phone,omitempty"`
}

// InitiateSettlementDTO is the request body for initiating settlement.
type InitiateSettlementDTO struct {
	SettlementDueDate string `json:"settlement_due_date" validate:"required"`
}

// WriteOffDTO is the request body for writing off an account.
type WriteOffDTO struct {
	Reason string `json:"reason" validate:"required"`
}

// EscalateDTO is the request body for escalating to collections.
type EscalateDTO struct {
	Reason string `json:"reason" validate:"required"`
}

// PostEntryDTO is the request body for posting a ledger entry.
type PostEntryDTO struct {
	Amount      int64  `json:"amount" validate:"required,gt=0"`
	Currency    string `json:"currency,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description" validate:"required"`
	OccurredAt  string `json:"occurred_at,omitempty"`
	SourceType  string `json:"source_type,omitempty"`
	SourceID    string `json:"source_id,omitempty"`
	PropertyID  string `json:"property_id,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// PostPayoutDTO is the request body for recording an owner payout.
type PostPayoutDTO struct {
	Amount          int64  `json:"amount" validate:"required,gt=0"`
	Currency        string `json:"currency,omitempty"`
	PayoutReference string `json:"payout_reference,omitempty"`
	StatementID     string `json:"statement_id,omitempty"`
	Notes           string `json:"notes,omitempty"`
}

// PostDoubleEntryPaymentDTO is the request body for posting a double-entry rent payment.
type PostDoubleEntryPaymentDTO struct {
	Amount         int64   `json:"amount" validate:"required,gt=0"`
	Currency       string  `json:"currency,omitempty"`
	Description    string  `json:"description" validate:"required"`
	OwnerAccountID string  `json:"owner_account_id" validate:"required"`
	CommissionRate float64 `json:"commission_rate" validate:"gte=0,lte=100"`
	PropertyID     string  `json:"property_id,omitempty"`
	EngagementID   string  `json:"engagement_id,omitempty"`
	SourceType     string  `json:"source_type,omitempty"`
	SourceID       string  `json:"source_id,omitempty"`
	OccurredAt     string  `json:"occurred_at,omitempty"`
}

// --- Renter Account Endpoints ---

// parseRenterAccountListFilters parses and validates the P10b filter query params
// for the renter account list endpoint. Returns (filters, true) on success or
// (zero, false) when a validation error response has already been written.
//
// category, entry_type, source_type are entry-level concepts; they are silently
// ignored here (never cause a 400 on this endpoint).
func parseRenterAccountListFilters(c *gin.Context) (domain.RenterAccountFilters, bool) {
	var f domain.RenterAccountFilters

	// --- status (renter allow-list) ---
	if v := c.Query("status"); v != "" {
		if _, ok := renterStatusAllowList[v]; !ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_status",
				"Invalid status for renter tab. Allowed: current, in_arrears, settling, awaiting_payment, awaiting_refund, in_collections, settled, written_off",
				nil)
			return f, false
		}
		s := domain.RenterAccountStatus(v)
		f.Status = &s
	}

	// --- property_id (UUID) ---
	if v := c.Query("property_id"); v != "" {
		pid, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_property_id", "property_id must be a valid UUID", err)
			return f, false
		}
		f.PropertyID = &pid
	}

	// --- property_code (partial ILIKE, max 32 chars) ---
	if v := c.Query("property_code"); v != "" {
		if len(v) > 32 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_code_format", "property_code must be at most 32 characters", nil)
			return f, false
		}
		f.PropertyCode = &v
	}

	// --- renter_code (partial ILIKE, max 32 chars) ---
	if v := c.Query("renter_code"); v != "" {
		if len(v) > 32 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_code_format", "renter_code must be at most 32 characters", nil)
			return f, false
		}
		f.RenterCode = &v
	}

	// --- q (free-text, max 200 chars; truncate silently) ---
	if v := strings.TrimSpace(c.Query("q")); v != "" {
		if len(v) > 200 {
			v = v[:200]
		}
		f.Q = &v
	}

	// --- date_from / date_to (updated_at proxy; end-of-day expansion for YYYY-MM-DD) ---
	if v := c.Query("date_from"); v != "" {
		parsed, err := parseOccurredAt(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_date_range", "Invalid date_from format. Use RFC3339 or YYYY-MM-DD", err)
			return f, false
		}
		f.DateFrom = &parsed
	}
	if v := c.Query("date_to"); v != "" {
		parsed, err := parseOccurredAt(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_date_range", "Invalid date_to format. Use RFC3339 or YYYY-MM-DD", err)
			return f, false
		}
		if len(v) == len("2006-01-02") {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
		f.DateTo = &parsed
	}
	if f.DateFrom != nil && f.DateTo != nil && f.DateFrom.After(*f.DateTo) {
		err := fmt.Errorf("date_from must be on or before date_to")
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", err.Error(), nil)
		return f, false
	}

	// --- amount_min / amount_max (minor units, non-negative) ---
	if v := c.Query("amount_min"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_amount_range", "amount_min must be a non-negative integer", nil)
			return f, false
		}
		f.AmountMin = &n
	}
	if v := c.Query("amount_max"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_amount_range", "amount_max must be a non-negative integer", nil)
			return f, false
		}
		f.AmountMax = &n
	}
	if f.AmountMin != nil && f.AmountMax != nil && *f.AmountMax < *f.AmountMin {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"invalid_amount_range", "amount_max must be >= amount_min", nil)
		return f, false
	}

	return f, true
}

// --- Ledger Endpoints ---

// validCategories is the P10 allow-list for the `category` query param (movement-category).
// This is the renamed successor to the old `entry_type` param.
var validCategories = map[string]struct{}{
	"rent_collection":            {},
	"owner_period_payout":        {},
	"owner_advance_disbursement": {},
	"owner_advance_recoupment":   {},
	"review_hold":                {},
	"review_release":             {},
	"agency_commission_earned":   {},
	"agency_fee":                 {},
	"vendor_payment":             {},
	"sales_commission":           {},
	"renter_refund":              {},
	"manual_adjustment":          {},
	"tax_payment":                {}, // a payment to the tax authority (agency legs)
	"owner_tax_reserve":          {}, // property tax set aside into the owner's tax reserve
	"owner_tax_reserve_release":  {}, // released from the reserve to the owner's available funds
	"owner_tax_reserve_payment":  {}, // paid from the reserve to the tax authority
	"unknown":                    {},
	// Legacy values accepted for backward compatibility
	"rent_payment":    {},
	"commission":      {},
	"payout":          {},
	"opening_balance": {},
	"adjustment":      {},
}

// legacyCategoryValues is the set of values that the old `entry_type` param could carry
// (movement-category meaning). When the caller uses `entry_type` with one of these values
// we accept it, map it to `category`, and emit deprecation headers.
var legacyCategoryValues = map[string]struct{}{
	"rent_payment":    {},
	"commission":      {},
	"payout":          {},
	"opening_balance": {},
	"adjustment":      {},
}

// validEntryTypes is the P10 allow-list for the NEW `entry_type` param — the true
// LedgerEntry.EntryType column (charge|payment|credit|debit|refund|write_off).
var validEntryTypes = map[string]struct{}{
	"charge":    {},
	"payment":   {},
	"credit":    {},
	"debit":     {},
	"refund":    {},
	"write_off": {},
}

// validSourceTypes is the allow-list for the `source_type` query param.
var validSourceTypes = map[string]struct{}{
	"import_job":   {},
	"expense":      {},
	"rent_payment": {},
	"manual":       {},
	"system":       {},
	// Legacy alias kept for backward compat
	"import": {},
}

// validSources is the allow-list for the source query parameter (maps to source_type).
// Retained for backward compatibility; new code uses validSourceTypes.
var validSources = map[string]struct{}{
	"import": {},
	"manual": {},
	"system": {},
}

// renterStatusAllowList is the allow-list for the `status` param on the renter ledger tab.
var renterStatusAllowList = map[string]struct{}{
	"current":          {},
	"in_arrears":       {},
	"settling":         {},
	"awaiting_payment": {},
	"awaiting_refund":  {},
	"in_collections":   {},
	"settled":          {},
	"written_off":      {},
}

// ownerStatusAllowList is the allow-list for the `status` param on the owner ledger tab.
var ownerStatusAllowList = map[string]struct{}{
	"active":            {},
	"pending_payout":    {},
	"payout_processing": {},
	"overpaid":          {},
	"suspended":         {},
	"closed":            {},
}

// sunsetDate is the Sunset header value for deprecated params (6 months from P10 ship date).
const sunsetDate = "2026-11-22"

// --- Owner Account DTOs ---

// CreateOwnerAccountDTO is the request body for creating an owner account.
type CreateOwnerAccountDTO struct {
	OwnerID        string  `json:"owner_id" validate:"required"`
	Currency       string  `json:"currency,omitempty"`
	CommissionType string  `json:"commission_type,omitempty"`
	CommissionRate float64 `json:"commission_rate"`
	OwnerName      string  `json:"owner_name,omitempty"`
	OwnerEmail     string  `json:"owner_email,omitempty"`
	OwnerPhone     string  `json:"owner_phone,omitempty"`
}

// --- Owner Account Endpoints ---

// parseOwnerAccountListFilters parses and validates the P10b filter query params
// for the owner account list endpoint. Returns (filters, true) on success or
// (zero, false) when a validation error response has already been written.
//
// category, entry_type, source_type, renter_code are silently ignored (not 400).
func parseOwnerAccountListFilters(c *gin.Context) (domain.OwnerAccountFilters, bool) {
	var f domain.OwnerAccountFilters

	// --- status (owner allow-list) ---
	if v := c.Query("status"); v != "" {
		if _, ok := ownerStatusAllowList[v]; !ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_status",
				"Invalid status for owner tab. Allowed: active, pending_payout, payout_processing, overpaid, suspended, closed",
				nil)
			return f, false
		}
		s := domain.OwnerAccountStatus(v)
		f.Status = &s
	}

	// --- property_id (UUID) ---
	if v := c.Query("property_id"); v != "" {
		pid, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_property_id", "property_id must be a valid UUID", err)
			return f, false
		}
		f.PropertyID = &pid
	}

	// --- property_code (partial ILIKE, max 32 chars) ---
	if v := c.Query("property_code"); v != "" {
		if len(v) > 32 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_code_format", "property_code must be at most 32 characters", nil)
			return f, false
		}
		f.PropertyCode = &v
	}

	// --- q (free-text, max 200 chars; truncate silently) ---
	if v := strings.TrimSpace(c.Query("q")); v != "" {
		if len(v) > 200 {
			v = v[:200]
		}
		f.Q = &v
	}

	// --- date_from / date_to (updated_at proxy; end-of-day expansion for YYYY-MM-DD) ---
	if v := c.Query("date_from"); v != "" {
		parsed, err := parseOccurredAt(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_date_range", "Invalid date_from format. Use RFC3339 or YYYY-MM-DD", err)
			return f, false
		}
		f.DateFrom = &parsed
	}
	if v := c.Query("date_to"); v != "" {
		parsed, err := parseOccurredAt(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_date_range", "Invalid date_to format. Use RFC3339 or YYYY-MM-DD", err)
			return f, false
		}
		if len(v) == len("2006-01-02") {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
		f.DateTo = &parsed
	}
	if f.DateFrom != nil && f.DateTo != nil && f.DateFrom.After(*f.DateTo) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"invalid_date_range", "date_from must be on or before date_to", nil)
		return f, false
	}

	// --- amount_min / amount_max (minor units, non-negative) ---
	if v := c.Query("amount_min"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_amount_range", "amount_min must be a non-negative integer", nil)
			return f, false
		}
		f.AmountMin = &n
	}
	if v := c.Query("amount_max"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_amount_range", "amount_max must be a non-negative integer", nil)
			return f, false
		}
		f.AmountMax = &n
	}
	if f.AmountMin != nil && f.AmountMax != nil && *f.AmountMax < *f.AmountMin {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"invalid_amount_range", "amount_max must be >= amount_min", nil)
		return f, false
	}

	return f, true
}

// --- Owner Ledger Endpoints ---

// postOwnerPayoutViaShim drives the legacy payout request through the Disbursement
// lifecycle (Create → request_signature → mark_deposited) and returns the same
// OwnerAccount response shape as the pre-shim endpoint so callers see no change.
//
// Trade-offs / known compromises (documented in the proposal §"Compatibility shim"):
//   - The three operations (Create, request_signature, mark_deposited) are not
//     wrapped in a single outer database transaction. Create is separated from the
//     two Transition calls. A failure between Create and the first Transition leaves
//     an orphaned draft disbursement; a failure between the two Transitions leaves a
//     pending_signature disbursement. Both cases are low-risk orphans that can be
//     cancelled by an operator. Full atomicity is deferred to the new Disbursement
//     Center API (DELETE /api/v1/disbursements/{id}).
//   - DepositDocumentID is a generated sentinel UUID (no real scan attached).
//     The sentinel is logged in the disbursement Notes for auditability.
//   - The response returns the OwnerAccount (not the Disbursement) to preserve
//     backward compatibility with existing callers.
func (h *AccountHandler) postOwnerPayoutViaShim(
	c *gin.Context,
	accountID, tenantID, userID sharedDomain.ID,
	req PostPayoutDTO,
	currency string,
) {
	ctx := c.Request.Context()

	// 1. Resolve the owner person ID from the account ID.
	acctResp, err := h.ownerAccountService.GetAccount(ctx, accountID, tenantID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve owner account", err)
		return
	}
	ownerID := acctResp.Account.OwnerID

	// 2. Build the notes string: carry legacy PayoutReference for auditability.
	notes := req.Notes
	if req.PayoutReference != "" {
		if notes != "" {
			notes = fmt.Sprintf("%s | legacy_ref: %s", notes, req.PayoutReference)
		} else {
			notes = fmt.Sprintf("legacy_ref: %s", req.PayoutReference)
		}
	}

	// 3. Create the disbursement in draft status.
	createReq := services.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.NewMoneyFromMinorUnits(req.Amount, currency),
		Method:    "bank_transfer", // legacy default — callers have no method field
		Notes:     notes,
	}

	disbursement, err := h.disbursementService.Create(ctx, createReq, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to create disbursement (compat shim)", err)
		return
	}

	// 4. Transition: draft → pending_signature.
	disbursement, err = h.disbursementService.Transition(
		ctx,
		disbursement.ID,
		services.ActionRequestSignature,
		services.TransitionPayload{},
		tenantID,
		userID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Disbursement shim: request_signature transition failed", err)
		return
	}

	// 5. Generate a sentinel UUID for DepositDocumentID.
	//    This is a known compromise: no real scan is attached.
	//    The sentinel is carried in the disbursement notes for auditability.
	sentinelDocID := sharedDomain.NewID()
	shimNotes := fmt.Sprintf(
		"legacy shim — no scan attached | sentinel_doc_id: %s | account_id: %s",
		sentinelDocID.String(),
		accountID.String(),
	)
	// Update the disbursement's notes to include sentinel metadata via UpdateDraft.
	// This is a best-effort audit annotation; failure does not abort the flow.
	_, _ = h.disbursementService.UpdateDraft(ctx, disbursement.ID,
		services.UpdateDraftFields{Notes: &shimNotes},
		tenantID, userID,
	)

	// 6. Transition: pending_signature → deposited.
	//    This is the step that writes the financial.transactions row and projects
	//    ledger entries synchronously within a single database transaction.
	_, err = h.disbursementService.Transition(
		ctx,
		disbursement.ID,
		services.ActionMarkDeposited,
		services.TransitionPayload{DepositDocumentID: &sentinelDocID},
		tenantID,
		userID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Disbursement shim: mark_deposited transition failed", err)
		return
	}

	// 7. Return the OwnerAccount response (same shape as the legacy path).
	//    Re-fetch the account so the balance reflects the new debit from the
	//    ledger projection (ledger entries are visible immediately after step 6).
	finalResp, err := h.ownerAccountService.GetAccount(ctx, accountID, tenantID)
	if err != nil {
		// Non-fatal: the payout was recorded. Return a minimal success.
		presentation.SendSuccessResponse(c, http.StatusCreated, "Payout recorded successfully (compat shim)", map[string]interface{}{
			"account_id":      accountID.String(),
			"disbursement_id": disbursement.ID.String(),
		})
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payout recorded successfully", finalResp.Account)
}

// --- Double-Entry Endpoints ---

// --- Batch Ledger Endpoints ---

// BatchLedgerEntryItemDTO is a single entry item in a batch request.
type BatchLedgerEntryItemDTO struct {
	AccountID   string `json:"account_id" validate:"required"`
	Amount      int64  `json:"amount" validate:"required,gt=0"`
	Currency    string `json:"currency,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description" validate:"required"`
	OccurredAt  string `json:"occurred_at,omitempty"`
	PropertyID  string `json:"property_id,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// BatchLedgerRequestDTO is the request body for batch ledger operations.
type BatchLedgerRequestDTO struct {
	EntryType string                    `json:"entry_type" validate:"required"`
	Entries   []BatchLedgerEntryItemDTO `json:"entries" validate:"required,min=1,max=100"`
}

// convertBatchDTO converts the HTTP DTO to the service-layer request.
func (h *AccountHandler) convertBatchDTO(dto BatchLedgerRequestDTO) (services.BatchLedgerRequest, error) {
	items := make([]services.BatchLedgerEntryItem, 0, len(dto.Entries))

	for i, entry := range dto.Entries {
		accountID, err := sharedDomain.ParseID(entry.AccountID)
		if err != nil {
			return services.BatchLedgerRequest{}, sharedDomain.NewDomainError("invalid_account_id",
				"Invalid account ID at index "+strconv.Itoa(i))
		}

		currency := entry.Currency
		if currency == "" {
			currency = "XOF"
		}

		occurredAt := time.Now().UTC()
		if entry.OccurredAt != "" {
			parsed, parseErr := parseOccurredAt(entry.OccurredAt)
			if parseErr != nil {
				return services.BatchLedgerRequest{}, sharedDomain.NewDomainError("invalid_occurred_at",
					"Invalid occurred_at at index "+strconv.Itoa(i)+". Use RFC3339 or YYYY-MM-DD format")
			}
			occurredAt = parsed
		}

		item := services.BatchLedgerEntryItem{
			AccountID:   accountID,
			Amount:      sharedDomain.NewMoneyFromMinorUnits(entry.Amount, currency),
			Category:    entry.Category,
			Description: entry.Description,
			OccurredAt:  occurredAt,
			Notes:       entry.Notes,
		}

		if entry.PropertyID != "" {
			propertyID, parseErr := sharedDomain.ParseID(entry.PropertyID)
			if parseErr != nil {
				return services.BatchLedgerRequest{}, sharedDomain.NewDomainError("invalid_property_id",
					"Invalid property ID at index "+strconv.Itoa(i))
			}
			item.PropertyID = &propertyID
		}

		items = append(items, item)
	}

	return services.BatchLedgerRequest{
		EntryType: dto.EntryType,
		Entries:   items,
	}, nil
}

// --- Agency Account Endpoints ---

// PostAgencyIncomeDTO is the request body for posting agency income.
type PostAgencyIncomeDTO struct {
	Amount      int64  `json:"amount" validate:"required,gt=0"`
	Currency    string `json:"currency,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description" validate:"required"`
	OccurredAt  string `json:"occurred_at,omitempty"`
	PropertyID  string `json:"property_id,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// PostAgencyExpenseDTO is the request body for posting agency expense.
type PostAgencyExpenseDTO struct {
	Amount      int64  `json:"amount" validate:"required,gt=0"`
	Currency    string `json:"currency,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description" validate:"required"`
	OccurredAt  string `json:"occurred_at,omitempty"`
	PropertyID  string `json:"property_id,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// =============================================================================
// P10 — Unified Ledger Filter Endpoints
// =============================================================================

// parseLedgerFiltersP10 extracts and validates all P10 filter params from c.Query.
// tabType is "renter", "owner", or "agency" — used for tab-specific validation.
// Returns (filters, deprecationHeaderSet, validationError).
// On validation error the handler should return immediately after this call.
func parseLedgerFiltersP10(c *gin.Context, tabType string) (domain.LedgerEntryFilters, bool, error) {
	var f domain.LedgerEntryFilters
	deprecationSet := false

	// ── Pagination handled by parsePagination separately ──

	// ── Date range ──
	if v := c.Query("date_from"); v != "" {
		parsed, err := parseOccurredAt(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_date_range", "Invalid date_from format. Use RFC3339 or YYYY-MM-DD", err)
			return f, false, err
		}
		f.DateFrom = &parsed
	}
	if v := c.Query("date_to"); v != "" {
		parsed, err := parseOccurredAt(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_date_range", "Invalid date_to format. Use RFC3339 or YYYY-MM-DD", err)
			return f, false, err
		}
		if len(v) == len("2006-01-02") {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
		f.DateTo = &parsed
	}
	if f.DateFrom != nil && f.DateTo != nil && f.DateFrom.After(*f.DateTo) {
		err := fmt.Errorf("date_from must be on or before date_to")
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"invalid_date_range", err.Error(), nil)
		return f, false, err
	}

	// ── property_id (UUID) ──
	if v := c.Query("property_id"); v != "" {
		pid, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_property_id", "property_id must be a valid UUID", err)
			return f, false, err
		}
		f.PropertyID = &pid
	}

	// ── property_code (partial match) ──
	if v := c.Query("property_code"); v != "" {
		if len(v) > 32 {
			err := fmt.Errorf("property_code must be at most 32 characters")
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_code_format", err.Error(), nil)
			return f, false, err
		}
		f.PropertyCode = &v
	}

	// ── renter_code (partial match) ──
	if v := c.Query("renter_code"); v != "" {
		if tabType == "agency" {
			// Strict-mode header: return error; otherwise silently ignore
			if c.GetHeader("X-Strict-Filters") == "true" {
				err := fmt.Errorf("renter_code is not applicable on the agency ledger")
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
					"renter_code_not_applicable", err.Error(), nil)
				return f, false, err
			}
			// silently ignore on agency tab
		} else {
			if len(v) > 32 {
				err := fmt.Errorf("renter_code must be at most 32 characters")
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
					"invalid_code_format", err.Error(), nil)
				return f, false, err
			}
			f.RenterCode = &v
		}
	}

	// ── category (movement-category, P10 rename of old entry_type) ──
	if v := c.Query("category"); v != "" {
		if _, ok := validCategories[v]; !ok {
			err := fmt.Errorf("invalid category: %q", v)
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_category",
				"Invalid category. Allowed: rent_collection, owner_period_payout, owner_advance_disbursement, owner_advance_recoupment, agency_commission_earned, agency_fee, vendor_payment, sales_commission, renter_refund, manual_adjustment, unknown",
				nil)
			return f, false, err
		}
		f.Category = v
	}

	// ── Legacy entry_type (deprecated — old category-meaning param) ──
	// If the caller sends entry_type with a legacy category value, accept it,
	// map it to Category, and emit deprecation headers.
	if v := c.Query("entry_type"); v != "" {
		if _, isLegacy := legacyCategoryValues[v]; isLegacy {
			// Accept and map to category
			f.Category = v
			log.Printf("[DEPRECATION] entry_type=%q used with legacy category meaning; use category= instead", v)
			c.Header("Deprecation", "true")
			c.Header("Sunset", sunsetDate)
			deprecationSet = true
		} else if _, isNewEntryType := validEntryTypes[v]; isNewEntryType {
			// New semantic: true entry_type column value
			f.EntryType = v
		} else {
			err := fmt.Errorf("invalid entry_type: %q", v)
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_entry_type",
				"Invalid entry_type. Allowed: charge, payment, credit, debit, refund, write_off",
				nil)
			return f, false, err
		}
	}

	// ── source_type ──
	if v := c.Query("source_type"); v != "" {
		if _, ok := validSourceTypes[v]; !ok {
			err := fmt.Errorf("invalid source_type: %q", v)
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_source_type",
				"Invalid source_type. Allowed: import_job, expense, rent_payment, manual, system",
				nil)
			return f, false, err
		}
		f.SourceType = v
	}

	// ── source_id (UUID) ──
	if v := c.Query("source_id"); v != "" {
		sid, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_source_id", "source_id must be a valid UUID", err)
			return f, false, err
		}
		f.SourceID = &sid
	}

	// ── counterparty_account_id (UUID) ──
	if v := c.Query("counterparty_account_id"); v != "" {
		cid, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_counterparty", "counterparty_account_id must be a valid UUID", err)
			return f, false, err
		}
		f.CounterpartyAccountID = &cid
	}

	// ── counterparty_owner_id (UUID) — renter-ledger only (§5.3).
	// Resolves to the owner_account for this owner, then filters
	// counterparty_account_id. Allows "View owner side" cross-link from renter rows.
	if v := c.Query("counterparty_owner_id"); v != "" {
		oid, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_counterparty_owner_id",
				"counterparty_owner_id must be a valid UUID", err)
			return f, false, err
		}
		f.CounterpartyOwnerID = &oid
	}

	// ── q (free-text search) ──
	if v := strings.TrimSpace(c.Query("q")); v != "" {
		if len(v) > 200 {
			v = v[:200]
		}
		f.Q = &v
	}

	// ── amount range ──
	if v := c.Query("amount_min"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			e := fmt.Errorf("amount_min must be a non-negative integer")
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_amount_range", e.Error(), nil)
			return f, false, e
		}
		f.AmountMin = &n
	}
	if v := c.Query("amount_max"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			e := fmt.Errorf("amount_max must be a non-negative integer")
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"invalid_amount_range", e.Error(), nil)
			return f, false, e
		}
		f.AmountMax = &n
	}
	if f.AmountMin != nil && f.AmountMax != nil && *f.AmountMax < *f.AmountMin {
		err := fmt.Errorf("amount_max must be >= amount_min")
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"invalid_amount_range", err.Error(), nil)
		return f, false, err
	}

	// ── status (tab-specific allow-list) ──
	if v := c.Query("status"); v != "" {
		switch tabType {
		case "agency":
			err := fmt.Errorf("status filter is not applicable on the agency ledger")
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"status_not_applicable", err.Error(), nil)
			return f, false, err
		case "renter":
			if _, ok := renterStatusAllowList[v]; !ok {
				err := fmt.Errorf("invalid status for renter ledger: %q", v)
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
					"invalid_status",
					"Invalid status for renter tab. Allowed: current, in_arrears, settling, awaiting_payment, awaiting_refund, in_collections, settled, written_off",
					nil)
				return f, false, err
			}
			f.Status = &v
		case "owner":
			if _, ok := ownerStatusAllowList[v]; !ok {
				err := fmt.Errorf("invalid status for owner ledger: %q", v)
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
					"invalid_status",
					"Invalid status for owner tab. Allowed: active, pending_payout, payout_processing, overpaid, suspended, closed",
					nil)
				return f, false, err
			}
			f.Status = &v
		}
	}

	return f, deprecationSet, nil
}

// --- Helpers ---

func (h *AccountHandler) extractContext(c *gin.Context) (userID, tenantID sharedDomain.ID, err error) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, sharedDomain.NewDomainError("unauthorized", "User not authenticated")
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, sharedDomain.NewDomainError("unauthorized", "Tenant not found")
	}

	userID, err = parseContextID(userIDVal, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return sharedDomain.ID{}, sharedDomain.ID{}, err
	}

	tenantID, err = parseContextID(tenantIDVal, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return sharedDomain.ID{}, sharedDomain.ID{}, err
	}

	return userID, tenantID, nil
}

// parseOccurredAt accepts both RFC3339 ("2026-02-15T00:00:00Z") and date-only ("2026-02-15") formats.
func parseOccurredAt(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t, nil
	}
	return time.Time{}, sharedDomain.NewDomainError("invalid_occurred_at", "Invalid occurred_at format. Use RFC3339 or YYYY-MM-DD")
}

func (h *AccountHandler) parsePagination(c *gin.Context) (page, pageSize int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

// TransactionLegResponse is a single leg in the GetTransactionLegs response.
type TransactionLegResponse struct {
	ID          string      `json:"id"`
	LegIndex    *int16      `json:"leg_index"`
	AccountType string      `json:"account_type"`
	EntryType   string      `json:"entry_type"`
	Amount      interface{} `json:"amount"`
	Description string      `json:"description"`
	OccurredAt  string      `json:"occurred_at"`
	Metadata    interface{} `json:"metadata,omitempty"`
}

// TransactionLegsResponse is the top-level data object for GetTransactionLegs.
type TransactionLegsResponse struct {
	TransactionID string                   `json:"transaction_id"`
	Legs          []TransactionLegResponse `json:"legs"`
	TotalCount    int                      `json:"total_count"`
}
