package handlers

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// CreditCheckHandler handles credit score and financial history verification
// Listens to VettingWorkflowStartedEvent and performs credit checks
type CreditCheckHandler struct {
	vettingService   *rentalServices.VettingWorkflowService
	prospectService  *rentalServices.ProspectService
	creditProvider   CreditCheckProvider
	logger           domain.Logger
}

// CreditCheckProvider defines the interface for credit check services
type CreditCheckProvider interface {
	// GetCreditReport retrieves full credit report
	GetCreditReport(ctx context.Context, request CreditReportRequest) (*CreditReportResult, error)

	// GetCreditScore retrieves credit score only (faster, cheaper)
	GetCreditScore(ctx context.Context, request CreditScoreRequest) (*CreditScoreResult, error)

	// CalculateRentalCreditScore calculates rental-specific credit score
	CalculateRentalCreditScore(report *CreditReportResult) int
}

// Request structures for credit checks
type CreditReportRequest struct {
	FirstName   string
	LastName    string
	SSN         *string // Required for full credit report
	DateOfBirth *time.Time
	Address     string
	City        string
	State       string
	ZipCode     string
}

type CreditScoreRequest struct {
	FirstName   string
	LastName    string
	SSN         *string
	DateOfBirth *time.Time
}

// Result structures for credit checks
type CreditReportResult struct {
	CreditScore         int
	ScoreRange          string       // excellent, good, fair, poor
	PaymentHistory      PaymentHistory
	CreditUtilization   float64      // Percentage
	TotalDebt           int64
	TotalCreditAccounts int
	DelinquentAccounts  int
	Collections         int
	Bankruptcies        []Bankruptcy
	Judgments           []Judgment
	Liens               []Lien
	Inquiries           []CreditInquiry
	AccountDetails      []CreditAccount
	ReportDate          time.Time
	ProviderReportID    string
	Score               int // 0-100 for rental suitability
}

type PaymentHistory struct {
	OnTimePaymentPercent float64
	LatePayments30Days   int
	LatePayments60Days   int
	LatePayments90Days   int
	ChargeOffs           int
}

type Bankruptcy struct {
	FilingDate   time.Time
	Type         string // chapter7, chapter13
	Status       string // active, discharged
	DischargeDate *time.Time
}

type Judgment struct {
	FilingDate time.Time
	Amount     int64
	Creditor   string
	Status     string // pending, satisfied
}

type Lien struct {
	FilingDate time.Time
	Amount     int64
	Type       string // tax, mechanic, judgment
	Status     string // active, released
}

type CreditInquiry struct {
	Date     time.Time
	Creditor string
	Type     string // hard, soft
}

type CreditAccount struct {
	AccountType    string // credit_card, auto_loan, mortgage, student_loan
	Status         string // open, closed, charge_off
	Balance        int64
	CreditLimit    int64
	PaymentHistory string
	MonthsReviewed int
}

type CreditScoreResult struct {
	CreditScore       int
	ScoreRange        string
	ProviderReportID  string
	ReportDate        time.Time
}

// NewCreditCheckHandler creates a new credit check handler
func NewCreditCheckHandler(
	vettingService *rentalServices.VettingWorkflowService,
	prospectService *rentalServices.ProspectService,
	creditProvider CreditCheckProvider,
	logger domain.Logger,
) *CreditCheckHandler {
	return &CreditCheckHandler{
		vettingService:  vettingService,
		prospectService: prospectService,
		creditProvider:  creditProvider,
		logger:          logger,
	}
}

// HandleVettingStarted processes the VettingWorkflowStartedEvent
func (h *CreditCheckHandler) HandleVettingStarted(ctx context.Context, event rentalDomain.VettingWorkflowStartedEvent) error {
	h.logger.Info(fmt.Sprintf("CreditCheckHandler: Processing vetting workflow %s for prospect %s",
		event.VettingID.String(), event.ProspectID.String()))

	// Check if credit check is required
	creditCheckRequired := false
	for _, checkType := range event.ChecksRequired {
		if checkType == string(rentalDomain.StepTypeCreditCheck) {
			creditCheckRequired = true
			break
		}
	}

	if !creditCheckRequired {
		h.logger.Debug(fmt.Sprintf("Credit check not required for vetting %s, skipping", event.VettingID.String()))
		return nil
	}

	// Retrieve prospect details
	prospectResp, err := h.prospectService.GetProspectByID(ctx, event.ProspectID, domain.ID{})
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to retrieve prospect %s: %v", event.ProspectID.String(), err))
		return h.updateVettingStepFailed(ctx, event.VettingID, fmt.Sprintf("Failed to retrieve prospect: %v", err))
	}

	prospect := prospectResp.Prospect

	// Check consent for credit check
	if !prospect.ConsentCreditCheck {
		h.logger.Warn(fmt.Sprintf("Prospect %s has not consented to credit check", prospect.ID.String()))
		return h.updateVettingStepFailed(ctx, event.VettingID, "Credit check consent not provided")
	}

	// Mark step as in progress
	if err := h.updateVettingStepInProgress(ctx, event.VettingID); err != nil {
		h.logger.Error(fmt.Sprintf("Failed to mark credit check as in progress: %v", err))
		return err
	}

	// Perform credit check (runs asynchronously)
	go h.performCreditCheck(context.Background(), event.VettingID, prospect)

	return nil
}

// performCreditCheck executes the actual credit check process
func (h *CreditCheckHandler) performCreditCheck(ctx context.Context, vettingID domain.ID, prospect *rentalDomain.Prospect) {
	startTime := time.Now()

	h.logger.Info(fmt.Sprintf("Starting credit check for prospect %s (vetting %s)",
		prospect.ID.String(), vettingID.String()))

	// Prepare credit report request
	creditReportReq := CreditReportRequest{
		FirstName:   prospect.FirstName,
		LastName:    prospect.LastName,
		DateOfBirth: prospect.PersonalInfo.DateOfBirth,
		// Address field doesn't exist in Prospect model - would need to be added or use PreviousAddress
		// SSN would come from prospect if collected
		// City/State/Zip from parsed address
	}

	// Run credit check
	creditReport, err := h.creditProvider.GetCreditReport(ctx, creditReportReq)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Credit check failed for prospect %s: %v", prospect.ID.String(), err))
		_ = h.updateVettingStepFailed(ctx, vettingID, fmt.Sprintf("Credit check failed: %v", err))
		return
	}

	// Calculate rental credit score
	rentalScore := h.creditProvider.CalculateRentalCreditScore(creditReport)

	// Analyze credit report for rental suitability
	analysis := h.analyzeCreditReport(creditReport, rentalScore)

	// Prepare result data
	resultData := map[string]interface{}{
		"processing_duration_seconds": time.Since(startTime).Seconds(),
		"credit_score":                creditReport.CreditScore,
		"score_range":                 creditReport.ScoreRange,
		"rental_credit_score":         rentalScore,
		"credit_utilization_percent":  creditReport.CreditUtilization,
		"total_debt":                  creditReport.TotalDebt,
		"total_accounts":              creditReport.TotalCreditAccounts,
		"delinquent_accounts":         creditReport.DelinquentAccounts,
		"collections_count":           creditReport.Collections,
		"bankruptcies": func() []map[string]interface{} {
			var bankruptcies []map[string]interface{}
			for _, b := range creditReport.Bankruptcies {
				bankruptcies = append(bankruptcies, map[string]interface{}{
					"filing_date": b.FilingDate,
					"type":        b.Type,
					"status":      b.Status,
				})
			}
			return bankruptcies
		}(),
		"payment_history": map[string]interface{}{
			"on_time_percent":    creditReport.PaymentHistory.OnTimePaymentPercent,
			"late_30_days":       creditReport.PaymentHistory.LatePayments30Days,
			"late_60_days":       creditReport.PaymentHistory.LatePayments60Days,
			"late_90_days":       creditReport.PaymentHistory.LatePayments90Days,
			"charge_offs":        creditReport.PaymentHistory.ChargeOffs,
		},
		"hard_inquiries_count": func() int {
			count := 0
			for _, inq := range creditReport.Inquiries {
				if inq.Type == "hard" {
					count++
				}
			}
			return count
		}(),
		"provider_report_id":     creditReport.ProviderReportID,
		"aggregate_score":        analysis.Score,
		"recommended_action":     analysis.RecommendedAction,
		"risk_level":             analysis.RiskLevel,
		"requires_manual_review": analysis.RequiresManualReview,
		"red_flags":              analysis.RedFlags,
		"positive_factors":       analysis.PositiveFactors,
	}

	// Determine step status
	stepStatus := string(rentalDomain.StepStatusCompleted)
	if analysis.RecommendedAction == "reject" {
		stepStatus = string(rentalDomain.StepStatusFailed)
	}

	// Update vetting workflow
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeCreditCheck),
		Status:     stepStatus,
		ResultData: resultData,
	}

	_, err = h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to update vetting step for workflow %s: %v", vettingID.String(), err))
		return
	}

	h.logger.Info(fmt.Sprintf("Credit check completed for vetting %s. Score: %d, Action: %s",
		vettingID.String(), analysis.Score, analysis.RecommendedAction))
}

// CreditAnalysis represents the analysis of a credit report
type CreditAnalysis struct {
	Score                int
	RecommendedAction    string
	RiskLevel            string
	RequiresManualReview bool
	RedFlags             []string
	PositiveFactors      []string
}

// analyzeCreditReport analyzes credit report and determines rental suitability
func (h *CreditCheckHandler) analyzeCreditReport(report *CreditReportResult, rentalScore int) CreditAnalysis {
	var redFlags []string
	var positiveFactors []string

	// Check for red flags
	if report.CreditScore < 580 {
		redFlags = append(redFlags, "Credit score below 580 (poor credit)")
	}
	if report.PaymentHistory.OnTimePaymentPercent < 80 {
		redFlags = append(redFlags, "On-time payment rate below 80%")
	}
	if report.Collections > 0 {
		redFlags = append(redFlags, fmt.Sprintf("%d collection accounts", report.Collections))
	}
	if len(report.Bankruptcies) > 0 {
		for _, b := range report.Bankruptcies {
			if b.Status == "active" || (b.DischargeDate != nil && time.Since(*b.DischargeDate) < 2*365*24*time.Hour) {
				redFlags = append(redFlags, fmt.Sprintf("Recent bankruptcy (%s)", b.Type))
			}
		}
	}
	if report.DelinquentAccounts > 0 {
		redFlags = append(redFlags, fmt.Sprintf("%d delinquent accounts", report.DelinquentAccounts))
	}
	if report.CreditUtilization > 80 {
		redFlags = append(redFlags, fmt.Sprintf("High credit utilization (%.1f%%)", report.CreditUtilization))
	}

	// Check for positive factors
	if report.CreditScore >= 700 {
		positiveFactors = append(positiveFactors, "Good credit score (700+)")
	}
	if report.PaymentHistory.OnTimePaymentPercent >= 95 {
		positiveFactors = append(positiveFactors, "Excellent payment history (95%+ on-time)")
	}
	if report.CreditUtilization < 30 {
		positiveFactors = append(positiveFactors, "Low credit utilization")
	}
	if report.DelinquentAccounts == 0 && report.Collections == 0 {
		positiveFactors = append(positiveFactors, "No delinquencies or collections")
	}

	// Determine risk level based on credit score
	riskLevel := "low"
	if report.CreditScore < 580 {
		riskLevel = "high"
	} else if report.CreditScore < 670 {
		riskLevel = "medium"
	}

	// Determine recommended action
	recommendedAction := "approve"
	requiresManualReview := false

	if rentalScore < 50 {
		recommendedAction = "reject"
	} else if rentalScore < 70 {
		recommendedAction = "manual_review"
		requiresManualReview = true
	}

	// Active bankruptcy is automatic rejection
	for _, b := range report.Bankruptcies {
		if b.Status == "active" {
			recommendedAction = "reject"
			riskLevel = "high"
			break
		}
	}

	// Multiple recent collections trigger manual review
	if report.Collections >= 3 {
		recommendedAction = "manual_review"
		requiresManualReview = true
	}

	// Poor payment history triggers manual review
	if report.PaymentHistory.OnTimePaymentPercent < 85 {
		requiresManualReview = true
		if report.PaymentHistory.OnTimePaymentPercent < 75 {
			recommendedAction = "reject"
		} else {
			recommendedAction = "manual_review"
		}
	}

	return CreditAnalysis{
		Score:                rentalScore,
		RecommendedAction:    recommendedAction,
		RiskLevel:            riskLevel,
		RequiresManualReview: requiresManualReview,
		RedFlags:             redFlags,
		PositiveFactors:      positiveFactors,
	}
}

// Helper methods

func (h *CreditCheckHandler) updateVettingStepInProgress(ctx context.Context, vettingID domain.ID) error {
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeCreditCheck),
		Status:     string(rentalDomain.StepStatusInProgress),
		ResultData: map[string]interface{}{
			"started_at": time.Now(),
		},
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	return err
}

func (h *CreditCheckHandler) updateVettingStepFailed(ctx context.Context, vettingID domain.ID, errorMessage string) error {
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeCreditCheck),
		Status:     string(rentalDomain.StepStatusFailed),
		ResultData: map[string]interface{}{
			"error":     errorMessage,
			"failed_at": time.Now(),
		},
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	return err
}

// GetHandlerName returns the name of this handler
func (h *CreditCheckHandler) GetHandlerName() string {
	return "CreditCheckHandler"
}

// GetEventTypes returns the event types this handler subscribes to
func (h *CreditCheckHandler) GetEventTypes() []string {
	return []string{"rental.vetting.workflow_started"}
}
