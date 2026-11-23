package services

// PaymentCenterService implements the ad-hoc payment recording endpoints and
// the KPI dashboard for the Payment Center page.
//
// Ad-hoc endpoints (P6c):
//   POST /api/v1/payments/vendor         — RecordVendorPayment
//   POST /api/v1/payments/renter-refund  — RecordRenterRefund
//
// KPI dashboard (P0a):
//   GET  /api/v1/payments/center-kpi    — GetPaymentCenterKPI
//
// Both write methods run in sync-projection mode: they call
// TransactionService.CreateTransaction which saves the outbox event, then the
// LedgerProjector.ProjectInline is called inside the same DB transaction so that
// ledger entries are visible before the HTTP response returns.

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// PaymentCenterKPIRequest describes the period for which KPIs are computed.
// Both DateFrom and DateTo are inclusive. If DateTo is zero it defaults to the
// end of the current day. If DateFrom is also zero the query is unbounded (all-time).
type PaymentCenterKPIRequest struct {
	DateFrom time.Time
	DateTo   time.Time
	// AllTime overrides DateFrom/DateTo and returns aggregates across the full
	// history of the tenant.
	AllTime bool
}

// PaymentCenterKPIResponse is the serialisable response for GET .../center-kpi.
// All money amounts are in the tenant's ledger currency (XOF for KCRA).
// commission_amount in financial.transactions is a JSON column with the shape
// {"amount": <int64>, "currency": "<ISO>"}. We read the JSONB path here.
type PaymentCenterKPIResponse struct {
	// Period echo — what interval was actually queried.
	PeriodFrom string `json:"period_from"`
	PeriodTo   string `json:"period_to"`
	// AllTime is true when the query was unbounded (no date filter applied).
	AllTime bool `json:"all_time"`

	// KPI values — amounts in minor units (e.g. centimes for XOF, though XOF
	// has exponent 0 so minor-units == whole-units).
	TotalRentCollected  moneyKPI `json:"total_rent_collected"`
	TotalCommissions    moneyKPI `json:"total_commissions"`
	TotalExpenses       moneyKPI `json:"total_expenses"`
	NetRevenue          moneyKPI `json:"net_revenue"`

	// Collection performance derived metrics.
	CollectionRate      float64 `json:"collection_rate"`
	AverageDaysToCollect int64  `json:"average_days_to_collect"`
	OverdueAmount       moneyKPI `json:"overdue_amount"`

	// HasData is false when the selected period returned no transactions.
	// The frontend uses this to trigger the "no data" banner.
	HasData bool `json:"has_data"`

	// TransactionCount is the total number of transactions found in the period
	// (useful for debugging and for the "all-time" fallback label).
	TransactionCount int64 `json:"transaction_count"`
}

// moneyKPI is the money shape used in PaymentCenterKPIResponse.
type moneyKPI struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// GetPaymentCenterKPI aggregates the four KPI values for the Payment Center
// page directly from financial.transactions, scoped to the caller's tenant.
//
// Query strategy: single SQL pass with conditional aggregation by category,
// avoiding N+1 queries.
//
//   SELECT
//     category,
//     COALESCE(SUM((amount->>'amount')::bigint), 0)            AS total_amount,
//     COALESCE(SUM((commission_amount->>'amount')::bigint), 0) AS total_commission,
//     COUNT(*)                                                  AS tx_count
//   FROM financial.transactions
//   WHERE tenant_id = $1
//     AND transaction_date BETWEEN $2 AND $3
//     AND category IN ('rent_collection','vendor_payment')
//   GROUP BY category
func (s *PaymentCenterService) GetPaymentCenterKPI(
	ctx context.Context,
	tenantID sharedDomain.ID,
	req PaymentCenterKPIRequest,
) (*PaymentCenterKPIResponse, error) {
	// Determine the effective query window.
	now := time.Now().UTC()
	from := req.DateFrom
	to := req.DateTo
	if to.IsZero() {
		to = now
	}
	allTime := req.AllTime || from.IsZero()

	// Aggregation runs in the driver-free reader (pgx over the RLS-fenced pool).
	rentAmount, rentCommission, rentCount, vendorAmount, totalCount, currency, err := s.kpiReader.PaymentCenterKPITotals(ctx, tenantID, allTime, from, to)
	if err != nil {
		return nil, fmt.Errorf("GetPaymentCenterKPI: query failed: %w", err)
	}

	// Net revenue = commissions earned − expenses paid.
	netRevenue := rentCommission - vendorAmount

	// Collection rate: computed only when there are rent transactions.
	var collectionRate float64
	if rentCount > 0 {
		// TODO(P0a): refine with overdue lease logic once rental.leases is joined;
		// for now use a placeholder of 100% when we have any rent collections.
		collectionRate = 100
	}

	periodFrom := ""
	periodTo := ""
	if !allTime {
		periodFrom = from.Format("2006-01-02")
		periodTo = to.Format("2006-01-02")
	}

	resp := &PaymentCenterKPIResponse{
		PeriodFrom: periodFrom,
		PeriodTo:   periodTo,
		AllTime:    allTime,
		TotalRentCollected: moneyKPI{Amount: rentAmount, Currency: currency},
		TotalCommissions:   moneyKPI{Amount: rentCommission, Currency: currency},
		TotalExpenses:      moneyKPI{Amount: vendorAmount, Currency: currency},
		NetRevenue:         moneyKPI{Amount: netRevenue, Currency: currency},
		CollectionRate:     collectionRate,
		AverageDaysToCollect: 0, // placeholder — requires lease join (P0a note)
		OverdueAmount:      moneyKPI{Amount: 0, Currency: currency},
		HasData:            totalCount > 0,
		TransactionCount:   totalCount,
	}

	return resp, nil
}

// RecordVendorPaymentRequest is the payload for POST /api/v1/payments/vendor.
type RecordVendorPaymentRequest struct {
	// VendorID is the UUID of the vendor receiving the payment.
	VendorID        sharedDomain.ID    `json:"vendor_id"`
	VendorName      string             `json:"vendor_name"`
	// Amount of the payment.
	Amount          sharedDomain.Money `json:"amount"`
	// ReferenceNumber is an optional external invoice or PO reference.
	ReferenceNumber string             `json:"reference_number,omitempty"`
	// Notes is free-form context captured at recording time.
	Notes           string             `json:"notes,omitempty"`
	// PropertyID is optional — links payment to a specific property.
	PropertyID      *sharedDomain.ID   `json:"property_id,omitempty"`
}

// RecordVendorPaymentResponse is returned by POST /api/v1/payments/vendor.
type RecordVendorPaymentResponse struct {
	TransactionID string             `json:"transaction_id"`
	VendorID      string             `json:"vendor_id"`
	Amount        sharedDomain.Money `json:"amount"`
	Status        string             `json:"status"`
}

// RecordRenterRefundRequest is the payload for POST /api/v1/payments/renter-refund.
type RecordRenterRefundRequest struct {
	// RenterID is the UUID of the renter receiving the refund.
	RenterID        sharedDomain.ID    `json:"renter_id"`
	RenterName      string             `json:"renter_name"`
	// Amount of the refund.
	Amount          sharedDomain.Money `json:"amount"`
	// Reason is one of: security_deposit, overpayment, other.
	Reason          string             `json:"reason"`
	// ReferenceNumber is an optional external reference.
	ReferenceNumber string             `json:"reference_number,omitempty"`
	// Notes is free-form context.
	Notes           string             `json:"notes,omitempty"`
}

// RecordRenterRefundResponse is returned by POST /api/v1/payments/renter-refund.
type RecordRenterRefundResponse struct {
	TransactionID string             `json:"transaction_id"`
	RenterID      string             `json:"renter_id"`
	Amount        sharedDomain.Money `json:"amount"`
	Reason        string             `json:"reason"`
	Status        string             `json:"status"`
}

// validRefundReasons is the closed set of accepted reason values.
var validRefundReasons = map[string]bool{
	"security_deposit": true,
	"overpayment":      true,
	"other":            true,
}

// paymentCenterKPIReader is the driver-free read port for the Payment Center KPI
// aggregation. Implemented by *repositories.PaymentCenterKPIReader (pgx).
type paymentCenterKPIReader interface {
	PaymentCenterKPITotals(ctx context.Context, tenantID sharedDomain.ID, allTime bool, from, to time.Time) (rentAmount, rentCommission, rentCount, vendorAmount, totalCount int64, currency string, err error)
}

// PaymentCenterService handles ad-hoc payment recording that does not go
// through the full batch pipeline.
type PaymentCenterService struct {
	transactionService *TransactionService
	ledgerProjector    ledgerInlineProjector // ctx-only (reuses the port in ledger_service.go)
	kpiReader          paymentCenterKPIReader
	logger             sharedDomain.Logger

	// tx is the unit-of-work boundary the record-payment write paths run on
	// (WithinTenantTx → CreateTransactionCtx + ProjectInlineCtx). Wired via
	// WithTxManager; must be non-nil for those paths.
	tx persistence.TxManager
}

// WithTxManager wires the unit-of-work boundary the RecordVendorPayment /
// RecordRenterRefund write paths run on. Returns the receiver for chaining.
func (s *PaymentCenterService) WithTxManager(tx persistence.TxManager) *PaymentCenterService {
	s.tx = tx
	return s
}

// NewPaymentCenterService creates a new PaymentCenterService.
func NewPaymentCenterService(
	transactionService *TransactionService,
	ledgerProjector ledgerInlineProjector,
	kpiReader paymentCenterKPIReader,
	logger sharedDomain.Logger,
) *PaymentCenterService {
	return &PaymentCenterService{
		transactionService: transactionService,
		ledgerProjector:    ledgerProjector,
		kpiReader:          kpiReader,
		logger:             logger,
	}
}

// RecordVendorPayment records an ad-hoc vendor payment and materialises the
// paired ledger entries synchronously.
//
//   POST /api/v1/payments/vendor
//
// Payload shape:
//
//	{
//	  "vendor_id":        "<uuid>",
//	  "vendor_name":      "Acme Plumbing",
//	  "amount":           {"amount": 150000, "currency": "XOF"},
//	  "reference_number": "INV-2026-042",   // optional
//	  "notes":            "Bathroom repair", // optional
//	  "property_id":      "<uuid>"           // optional
//	}
func (s *PaymentCenterService) RecordVendorPayment(
	ctx context.Context,
	req RecordVendorPaymentRequest,
	tenantID sharedDomain.ID,
	recordedBy sharedDomain.ID,
) (*RecordVendorPaymentResponse, error) {
	if req.VendorName == "" {
		return nil, sharedDomain.NewDomainError("validation_error", "vendor_name is required")
	}
	if req.Amount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError("validation_error", "amount must be greater than zero")
	}
	if req.Amount.Currency == "" {
		return nil, sharedDomain.NewDomainError("validation_error", "amount.currency is required")
	}

	// Resolve property ID for the transaction (use tenant as placeholder when absent).
	propertyID := tenantID
	if req.PropertyID != nil {
		propertyID = *req.PropertyID
	}

	description := fmt.Sprintf("Vendor payment to %s", req.VendorName)
	if req.ReferenceNumber != "" {
		description += fmt.Sprintf(" (ref: %s)", req.ReferenceNumber)
	}

	txReq := CreateTransactionRequest{
		TransactionType: "vendor_payment",
		Category:        domain.CategoryVendorPayment,
		Description:     description,
		Amount:          req.Amount,
		ClientID:        req.VendorID,
		ClientName:      req.VendorName,
		AgentID:         recordedBy,
		AgentName:       "agency",
		PropertyID:      propertyID,
		PropertyTitle:   "N/A",
		SourceType:      "manual_vendor_payment",
		Notes:           req.Notes,
	}

	var createdTxID string

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		transaction, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, recordedBy)
		if err != nil {
			return fmt.Errorf("create transaction: %w", err)
		}
		createdTxID = transaction.ID.String()

		if s.ledgerProjector != nil {
			if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, transaction); projErr != nil {
				s.logger.Warn("vendor payment ledger projection failed (non-fatal)",
					sharedDomain.Field{Key: "transaction_id", Value: transaction.ID},
					sharedDomain.Field{Key: "error", Value: projErr.Error()},
				)
				// non-fatal: ledger will be materialised async by the outbox worker
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &RecordVendorPaymentResponse{
		TransactionID: createdTxID,
		VendorID:      req.VendorID.String(),
		Amount:        req.Amount,
		Status:        "recorded",
	}, nil
}

// RecordRenterRefund records an ad-hoc renter refund and materialises the
// paired ledger entries synchronously.
//
//   POST /api/v1/payments/renter-refund
//
// Payload shape:
//
//	{
//	  "renter_id":        "<uuid>",
//	  "renter_name":      "Jean Dupont",
//	  "amount":           {"amount": 50000, "currency": "XOF"},
//	  "reason":           "security_deposit",  // security_deposit | overpayment | other
//	  "reference_number": "REF-2026-007",      // optional
//	  "notes":            "Deposit refund"     // optional
//	}
func (s *PaymentCenterService) RecordRenterRefund(
	ctx context.Context,
	req RecordRenterRefundRequest,
	tenantID sharedDomain.ID,
	recordedBy sharedDomain.ID,
) (*RecordRenterRefundResponse, error) {
	if req.RenterName == "" {
		return nil, sharedDomain.NewDomainError("validation_error", "renter_name is required")
	}
	if req.Amount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError("validation_error", "amount must be greater than zero")
	}
	if req.Amount.Currency == "" {
		return nil, sharedDomain.NewDomainError("validation_error", "amount.currency is required")
	}
	if !validRefundReasons[req.Reason] {
		return nil, sharedDomain.NewDomainError("validation_error",
			"reason must be one of: security_deposit, overpayment, other")
	}

	description := fmt.Sprintf("Renter refund to %s (%s)", req.RenterName, req.Reason)
	if req.ReferenceNumber != "" {
		description += fmt.Sprintf(" — ref: %s", req.ReferenceNumber)
	}

	txReq := CreateTransactionRequest{
		TransactionType: "renter_refund",
		Category:        domain.CategoryRenterRefund,
		Description:     description,
		Amount:          req.Amount,
		ClientID:        req.RenterID,
		ClientName:      req.RenterName,
		AgentID:         recordedBy,
		AgentName:       "agency",
		PropertyID:      tenantID, // no single property — use tenant as placeholder
		PropertyTitle:   "N/A",
		SourceType:      "manual_renter_refund",
		Notes:           req.Notes,
	}

	var createdTxID string

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		transaction, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, recordedBy)
		if err != nil {
			return fmt.Errorf("create transaction: %w", err)
		}
		createdTxID = transaction.ID.String()

		if s.ledgerProjector != nil {
			if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, transaction); projErr != nil {
				s.logger.Warn("renter refund ledger projection failed (non-fatal)",
					sharedDomain.Field{Key: "transaction_id", Value: transaction.ID},
					sharedDomain.Field{Key: "error", Value: projErr.Error()},
				)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &RecordRenterRefundResponse{
		TransactionID: createdTxID,
		RenterID:      req.RenterID.String(),
		Amount:        req.Amount,
		Reason:        req.Reason,
		Status:        "recorded",
	}, nil
}
