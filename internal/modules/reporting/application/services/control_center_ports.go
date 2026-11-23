package services

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// control_center_ports.go — Financial Control Center aggregation (Build 2,
// docs/proposals/agency/finance-control-center-and-clearance.md §4). Two
// narrow, consumer-owned read ports over financial's EXISTING Collections
// (F2a) and Disbursement KPI reads — mirroring the KPIReader/
// CollectionRateReader precedent in agency_overview_service.go: each port is
// a single method, uses only context + shared/domain.ID (+ primitives), and
// returns a LOCAL DTO rather than a financial/application/services or
// financial/domain type, so neither port grows the cross-module coupling
// ratchet (internal/architecture/cross_module_baseline.txt only allows
// shrinking that set).
//
// Adapters are NOT wired in financial_startup.go like CollectionRateReader —
// unlike InvoiceService, both financial.CollectionsService and
// financial.DisbursementService are constructed inside
// FinancialModule.RegisterRoutes (financial_routes.go), which runs AFTER
// every module's Startup. Wiring these two ports therefore follows the
// FinancialReportsProvider/PayeeResolver precedent instead: adapters are
// defined in cmd/api/main.go and wired in cmd/api/init_modules.go, AFTER
// registerModuleRoutes(app).

// CollectionsKPISummary mirrors financial's CollectionsKPITotals (amount in
// minor units + count, per bucket). Duplicated here rather than imported —
// see the port-boundary note above.
type CollectionsKPISummary struct {
	ReceivedThisMonthAmount int64
	ReceivedThisMonthCount  int64
	InTransitAmount         int64
	InTransitCount          int64
	ToBeMatchedAmount       int64
	ToBeMatchedCount        int64
	ReconciledAmount        int64
	ReconciledCount         int64
	ReadyToPayAmount        int64
	ReadyToPayCount         int64
	Currency                string
}

// CollectionsKPIReader is the Control Center's consumer-owned port over the
// Collections workspace's existing header-KPI read (F2a;
// CollectionsService.GetKPIs / collectionsReader.GetKPIs,
// internal/modules/financial/application/services/collections_service.go:78)
// plus its "exceptions" tab list read (CollectionsService.ListCollections,
// Tab: "exceptions"). Satisfied by an adapter over
// *financialServices.CollectionsService.
type CollectionsKPIReader interface {
	// GetCollectionsKPIs returns the Collections workspace header KPIs for
	// [periodFrom, periodTo]. received_this_month/reconciled are bound to the
	// period by the underlying financial query (collections.sql); the
	// adapter (cmd/api/main.go's collectionsKPIReaderAdapter) ADDITIONALLY
	// re-derives InTransitAmount/InTransitCount scoped to the SAME period (by
	// payment date — Fix 1, finance-control-center-and-clearance.md), so
	// every bucket this method returns now reflects the requested month, not
	// an always-unbounded current queue.
	GetCollectionsKPIs(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time) (CollectionsKPISummary, error)

	// GetCollectionsExceptions returns up to limit rows from the Collections
	// workspace's "exceptions" tab (flagged + failed/disputed incoming
	// payments; see collections.sql's tab predicate) whose payment date falls
	// in [periodFrom, periodTo], newest-received first, plus the TOTAL
	// matching row count (which may exceed limit — used for
	// ControlCenterResponse.ExceptionsCount).
	GetCollectionsExceptions(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time, limit int) ([]ControlCenterExceptionItem, int, error)
}

// DisbursementKPISummary is the Control Center's view of the disbursement
// pipeline: the four "awaiting action" pending buckets (mirrors
// dto.DisbursementKPIResponse, disbursement_dto.go:137) plus Blocked
// (status=failed) — a bucket the existing /disbursements/kpis HANDLER route
// does not surface (disbursement_handler.go:296 only loops draft/
// pending_signature/deposited/confirmed).
type DisbursementKPISummary struct {
	PendingSignatureCount    int64
	PendingSignatureTotal    int64
	PendingDepositCount      int64
	PendingDepositTotal      int64
	PendingConfirmationCount int64
	PendingConfirmationTotal int64
	PendingValidationCount   int64
	PendingValidationTotal   int64
	BlockedCount             int64
	BlockedTotal             int64
	Currency                 string

	// Payables panel sub-counts (mockup page 31; mirrors
	// financialServices.DisbursementKPIAggregate's same-named fields — see
	// disbursement_service.go's GetKPIAggregate for the exact derivation).
	OwnersReadyCount             int64
	SuppliersReadyCount          int64
	BatchesAwaitingApprovalCount int64
}

// DisbursementKPIReader is the Control Center's consumer-owned port over the
// disbursement pipeline's pending/blocked buckets, plus the blocked-rows list
// behind the priority-exceptions queue. Satisfied by an adapter over
// *financialServices.DisbursementService.GetKPIAggregate/List (a new
// service-level aggregate that reuses List/bucket logic — see
// disbursement_service.go — rather than duplicating the handler's loop here).
type DisbursementKPIReader interface {
	// GetDisbursementKPIs returns the disbursement pipeline's buckets for
	// disbursements whose created_at falls in [periodFrom, periodTo] — Fix 1,
	// finance-control-center-and-clearance.md: AmountToPay/Payables now
	// reflect the SELECTED month, not an always-unbounded current queue.
	GetDisbursementKPIs(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time) (DisbursementKPISummary, error)

	// GetBlockedDisbursements returns up to limit owner/vendor disbursements
	// in status=failed whose created_at falls in [periodFrom, periodTo]
	// (newest-failed first), plus the TOTAL matching owner+vendor count
	// (which may exceed limit — used for ControlCenterResponse.
	// ExceptionsCount). Other payee types (renter/tax_authority/other) are
	// deliberately excluded — the mockup's priority-exceptions table only
	// names owner_payment/supplier_invoice rows.
	GetBlockedDisbursements(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time, limit int) ([]ControlCenterExceptionItem, int, error)
}

// ControlCenterExceptionItem is one row contributed by a Control Center
// exception source (Collections' exceptions tab, or blocked disbursements)
// BEFORE it is converted to the public ControlCenterException shape —
// buildControlCenterExceptions derives Description/Action/LinkTarget from
// Type and SLA from OccurredAt (see control_center_service.go).
type ControlCenterExceptionItem struct {
	// Type is "receipt" (flagged incoming payment, awaiting matching),
	// "fund_transfer" (failed/disputed incoming payment), "owner_payment"
	// (blocked owner disbursement), or "supplier_invoice" (blocked vendor
	// disbursement).
	Type        string
	Amount      int64
	Currency    string
	Responsible string    // payer/payee display name, best-effort
	OccurredAt  time.Time // payment_date / disbursement failed_at(or created_at) — drives SLA + ordering
}
