package handlers

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// EmploymentVerificationHandler handles employment and income verification
// Listens to VettingWorkflowStartedEvent and performs employment checks
type EmploymentVerificationHandler struct {
	vettingService         *rentalServices.VettingWorkflowService
	prospectService        *rentalServices.ProspectService
	employmentProvider     EmploymentVerificationProvider
	logger                 domain.Logger
}

// EmploymentVerificationProvider defines the interface for employment verification services
type EmploymentVerificationProvider interface {
	// VerifyEmployment verifies current employment status
	VerifyEmployment(ctx context.Context, request EmploymentVerificationRequest) (*EmploymentVerificationResult, error)

	// VerifyIncome verifies income and financial stability
	VerifyIncome(ctx context.Context, request IncomeVerificationRequest) (*IncomeVerificationResult, error)

	// Calculate debt-to-income ratio
	CalculateDebtToIncomeRatio(monthlyIncome int64, monthlyDebt int64) float64
}

// Request structures for employment verification
type EmploymentVerificationRequest struct {
	EmployerName      string
	EmployerPhone     string
	Position          string
	StartDate         time.Time
	CurrentlyEmployed bool
	ApplicantName     string
	ApplicantSSN      *string // Optional
}

type IncomeVerificationRequest struct {
	ApplicantName       string
	ApplicantSSN        *string
	StatedMonthlyIncome int64
	EmployerName        string
	PayStubs            []PayStubDocument
	TaxReturns          []TaxReturnDocument
}

type PayStubDocument struct {
	DocumentID   string
	GrossPay     int64
	NetPay       int64
	PayPeriod    string    // weekly, biweekly, monthly
	PayDate      time.Time
}

type TaxReturnDocument struct {
	DocumentID     string
	TaxYear        int
	TotalIncome    int64
	AdjustedIncome int64
}

// Result structures for employment verification
type EmploymentVerificationResult struct {
	Verified              bool
	EmployerConfirmed     bool
	PositionConfirmed     bool
	TenureDays            int
	EmploymentStatus      string // active, terminated, laid_off
	LastWorkDate          *time.Time
	AverageHoursPerWeek   *int
	RecommendedAction     string // approve, reject, manual_review
	Score                 int    // 0-100
	VerificationMethod    string // phone, email, third_party
	ProviderReportID      string
	VerifiedAt            time.Time
	Notes                 string
}

type IncomeVerificationResult struct {
	Verified                bool
	VerifiedMonthlyIncome   int64
	StatedMonthlyIncome     int64
	IncomeDiscrepancy       float64 // Percentage difference
	IncomeSource            string  // employment, self_employment, benefits, other
	IncomeStability         string  // stable, variable, inconsistent
	MeetsMinimumRequirement bool
	RecommendedAction       string
	Score                   int // 0-100
	ProviderReportID        string
	VerifiedAt              time.Time
	Notes                   string
}

// NewEmploymentVerificationHandler creates a new employment verification handler
func NewEmploymentVerificationHandler(
	vettingService *rentalServices.VettingWorkflowService,
	prospectService *rentalServices.ProspectService,
	employmentProvider EmploymentVerificationProvider,
	logger domain.Logger,
) *EmploymentVerificationHandler {
	return &EmploymentVerificationHandler{
		vettingService:     vettingService,
		prospectService:    prospectService,
		employmentProvider: employmentProvider,
		logger:             logger,
	}
}

// HandleVettingStarted processes the VettingWorkflowStartedEvent
func (h *EmploymentVerificationHandler) HandleVettingStarted(ctx context.Context, event rentalDomain.VettingWorkflowStartedEvent) error {
	h.logger.Info(fmt.Sprintf("EmploymentVerificationHandler: Processing vetting workflow %s for prospect %s",
		event.VettingID.String(), event.ProspectID.String()))

	// Check if employment verification is required
	employmentCheckRequired := false
	for _, checkType := range event.ChecksRequired {
		if checkType == string(rentalDomain.StepTypeEmploymentVerification) {
			employmentCheckRequired = true
			break
		}
	}

	if !employmentCheckRequired {
		h.logger.Debug(fmt.Sprintf("Employment verification not required for vetting %s, skipping", event.VettingID.String()))
		return nil
	}

	// Retrieve prospect details
	prospectResp, err := h.prospectService.GetProspectByID(ctx, event.ProspectID, domain.ID{})
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to retrieve prospect %s: %v", event.ProspectID.String(), err))
		return h.updateVettingStepFailed(ctx, event.VettingID, fmt.Sprintf("Failed to retrieve prospect: %v", err))
	}

	prospect := prospectResp.Prospect

	// Mark step as in progress
	if err := h.updateVettingStepInProgress(ctx, event.VettingID); err != nil {
		h.logger.Error(fmt.Sprintf("Failed to mark employment verification as in progress: %v", err))
		return err
	}

	// Perform employment verification (runs asynchronously)
	go h.performEmploymentVerification(context.Background(), event.VettingID, prospect)

	return nil
}

// performEmploymentVerification executes the actual employment verification process
func (h *EmploymentVerificationHandler) performEmploymentVerification(ctx context.Context, vettingID domain.ID, prospect *rentalDomain.Prospect) {
	startTime := time.Now()

	h.logger.Info(fmt.Sprintf("Starting employment verification for prospect %s (vetting %s)",
		prospect.ID.String(), vettingID.String()))

	// Check if employment information is available
	if prospect.EmploymentInfo.EmploymentStatus == "" {
		h.logger.Error(fmt.Sprintf("No employment information provided for prospect %s", prospect.ID.String()))
		_ = h.updateVettingStepFailed(ctx, vettingID, "No employment information provided")
		return
	}

	employmentInfo := prospect.EmploymentInfo

	// Prepare employment verification request
	employmentVerifyReq := EmploymentVerificationRequest{
		EmployerName:      employmentInfo.EmployerName,
		EmployerPhone:     employmentInfo.EmployerContact.PhoneNumber,
		Position:          employmentInfo.JobTitle,
		CurrentlyEmployed: true,
		ApplicantName:     prospect.FirstName + " " + prospect.LastName,
	}

	// Prepare income verification request
	var statedMonthlyIncome int64
	if employmentInfo.MonthlyIncome != nil {
		statedMonthlyIncome = employmentInfo.MonthlyIncome.Amount
	}

	incomeVerifyReq := IncomeVerificationRequest{
		ApplicantName:       prospect.FirstName + " " + prospect.LastName,
		StatedMonthlyIncome: statedMonthlyIncome,
		EmployerName:        employmentInfo.EmployerName,
		// PayStubs and TaxReturns would be extracted from uploaded documents
	}

	// Run both verifications in parallel
	employmentResultChan := make(chan *EmploymentVerificationResult)
	incomeResultChan := make(chan *IncomeVerificationResult)
	employmentErrChan := make(chan error)
	incomeErrChan := make(chan error)

	// Employment verification
	go func() {
		result, err := h.employmentProvider.VerifyEmployment(ctx, employmentVerifyReq)
		if err != nil {
			employmentErrChan <- err
			return
		}
		employmentResultChan <- result
	}()

	// Income verification
	go func() {
		result, err := h.employmentProvider.VerifyIncome(ctx, incomeVerifyReq)
		if err != nil {
			incomeErrChan <- err
			return
		}
		incomeResultChan <- result
	}()

	// Collect results
	var employmentResult *EmploymentVerificationResult
	var incomeResult *IncomeVerificationResult
	var checkErrors []error

	for i := 0; i < 2; i++ {
		select {
		case result := <-employmentResultChan:
			employmentResult = result
		case err := <-employmentErrChan:
			checkErrors = append(checkErrors, fmt.Errorf("employment verification failed: %w", err))
		case result := <-incomeResultChan:
			incomeResult = result
		case err := <-incomeErrChan:
			checkErrors = append(checkErrors, fmt.Errorf("income verification failed: %w", err))
		case <-time.After(2 * time.Minute): // Timeout
			checkErrors = append(checkErrors, fmt.Errorf("employment verification timeout"))
		}
	}

	// If both checks failed, mark step as failed
	if len(checkErrors) == 2 {
		h.logger.Error(fmt.Sprintf("All employment checks failed for vetting %s: %v", vettingID.String(), checkErrors))
		_ = h.updateVettingStepFailed(ctx, vettingID, fmt.Sprintf("All employment checks failed: %v", checkErrors))
		return
	}

	// Calculate aggregate results
	aggregateResult := h.aggregateEmploymentResults(employmentResult, incomeResult, prospect)

	// Prepare result data
	resultData := map[string]interface{}{
		"processing_duration_seconds": time.Since(startTime).Seconds(),
		"employment_verification": map[string]interface{}{
			"verified": func() bool {
				if employmentResult != nil {
					return employmentResult.Verified
				}
				return false
			}(),
			"employer_confirmed": func() bool {
				if employmentResult != nil {
					return employmentResult.EmployerConfirmed
				}
				return false
			}(),
			"position_confirmed": func() bool {
				if employmentResult != nil {
					return employmentResult.PositionConfirmed
				}
				return false
			}(),
			"tenure_days": func() int {
				if employmentResult != nil {
					return employmentResult.TenureDays
				}
				return 0
			}(),
			"employment_status": func() string {
				if employmentResult != nil {
					return employmentResult.EmploymentStatus
				}
				return "unknown"
			}(),
			"score": func() int {
				if employmentResult != nil {
					return employmentResult.Score
				}
				return 0
			}(),
		},
		"income_verification": map[string]interface{}{
			"verified": func() bool {
				if incomeResult != nil {
					return incomeResult.Verified
				}
				return false
			}(),
			"verified_monthly_income": func() int64 {
				if incomeResult != nil {
					return incomeResult.VerifiedMonthlyIncome
				}
				return 0
			}(),
			"stated_monthly_income": func() int64 {
				if incomeResult != nil {
					return incomeResult.StatedMonthlyIncome
				}
				return 0
			}(),
			"income_discrepancy_percent": func() float64 {
				if incomeResult != nil {
					return incomeResult.IncomeDiscrepancy
				}
				return 0
			}(),
			"meets_minimum_requirement": func() bool {
				if incomeResult != nil {
					return incomeResult.MeetsMinimumRequirement
				}
				return false
			}(),
			"score": func() int {
				if incomeResult != nil {
					return incomeResult.Score
				}
				return 0
			}(),
		},
		"aggregate_score":            aggregateResult.Score,
		"recommended_action":         aggregateResult.RecommendedAction,
		"income_to_rent_ratio":       aggregateResult.IncomeToRentRatio,
		"meets_income_requirement":   aggregateResult.MeetsIncomeRequirement,
		"requires_manual_review":     aggregateResult.RequiresManualReview,
		"failed_checks":              checkErrors,
	}

	// Determine step status
	stepStatus := string(rentalDomain.StepStatusCompleted)
	if aggregateResult.RecommendedAction == "reject" {
		stepStatus = string(rentalDomain.StepStatusFailed)
	}

	// Update vetting workflow
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeEmploymentVerification),
		Status:     stepStatus,
		ResultData: resultData,
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to update vetting step for workflow %s: %v", vettingID.String(), err))
		return
	}

	h.logger.Info(fmt.Sprintf("Employment verification completed for vetting %s. Score: %d, Action: %s",
		vettingID.String(), aggregateResult.Score, aggregateResult.RecommendedAction))
}

// AggregateEmploymentResult represents the combined employment verification results
type AggregateEmploymentResult struct {
	Score                  int
	RecommendedAction      string
	IncomeToRentRatio      float64
	MeetsIncomeRequirement bool
	RequiresManualReview   bool
}

// aggregateEmploymentResults combines employment and income verification results
func (h *EmploymentVerificationHandler) aggregateEmploymentResults(
	employment *EmploymentVerificationResult,
	income *IncomeVerificationResult,
	prospect *rentalDomain.Prospect,
) AggregateEmploymentResult {

	employmentScore := 50 // Default if check failed
	incomeScore := 50

	if employment != nil {
		employmentScore = employment.Score
	}
	if income != nil {
		incomeScore = income.Score
	}

	// Weighted average (employment: 40%, income: 60%)
	aggregateScore := int(float64(employmentScore)*0.4 + float64(incomeScore)*0.6)

	// Calculate income-to-rent ratio
	// Standard requirement: monthly income should be 3x rent
	var incomeToRentRatio float64
	var meetsIncomeRequirement bool

	if income != nil && income.VerifiedMonthlyIncome > 0 {
		// Assume rent is in prospect.BudgetRange.Max
		if prospect.BudgetRange.Max != nil && prospect.BudgetRange.Max.Amount > 0 {
			incomeToRentRatio = float64(income.VerifiedMonthlyIncome) / float64(prospect.BudgetRange.Max.Amount)
			meetsIncomeRequirement = incomeToRentRatio >= 3.0
		}
	}

	// Determine recommended action
	recommendedAction := "approve"
	requiresManualReview := false

	if aggregateScore < 60 {
		recommendedAction = "reject"
	} else if aggregateScore < 75 {
		recommendedAction = "manual_review"
		requiresManualReview = true
	}

	// Income requirement not met
	if !meetsIncomeRequirement && incomeToRentRatio > 0 {
		if incomeToRentRatio < 2.5 {
			recommendedAction = "reject"
		} else if incomeToRentRatio < 3.0 {
			recommendedAction = "manual_review"
			requiresManualReview = true
		}
	}

	// Employment not verified triggers manual review
	if employment != nil && !employment.Verified {
		requiresManualReview = true
		recommendedAction = "manual_review"
	}

	// Large income discrepancy triggers manual review
	if income != nil && income.IncomeDiscrepancy > 15.0 {
		requiresManualReview = true
		if income.IncomeDiscrepancy > 30.0 {
			recommendedAction = "reject"
		}
	}

	return AggregateEmploymentResult{
		Score:                  aggregateScore,
		RecommendedAction:      recommendedAction,
		IncomeToRentRatio:      incomeToRentRatio,
		MeetsIncomeRequirement: meetsIncomeRequirement,
		RequiresManualReview:   requiresManualReview,
	}
}

// Helper methods

func (h *EmploymentVerificationHandler) updateVettingStepInProgress(ctx context.Context, vettingID domain.ID) error {
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeEmploymentVerification),
		Status:     string(rentalDomain.StepStatusInProgress),
		ResultData: map[string]interface{}{
			"started_at": time.Now(),
		},
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	return err
}

func (h *EmploymentVerificationHandler) updateVettingStepFailed(ctx context.Context, vettingID domain.ID, errorMessage string) error {
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeEmploymentVerification),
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
func (h *EmploymentVerificationHandler) GetHandlerName() string {
	return "EmploymentVerificationHandler"
}

// GetEventTypes returns the event types this handler subscribes to
func (h *EmploymentVerificationHandler) GetEventTypes() []string {
	return []string{"rental.vetting.workflow_started"}
}
