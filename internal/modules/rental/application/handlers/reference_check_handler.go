package handlers

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// ReferenceCheckHandler handles personal and landlord reference verification
// Listens to VettingWorkflowStartedEvent and performs reference checks
type ReferenceCheckHandler struct {
	vettingService    *rentalServices.VettingWorkflowService
	prospectService   *rentalServices.ProspectService
	referenceProvider ReferenceCheckProvider
	logger            domain.Logger
}

// ReferenceCheckProvider defines the interface for reference verification services
type ReferenceCheckProvider interface {
	// VerifyLandlordReference verifies landlord reference
	VerifyLandlordReference(ctx context.Context, request LandlordReferenceRequest) (*LandlordReferenceResult, error)

	// VerifyPersonalReference verifies personal reference
	VerifyPersonalReference(ctx context.Context, request PersonalReferenceRequest) (*PersonalReferenceResult, error)

	// VerifyEmployerReference verifies employer as a reference
	VerifyEmployerReference(ctx context.Context, request EmployerReferenceRequest) (*EmployerReferenceResult, error)
}

// Request structures for reference checks
type LandlordReferenceRequest struct {
	ApplicantName     string
	LandlordName      string
	LandlordPhone     string
	LandlordEmail     string
	PropertyAddress   string
	TenancyStartDate  *time.Time
	TenancyEndDate    *time.Time
	MonthlyRent       int64
	StillTenant       bool
}

type PersonalReferenceRequest struct {
	ApplicantName    string
	ReferenceName    string
	ReferencePhone   string
	ReferenceEmail   string
	Relationship     string
	YearsKnown       int
}

type EmployerReferenceRequest struct {
	ApplicantName     string
	EmployerName      string
	EmployerPhone     string
	SupervisorName    string
	Position          string
	YearsEmployed     int
}

// Result structures for reference checks
type LandlordReferenceResult struct {
	Verified              bool
	Contacted             bool
	ResponseReceived      bool
	PaymentHistory        string // excellent, good, fair, poor
	AlwaysPaidOnTime      bool
	LatePaymentCount      int
	PropertyCondition     string // excellent, good, fair, poor
	LeaseViolations       bool
	ViolationDetails      string
	NoiseComplaints       bool
	WouldRentAgain        bool
	ReasonForLeaving      string
	NoticeGiven           bool
	SecurityDepositReturned bool
	SecurityDepositAmount   *int64
	RecommendedAction     string
	Score                 int // 0-100
	VerificationMethod    string // phone, email, survey
	VerifiedAt            time.Time
	Notes                 string
}

type PersonalReferenceResult struct {
	Verified           bool
	Contacted          bool
	ResponseReceived   bool
	Character          string // excellent, good, fair, poor
	Reliability        string // excellent, good, fair, poor
	Responsibility     string // excellent, good, fair, poor
	WouldRecommend     bool
	HasConcerns        bool
	ConcernDetails     string
	RecommendedAction  string
	Score              int // 0-100
	VerificationMethod string
	VerifiedAt         time.Time
	Notes              string
}

type EmployerReferenceResult struct {
	Verified           bool
	Contacted          bool
	ResponseReceived   bool
	JobPerformance     string // excellent, good, fair, poor
	Attendance         string // excellent, good, fair, poor
	WouldRehire        bool
	ReasonForLeaving   string
	EligibleForRehire  bool
	RecommendedAction  string
	Score              int // 0-100
	VerificationMethod string
	VerifiedAt         time.Time
	Notes              string
}

// NewReferenceCheckHandler creates a new reference check handler
func NewReferenceCheckHandler(
	vettingService *rentalServices.VettingWorkflowService,
	prospectService *rentalServices.ProspectService,
	referenceProvider ReferenceCheckProvider,
	logger domain.Logger,
) *ReferenceCheckHandler {
	return &ReferenceCheckHandler{
		vettingService:    vettingService,
		prospectService:   prospectService,
		referenceProvider: referenceProvider,
		logger:            logger,
	}
}

// HandleVettingStarted processes the VettingWorkflowStartedEvent
func (h *ReferenceCheckHandler) HandleVettingStarted(ctx context.Context, event rentalDomain.VettingWorkflowStartedEvent) error {
	h.logger.Info(fmt.Sprintf("ReferenceCheckHandler: Processing vetting workflow %s for prospect %s",
		event.VettingID.String(), event.ProspectID.String()))

	// Check if reference check is required
	referenceCheckRequired := false
	for _, checkType := range event.ChecksRequired {
		if checkType == string(rentalDomain.StepTypeReferenceCheck) {
			referenceCheckRequired = true
			break
		}
	}

	if !referenceCheckRequired {
		h.logger.Debug(fmt.Sprintf("Reference check not required for vetting %s, skipping", event.VettingID.String()))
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
		h.logger.Error(fmt.Sprintf("Failed to mark reference check as in progress: %v", err))
		return err
	}

	// Perform reference check (runs asynchronously)
	go h.performReferenceCheck(context.Background(), event.VettingID, prospect)

	return nil
}

// performReferenceCheck executes the actual reference check process
func (h *ReferenceCheckHandler) performReferenceCheck(ctx context.Context, vettingID domain.ID, prospect *rentalDomain.Prospect) {
	startTime := time.Now()

	h.logger.Info(fmt.Sprintf("Starting reference check for prospect %s (vetting %s)",
		prospect.ID.String(), vettingID.String()))

	// Check if references are provided
	if len(prospect.References) == 0 {
		h.logger.Warn(fmt.Sprintf("No references provided for prospect %s", prospect.ID.String()))
		_ = h.updateVettingStepFailed(ctx, vettingID, "No references provided")
		return
	}

	// Categorize references based on relationship field
	// Note: Reference struct only has Relationship string field, not Type enum
	var landlordRefs []rentalDomain.Reference
	var personalRefs []rentalDomain.Reference
	var employerRefs []rentalDomain.Reference

	for _, ref := range prospect.References {
		// Categorize by checking relationship string for keywords
		relationship := ref.Relationship
		if relationship == "landlord" || relationship == "former_landlord" || relationship == "previous_landlord" {
			landlordRefs = append(landlordRefs, ref)
		} else if relationship == "employer" || relationship == "supervisor" || relationship == "manager" {
			employerRefs = append(employerRefs, ref)
		} else {
			// Default to personal reference (friend, family, colleague, etc.)
			personalRefs = append(personalRefs, ref)
		}
	}

	// Verify references in parallel
	landlordResults := make([]*LandlordReferenceResult, 0)
	personalResults := make([]*PersonalReferenceResult, 0)
	employerResults := make([]*EmployerReferenceResult, 0)

	resultsChan := make(chan interface{})
	errorsChan := make(chan error)

	// Start landlord reference checks
	for _, ref := range landlordRefs {
		go func(r rentalDomain.Reference) {
			req := LandlordReferenceRequest{
				ApplicantName:    prospect.FirstName + " " + prospect.LastName,
				LandlordName:     r.Name,
				LandlordPhone:    r.Phone,
				LandlordEmail:    r.Email,
				// PropertyAddress:  r.Address, // Field does not exist in Reference struct
				// MonthlyRent:      0, // Not available in Reference struct - would need to come from rental history
			}
			result, err := h.referenceProvider.VerifyLandlordReference(ctx, req)
			if err != nil {
				errorsChan <- fmt.Errorf("landlord reference failed: %w", err)
				return
			}
			resultsChan <- result
		}(ref)
	}

	// Start personal reference checks
	for _, ref := range personalRefs {
		go func(r rentalDomain.Reference) {
			req := PersonalReferenceRequest{
				ApplicantName:  prospect.FirstName + " " + prospect.LastName,
				ReferenceName:  r.Name,
				ReferencePhone: r.Phone,
				ReferenceEmail: r.Email,
				Relationship:   r.Relationship,
				YearsKnown:     r.YearsKnown,
			}
			result, err := h.referenceProvider.VerifyPersonalReference(ctx, req)
			if err != nil {
				errorsChan <- fmt.Errorf("personal reference failed: %w", err)
				return
			}
			resultsChan <- result
		}(ref)
	}

	// Start employer reference checks
	for _, ref := range employerRefs {
		go func(r rentalDomain.Reference) {
			req := EmployerReferenceRequest{
				ApplicantName:  prospect.FirstName + " " + prospect.LastName,
				EmployerName:   r.Name,
				EmployerPhone:  r.Phone,
				SupervisorName: r.Relationship, // Assuming relationship field contains supervisor name
				YearsEmployed:  r.YearsKnown,
			}
			result, err := h.referenceProvider.VerifyEmployerReference(ctx, req)
			if err != nil {
				errorsChan <- fmt.Errorf("employer reference failed: %w", err)
				return
			}
			resultsChan <- result
		}(ref)
	}

	// Collect results with timeout
	totalRefs := len(landlordRefs) + len(personalRefs) + len(employerRefs)
	var checkErrors []error

	for i := 0; i < totalRefs; i++ {
		select {
		case result := <-resultsChan:
			switch r := result.(type) {
			case *LandlordReferenceResult:
				landlordResults = append(landlordResults, r)
			case *PersonalReferenceResult:
				personalResults = append(personalResults, r)
			case *EmployerReferenceResult:
				employerResults = append(employerResults, r)
			}
		case err := <-errorsChan:
			checkErrors = append(checkErrors, err)
		case <-time.After(3 * time.Minute): // Timeout for all reference checks
			checkErrors = append(checkErrors, fmt.Errorf("reference check timeout"))
		}
	}

	// Calculate aggregate results
	analysis := h.analyzeReferenceResults(landlordResults, personalResults, employerResults)

	// Prepare result data
	resultData := map[string]interface{}{
		"processing_duration_seconds": time.Since(startTime).Seconds(),
		"landlord_references": func() []map[string]interface{} {
			refs := make([]map[string]interface{}, 0)
			for _, r := range landlordResults {
				refs = append(refs, map[string]interface{}{
					"verified":            r.Verified,
					"contacted":           r.Contacted,
					"response_received":   r.ResponseReceived,
					"payment_history":     r.PaymentHistory,
					"always_paid_on_time": r.AlwaysPaidOnTime,
					"would_rent_again":    r.WouldRentAgain,
					"score":               r.Score,
				})
			}
			return refs
		}(),
		"personal_references": func() []map[string]interface{} {
			refs := make([]map[string]interface{}, 0)
			for _, r := range personalResults {
				refs = append(refs, map[string]interface{}{
					"verified":         r.Verified,
					"contacted":        r.Contacted,
					"response_received": r.ResponseReceived,
					"character":        r.Character,
					"would_recommend":  r.WouldRecommend,
					"score":            r.Score,
				})
			}
			return refs
		}(),
		"employer_references": func() []map[string]interface{} {
			refs := make([]map[string]interface{}, 0)
			for _, r := range employerResults {
				refs = append(refs, map[string]interface{}{
					"verified":          r.Verified,
					"contacted":         r.Contacted,
					"response_received": r.ResponseReceived,
					"job_performance":   r.JobPerformance,
					"would_rehire":      r.WouldRehire,
					"score":             r.Score,
				})
			}
			return refs
		}(),
		"aggregate_score":        analysis.Score,
		"recommended_action":     analysis.RecommendedAction,
		"requires_manual_review": analysis.RequiresManualReview,
		"verified_count":         analysis.VerifiedCount,
		"positive_count":         analysis.PositiveCount,
		"negative_count":         analysis.NegativeCount,
		"red_flags":              analysis.RedFlags,
		"failed_checks":          checkErrors,
	}

	// Determine step status
	stepStatus := string(rentalDomain.StepStatusCompleted)
	if analysis.RecommendedAction == "reject" {
		stepStatus = string(rentalDomain.StepStatusFailed)
	}

	// Update vetting workflow
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeReferenceCheck),
		Status:     stepStatus,
		ResultData: resultData,
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to update vetting step for workflow %s: %v", vettingID.String(), err))
		return
	}

	h.logger.Info(fmt.Sprintf("Reference check completed for vetting %s. Score: %d, Action: %s",
		vettingID.String(), analysis.Score, analysis.RecommendedAction))
}

// ReferenceAnalysis represents the analysis of all reference checks
type ReferenceAnalysis struct {
	Score                int
	RecommendedAction    string
	RequiresManualReview bool
	VerifiedCount        int
	PositiveCount        int
	NegativeCount        int
	RedFlags             []string
}

// analyzeReferenceResults analyzes all reference check results
func (h *ReferenceCheckHandler) analyzeReferenceResults(
	landlordResults []*LandlordReferenceResult,
	personalResults []*PersonalReferenceResult,
	employerResults []*EmployerReferenceResult,
) ReferenceAnalysis {

	var scores []int
	var redFlags []string
	verifiedCount := 0
	positiveCount := 0
	negativeCount := 0

	// Analyze landlord references
	for _, r := range landlordResults {
		if r.Verified {
			verifiedCount++
		}
		scores = append(scores, r.Score)

		if r.WouldRentAgain {
			positiveCount++
		} else {
			negativeCount++
			redFlags = append(redFlags, "Landlord would not rent again")
		}

		if r.LeaseViolations {
			negativeCount++
			redFlags = append(redFlags, "Previous lease violations reported")
		}

		if r.LatePaymentCount > 2 {
			redFlags = append(redFlags, fmt.Sprintf("%d late payments reported by landlord", r.LatePaymentCount))
		}
	}

	// Analyze personal references
	for _, r := range personalResults {
		if r.Verified {
			verifiedCount++
		}
		scores = append(scores, r.Score)

		if r.WouldRecommend {
			positiveCount++
		} else {
			negativeCount++
			redFlags = append(redFlags, "Personal reference would not recommend")
		}

		if r.HasConcerns {
			negativeCount++
			redFlags = append(redFlags, "Personal reference has concerns")
		}
	}

	// Analyze employer references
	for _, r := range employerResults {
		if r.Verified {
			verifiedCount++
		}
		scores = append(scores, r.Score)

		if r.WouldRehire {
			positiveCount++
		}
	}

	// Calculate aggregate score
	aggregateScore := 0
	if len(scores) > 0 {
		sum := 0
		for _, s := range scores {
			sum += s
		}
		aggregateScore = sum / len(scores)
	}

	// Determine recommended action
	recommendedAction := "approve"
	requiresManualReview := false

	// Not enough verified references
	if verifiedCount < 2 {
		recommendedAction = "manual_review"
		requiresManualReview = true
		redFlags = append(redFlags, "Insufficient verified references")
	}

	// Low aggregate score
	if aggregateScore < 60 {
		recommendedAction = "reject"
	} else if aggregateScore < 75 {
		recommendedAction = "manual_review"
		requiresManualReview = true
	}

	// More negative than positive references
	if negativeCount > positiveCount {
		recommendedAction = "reject"
	}

	// Any landlord wouldn't rent again
	for _, r := range landlordResults {
		if !r.WouldRentAgain {
			recommendedAction = "manual_review"
			requiresManualReview = true
		}
	}

	return ReferenceAnalysis{
		Score:                aggregateScore,
		RecommendedAction:    recommendedAction,
		RequiresManualReview: requiresManualReview,
		VerifiedCount:        verifiedCount,
		PositiveCount:        positiveCount,
		NegativeCount:        negativeCount,
		RedFlags:             redFlags,
	}
}

// Helper methods

func (h *ReferenceCheckHandler) updateVettingStepInProgress(ctx context.Context, vettingID domain.ID) error {
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeReferenceCheck),
		Status:     string(rentalDomain.StepStatusInProgress),
		ResultData: map[string]interface{}{
			"started_at": time.Now(),
		},
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	return err
}

func (h *ReferenceCheckHandler) updateVettingStepFailed(ctx context.Context, vettingID domain.ID, errorMessage string) error {
	tenantID := domain.ID{}
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeReferenceCheck),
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
func (h *ReferenceCheckHandler) GetHandlerName() string {
	return "ReferenceCheckHandler"
}

// GetEventTypes returns the event types this handler subscribes to
func (h *ReferenceCheckHandler) GetEventTypes() []string {
	return []string{"rental.vetting.workflow_started"}
}
