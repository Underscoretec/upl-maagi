package repositories

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
)

// RenterPortalRepository provides optimised read-only queries for the renter portal
// /me endpoints. All SQL targets RLS-protected tables and runs inside
// runInTenantTx on the pilot pool, so row-level security (the tenant GUC) is
// applied to every query. Queries are hand-rolled pgx (raw SQL) because they span
// several schemas (rental, financial, maintenance, messaging, documents, owner).
type RenterPortalRepository struct {
	pool *pgxpool.Pool
}

// NewRenterPortalRepository creates a new RenterPortalRepository.
func NewRenterPortalRepository(pool *pgxpool.Pool) *RenterPortalRepository {
	return &RenterPortalRepository{pool: pool}
}

// rebindPortal rewrites GORM-style `?` placeholders to pgx `$N` placeholders in
// order. The portal SQL uses `?` only as bind placeholders (no jsonb `?`
// operators), so a straight positional substitution is safe.
func rebindPortal(sqlText string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(sqlText); i++ {
		if sqlText[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
		} else {
			b.WriteByte(sqlText[i])
		}
	}
	return b.String()
}

// portalCollect runs a multi-row query and maps rows to T by column name (db tags).
func portalCollect[T any](ctx context.Context, tx pgx.Tx, sqlText string, args ...interface{}) ([]T, error) {
	rows, err := tx.Query(ctx, rebindPortal(sqlText), args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[T])
}

// portalOne runs a single-row query; ok=false when no row matched (mirrors the
// GORM Raw().Scan(&struct) behaviour of leaving the struct zero-valued).
func portalOne[T any](ctx context.Context, tx pgx.Tx, sqlText string, args ...interface{}) (T, bool, error) {
	items, err := portalCollect[T](ctx, tx, sqlText, args...)
	var zero T
	if err != nil {
		return zero, false, err
	}
	if len(items) == 0 {
		return zero, false, nil
	}
	return items[0], true, nil
}

// portalScalar runs a single-value query.
func portalScalar[T any](ctx context.Context, tx pgx.Tx, sqlText string, args ...interface{}) (T, error) {
	var v T
	err := tx.QueryRow(ctx, rebindPortal(sqlText), args...).Scan(&v)
	return v, err
}

// ─── result structs ──────────────────────────────────────────────────────────

// RenterAccountSummary provides a financial overview for the renter's account.
type RenterAccountSummary struct {
	CurrentMonthDue   float64 `json:"current_month_due"`
	CurrentMonthPaid  float64 `json:"current_month_paid"`
	TotalArrears      float64 `json:"total_arrears"` // sum of (amount_due - amount_paid) for overdue payments
	ArrearsCount      int     `json:"arrears_count"` // number of overdue payment periods
	OldestArrearsDate string  `json:"oldest_arrears_date,omitempty"`
	TotalPenalties    float64 `json:"total_penalties"` // sum of late_fee_amount
	PenaltiesCount    int     `json:"penalties_count"`
	TotalOutstanding  float64 `json:"total_outstanding"` // arrears + current month balance + penalties
	Currency          string  `json:"currency"`
}

// RenterDashboardData is the aggregated payload returned by GetRenterDashboard.
type RenterDashboardData struct {
	Leases             []RenterLeaseInfo     `json:"leases"`
	NextPayment        *NextPaymentInfo      `json:"next_payment"`
	RecentPayments     []RecentPaymentInfo   `json:"recent_payments"`
	MaintenanceCount   int64                 `json:"active_maintenance_count"`
	UnreadMessageCount int64                 `json:"unread_message_count"`
	UrgencyBanner      *UrgencyBannerInfo    `json:"urgency_banner,omitempty"`
	AccountSummary     *RenterAccountSummary `json:"account_summary,omitempty"`
}

// UrgencyBannerInfo provides urgency context for the dashboard banner.
type UrgencyBannerInfo struct {
	Type             string  `json:"type"` // "overdue", "due_soon", "lease_expiring"
	Message          string  `json:"message"`
	Amount           float64 `json:"amount,omitempty"`
	Currency         string  `json:"currency,omitempty"`
	DueDate          string  `json:"due_date,omitempty"`
	DaysLeft         int     `json:"days_left"`
	LeaseID          string  `json:"lease_id,omitempty"`
	TotalOutstanding float64 `json:"total_outstanding,omitempty"`
	ArrearsMonths    int     `json:"arrears_months,omitempty"`
}

// RenterLeaseInfo represents a single active lease entry for the dashboard.
type RenterLeaseInfo struct {
	LeaseID         string   `json:"lease_id"`
	LeaseNumber     string   `json:"lease_number"`
	Status          string   `json:"status"`
	PropertyID      string   `json:"property_id"`
	PropertyName    string   `json:"property_name"`
	Address         string   `json:"address"`
	UnitID          *string  `json:"unit_id,omitempty"`
	UnitNumber      *string  `json:"unit_number,omitempty"`
	UnitType        *string  `json:"unit_type,omitempty"`
	FloorNumber     *int     `json:"floor_number,omitempty"`
	Bedrooms        *int     `json:"bedrooms,omitempty"`
	Bathrooms       *int     `json:"bathrooms,omitempty"`
	TotalArea       *float64 `json:"total_area,omitempty"`
	DaysUntilExpiry *int     `json:"days_until_expiry,omitempty"`
	MonthlyRent     float64  `json:"monthly_rent"`
	Currency        string   `json:"currency"`
	PaymentDay      int      `json:"payment_day"`
	StartDate       string   `json:"start_date"`
	EndDate         string   `json:"end_date"`
	// BillingMode routes the service-layer re-point of the account summary onto
	// the invoice ledger for invoice-mode leases (IF-11 G2). "schedule" | "invoice".
	BillingMode string `json:"billing_mode,omitempty"`
}

// NextPaymentInfo represents the renter's next due payment.
type NextPaymentInfo struct {
	PaymentID string  `json:"payment_id"`
	LeaseID   string  `json:"lease_id"`
	DueDate   string  `json:"due_date"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Status    string  `json:"status"`
}

// RecentPaymentInfo represents a summarised payment history entry.
type RecentPaymentInfo struct {
	PaymentID   string  `json:"payment_id"`
	LeaseID     string  `json:"lease_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	PaymentDate *string `json:"payment_date,omitempty"`
	DueDate     string  `json:"due_date"`
	Status      string  `json:"status"`
}

// RenterLeaseDetail represents a full lease entry with property information.
type RenterLeaseDetail struct {
	LeaseID         string   `json:"lease_id"`
	LeaseNumber     string   `json:"lease_number"`
	Status          string   `json:"status"`
	PropertyID      string   `json:"property_id"`
	PropertyName    string   `json:"property_name"`
	Address         string   `json:"address"`
	UnitID          *string  `json:"unit_id,omitempty"`
	UnitNumber      *string  `json:"unit_number,omitempty"`
	UnitType        *string  `json:"unit_type,omitempty"`
	FloorNumber     *int     `json:"floor_number,omitempty"`
	Bedrooms        *int     `json:"bedrooms,omitempty"`
	Bathrooms       *int     `json:"bathrooms,omitempty"`
	TotalArea       *float64 `json:"total_area,omitempty"`
	DaysUntilExpiry *int     `json:"days_until_expiry,omitempty"`
	MonthlyRent     float64  `json:"monthly_rent"`
	Currency        string   `json:"currency"`
	PaymentDay      int      `json:"payment_day"`
	StartDate       string   `json:"start_date"`
	EndDate         string   `json:"end_date"`
	AutoRenew       bool     `json:"auto_renew"`
	ContractURL     *string  `json:"contract_url,omitempty"`
	CreatedAt       string   `json:"created_at"`
}

// RenterPaymentDetail represents a payment row for the payment history endpoint.
type RenterPaymentDetail struct {
	PaymentID      string  `json:"payment_id"`
	LeaseID        string  `json:"lease_id"`
	PropertyName   string  `json:"property_name"`
	PeriodStart    string  `json:"period_start"`
	PeriodEnd      string  `json:"period_end"`
	DueDate        string  `json:"due_date"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	PaidAmount     float64 `json:"paid_amount"`
	Balance        float64 `json:"balance"`
	Status         string  `json:"status"`
	PaymentDate    *string `json:"payment_date,omitempty"`
	PaymentMethod  *string `json:"payment_method,omitempty"`
	Reference      *string `json:"reference_number,omitempty"`
	LateFeeAmount  float64 `json:"late_fee_amount"`
	LateFeeApplied bool    `json:"late_fee_applied"`
	TotalWithFees  float64 `json:"total_with_fees"`        // amount + late_fee_amount
	PaymentType    string  `json:"payment_type,omitempty"` // "rent", "opening_balance", etc.
}

// RenterMessageInfo represents a message visible to the renter.
type RenterMessageInfo struct {
	MessageID     string  `json:"message_id"`
	SenderType    string  `json:"sender_type"`
	SenderID      string  `json:"sender_id"`
	RecipientType string  `json:"recipient_type"`
	RecipientID   string  `json:"recipient_id"`
	Topic         *string `json:"topic,omitempty"`
	MessageText   string  `json:"message_text"`
	PropertyID    *string `json:"property_id,omitempty"`
	ReadAt        *string `json:"read_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
}

// PaginatedRenterLeases wraps a lease list with pagination metadata.
type PaginatedRenterLeases struct {
	Leases      []RenterLeaseDetail `json:"leases"`
	Page        int                 `json:"page"`
	Limit       int                 `json:"limit"`
	Total       int64               `json:"total"`
	TotalPages  int                 `json:"total_pages"`
	HasNext     bool                `json:"has_next"`
	HasPrevious bool                `json:"has_previous"`
}

// PaginatedRenterPayments wraps a payment list with pagination metadata.
type PaginatedRenterPayments struct {
	Payments    []RenterPaymentDetail `json:"payments"`
	Page        int                   `json:"page"`
	Limit       int                   `json:"limit"`
	Total       int64                 `json:"total"`
	TotalPages  int                   `json:"total_pages"`
	HasNext     bool                  `json:"has_next"`
	HasPrevious bool                  `json:"has_previous"`
}

// PaginatedRenterMessages wraps a message list with pagination metadata.
type PaginatedRenterMessages struct {
	Messages    []RenterMessageInfo `json:"messages"`
	Page        int                 `json:"page"`
	Limit       int                 `json:"limit"`
	Total       int64               `json:"total"`
	TotalPages  int                 `json:"total_pages"`
	HasNext     bool                `json:"has_next"`
	HasPrevious bool                `json:"has_previous"`
}

// RenterDocumentInfo represents a document visible to the renter.
type RenterDocumentInfo struct {
	DocumentID   string   `json:"document_id"`
	DocumentType string   `json:"document_type"` // invoice, receipt, lease_agreement
	Title        string   `json:"title"`
	Amount       *float64 `json:"amount,omitempty"`
	Currency     *string  `json:"currency,omitempty"`
	Status       string   `json:"status"`
	DocumentDate string   `json:"document_date"`
	LeaseID      *string  `json:"lease_id,omitempty"`
	LeaseNumber  *string  `json:"lease_number,omitempty"`
	DownloadURL  *string  `json:"download_url,omitempty"`
}

// PaginatedRenterDocuments wraps a document list with pagination metadata.
type PaginatedRenterDocuments struct {
	Documents   []RenterDocumentInfo `json:"documents"`
	Page        int                  `json:"page"`
	Limit       int                  `json:"limit"`
	Total       int64                `json:"total"`
	TotalPages  int                  `json:"total_pages"`
	HasNext     bool                 `json:"has_next"`
	HasPrevious bool                 `json:"has_previous"`
}

// DocumentFilters holds optional filter parameters for GetRenterDocuments.
type DocumentFilters struct {
	LeaseID      *domain.ID
	DocumentType string // invoice, receipt, lease_agreement
	Page         int
	Limit        int
}

// ─── pagination helper ────────────────────────────────────────────────────────

func renterPortalPaginate(page, limit int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit, (page - 1) * limit
}

func renterPortalTotalPages(total int64, limit int) int {
	if limit <= 0 {
		return 0
	}
	pages := int(total) / limit
	if int(total)%limit > 0 {
		pages++
	}
	return pages
}

// ─── GetRenterDashboard ───────────────────────────────────────────────────────

// getAccountSummaryTx computes the renter's financial account overview (current
// month figures, arrears, penalties) on an existing tx.
func (r *RenterPortalRepository) getAccountSummaryTx(ctx context.Context, tx pgx.Tx, renterID, tenantID domain.ID) (*RenterAccountSummary, error) {
	type summaryRow struct {
		CurrentMonthDue   float64    `db:"current_month_due"`
		CurrentMonthPaid  float64    `db:"current_month_paid"`
		TotalArrears      float64    `db:"total_arrears"`
		ArrearsCount      int        `db:"arrears_count"`
		OldestArrearsDate *time.Time `db:"oldest_arrears_date"`
		TotalPenalties    float64    `db:"total_penalties"`
		PenaltiesCount    int        `db:"penalties_count"`
		Currency          string     `db:"currency"`
	}

	summarySQL := `
		SELECT
			COALESCE(SUM(CASE
				WHEN DATE_TRUNC('month', COALESCE(rp.due_date, rp.period_start)) = DATE_TRUNC('month', CURRENT_DATE)
				THEN COALESCE((rp.amount_due->>'amount')::numeric, 0)
				ELSE 0
			END), 0)                                                               AS current_month_due,
			COALESCE(SUM(CASE
				WHEN DATE_TRUNC('month', COALESCE(rp.due_date, rp.period_start)) = DATE_TRUNC('month', CURRENT_DATE)
				THEN COALESCE((rp.amount_paid->>'amount')::numeric, rp.paid_amount, 0)
				ELSE 0
			END), 0)                                                               AS current_month_paid,
			COALESCE(SUM(CASE
				WHEN rp.status = 'overdue'
				  OR (rp.status = 'pending' AND COALESCE(rp.due_date, rp.period_start) < CURRENT_DATE)
				THEN GREATEST(
					COALESCE((rp.amount_due->>'amount')::numeric, 0) -
					COALESCE((rp.amount_paid->>'amount')::numeric, rp.paid_amount, 0),
					0
				)
				ELSE 0
			END), 0)                                                               AS total_arrears,
			COALESCE(COUNT(*) FILTER (
				WHERE rp.status = 'overdue'
				   OR (rp.status = 'pending' AND COALESCE(rp.due_date, rp.period_start) < CURRENT_DATE)
			), 0)::int                                                             AS arrears_count,
			MIN(CASE
				WHEN rp.status = 'overdue'
				  OR (rp.status = 'pending' AND COALESCE(rp.due_date, rp.period_start) < CURRENT_DATE)
				THEN COALESCE(rp.due_date, rp.period_start)
				ELSE NULL
			END)                                                                   AS oldest_arrears_date,
			COALESCE(SUM(CASE
				WHEN rp.late_fee_applied = true
				THEN COALESCE((rp.late_fee_amount->>'amount')::numeric, 0)
				ELSE 0
			END), 0)                                                               AS total_penalties,
			COALESCE(COUNT(*) FILTER (WHERE rp.late_fee_applied = true), 0)::int  AS penalties_count,
			COALESCE(MAX(rp.amount_due->>'currency'), MAX(l.monthly_rent->>'currency'), 'XOF') AS currency
		FROM rental.rent_payments rp
		JOIN rental.leases l ON l.id = rp.lease_id
		WHERE l.renter_id = ?
		  AND l.tenant_id = ?
		  AND l.status = 'active'
		  AND l.deleted_at IS NULL
	`
	row, _, err := portalOne[summaryRow](ctx, tx, summarySQL, renterID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to compute account summary: %w", err)
	}

	currentMonthBalance := row.CurrentMonthDue - row.CurrentMonthPaid
	if currentMonthBalance < 0 {
		currentMonthBalance = 0
	}
	totalOutstanding := row.TotalArrears + currentMonthBalance + row.TotalPenalties

	summary := &RenterAccountSummary{
		CurrentMonthDue:  row.CurrentMonthDue,
		CurrentMonthPaid: row.CurrentMonthPaid,
		TotalArrears:     row.TotalArrears,
		ArrearsCount:     row.ArrearsCount,
		TotalPenalties:   row.TotalPenalties,
		PenaltiesCount:   row.PenaltiesCount,
		TotalOutstanding: totalOutstanding,
		Currency:         row.Currency,
	}
	if row.OldestArrearsDate != nil {
		summary.OldestArrearsDate = row.OldestArrearsDate.Format("2006-01-02")
	}
	return summary, nil
}

// ─── GetRenterLeases ──────────────────────────────────────────────────────────

// LeaseFilters holds optional filter parameters for GetRenterLeases.
type LeaseFilters struct {
	Status string
	Page   int
	Limit  int
}

// ─── GetRenterPayments ────────────────────────────────────────────────────────

// PaymentFilters holds optional filter parameters for GetRenterPayments.
type PaymentFilters struct {
	Year    int
	LeaseID *domain.ID
	Status  string
	Page    int
	Limit   int
}

// ─── GetRenterMessages ────────────────────────────────────────────────────────

// MessageFilters holds optional filter parameters for GetRenterMessages.
type MessageFilters struct {
	Unread bool
	Page   int
	Limit  int
}

// ─── CreateMessage ────────────────────────────────────────────────────────────

// CreateMessageInput carries the data needed to send a message to the agency.
type CreateMessageInput struct {
	TenantID    domain.ID
	SenderID    domain.ID // renter's user ID
	RecipientID domain.ID // agency admin user ID
	Topic       string
	MessageText string
	PropertyID  *domain.ID
}

// ─── GetRenterDocuments ───────────────────────────────────────────────────────

// ─── GetDocumentDownloadURL ───────────────────────────────────────────────────
