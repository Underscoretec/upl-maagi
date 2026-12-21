package dto

import (
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MoneyDTO carries monetary value in the request.
type MoneyDTO struct {
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required,len=3"`
}

// MoneyResponseDTO carries monetary value in the response, in both minor and major units.
type MoneyResponseDTO struct {
	Amount      int64   `json:"amount"`       // minor units (e.g. centimes)
	AmountMajor float64 `json:"amount_major"` // major units (e.g. francs)
	Currency    string  `json:"currency"`
}

// MoneyToResponse is the exported alias used by other handler files in the handlers package.
func MoneyToResponse(m sharedDomain.Money) MoneyResponseDTO {
	return moneyToResponseDTO(m)
}

func moneyToResponseDTO(m sharedDomain.Money) MoneyResponseDTO {
	// Convert minor units to major using the currency's ISO 4217 exponent.
	// XOF (exponent=0): 25000 → 25000 (no conversion — already whole francs)
	// USD (exponent=2): 5000  → 50.00 (divide by 100)
	// The old code hardcoded / 100.0 which was wrong for zero-decimal currencies.
	exp := sharedDomain.GetCurrencyExponent(m.Currency)
	divisor := 1.0
	for i := 0; i < exp; i++ {
		divisor *= 10
	}
	return MoneyResponseDTO{
		Amount:      m.Amount,
		AmountMajor: float64(m.Amount) / divisor,
		Currency:    m.Currency,
	}
}

func moneyPtrToResponseDTO(m *sharedDomain.Money) *MoneyResponseDTO {
	if m == nil {
		return nil
	}
	r := moneyToResponseDTO(*m)
	return &r
}

// CreateExpenseRequest is the request body for POST /expenses.
type CreateExpenseRequest struct {
	Category     string                 `json:"category" binding:"required"`
	Subcategory  string                 `json:"subcategory,omitempty"`
	Description  string                 `json:"description" binding:"required,min=1,max=2000"`
	Reference    string                 `json:"reference,omitempty"`
	Amount       MoneyDTO               `json:"amount" binding:"required"`
	TaxAmount    *MoneyDTO              `json:"tax_amount,omitempty"`
	BearerType   string                 `json:"bearer_type" binding:"required,oneof=owner renter agency passthrough"`
	BearerID     *string                `json:"bearer_id,omitempty"`
	PropertyID   *string                `json:"property_id,omitempty"`
	UnitID       *string                `json:"unit_id,omitempty"`
	LeaseID      *string                `json:"lease_id,omitempty"`
	VendorID     *string                `json:"vendor_id,omitempty"`
	IncurredDate string                 `json:"incurred_date" binding:"required"` // RFC3339 or YYYY-MM-DD
	DueDate      *string                `json:"due_date,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	ExpenseLineDTO
}

// ExpenseLineDTO carries the statement-line attributes of an expense. Empty
// fields take defaults from the bearer (purpose; funded_by for owner-share lines).
type ExpenseLineDTO struct {
	Purpose          string `json:"purpose,omitempty"`
	FundedBy         string `json:"funded_by,omitempty"`
	Channel          string `json:"channel,omitempty"`
	ChannelDetail    string `json:"channel_detail,omitempty"`
	PaymentReference string `json:"payment_reference,omitempty"`
	RecipientType    string `json:"recipient_type,omitempty"`
	RecipientName    string `json:"recipient_name,omitempty"`
}

// ToDomain converts the DTO to domain line attributes.
func (l ExpenseLineDTO) ToDomain() domain.LineAttributes {
	return domain.LineAttributes{
		Purpose: domain.LinePurpose(l.Purpose), FundedBy: domain.FundedBy(l.FundedBy),
		Channel: l.Channel, ChannelDetail: l.ChannelDetail, PaymentReference: l.PaymentReference,
		RecipientType: domain.RecipientType(l.RecipientType), RecipientName: l.RecipientName,
	}
}

// UpdateExpenseRequest is the request body for PATCH /expenses/:id.
type UpdateExpenseRequest struct {
	Description *string                `json:"description,omitempty"`
	Reference   *string                `json:"reference,omitempty"`
	Amount      *MoneyDTO              `json:"amount,omitempty"`
	TaxAmount   *MoneyDTO              `json:"tax_amount,omitempty"`
	DueDate     *string                `json:"due_date,omitempty"`
	Subcategory *string                `json:"subcategory,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	// Any statement-line field present replaces all of them (absent ones take
	// their defaults), so send the full set when changing one.
	*ExpenseLineDTO
}

// RejectExpenseRequest is the request body for POST /expenses/:id/reject.
type RejectExpenseRequest struct {
	Reason string `json:"reason" binding:"required,min=5,max=500"`
}

// MarkExpensePaidRequest is the request body for POST /expenses/:id/mark-paid.
type MarkExpensePaidRequest struct {
	PaidAt           string `json:"paid_at" binding:"required"` // RFC3339
	Channel          string `json:"channel,omitempty"`
	ChannelDetail    string `json:"channel_detail,omitempty"`
	PaymentReference string `json:"payment_reference,omitempty"`
}

// VoidExpenseRequest is the request body for POST /expenses/:id/void.
type VoidExpenseRequest struct {
	Reason string `json:"reason" binding:"required,min=5,max=500"`
}

// AttachReceiptRequest is the request body for POST /expenses/:id/receipts.
type AttachReceiptRequest struct {
	FileID string `json:"file_id" binding:"required,uuid"`
}

// ExpenseResponse is the canonical response shape for a single expense.
type ExpenseResponse struct {
	ID                  string                 `json:"id"`
	TenantID            string                 `json:"tenant_id"`
	Category            string                 `json:"category"`
	Subcategory         string                 `json:"subcategory,omitempty"`
	Description         string                 `json:"description"`
	Reference           string                 `json:"reference,omitempty"`
	Amount              MoneyResponseDTO       `json:"amount"`
	TaxAmount           *MoneyResponseDTO      `json:"tax_amount,omitempty"`
	TotalAmount         MoneyResponseDTO       `json:"total_amount"`
	BearerType          string                 `json:"bearer_type"`
	BearerID            *string                `json:"bearer_id,omitempty"`
	PropertyID          *string                `json:"property_id,omitempty"`
	UnitID              *string                `json:"unit_id,omitempty"`
	LeaseID             *string                `json:"lease_id,omitempty"`
	SourceType          string                 `json:"source_type"`
	SourceID            *string                `json:"source_id,omitempty"`
	VendorID            *string                `json:"vendor_id,omitempty"`
	VendorName          string                 `json:"vendor_name,omitempty"`
	Purpose             string                 `json:"purpose"`
	CostType            string                 `json:"cost_type,omitempty"`
	FundedBy            string                 `json:"funded_by,omitempty"`
	Channel             string                 `json:"channel,omitempty"`
	ChannelDetail       string                 `json:"channel_detail,omitempty"`
	PaymentReference    string                 `json:"payment_reference,omitempty"`
	RecipientType       string                 `json:"recipient_type,omitempty"`
	RecipientName       string                 `json:"recipient_name,omitempty"`
	Status              string                 `json:"status"`
	IncurredDate        string                 `json:"incurred_date"`
	DueDate             *string                `json:"due_date,omitempty"`
	PaidDate            *string                `json:"paid_date,omitempty"`
	ApprovedBy          *string                `json:"approved_by,omitempty"`
	ApprovedAt          *string                `json:"approved_at,omitempty"`
	RejectedBy          *string                `json:"rejected_by,omitempty"`
	RejectedAt          *string                `json:"rejected_at,omitempty"`
	RejectionNote       string                 `json:"rejection_note,omitempty"`
	Receipts            []string               `json:"receipts"`
	RecurringScheduleID *string                `json:"recurring_schedule_id,omitempty"`
	Metadata            map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt           string                 `json:"created_at"`
	UpdatedAt           string                 `json:"updated_at"`
	CreatedBy           string                 `json:"created_by"`
	Version             int                    `json:"version"`
	// PaymentInProgress is the vendor payment under way that pays this bill, if any.
	PaymentInProgress *services.OpenBillPayment `json:"payment_in_progress,omitempty"`
}

// ExpenseMonthlyPointResponse is the per-month data point in the statistics trend.
type ExpenseMonthlyPointResponse struct {
	Month       string           `json:"month"`
	TotalAmount MoneyResponseDTO `json:"total_amount"`
	Count       int64            `json:"count"`
}

// VendorAmountEntryResponse is a single vendor entry in the top-vendors list.
type VendorAmountEntryResponse struct {
	VendorID    string           `json:"vendor_id"`
	VendorName  string           `json:"vendor_name"`
	TotalAmount MoneyResponseDTO `json:"total_amount"`
	Count       int64            `json:"count"`
}

// ExpenseStatisticsResponse is the response shape for GET /expenses/statistics.
// Phase 11 fields are additive — all pre-existing consumers receive the old fields unchanged.
type ExpenseStatisticsResponse struct {
	TotalCount    int64            `json:"total_count"`
	CountByStatus map[string]int64 `json:"count_by_status"`

	// Phase 11 — enriched statistics
	TotalAmountByCategory map[string]MoneyResponseDTO   `json:"total_amount_by_category"`
	TotalAmountByStatus   map[string]MoneyResponseDTO   `json:"total_amount_by_status"`
	TotalAmountByBearer   map[string]MoneyResponseDTO   `json:"total_amount_by_bearer"`
	MonthlyTrend          []ExpenseMonthlyPointResponse `json:"monthly_trend"`
	TopVendorsByAmount    []VendorAmountEntryResponse   `json:"top_vendors_by_amount"`
	PendingApprovalCount  int64                         `json:"pending_approval_count"`
	PendingApprovalAmount MoneyResponseDTO              `json:"pending_approval_amount"`
}

// ExpenseToResponse converts a domain Expense to its HTTP response representation.
func ExpenseToResponse(e *domain.Expense) *ExpenseResponse {
	resp := &ExpenseResponse{
		ID:            e.ID.String(),
		TenantID:      e.TenantID.String(),
		Category:      string(e.Category),
		Subcategory:   e.Subcategory,
		Description:   e.Description,
		Reference:     e.Reference,
		Amount:        moneyToResponseDTO(e.Amount),
		TaxAmount:     moneyPtrToResponseDTO(e.TaxAmount),
		TotalAmount:   moneyToResponseDTO(e.TotalAmount),
		BearerType:    string(e.BearerType),
		SourceType:    string(e.SourceType),
		VendorName:    e.VendorName,
		Purpose:       string(e.Purpose),
		FundedBy:      string(e.FundedBy),
		Channel:       e.Channel,
		ChannelDetail: e.ChannelDetail,
		RecipientType: string(e.RecipientType),
		RecipientName: e.RecipientName,
		Status:        string(e.Status),
		IncurredDate:  e.IncurredDate.UTC().Format(time.RFC3339),
		RejectionNote: e.RejectionNote,
		Receipts:      make([]string, 0),
		CreatedAt:     e.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     e.UpdatedAt.UTC().Format(time.RFC3339),
		CreatedBy:     e.CreatedBy.String(),
		Version:       e.Version,
	}

	resp.PaymentReference = e.PaymentReference
	if e.Purpose == domain.PurposeOwnerCost {
		resp.CostType = string(e.Category.CostType())
	}
	if e.BearerID != nil {
		s := e.BearerID.String()
		resp.BearerID = &s
	}
	if e.PropertyID != nil {
		s := e.PropertyID.String()
		resp.PropertyID = &s
	}
	if e.UnitID != nil {
		s := e.UnitID.String()
		resp.UnitID = &s
	}
	if e.LeaseID != nil {
		s := e.LeaseID.String()
		resp.LeaseID = &s
	}
	if e.SourceID != nil {
		s := e.SourceID.String()
		resp.SourceID = &s
	}
	if e.VendorID != nil {
		s := e.VendorID.String()
		resp.VendorID = &s
	}
	if e.DueDate != nil {
		s := e.DueDate.UTC().Format(time.RFC3339)
		resp.DueDate = &s
	}
	if e.PaidDate != nil {
		s := e.PaidDate.UTC().Format(time.RFC3339)
		resp.PaidDate = &s
	}
	if e.ApprovedBy != nil {
		s := e.ApprovedBy.String()
		resp.ApprovedBy = &s
	}
	if e.ApprovedAt != nil {
		s := e.ApprovedAt.UTC().Format(time.RFC3339)
		resp.ApprovedAt = &s
	}
	if e.RejectedBy != nil {
		s := e.RejectedBy.String()
		resp.RejectedBy = &s
	}
	if e.RejectedAt != nil {
		s := e.RejectedAt.UTC().Format(time.RFC3339)
		resp.RejectedAt = &s
	}
	if e.RecurringScheduleID != nil {
		s := e.RecurringScheduleID.String()
		resp.RecurringScheduleID = &s
	}
	for _, rid := range e.Receipts {
		resp.Receipts = append(resp.Receipts, rid.String())
	}
	if e.Metadata != nil {
		resp.Metadata = e.Metadata
	}

	return resp
}

// ExpenseStatisticsToResponse converts service statistics to the HTTP response.
func ExpenseStatisticsToResponse(s *services.ExpenseStatistics) *ExpenseStatisticsResponse {
	byStatus := make(map[string]int64, len(s.CountByStatus))
	for k, v := range s.CountByStatus {
		byStatus[string(k)] = v
	}

	byCategory := make(map[string]MoneyResponseDTO, len(s.TotalAmountByCategory))
	for k, v := range s.TotalAmountByCategory {
		byCategory[string(k)] = moneyToResponseDTO(v)
	}

	byStatusAmt := make(map[string]MoneyResponseDTO, len(s.TotalAmountByStatus))
	for k, v := range s.TotalAmountByStatus {
		byStatusAmt[string(k)] = moneyToResponseDTO(v)
	}

	byBearer := make(map[string]MoneyResponseDTO, len(s.TotalAmountByBearer))
	for k, v := range s.TotalAmountByBearer {
		byBearer[string(k)] = moneyToResponseDTO(v)
	}

	trend := make([]ExpenseMonthlyPointResponse, len(s.MonthlyTrend))
	for i, p := range s.MonthlyTrend {
		trend[i] = ExpenseMonthlyPointResponse{
			Month:       p.Month,
			TotalAmount: moneyToResponseDTO(p.TotalAmount),
			Count:       p.Count,
		}
	}

	vendors := make([]VendorAmountEntryResponse, len(s.TopVendorsByAmount))
	for i, v := range s.TopVendorsByAmount {
		vendors[i] = VendorAmountEntryResponse{
			VendorID:    v.VendorID.String(),
			VendorName:  v.VendorName,
			TotalAmount: moneyToResponseDTO(v.TotalAmount),
			Count:       v.Count,
		}
	}

	return &ExpenseStatisticsResponse{
		TotalCount:            s.TotalCount,
		CountByStatus:         byStatus,
		TotalAmountByCategory: byCategory,
		TotalAmountByStatus:   byStatusAmt,
		TotalAmountByBearer:   byBearer,
		MonthlyTrend:          trend,
		TopVendorsByAmount:    vendors,
		PendingApprovalCount:  s.PendingApprovalCount,
		PendingApprovalAmount: moneyToResponseDTO(s.PendingApprovalAmount),
	}
}

// ParseFlexibleDate parses a date string in RFC3339 or YYYY-MM-DD layout.
func ParseFlexibleDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}
