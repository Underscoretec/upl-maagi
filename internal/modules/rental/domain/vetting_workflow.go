package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// ScoreMap is a map[string]float64 with GORM Scan/Value for JSONB serialization.
type ScoreMap map[string]float64

func (s *ScoreMap) Scan(value interface{}) error {
	if value == nil {
		*s = ScoreMap{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("ScoreMap.Scan: expected []byte, got %T", value)
	}
	return json.Unmarshal(bytes, s)
}

func (s ScoreMap) Value() (driver.Value, error) {
	if s == nil {
		return json.Marshal(map[string]float64{})
	}
	return json.Marshal(s)
}

// VettingWorkflow represents an automated verification process for a prospect
type VettingWorkflow struct {
	domain.AggregateRoot

	// Core Identity
	ProspectID   domain.ID           `json:"prospect_id"`
	WorkflowName string              `json:"workflow_name"` // Name of the workflow template
	WorkflowType VettingWorkflowType `json:"workflow_type"` // Type of vetting workflow

	// Workflow Configuration
	VettingRules         VettingRules `json:"vetting_rules"`          // Configuration rules for this workflow
	AutoApprove          bool         `json:"auto_approve"`           // Whether to auto-approve on success
	RequiresManualReview bool         `json:"requires_manual_review"` // Requires manual review

	// Workflow Status
	Status            VettingStatus  `json:"status"`
	StartedAt         *time.Time     `json:"started_at,omitempty"`
	CompletedAt       *time.Time     `json:"completed_at,omitempty"`
	EstimatedDuration *time.Duration `json:"estimated_duration,omitempty"` // in nanoseconds
	ActualDuration    *time.Duration `json:"actual_duration,omitempty"`    // in nanoseconds

	// Verification Steps
	VerificationSteps []VerificationStep `json:"verification_steps"`
	CompletedSteps    int                `json:"completed_steps"`
	TotalSteps        int                `json:"total_steps"`

	// Results and Scoring
	OverallScore   float64        `json:"overall_score"`   // 0-100 score
	ScoreBreakdown ScoreMap       `json:"score_breakdown"` // Score by category
	PassThreshold  float64        `json:"pass_threshold"`  // Minimum passing score
	Results        VettingResults `json:"results"`

	// Failure and Issues
	FailureReasons []string         `json:"failure_reasons,omitempty"`
	Warnings       []VettingWarning `json:"warnings,omitempty"`
	CriticalIssues []VettingIssue   `json:"critical_issues,omitempty"`

	// External Integration
	ExternalProviders []ExternalProvider `json:"external_providers"` // Third-party services used
	ApiCallsLog       []ApiCallLog       `json:"api_calls_log"`      // Log of external API calls

	// Manual Review
	ManualReviewRequired bool            `json:"manual_review_required"`
	ReviewedAt           *time.Time      `json:"reviewed_at,omitempty"`
	ReviewedBy           *domain.ID      `json:"reviewed_by,omitempty"`
	ReviewNotes          *string         `json:"review_notes,omitempty"`
	ReviewDecision       *ReviewDecision `json:"review_decision,omitempty"`

	// Retry and Error Handling
	RetryCount   int          `json:"retry_count"`
	MaxRetries   int          `json:"max_retries"`
	LastError    *string      `json:"last_error,omitempty"`
	ErrorDetails ErrorDetails `json:"error_details"`

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// VettingWorkflowType represents the type of vetting workflow
type VettingWorkflowType string

const (
	WorkflowTypeBasic         VettingWorkflowType = "basic"         // Basic verification (identity, employment)
	WorkflowTypeStandard      VettingWorkflowType = "standard"      // Standard verification (+ credit, references)
	WorkflowTypeComprehensive VettingWorkflowType = "comprehensive" // Full verification (+ background, rental history)
	WorkflowTypeRenewal       VettingWorkflowType = "renewal"       // Renewal verification (lighter checks)
	WorkflowTypeCustom        VettingWorkflowType = "custom"        // Custom workflow
)

// VettingStatus represents the current status of the vetting workflow
type VettingStatus string

const (
	VettingStatusPending    VettingStatus = "pending"     // Workflow created but not started
	VettingStatusInProgress VettingStatus = "in_progress" // Currently processing
	VettingStatusPaused     VettingStatus = "paused"      // Temporarily paused
	VettingStatusCompleted  VettingStatus = "completed"   // Successfully completed
	VettingStatusFailed     VettingStatus = "failed"      // Failed verification
	VettingStatusExpired    VettingStatus = "expired"     // Expired before completion
	VettingStatusCancelled  VettingStatus = "cancelled"   // Manually cancelled
)

// ReviewDecision represents the decision from manual review
type ReviewDecision string

const (
	ReviewDecisionApprove ReviewDecision = "approve"
	ReviewDecisionReject  ReviewDecision = "reject"
	ReviewDecisionPending ReviewDecision = "pending"
)

// VettingRules represents the configuration for a vetting workflow
type VettingRules struct {
	VerifyIdentity     bool `json:"verify_identity"`
	VerifyEmployment   bool `json:"verify_employment"`
	VerifyIncome       bool `json:"verify_income"`
	CheckCreditHistory bool `json:"check_credit_history"`
	CheckBackground    bool `json:"check_background"`
	VerifyReferences   bool `json:"verify_references"`
	CheckRentalHistory bool `json:"check_rental_history"`

	// Thresholds
	MinimumCreditScore      int     `json:"minimum_credit_score"`
	MinimumIncomeMultiplier float64 `json:"minimum_income_multiplier"` // e.g., 3.0 for 3x rent
	MaximumDelinquencies    int     `json:"maximum_delinquencies"`

	// Timeouts and limits
	StepTimeoutMinutes   int `json:"step_timeout_minutes"`
	WorkflowTimeoutHours int `json:"workflow_timeout_hours"`
	RequiredReferences   int `json:"required_references"`

	// Custom rules
	CustomRules map[string]interface{} `json:"custom_rules,omitempty"`
}

// VerificationStep represents a single step in the vetting process
type VerificationStep struct {
	StepID           string                 `json:"step_id"`
	StepName         string                 `json:"step_name"`
	StepType         VerificationStepType   `json:"step_type"`
	Status           VerificationStepStatus `json:"status"`
	StartedAt        *time.Time             `json:"started_at,omitempty"`
	CompletedAt      *time.Time             `json:"completed_at,omitempty"`
	Duration         *time.Duration         `json:"duration,omitempty"`
	Score            *float64               `json:"score,omitempty"` // 0-100
	Result           map[string]interface{} `json:"result,omitempty"`
	ErrorMessage     *string                `json:"error_message,omitempty"`
	RetryCount       int                    `json:"retry_count"`
	ExternalProvider *string                `json:"external_provider,omitempty"`
	ExternalID       *string                `json:"external_id,omitempty"` // External provider's ID for this check
}

// VerificationStepType represents the type of verification step
type VerificationStepType string

const (
	StepTypeIdentityVerification   VerificationStepType = "identity_verification"
	StepTypeEmploymentVerification VerificationStepType = "employment_verification"
	StepTypeIncomeVerification     VerificationStepType = "income_verification"
	StepTypeCreditCheck            VerificationStepType = "credit_check"
	StepTypeBackgroundCheck        VerificationStepType = "background_check"
	StepTypeReferenceCheck         VerificationStepType = "reference_check"
	StepTypeRentalHistoryCheck     VerificationStepType = "rental_history_check"
	StepTypeDocumentVerification   VerificationStepType = "document_verification"
	StepTypeCustomCheck            VerificationStepType = "custom_check"
)

// VerificationStepStatus represents the status of a verification step
type VerificationStepStatus string

const (
	StepStatusPending    VerificationStepStatus = "pending"
	StepStatusInProgress VerificationStepStatus = "in_progress"
	StepStatusCompleted  VerificationStepStatus = "completed"
	StepStatusFailed     VerificationStepStatus = "failed"
	StepStatusSkipped    VerificationStepStatus = "skipped"
	StepStatusTimeout    VerificationStepStatus = "timeout"
)

// VettingResults represents the consolidated results of the vetting process
type VettingResults struct {
	Identity      *IdentityResult      `json:"identity,omitempty"`
	Employment    *EmploymentResult    `json:"employment,omitempty"`
	Income        *IncomeResult        `json:"income,omitempty"`
	Credit        *CreditResult        `json:"credit,omitempty"`
	Background    *BackgroundResult    `json:"background,omitempty"`
	References    *ReferencesResult    `json:"references,omitempty"`
	RentalHistory *RentalHistoryResult `json:"rental_history,omitempty"`
	Documents     *DocumentsResult     `json:"documents,omitempty"`

	// Summary fields
	Passed          bool     `json:"passed"`
	FailedChecks    []string `json:"failed_checks,omitempty"`
	Recommendations []string `json:"recommendations,omitempty"`
	RiskFactors     []string `json:"risk_factors,omitempty"`
	PositiveFactors []string `json:"positive_factors,omitempty"`

	// Scoring details
	DetailedScores ScoreMap `json:"detailed_scores,omitempty"`
}

// Individual result types
type IdentityResult struct {
	Verified        bool      `json:"verified"`
	ConfidenceScore float64   `json:"confidence_score"`
	MatchedName     bool      `json:"matched_name"`
	MatchedAddress  bool      `json:"matched_address"`
	MatchedDOB      bool      `json:"matched_dob"`
	Provider        string    `json:"provider"`
	VerifiedAt      time.Time `json:"verified_at"`
}

type EmploymentResult struct {
	Verified       bool       `json:"verified"`
	EmployerName   string     `json:"employer_name"`
	Position       string     `json:"position"`
	StartDate      *time.Time `json:"start_date,omitempty"`
	EmploymentType string     `json:"employment_type"`
	Salary         *float64   `json:"salary,omitempty"`
	VerifiedBy     string     `json:"verified_by"` // phone, email, document
	Provider       string     `json:"provider"`
	VerifiedAt     time.Time  `json:"verified_at"`
}

type IncomeResult struct {
	Verified           bool      `json:"verified"`
	MonthlyIncome      float64   `json:"monthly_income"`
	AnnualIncome       float64   `json:"annual_income"`
	IncomeType         string    `json:"income_type"`
	Stability          string    `json:"stability"`           // stable, increasing, decreasing
	VerificationMethod string    `json:"verification_method"` // paystub, bank_statement, tax_return
	Provider           string    `json:"provider"`
	VerifiedAt         time.Time `json:"verified_at"`
}

type CreditResult struct {
	Score             int       `json:"score"`
	ScoreRange        string    `json:"score_range"` // excellent, good, fair, poor
	Delinquencies     int       `json:"delinquencies"`
	OpenAccounts      int       `json:"open_accounts"`
	CreditUtilization float64   `json:"credit_utilization"`
	PaymentHistory    string    `json:"payment_history"` // excellent, good, fair, poor
	Provider          string    `json:"provider"`
	CheckedAt         time.Time `json:"checked_at"`
}

type BackgroundResult struct {
	Passed          bool      `json:"passed"`
	CriminalHistory bool      `json:"criminal_history"`
	Evictions       int       `json:"evictions"`
	Bankruptcies    int       `json:"bankruptcies"`
	SexOffender     bool      `json:"sex_offender"`
	Provider        string    `json:"provider"`
	CheckedAt       time.Time `json:"checked_at"`
}

type ReferencesResult struct {
	ContactedCount    int               `json:"contacted_count"`
	VerifiedCount     int               `json:"verified_count"`
	AverageRating     float64           `json:"average_rating"`
	References        []ReferenceResult `json:"references"`
	OverallAssessment string            `json:"overall_assessment"`
}

type ReferenceResult struct {
	Name         string     `json:"name"`
	Relationship string     `json:"relationship"`
	Contacted    bool       `json:"contacted"`
	Rating       *float64   `json:"rating,omitempty"`
	Comments     string     `json:"comments"`
	ContactedAt  *time.Time `json:"contacted_at,omitempty"`
}

type RentalHistoryResult struct {
	HistoryLength   int     `json:"history_length_years"`
	VerifiedEntries int     `json:"verified_entries"`
	LatePayments    int     `json:"late_payments"`
	Evictions       int     `json:"evictions"`
	LandlordRating  float64 `json:"landlord_rating"`
	Assessment      string  `json:"assessment"`
}

type DocumentsResult struct {
	SubmittedCount int              `json:"submitted_count"`
	VerifiedCount  int              `json:"verified_count"`
	Documents      []DocumentResult `json:"documents"`
	Completeness   float64          `json:"completeness"` // percentage
}

type DocumentResult struct {
	Type       string     `json:"type"`
	Submitted  bool       `json:"submitted"`
	Verified   bool       `json:"verified"`
	Quality    string     `json:"quality"` // excellent, good, poor
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
}

// VettingWarning represents a non-critical issue found during vetting
type VettingWarning struct {
	Type      string                 `json:"type"`
	Message   string                 `json:"message"`
	Severity  string                 `json:"severity"` // low, medium, high
	Step      string                 `json:"step"`
	Details   map[string]interface{} `json:"details,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

// VettingIssue represents a critical issue that may prevent approval
type VettingIssue struct {
	IssueID        string                 `json:"issue_id"`
	Type           string                 `json:"type"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description"`
	Severity       string                 `json:"severity"` // critical, high, medium, low
	Step           string                 `json:"step"`
	Impact         string                 `json:"impact"` // blocking, warning, informational
	Recommendation string                 `json:"recommendation"`
	Details        map[string]interface{} `json:"details,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	Resolved       bool                   `json:"resolved"`
	ResolvedAt     *time.Time             `json:"resolved_at,omitempty"`
	ResolvedBy     *domain.ID             `json:"resolved_by,omitempty"`
}

// ExternalProvider represents a third-party service used in vetting
type ExternalProvider struct {
	Name         string    `json:"name"`
	Type         string    `json:"type"` // credit, background, identity, employment
	UsedForSteps []string  `json:"used_for_steps"`
	Status       string    `json:"status"` // active, inactive, error
	LastUsed     time.Time `json:"last_used"`
	CallsCount   int       `json:"calls_count"`
	TotalCost    *float64  `json:"total_cost,omitempty"`
}

// ApiCallLog represents a log entry for external API calls
type ApiCallLog struct {
	Timestamp    time.Time     `json:"timestamp"`
	Provider     string        `json:"provider"`
	Endpoint     string        `json:"endpoint"`
	Method       string        `json:"method"`
	RequestID    string        `json:"request_id"`
	ResponseTime time.Duration `json:"response_time"`
	StatusCode   int           `json:"status_code"`
	Success      bool          `json:"success"`
	Cost         *float64      `json:"cost,omitempty"`
	ErrorMessage *string       `json:"error_message,omitempty"`
	StepID       string        `json:"step_id"`
}

// ErrorDetails represents detailed error information
type ErrorDetails struct {
	ErrorType  string                 `json:"error_type"`
	ErrorCode  string                 `json:"error_code"`
	Message    string                 `json:"message"`
	StackTrace *string                `json:"stack_trace,omitempty"`
	Context    map[string]interface{} `json:"context,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
	Retryable  bool                   `json:"retryable"`
}

// NewVettingWorkflow creates a new vetting workflow
func NewVettingWorkflow(
	prospectID domain.ID,
	workflowType VettingWorkflowType,
	vettingRules VettingRules,
	tenantID domain.ID,
	createdBy domain.ID,
) (*VettingWorkflow, error) {

	if !workflowType.IsValid() {
		return nil, fmt.Errorf("invalid workflow type: %s", workflowType)
	}

	// A request that switches no check on gets the checks of its workflow type, so a
	// "standard" vetting is not an empty one. A custom workflow keeps what it was given.
	vettingRules = vettingRules.withTypeDefaults(workflowType)

	workflow := &VettingWorkflow{
		AggregateRoot:     domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		ProspectID:        prospectID,
		WorkflowName:      fmt.Sprintf("%s_vetting_%d", workflowType, time.Now().Unix()),
		WorkflowType:      workflowType,
		VettingRules:      vettingRules,
		Status:            VettingStatusPending,
		VerificationSteps: []VerificationStep{},
		CompletedSteps:    0,
		TotalSteps:        0,
		OverallScore:      0,
		ScoreBreakdown:    make(ScoreMap),
		PassThreshold:     vettingRules.getDefaultPassThreshold(),
		Results:           VettingResults{},
		FailureReasons:    []string{},
		Warnings:          []VettingWarning{},
		CriticalIssues:    []VettingIssue{},
		ExternalProviders: []ExternalProvider{},
		ApiCallsLog:       []ApiCallLog{},
		RetryCount:        0,
		MaxRetries:        3,
		ErrorDetails:      ErrorDetails{},
		CreatedBy:         createdBy,
		UpdatedBy:         createdBy,
	}

	// Build verification steps based on rules
	workflow.buildVerificationSteps()

	return workflow, nil
}

// Start begins the vetting workflow
func (vw *VettingWorkflow) Start(startedBy domain.ID) error {
	if vw.Status != VettingStatusPending {
		return fmt.Errorf("workflow must be in pending status to start")
	}

	vw.Status = VettingStatusInProgress
	now := time.Now()
	vw.StartedAt = &now
	vw.UpdatedBy = startedBy
	vw.UpdatedAt = now

	// Estimate duration based on workflow type and steps
	estimatedDuration := vw.estimateDuration()
	vw.EstimatedDuration = &estimatedDuration

	// Event publishing moved to application service layer

	return nil
}

// CompleteStep completes a verification step
func (vw *VettingWorkflow) CompleteStep(
	stepID string,
	success bool,
	score *float64,
	result map[string]interface{},
	provider string,
	completedBy domain.ID,
) error {

	if vw.Status != VettingStatusInProgress {
		return fmt.Errorf("workflow must be in progress to complete steps")
	}

	// Find the step
	stepIndex := -1
	for i, step := range vw.VerificationSteps {
		if step.StepID == stepID {
			stepIndex = i
			break
		}
	}

	if stepIndex == -1 {
		return fmt.Errorf("step not found: %s", stepID)
	}

	step := &vw.VerificationSteps[stepIndex]

	if step.Status != StepStatusInProgress && step.Status != StepStatusPending {
		return fmt.Errorf("step %s is not in progress or pending", stepID)
	}

	// Update step
	now := time.Now()
	step.CompletedAt = &now
	step.Result = result
	step.ExternalProvider = &provider

	if step.StartedAt != nil {
		duration := now.Sub(*step.StartedAt)
		step.Duration = &duration
	}

	if success {
		step.Status = StepStatusCompleted
		step.Score = score
		vw.CompletedSteps++
	} else {
		step.Status = StepStatusFailed
		if errorMsg, ok := result["error_message"].(string); ok {
			step.ErrorMessage = &errorMsg
		}
	}

	vw.UpdatedBy = completedBy
	vw.UpdatedAt = now

	// Update score breakdown
	if success && score != nil {
		vw.ScoreBreakdown[string(step.StepType)] = *score
		vw.recalculateOverallScore()
	}

	// Check if workflow is complete
	if vw.isWorkflowComplete() {
		vw.complete()
	}

	return nil
}

// Fail marks the workflow as failed
func (vw *VettingWorkflow) Fail(reason string, failedBy domain.ID) error {
	if vw.Status == VettingStatusCompleted {
		return fmt.Errorf("cannot fail completed workflow")
	}

	vw.Status = VettingStatusFailed
	vw.FailureReasons = append(vw.FailureReasons, reason)
	now := time.Now()
	vw.CompletedAt = &now
	vw.UpdatedBy = failedBy
	vw.UpdatedAt = now

	if vw.StartedAt != nil {
		duration := now.Sub(*vw.StartedAt)
		vw.ActualDuration = &duration
	}

	return nil
}

// AddWarning adds a warning to the workflow
func (vw *VettingWorkflow) AddWarning(warningType, message, severity, step string, details map[string]interface{}) {
	warning := VettingWarning{
		Type:      warningType,
		Message:   message,
		Severity:  severity,
		Step:      step,
		Details:   details,
		CreatedAt: time.Now(),
	}

	vw.Warnings = append(vw.Warnings, warning)
}

// AddCriticalIssue adds a critical issue to the workflow
func (vw *VettingWorkflow) AddCriticalIssue(
	issueType, title, description, severity, step, impact, recommendation string,
	details map[string]interface{},
) string {

	issueID := fmt.Sprintf("%s_%s_%d", issueType, step, time.Now().Unix())

	issue := VettingIssue{
		IssueID:        issueID,
		Type:           issueType,
		Title:          title,
		Description:    description,
		Severity:       severity,
		Step:           step,
		Impact:         impact,
		Recommendation: recommendation,
		Details:        details,
		CreatedAt:      time.Now(),
		Resolved:       false,
	}

	vw.CriticalIssues = append(vw.CriticalIssues, issue)

	return issueID
}

// PerformManualReview performs manual review of the workflow
func (vw *VettingWorkflow) PerformManualReview(
	decision ReviewDecision,
	notes string,
	reviewedBy domain.ID,
) error {

	if !vw.RequiresManualReview && !vw.ManualReviewRequired {
		return fmt.Errorf("workflow does not require manual review")
	}

	now := time.Now()
	vw.ReviewedAt = &now
	vw.ReviewedBy = &reviewedBy
	vw.ReviewNotes = &notes
	vw.ReviewDecision = &decision
	vw.UpdatedBy = reviewedBy
	vw.UpdatedAt = now

	// Update workflow status based on review decision
	switch decision {
	case ReviewDecisionApprove:
		if vw.Status == VettingStatusCompleted {
			// Already completed, just mark review as done
			vw.ManualReviewRequired = false
		}
	case ReviewDecisionReject:
		vw.Status = VettingStatusFailed
		vw.FailureReasons = append(vw.FailureReasons, "Failed manual review: "+notes)
		if vw.CompletedAt == nil {
			vw.CompletedAt = &now
		}
	}

	return nil
}

// GetProgress returns the workflow progress
func (vw *VettingWorkflow) GetProgress() float64 {
	if vw.TotalSteps == 0 {
		return 0
	}
	return float64(vw.CompletedSteps) / float64(vw.TotalSteps) * 100
}

// IsCompleted checks if the workflow is completed
func (vw *VettingWorkflow) IsCompleted() bool {
	return vw.Status == VettingStatusCompleted
}

// IsPassed checks if the workflow passed all checks
func (vw *VettingWorkflow) IsPassed() bool {
	return vw.IsCompleted() && vw.OverallScore >= vw.PassThreshold && vw.Results.Passed
}

// GetRemainingSteps returns steps that are not yet completed
func (vw *VettingWorkflow) GetRemainingSteps() []VerificationStep {
	var remaining []VerificationStep
	for _, step := range vw.VerificationSteps {
		if step.Status == StepStatusPending || step.Status == StepStatusInProgress {
			remaining = append(remaining, step)
		}
	}
	return remaining
}

// GetFailedSteps returns steps that failed
func (vw *VettingWorkflow) GetFailedSteps() []VerificationStep {
	var failed []VerificationStep
	for _, step := range vw.VerificationSteps {
		if step.Status == StepStatusFailed {
			failed = append(failed, step)
		}
	}
	return failed
}

// HasCriticalIssues checks if there are unresolved critical issues
func (vw *VettingWorkflow) HasCriticalIssues() bool {
	for _, issue := range vw.CriticalIssues {
		if !issue.Resolved && (issue.Impact == "blocking" || issue.Severity == "critical") {
			return true
		}
	}
	return false
}

// Private methods

// buildVerificationSteps creates verification steps based on the rules
func (vw *VettingWorkflow) buildVerificationSteps() {
	steps := []VerificationStep{}

	if vw.VettingRules.VerifyIdentity {
		steps = append(steps, VerificationStep{
			StepID:   "identity_verification",
			StepName: "Identity Verification",
			StepType: StepTypeIdentityVerification,
			Status:   StepStatusPending,
		})
	}

	if vw.VettingRules.VerifyEmployment {
		steps = append(steps, VerificationStep{
			StepID:   "employment_verification",
			StepName: "Employment Verification",
			StepType: StepTypeEmploymentVerification,
			Status:   StepStatusPending,
		})
	}

	if vw.VettingRules.VerifyIncome {
		steps = append(steps, VerificationStep{
			StepID:   "income_verification",
			StepName: "Income Verification",
			StepType: StepTypeIncomeVerification,
			Status:   StepStatusPending,
		})
	}

	if vw.VettingRules.CheckCreditHistory {
		steps = append(steps, VerificationStep{
			StepID:   "credit_check",
			StepName: "Credit History Check",
			StepType: StepTypeCreditCheck,
			Status:   StepStatusPending,
		})
	}

	if vw.VettingRules.CheckBackground {
		steps = append(steps, VerificationStep{
			StepID:   "background_check",
			StepName: "Background Check",
			StepType: StepTypeBackgroundCheck,
			Status:   StepStatusPending,
		})
	}

	if vw.VettingRules.VerifyReferences {
		steps = append(steps, VerificationStep{
			StepID:   "reference_check",
			StepName: "Reference Verification",
			StepType: StepTypeReferenceCheck,
			Status:   StepStatusPending,
		})
	}

	if vw.VettingRules.CheckRentalHistory {
		steps = append(steps, VerificationStep{
			StepID:   "rental_history_check",
			StepName: "Rental History Check",
			StepType: StepTypeRentalHistoryCheck,
			Status:   StepStatusPending,
		})
	}

	vw.VerificationSteps = steps
	vw.TotalSteps = len(steps)
}

// isWorkflowComplete checks if all steps are completed
func (vw *VettingWorkflow) isWorkflowComplete() bool {
	for _, step := range vw.VerificationSteps {
		if step.Status == StepStatusPending || step.Status == StepStatusInProgress {
			return false
		}
	}
	return true
}

// complete marks the workflow as completed
func (vw *VettingWorkflow) complete() {
	vw.Status = VettingStatusCompleted
	now := time.Now()
	vw.CompletedAt = &now

	if vw.StartedAt != nil {
		duration := now.Sub(*vw.StartedAt)
		vw.ActualDuration = &duration
	}

	// Build consolidated results
	vw.buildResults()

	// Determine if manual review is required
	if vw.RequiresManualReview || vw.HasCriticalIssues() || vw.OverallScore < vw.PassThreshold {
		vw.ManualReviewRequired = true
	}

	// Event publishing moved to application service layer
}

// recalculateOverallScore recalculates the overall score from step scores
func (vw *VettingWorkflow) recalculateOverallScore() {
	if len(vw.ScoreBreakdown) == 0 {
		return
	}

	total := 0.0
	count := 0

	for _, score := range vw.ScoreBreakdown {
		total += score
		count++
	}

	if count > 0 {
		vw.OverallScore = total / float64(count)
	}
}

// buildResults builds the consolidated results
func (vw *VettingWorkflow) buildResults() {
	vw.Results.Passed = vw.OverallScore >= vw.PassThreshold && !vw.HasCriticalIssues()
	vw.Results.FailedChecks = []string{}
	vw.Results.DetailedScores = vw.ScoreBreakdown

	// Collect failed checks
	for _, step := range vw.VerificationSteps {
		if step.Status == StepStatusFailed {
			vw.Results.FailedChecks = append(vw.Results.FailedChecks, step.StepName)
		}
	}
}

// estimateDuration estimates workflow duration based on type
func (vw *VettingWorkflow) estimateDuration() time.Duration {
	baseDuration := map[VettingWorkflowType]time.Duration{
		WorkflowTypeBasic:         2 * time.Hour,
		WorkflowTypeStandard:      4 * time.Hour,
		WorkflowTypeComprehensive: 8 * time.Hour,
		WorkflowTypeRenewal:       1 * time.Hour,
		WorkflowTypeCustom:        6 * time.Hour,
	}

	if duration, ok := baseDuration[vw.WorkflowType]; ok {
		return duration
	}

	return 4 * time.Hour // Default
}

// hasChecks reports whether any verification check is switched on.
func (vr VettingRules) hasChecks() bool {
	return vr.VerifyIdentity || vr.VerifyEmployment || vr.VerifyIncome || vr.CheckCreditHistory ||
		vr.CheckBackground || vr.VerifyReferences || vr.CheckRentalHistory
}

// withTypeDefaults returns the rules with the workflow type's checks switched on when none was chosen:
// basic = identity and employment; standard = basic + credit history and references; comprehensive =
// standard + income, background and rental history; renewal = rental history only. Thresholds and
// limits already set are kept. A custom workflow, and rules that already name a check, are unchanged.
func (vr VettingRules) withTypeDefaults(t VettingWorkflowType) VettingRules {
	if vr.hasChecks() {
		return vr
	}
	switch t {
	case WorkflowTypeBasic:
		vr.VerifyIdentity, vr.VerifyEmployment = true, true
	case WorkflowTypeStandard:
		vr.VerifyIdentity, vr.VerifyEmployment = true, true
		vr.CheckCreditHistory, vr.VerifyReferences = true, true
	case WorkflowTypeComprehensive:
		vr.VerifyIdentity, vr.VerifyEmployment, vr.VerifyIncome = true, true, true
		vr.CheckCreditHistory, vr.VerifyReferences = true, true
		vr.CheckBackground, vr.CheckRentalHistory = true, true
	case WorkflowTypeRenewal:
		vr.CheckRentalHistory = true
	default:
		return vr
	}
	if vr.VerifyReferences && vr.RequiredReferences == 0 {
		vr.RequiredReferences = 2
	}
	return vr
}

// Helper methods for VettingRules
func (vr VettingRules) getDefaultPassThreshold() float64 {
	switch {
	case vr.MinimumCreditScore >= 750:
		return 80.0
	case vr.MinimumCreditScore >= 650:
		return 70.0
	default:
		return 60.0
	}
}

// Validation methods
func (vwt VettingWorkflowType) IsValid() bool {
	switch vwt {
	case WorkflowTypeBasic, WorkflowTypeStandard, WorkflowTypeComprehensive,
		WorkflowTypeRenewal, WorkflowTypeCustom:
		return true
	}
	return false
}

func (vs VettingStatus) IsValid() bool {
	switch vs {
	case VettingStatusPending, VettingStatusInProgress, VettingStatusPaused,
		VettingStatusCompleted, VettingStatusFailed, VettingStatusExpired,
		VettingStatusCancelled:
		return true
	}
	return false
}

// Database interface implementations
func (vwt VettingWorkflowType) Value() (driver.Value, error) {
	return string(vwt), nil
}

func (vwt *VettingWorkflowType) Scan(value interface{}) error {
	if value == nil {
		*vwt = WorkflowTypeBasic
		return nil
	}

	switch s := value.(type) {
	case string:
		*vwt = VettingWorkflowType(s)
	case []byte:
		*vwt = VettingWorkflowType(s)
	default:
		return fmt.Errorf("cannot scan %T into VettingWorkflowType", value)
	}

	return nil
}

func (vs VettingStatus) Value() (driver.Value, error) {
	return string(vs), nil
}

func (vs *VettingStatus) Scan(value interface{}) error {
	if value == nil {
		*vs = VettingStatusPending
		return nil
	}

	switch s := value.(type) {
	case string:
		*vs = VettingStatus(s)
	case []byte:
		*vs = VettingStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into VettingStatus", value)
	}

	return nil
}

// JSONB implementations for complex types
func (vr *VettingRules) Scan(value interface{}) error {
	return scanJSONValue(value, vr)
}

func (vr VettingRules) Value() (driver.Value, error) {
	return json.Marshal(vr)
}

func (vres *VettingResults) Scan(value interface{}) error {
	return scanJSONValue(value, vres)
}

func (vres VettingResults) Value() (driver.Value, error) {
	return json.Marshal(vres)
}

func (ed *ErrorDetails) Scan(value interface{}) error {
	return scanJSONValue(value, ed)
}

func (ed ErrorDetails) Value() (driver.Value, error) {
	return json.Marshal(ed)
}

// Table name for GORM
func (VettingWorkflow) TableName() string {
	return "rental.vetting_workflows"
}
