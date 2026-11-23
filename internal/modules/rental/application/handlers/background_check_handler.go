package handlers

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// BackgroundCheckHandler handles background and criminal record verification
// Listens to VettingWorkflowStartedEvent and performs criminal/eviction checks
type BackgroundCheckHandler struct {
	vettingService     *rentalServices.VettingWorkflowService
	prospectService    *rentalServices.ProspectService
	backgroundProvider BackgroundCheckProvider // External service integration
	logger             domain.Logger
}

// BackgroundCheckProvider defines the interface for external background check services
type BackgroundCheckProvider interface {
	// RunCriminalCheck performs criminal record check
	RunCriminalCheck(ctx context.Context, request CriminalCheckRequest) (*CriminalCheckResult, error)

	// RunEvictionCheck performs eviction history check
	RunEvictionCheck(ctx context.Context, request EvictionCheckRequest) (*EvictionCheckResult, error)

	// RunSexOffenderCheck checks sex offender registry
	RunSexOffenderCheck(ctx context.Context, request SexOffenderCheckRequest) (*SexOffenderCheckResult, error)
}

// Request structures for background checks
type CriminalCheckRequest struct {
	FirstName   string
	LastName    string
	DateOfBirth *time.Time
	SSN         *string // Optional, if provided
	Address     string
	City        string
	State       string
	ZipCode     string
}

type EvictionCheckRequest struct {
	FirstName string
	LastName  string
	Address   string
	City      string
	State     string
	ZipCode   string
}

type SexOffenderCheckRequest struct {
	FirstName string
	LastName  string
	Address   string
	City      string
	State     string
	ZipCode   string
}

// Result structures for background checks
type CriminalCheckResult struct {
	HasCriminalRecord  bool
	RecordCount        int
	Convictions        []CriminalConviction
	PendingCases       []CriminalCase
	RecommendedAction  string // approve, reject, manual_review
	RiskLevel          string // low, medium, high
	Score              int    // 0-100
	ProviderReportID   string
	CheckedAt          time.Time
}

type CriminalConviction struct {
	Offense      string
	ConvictionDate time.Time
	Jurisdiction string
	Disposition  string
	Severity     string // misdemeanor, felony
}

type CriminalCase struct {
	CaseNumber  string
	Offense     string
	FiledDate   time.Time
	Status      string
	Jurisdiction string
}

type EvictionCheckResult struct {
	HasEvictionHistory bool
	EvictionCount      int
	Evictions          []EvictionRecord
	RecommendedAction  string
	RiskLevel          string
	Score              int // 0-100
	ProviderReportID   string
	CheckedAt          time.Time
}

type EvictionRecord struct {
	FilingDate   time.Time
	Court        string
	CaseNumber   string
	Outcome      string
	AmountOwed   *int64
	PropertyAddress string
}

type SexOffenderCheckResult struct {
	IsRegistered       bool
	RegistryMatches    []SexOffenderMatch
	RecommendedAction  string
	RiskLevel          string
	Score              int // 0-100
	ProviderReportID   string
	CheckedAt          time.Time
}

type SexOffenderMatch struct {
	Name         string
	DateOfBirth  *time.Time
	Address      string
	OffenseDate  time.Time
	OffenseType  string
	RegistryState string
}

// NewBackgroundCheckHandler creates a new background check handler
func NewBackgroundCheckHandler(
	vettingService *rentalServices.VettingWorkflowService,
	prospectService *rentalServices.ProspectService,
	backgroundProvider BackgroundCheckProvider,
	logger domain.Logger,
) *BackgroundCheckHandler {
	return &BackgroundCheckHandler{
		vettingService:     vettingService,
		prospectService:    prospectService,
		backgroundProvider: backgroundProvider,
		logger:             logger,
	}
}

// HandleVettingStarted processes the VettingWorkflowStartedEvent
// This is the entry point called by the event bus
func (h *BackgroundCheckHandler) HandleVettingStarted(ctx context.Context, event rentalDomain.VettingWorkflowStartedEvent) error {
	h.logger.Info(fmt.Sprintf("BackgroundCheckHandler: Processing vetting workflow %s for prospect %s",
		event.VettingID.String(), event.ProspectID.String()))

	// Check if background check is required for this vetting type
	backgroundCheckRequired := false
	for _, checkType := range event.ChecksRequired {
		if checkType == string(rentalDomain.StepTypeBackgroundCheck) {
			backgroundCheckRequired = true
			break
		}
	}

	if !backgroundCheckRequired {
		h.logger.Debug(fmt.Sprintf("Background check not required for vetting %s, skipping", event.VettingID.String()))
		return nil
	}

	// Retrieve prospect details
	prospectResp, err := h.prospectService.GetProspectByID(ctx, event.ProspectID, domain.ID{} /* tenantID from event context */)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to retrieve prospect %s: %v", event.ProspectID.String(), err))
		return h.updateVettingStepFailed(ctx, event.VettingID, fmt.Sprintf("Failed to retrieve prospect: %v", err))
	}

	prospect := prospectResp.Prospect

	// Mark step as in progress
	if err := h.updateVettingStepInProgress(ctx, event.VettingID); err != nil {
		h.logger.Error(fmt.Sprintf("Failed to mark background check as in progress: %v", err))
		return err
	}

	// Perform background check (runs asynchronously)
	go h.performBackgroundCheck(context.Background(), event.VettingID, prospect)

	return nil
}

// performBackgroundCheck executes the actual background check process
func (h *BackgroundCheckHandler) performBackgroundCheck(ctx context.Context, vettingID domain.ID, prospect *rentalDomain.Prospect) {
	startTime := time.Now()

	h.logger.Info(fmt.Sprintf("Starting background check for prospect %s (vetting %s)",
		prospect.ID.String(), vettingID.String()))

	// Prepare check requests
	criminalCheckReq := CriminalCheckRequest{
		FirstName:   prospect.FirstName,
		LastName:    prospect.LastName,
		DateOfBirth: prospect.PersonalInfo.DateOfBirth,
		// Address field doesn't exist in Prospect model - would need to be added or use PreviousAddress
		// City/State/Zip would come from parsed address or prospect fields
	}

	evictionCheckReq := EvictionCheckRequest{
		FirstName: prospect.FirstName,
		LastName:  prospect.LastName,
		// Address field doesn't exist in Prospect model - would need to be added or use PreviousAddress
		// City/State/Zip would come from parsed address
	}

	sexOffenderCheckReq := SexOffenderCheckRequest{
		FirstName: prospect.FirstName,
		LastName:  prospect.LastName,
		// Address field doesn't exist in Prospect model - would need to be added or use PreviousAddress
	}

	// Run all checks in parallel
	criminalResultChan := make(chan *CriminalCheckResult)
	evictionResultChan := make(chan *EvictionCheckResult)
	sexOffenderResultChan := make(chan *SexOffenderCheckResult)

	criminalErrChan := make(chan error)
	evictionErrChan := make(chan error)
	sexOffenderErrChan := make(chan error)

	// Criminal check
	go func() {
		result, err := h.backgroundProvider.RunCriminalCheck(ctx, criminalCheckReq)
		if err != nil {
			criminalErrChan <- err
			return
		}
		criminalResultChan <- result
	}()

	// Eviction check
	go func() {
		result, err := h.backgroundProvider.RunEvictionCheck(ctx, evictionCheckReq)
		if err != nil {
			evictionErrChan <- err
			return
		}
		evictionResultChan <- result
	}()

	// Sex offender check
	go func() {
		result, err := h.backgroundProvider.RunSexOffenderCheck(ctx, sexOffenderCheckReq)
		if err != nil {
			sexOffenderErrChan <- err
			return
		}
		sexOffenderResultChan <- result
	}()

	// Collect results
	var criminalResult *CriminalCheckResult
	var evictionResult *EvictionCheckResult
	var sexOffenderResult *SexOffenderCheckResult
	var checkErrors []error

	for i := 0; i < 3; i++ {
		select {
		case result := <-criminalResultChan:
			criminalResult = result
		case err := <-criminalErrChan:
			checkErrors = append(checkErrors, fmt.Errorf("criminal check failed: %w", err))
		case result := <-evictionResultChan:
			evictionResult = result
		case err := <-evictionErrChan:
			checkErrors = append(checkErrors, fmt.Errorf("eviction check failed: %w", err))
		case result := <-sexOffenderResultChan:
			sexOffenderResult = result
		case err := <-sexOffenderErrChan:
			checkErrors = append(checkErrors, fmt.Errorf("sex offender check failed: %w", err))
		case <-time.After(2 * time.Minute): // Timeout for external API calls
			checkErrors = append(checkErrors, fmt.Errorf("background check timeout"))
		}
	}

	// If all checks failed, mark step as failed
	if len(checkErrors) == 3 {
		h.logger.Error(fmt.Sprintf("All background checks failed for vetting %s: %v", vettingID.String(), checkErrors))
		_ = h.updateVettingStepFailed(ctx, vettingID, fmt.Sprintf("All background checks failed: %v", checkErrors))
		return
	}

	// Calculate aggregate results
	aggregateResult := h.aggregateBackgroundCheckResults(criminalResult, evictionResult, sexOffenderResult)

	// Prepare result data for vetting workflow
	resultData := map[string]interface{}{
		"processing_duration_seconds": time.Since(startTime).Seconds(),
		"criminal_check": map[string]interface{}{
			"has_record":  criminalResult != nil && criminalResult.HasCriminalRecord,
			"record_count": func() int {
				if criminalResult != nil {
					return criminalResult.RecordCount
				}
				return 0
			}(),
			"risk_level": func() string {
				if criminalResult != nil {
					return criminalResult.RiskLevel
				}
				return "unknown"
			}(),
			"score": func() int {
				if criminalResult != nil {
					return criminalResult.Score
				}
				return 0
			}(),
			"provider_report_id": func() string {
				if criminalResult != nil {
					return criminalResult.ProviderReportID
				}
				return ""
			}(),
		},
		"eviction_check": map[string]interface{}{
			"has_history":     evictionResult != nil && evictionResult.HasEvictionHistory,
			"eviction_count": func() int {
				if evictionResult != nil {
					return evictionResult.EvictionCount
				}
				return 0
			}(),
			"risk_level": func() string {
				if evictionResult != nil {
					return evictionResult.RiskLevel
				}
				return "unknown"
			}(),
			"score": func() int {
				if evictionResult != nil {
					return evictionResult.Score
				}
				return 0
			}(),
		},
		"sex_offender_check": map[string]interface{}{
			"is_registered": sexOffenderResult != nil && sexOffenderResult.IsRegistered,
			"risk_level": func() string {
				if sexOffenderResult != nil {
					return sexOffenderResult.RiskLevel
				}
				return "unknown"
			}(),
			"score": func() int {
				if sexOffenderResult != nil {
					return sexOffenderResult.Score
				}
				return 0
			}(),
		},
		"aggregate_score":            aggregateResult.Score,
		"recommended_action":         aggregateResult.RecommendedAction,
		"aggregate_risk_level":       aggregateResult.RiskLevel,
		"requires_manual_review":     aggregateResult.RequiresManualReview,
		"failed_checks":              checkErrors,
	}

	// Determine step status based on results
	stepStatus := string(rentalDomain.StepStatusCompleted)
	if aggregateResult.RecommendedAction == "reject" {
		stepStatus = string(rentalDomain.StepStatusFailed)
	}

	// Update vetting workflow with results
	tenantID := domain.ID{} // TODO: Extract from context
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeBackgroundCheck),
		Status:     stepStatus,
		ResultData: resultData,
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to update vetting step for workflow %s: %v", vettingID.String(), err))
		return
	}

	h.logger.Info(fmt.Sprintf("Background check completed for vetting %s. Score: %d, Action: %s",
		vettingID.String(), aggregateResult.Score, aggregateResult.RecommendedAction))
}

// AggregateBackgroundResult represents the combined results of all background checks
type AggregateBackgroundResult struct {
	Score                 int
	RecommendedAction     string
	RiskLevel             string
	RequiresManualReview  bool
}

// aggregateBackgroundCheckResults combines all check results into a single score
func (h *BackgroundCheckHandler) aggregateBackgroundCheckResults(
	criminal *CriminalCheckResult,
	eviction *EvictionCheckResult,
	sexOffender *SexOffenderCheckResult,
) AggregateBackgroundResult {

	// Default values if checks failed
	criminalScore := 100
	evictionScore := 100
	sexOffenderScore := 100

	if criminal != nil {
		criminalScore = criminal.Score
	}
	if eviction != nil {
		evictionScore = eviction.Score
	}
	if sexOffender != nil {
		sexOffenderScore = sexOffender.Score
	}

	// Weighted average (criminal: 40%, eviction: 40%, sex offender: 20%)
	aggregateScore := int(float64(criminalScore)*0.4 + float64(evictionScore)*0.4 + float64(sexOffenderScore)*0.2)

	// Determine risk level
	riskLevel := "low"
	if aggregateScore < 50 {
		riskLevel = "high"
	} else if aggregateScore < 75 {
		riskLevel = "medium"
	}

	// Determine recommended action
	recommendedAction := "approve"
	requiresManualReview := false

	// Automatic rejection for sex offender registry match
	if sexOffender != nil && sexOffender.IsRegistered {
		recommendedAction = "reject"
		riskLevel = "high"
	} else if aggregateScore < 60 {
		recommendedAction = "reject"
	} else if aggregateScore < 75 {
		recommendedAction = "manual_review"
		requiresManualReview = true
	}

	// Multiple felonies require manual review
	if criminal != nil && len(criminal.Convictions) > 2 {
		requiresManualReview = true
		recommendedAction = "manual_review"
	}

	// Multiple evictions trigger manual review
	if eviction != nil && eviction.EvictionCount > 1 {
		requiresManualReview = true
		recommendedAction = "manual_review"
	}

	return AggregateBackgroundResult{
		Score:                aggregateScore,
		RecommendedAction:    recommendedAction,
		RiskLevel:            riskLevel,
		RequiresManualReview: requiresManualReview,
	}
}

// Helper methods for updating vetting step status

func (h *BackgroundCheckHandler) updateVettingStepInProgress(ctx context.Context, vettingID domain.ID) error {
	tenantID := domain.ID{} // TODO: Extract from context
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeBackgroundCheck),
		Status:     string(rentalDomain.StepStatusInProgress),
		ResultData: map[string]interface{}{
			"started_at": time.Now(),
		},
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	return err
}

func (h *BackgroundCheckHandler) updateVettingStepFailed(ctx context.Context, vettingID domain.ID, errorMessage string) error {
	tenantID := domain.ID{} // TODO: Extract from context
	updateReq := rentalServices.UpdateVettingStepRequest{
		StepName:   string(rentalDomain.StepTypeBackgroundCheck),
		Status:     string(rentalDomain.StepStatusFailed),
		ResultData: map[string]interface{}{
			"error":      errorMessage,
			"failed_at":  time.Now(),
		},
	}

	_, err := h.vettingService.UpdateVettingStep(ctx, vettingID, tenantID, updateReq)
	return err
}

// GetHandlerName returns the name of this handler for registration
func (h *BackgroundCheckHandler) GetHandlerName() string {
	return "BackgroundCheckHandler"
}

// GetEventTypes returns the event types this handler subscribes to
func (h *BackgroundCheckHandler) GetEventTypes() []string {
	return []string{"rental.vetting.workflow_started"}
}
