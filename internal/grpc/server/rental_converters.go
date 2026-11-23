package server

import (
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	// Generated protobuf types
	rentalpb "maagi/internal/grpc/generated/proto/rental/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"

	// Domain types
	rentalDomain "maagi/internal/modules/rental/domain"
)

// ==== Prospect Conversions ====

// convertProspectToProto converts a domain Prospect to protobuf
func (s *RenterManagementServer) convertProspectToProto(prospect *rentalDomain.Prospect) (*rentalpb.Prospect, error) {
	if prospect == nil {
		return nil, nil
	}

	// Convert basic fields
	prospectPb := &rentalpb.Prospect{
		Id:          &commonpb.ID{Value: prospect.ID.String()},
		TenantId:    &commonpb.ID{Value: prospect.TenantID.String()},
		Email:       prospect.Email,
		FirstName:   prospect.FirstName,
		LastName:    prospect.LastName,
		PhoneNumber: prospect.PhoneNumber,
		Status:      convertProspectStatusToProto(prospect.Status),
		Source:      prospect.Source,
		Notes:       prospect.Notes,
		CreatedBy:   &commonpb.ID{Value: prospect.CreatedBy.String()},
		UpdatedBy:   &commonpb.ID{Value: prospect.UpdatedBy.String()},
		CreatedAt:   timestamppb.New(prospect.CreatedAt),
		UpdatedAt:   timestamppb.New(prospect.UpdatedAt),
	}

	// Convert interested property IDs
	for _, propID := range prospect.InterestedProperties {
		prospectPb.InterestedPropertyIds = append(prospectPb.InterestedPropertyIds, 
			&commonpb.ID{Value: propID.String()})
	}

	// Convert desired move date
	if prospect.DesiredMoveDate != nil {
		prospectPb.DesiredMoveDate = timestamppb.New(*prospect.DesiredMoveDate)
	}

	// Convert budget range
	prospectPb.BudgetRange = &rentalpb.MoneyRange{
		Currency: prospect.BudgetRange.Currency,
	}
	if prospect.BudgetRange.Min != nil {
		prospectPb.BudgetRange.MinAmount = &commonpb.Money{
			Amount:   prospect.BudgetRange.Min.Amount,
			Currency: prospect.BudgetRange.Min.Currency,
		}
	}
	if prospect.BudgetRange.Max != nil {
		prospectPb.BudgetRange.MaxAmount = &commonpb.Money{
			Amount:   prospect.BudgetRange.Max.Amount,
			Currency: prospect.BudgetRange.Max.Currency,
		}
	}

	// Convert source details
	prospectPb.SourceDetails = make(map[string]string)
	for k, v := range prospect.SourceDetails {
		if str, ok := v.(string); ok {
			prospectPb.SourceDetails[k] = str
		}
	}

	// Convert referrer ID
	if prospect.ReferrerID != nil {
		prospectPb.ReferrerId = &commonpb.ID{Value: prospect.ReferrerID.String()}
	}

	// Convert status history
	for _, transition := range prospect.StatusHistory {
		transitionPb := &rentalpb.StatusTransition{
			ToStatus:     convertProspectStatusToProto(transition.ToStatus),
			TransitionAt: timestamppb.New(transition.TransitionAt),
			TransitionBy: &commonpb.ID{Value: transition.TransitionBy.String()},
			Reason:       transition.Reason,
		}
		if transition.FromStatus != nil {
			transitionPb.FromStatus = convertProspectStatusToProto(*transition.FromStatus)
		}

		// Convert metadata
		transitionPb.Metadata = make(map[string]string)
		for k, v := range transition.Metadata {
			if str, ok := v.(string); ok {
				transitionPb.Metadata[k] = str
			}
		}

		prospectPb.StatusHistory = append(prospectPb.StatusHistory, transitionPb)
	}

	// Convert personal information
	prospectPb.PersonalInfo = convertPersonalInfoToProto(prospect.PersonalInfo)

	// Convert employment information
	prospectPb.EmploymentInfo = convertEmploymentInfoToProto(prospect.EmploymentInfo)

	// Convert references
	for _, ref := range prospect.References {
		refPb := convertReferenceToProto(ref)
		prospectPb.References = append(prospectPb.References, refPb)
	}

	// Convert documents
	for _, doc := range prospect.Documents {
		docPb := convertDocumentToProto(doc)
		prospectPb.Documents = append(prospectPb.Documents, docPb)
	}

	// Convert consent information
	prospectPb.ConsentCreditCheck = prospect.ConsentCreditCheck
	if prospect.ConsentGivenAt != nil {
		prospectPb.ConsentGivenAt = timestamppb.New(*prospect.ConsentGivenAt)
	}

	// Convert lifecycle timestamps
	if prospect.ApplicationSubmittedAt != nil {
		prospectPb.ApplicationSubmittedAt = timestamppb.New(*prospect.ApplicationSubmittedAt)
	}
	if prospect.VettingStartedAt != nil {
		prospectPb.VettingStartedAt = timestamppb.New(*prospect.VettingStartedAt)
	}
	if prospect.ApprovedAt != nil {
		prospectPb.ApprovedAt = timestamppb.New(*prospect.ApprovedAt)
	}
	if prospect.ConvertedToRenterAt != nil {
		prospectPb.ConvertedToRenterAt = timestamppb.New(*prospect.ConvertedToRenterAt)
	}
	if prospect.RejectedAt != nil {
		prospectPb.RejectedAt = timestamppb.New(*prospect.RejectedAt)
	}

	// Convert renter profile ID
	if prospect.RenterProfileID != nil {
		prospectPb.RenterProfileId = &commonpb.ID{Value: prospect.RenterProfileID.String()}
	}

	// Convert tags
	prospectPb.Tags = make([]string, len(prospect.Tags))
	copy(prospectPb.Tags, prospect.Tags)

	// Convert metadata
	prospectPb.Metadata = make(map[string]string)
	for k, v := range prospect.Metadata {
		if str, ok := v.(string); ok {
			prospectPb.Metadata[k] = str
		}
	}

	return prospectPb, nil
}

// convertProspectStatusToProto converts domain ProspectStatus to protobuf
func convertProspectStatusToProto(status rentalDomain.ProspectStatus) rentalpb.ProspectStatus {
	switch status {
	case rentalDomain.ProspectStatusProspect:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_PROSPECT
	case rentalDomain.ProspectStatusApplicant:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_APPLICANT
	case rentalDomain.ProspectStatusInVetting:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_IN_VETTING
	case rentalDomain.ProspectStatusApproved:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_APPROVED
	case rentalDomain.ProspectStatusRenter:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_RENTER
	case rentalDomain.ProspectStatusFormerRenter:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_FORMER_RENTER
	case rentalDomain.ProspectStatusRejected:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_REJECTED
	default:
		return rentalpb.ProspectStatus_PROSPECT_STATUS_UNSPECIFIED
	}
}

// convertProspectStatusFromProto converts protobuf ProspectStatus to domain
func convertProspectStatusFromProto(status rentalpb.ProspectStatus) rentalDomain.ProspectStatus {
	switch status {
	case rentalpb.ProspectStatus_PROSPECT_STATUS_PROSPECT:
		return rentalDomain.ProspectStatusProspect
	case rentalpb.ProspectStatus_PROSPECT_STATUS_APPLICANT:
		return rentalDomain.ProspectStatusApplicant
	case rentalpb.ProspectStatus_PROSPECT_STATUS_IN_VETTING:
		return rentalDomain.ProspectStatusInVetting
	case rentalpb.ProspectStatus_PROSPECT_STATUS_APPROVED:
		return rentalDomain.ProspectStatusApproved
	case rentalpb.ProspectStatus_PROSPECT_STATUS_RENTER:
		return rentalDomain.ProspectStatusRenter
	case rentalpb.ProspectStatus_PROSPECT_STATUS_FORMER_RENTER:
		return rentalDomain.ProspectStatusFormerRenter
	case rentalpb.ProspectStatus_PROSPECT_STATUS_REJECTED:
		return rentalDomain.ProspectStatusRejected
	default:
		return rentalDomain.ProspectStatusProspect
	}
}

// ==== Vetting Workflow Conversions ====

// convertVettingWorkflowToProto converts domain VettingWorkflow to protobuf
func (s *RenterManagementServer) convertVettingWorkflowToProto(workflow *rentalDomain.VettingWorkflow) (*rentalpb.VettingWorkflow, error) {
	if workflow == nil {
		return nil, nil
	}

	workflowPb := &rentalpb.VettingWorkflow{
		Id:           &commonpb.ID{Value: workflow.ID.String()},
		TenantId:     &commonpb.ID{Value: workflow.TenantID.String()},
		ProspectId:   &commonpb.ID{Value: workflow.ProspectID.String()},
		WorkflowName: workflow.WorkflowName,
		WorkflowType: convertVettingWorkflowTypeToProto(workflow.WorkflowType),
		VettingRules: convertVettingRulesToProto(workflow.VettingRules),
		AutoApprove:  workflow.AutoApprove,
		RequiresManualReview: workflow.RequiresManualReview,
		Status: convertVettingStatusToProto(workflow.Status),
		CompletedSteps: int32(workflow.CompletedSteps),
		TotalSteps:     int32(workflow.TotalSteps),
		OverallScore:   workflow.OverallScore,
		PassThreshold:  workflow.PassThreshold,
		ManualReviewRequired: workflow.ManualReviewRequired,
		RetryCount:   int32(workflow.RetryCount),
		MaxRetries:   int32(workflow.MaxRetries),
		CreatedBy:    &commonpb.ID{Value: workflow.CreatedBy.String()},
		UpdatedBy:    &commonpb.ID{Value: workflow.UpdatedBy.String()},
		CreatedAt:    timestamppb.New(workflow.CreatedAt),
		UpdatedAt:    timestamppb.New(workflow.UpdatedAt),
	}

	// Convert timestamps
	if workflow.StartedAt != nil {
		workflowPb.StartedAt = timestamppb.New(*workflow.StartedAt)
	}
	if workflow.CompletedAt != nil {
		workflowPb.CompletedAt = timestamppb.New(*workflow.CompletedAt)
	}
	if workflow.ReviewedAt != nil {
		workflowPb.ReviewedAt = timestamppb.New(*workflow.ReviewedAt)
	}

	// Convert durations
	if workflow.EstimatedDuration != nil {
		workflowPb.EstimatedDuration = convertDurationToProto(*workflow.EstimatedDuration)
	}
	if workflow.ActualDuration != nil {
		workflowPb.ActualDuration = convertDurationToProto(*workflow.ActualDuration)
	}

	// Convert verification steps
	for _, step := range workflow.VerificationSteps {
		stepPb := convertVerificationStepToProto(step)
		workflowPb.VerificationSteps = append(workflowPb.VerificationSteps, stepPb)
	}

	// Convert score breakdown
	workflowPb.ScoreBreakdown = make(map[string]float64)
	for k, v := range workflow.ScoreBreakdown {
		workflowPb.ScoreBreakdown[k] = v
	}

	// Convert results
	workflowPb.Results = convertVettingResultsToProto(workflow.Results)

	// Convert failure reasons
	workflowPb.FailureReasons = make([]string, len(workflow.FailureReasons))
	copy(workflowPb.FailureReasons, workflow.FailureReasons)

	// Convert warnings
	for _, warning := range workflow.Warnings {
		warningPb := convertVettingWarningToProto(warning)
		workflowPb.Warnings = append(workflowPb.Warnings, warningPb)
	}

	// Convert critical issues
	for _, issue := range workflow.CriticalIssues {
		issuePb := convertVettingIssueToProto(issue)
		workflowPb.CriticalIssues = append(workflowPb.CriticalIssues, issuePb)
	}

	// Convert external providers
	for _, provider := range workflow.ExternalProviders {
		providerPb := convertExternalProviderToProto(provider)
		workflowPb.ExternalProviders = append(workflowPb.ExternalProviders, providerPb)
	}

	// Convert API call logs
	for _, apiCall := range workflow.ApiCallsLog {
		callPb := convertApiCallLogToProto(apiCall)
		workflowPb.ApiCallsLog = append(workflowPb.ApiCallsLog, callPb)
	}

	// Convert reviewed by
	if workflow.ReviewedBy != nil {
		workflowPb.ReviewedBy = &commonpb.ID{Value: workflow.ReviewedBy.String()}
	}

	// Convert review notes
	if workflow.ReviewNotes != nil {
		workflowPb.ReviewNotes = *workflow.ReviewNotes
	}

	// Convert review decision
	if workflow.ReviewDecision != nil {
		workflowPb.ReviewDecision = convertReviewDecisionToProto(*workflow.ReviewDecision)
	}

	// Convert last error
	if workflow.LastError != nil {
		workflowPb.LastError = *workflow.LastError
	}

	// Convert error details
	workflowPb.ErrorDetails = convertErrorDetailsToProto(workflow.ErrorDetails)

	return workflowPb, nil
}

// convertVettingWorkflowTypeToProto converts domain VettingWorkflowType to protobuf
func convertVettingWorkflowTypeToProto(workflowType rentalDomain.VettingWorkflowType) rentalpb.VettingWorkflowType {
	switch workflowType {
	case rentalDomain.WorkflowTypeBasic:
		return rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_BASIC
	case rentalDomain.WorkflowTypeStandard:
		return rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_STANDARD
	case rentalDomain.WorkflowTypeComprehensive:
		return rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_COMPREHENSIVE
	case rentalDomain.WorkflowTypeRenewal:
		return rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_RENEWAL
	case rentalDomain.WorkflowTypeCustom:
		return rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_CUSTOM
	default:
		return rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_UNSPECIFIED
	}
}

// convertVettingWorkflowTypeFromProto converts protobuf VettingWorkflowType to domain
func (s *RenterManagementServer) convertVettingWorkflowTypeFromProto(workflowType rentalpb.VettingWorkflowType) rentalDomain.VettingWorkflowType {
	switch workflowType {
	case rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_BASIC:
		return rentalDomain.WorkflowTypeBasic
	case rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_STANDARD:
		return rentalDomain.WorkflowTypeStandard
	case rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_COMPREHENSIVE:
		return rentalDomain.WorkflowTypeComprehensive
	case rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_RENEWAL:
		return rentalDomain.WorkflowTypeRenewal
	case rentalpb.VettingWorkflowType_VETTING_WORKFLOW_TYPE_CUSTOM:
		return rentalDomain.WorkflowTypeCustom
	default:
		return rentalDomain.WorkflowTypeBasic
	}
}

// convertVettingStatusToProto converts domain VettingStatus to protobuf
func convertVettingStatusToProto(status rentalDomain.VettingStatus) rentalpb.VettingStatus {
	switch status {
	case rentalDomain.VettingStatusPending:
		return rentalpb.VettingStatus_VETTING_STATUS_PENDING
	case rentalDomain.VettingStatusInProgress:
		return rentalpb.VettingStatus_VETTING_STATUS_IN_PROGRESS
	case rentalDomain.VettingStatusPaused:
		return rentalpb.VettingStatus_VETTING_STATUS_PAUSED
	case rentalDomain.VettingStatusCompleted:
		return rentalpb.VettingStatus_VETTING_STATUS_COMPLETED
	case rentalDomain.VettingStatusFailed:
		return rentalpb.VettingStatus_VETTING_STATUS_FAILED
	case rentalDomain.VettingStatusExpired:
		return rentalpb.VettingStatus_VETTING_STATUS_EXPIRED
	case rentalDomain.VettingStatusCancelled:
		return rentalpb.VettingStatus_VETTING_STATUS_CANCELLED
	default:
		return rentalpb.VettingStatus_VETTING_STATUS_UNSPECIFIED
	}
}

// convertVettingRulesFromProto converts protobuf VettingRules to domain
func (s *RenterManagementServer) convertVettingRulesFromProto(rules *rentalpb.VettingRules) rentalDomain.VettingRules {
	if rules == nil {
		return rentalDomain.VettingRules{}
	}

	domainRules := rentalDomain.VettingRules{
		VerifyIdentity:              rules.VerifyIdentity,
		VerifyEmployment:           rules.VerifyEmployment,
		VerifyIncome:               rules.VerifyIncome,
		CheckCreditHistory:         rules.CheckCreditHistory,
		CheckBackground:            rules.CheckBackground,
		VerifyReferences:           rules.VerifyReferences,
		CheckRentalHistory:         rules.CheckRentalHistory,
		MinimumCreditScore:         int(rules.MinimumCreditScore),
		MinimumIncomeMultiplier:    rules.MinimumIncomeMultiplier,
		MaximumDelinquencies:       int(rules.MaximumDelinquencies),
		StepTimeoutMinutes:         int(rules.StepTimeoutMinutes),
		WorkflowTimeoutHours:       int(rules.WorkflowTimeoutHours),
		RequiredReferences:         int(rules.RequiredReferences),
	}

	// Convert custom rules
	if rules.CustomRules != nil {
		domainRules.CustomRules = make(map[string]interface{})
		for k, v := range rules.CustomRules {
			domainRules.CustomRules[k] = v
		}
	}

	return domainRules
}

// ==== Helper conversion functions ====

func convertPersonalInfoToProto(info rentalDomain.PersonalInformation) *rentalpb.PersonalInformation {
	infoPb := &rentalpb.PersonalInformation{
		Nationality:      info.Nationality,
		IdType:          info.IDType,
		IdNumber:        info.IDNumber,
		MaritalStatus:   info.MaritalStatus,
		NumberOfChildren: int32(info.NumberOfChildren),
	}

	if info.DateOfBirth != nil {
		infoPb.DateOfBirth = timestamppb.New(*info.DateOfBirth)
	}
	if info.IDExpiryDate != nil {
		infoPb.IdExpiryDate = timestamppb.New(*info.IDExpiryDate)
	}

	infoPb.PreviousAddress = convertRentalAddressToProto(info.PreviousAddress)
	infoPb.EmergencyContact = convertRentalContactToProto(info.EmergencyContact)

	return infoPb
}

func convertEmploymentInfoToProto(info rentalDomain.EmploymentInformation) *rentalpb.EmploymentInformation {
	infoPb := &rentalpb.EmploymentInformation{
		EmploymentStatus: info.EmploymentStatus,
		EmployerName:     info.EmployerName,
		JobTitle:         info.JobTitle,
		EmploymentType:   info.EmploymentType,
		IncomeVerified:   info.IncomeVerified,
		YearsEmployed:    int32(info.YearsEmployed),
	}

	if info.StartDate != nil {
		infoPb.StartDate = timestamppb.New(*info.StartDate)
	}
	
	infoPb.EmployerContact = convertRentalContactToProto(info.EmployerContact)

	if info.MonthlyIncome != nil {
		infoPb.MonthlyIncome = &commonpb.Money{
			Amount:   info.MonthlyIncome.Amount,
			Currency: info.MonthlyIncome.Currency,
		}
	}

	return infoPb
}

func convertRentalAddressToProto(addr rentalDomain.Address) *rentalpb.Address {
	return &rentalpb.Address{
		Street:      addr.Street,
		City:        addr.City,
		State:       addr.State,
		PostalCode:  addr.PostalCode,
		Country:     addr.Country,
		CountryCode: addr.Country, // Assuming country is the country code
	}
}

func convertRentalContactToProto(contact rentalDomain.Contact) *rentalpb.Contact {
	return &rentalpb.Contact{
		Name:         contact.Name,
		PhoneNumber:  contact.PhoneNumber,
		Email:        contact.Email,
		Relationship: contact.Relationship,
	}
}

func convertReferenceToProto(ref rentalDomain.Reference) *rentalpb.Reference {
	refPb := &rentalpb.Reference{
		Id:           &commonpb.ID{Value: "ref-" + ref.Name}, // Generate a temporary ID
		Name:         ref.Name,
		Relationship: ref.Relationship,
		PhoneNumber:  ref.Phone,
		Email:        ref.Email,
		YearsKnown:   int32(ref.YearsKnown),
		Contacted:    false, // Domain doesn't track this yet
		Notes:        "",    // Domain doesn't have this field yet
		Rating:       0,     // Domain doesn't have this field yet
	}

	return refPb
}

func convertDocumentToProto(doc rentalDomain.Document) *rentalpb.Document {
	docPb := &rentalpb.Document{
		Id:        &commonpb.ID{Value: doc.ID.String()},
		Type:      doc.Type,
		Url:       doc.URL,
		FileName:  doc.FileName,
		FileSize:  doc.FileSize,
		MimeType:  doc.MimeType,
		UploadedAt: timestamppb.New(doc.UploadedAt),
		UploadedBy: &commonpb.ID{Value: doc.UploadedBy.String()},
		Verified:   doc.Verified,
	}

	if doc.VerifiedAt != nil {
		docPb.VerifiedAt = timestamppb.New(*doc.VerifiedAt)
	}
	if doc.VerifiedBy != nil {
		docPb.VerifiedBy = &commonpb.ID{Value: doc.VerifiedBy.String()}
	}

	return docPb
}

// Additional conversion functions for vetting workflow components
func convertDurationToProto(d time.Duration) *durationpb.Duration {
	return durationpb.New(d)
}

// Placeholder functions for complex vetting workflow components
// These would need full implementation based on the domain structures

func convertVettingRulesToProto(rules rentalDomain.VettingRules) *rentalpb.VettingRules {
	return &rentalpb.VettingRules{
		VerifyIdentity:              rules.VerifyIdentity,
		VerifyEmployment:           rules.VerifyEmployment,
		VerifyIncome:               rules.VerifyIncome,
		CheckCreditHistory:         rules.CheckCreditHistory,
		CheckBackground:            rules.CheckBackground,
		VerifyReferences:           rules.VerifyReferences,
		CheckRentalHistory:         rules.CheckRentalHistory,
		MinimumCreditScore:         int32(rules.MinimumCreditScore),
		MinimumIncomeMultiplier:    rules.MinimumIncomeMultiplier,
		MaximumDelinquencies:       int32(rules.MaximumDelinquencies),
		StepTimeoutMinutes:         int32(rules.StepTimeoutMinutes),
		WorkflowTimeoutHours:       int32(rules.WorkflowTimeoutHours),
		RequiredReferences:         int32(rules.RequiredReferences),
	}
}

func convertVerificationStepToProto(step rentalDomain.VerificationStep) *rentalpb.VerificationStep {
	// This is a simplified conversion - full implementation would depend on complete domain structure
	return &rentalpb.VerificationStep{
		StepId:   step.StepID,
		StepName: step.StepName,
		// Additional fields would be converted here
	}
}

func convertVettingResultsToProto(results rentalDomain.VettingResults) *rentalpb.VettingResults {
	// Simplified conversion - full implementation would convert all result types
	return &rentalpb.VettingResults{
		Passed: results.Passed,
	}
}

func convertVettingWarningToProto(warning rentalDomain.VettingWarning) *rentalpb.VettingWarning {
	return &rentalpb.VettingWarning{
		Type:      warning.Type,
		Message:   warning.Message,
		Severity:  warning.Severity,
		Step:      warning.Step,
		CreatedAt: timestamppb.New(warning.CreatedAt),
	}
}

func convertVettingIssueToProto(issue rentalDomain.VettingIssue) *rentalpb.VettingIssue {
	issuePb := &rentalpb.VettingIssue{
		IssueId:        issue.IssueID,
		Type:           issue.Type,
		Title:          issue.Title,
		Description:    issue.Description,
		Severity:       issue.Severity,
		Step:           issue.Step,
		Impact:         issue.Impact,
		Recommendation: issue.Recommendation,
		CreatedAt:      timestamppb.New(issue.CreatedAt),
		Resolved:       issue.Resolved,
	}

	if issue.ResolvedAt != nil {
		issuePb.ResolvedAt = timestamppb.New(*issue.ResolvedAt)
	}
	if issue.ResolvedBy != nil {
		issuePb.ResolvedBy = &commonpb.ID{Value: issue.ResolvedBy.String()}
	}

	return issuePb
}

func convertExternalProviderToProto(provider rentalDomain.ExternalProvider) *rentalpb.ExternalProvider {
	totalCost := float64(0)
	if provider.TotalCost != nil {
		totalCost = *provider.TotalCost
	}
	
	return &rentalpb.ExternalProvider{
		Name:        provider.Name,
		Type:        provider.Type,
		UsedForSteps: provider.UsedForSteps,
		Status:      provider.Status,
		LastUsed:    timestamppb.New(provider.LastUsed),
		CallsCount:  int32(provider.CallsCount),
		TotalCost:   totalCost,
	}
}

func convertApiCallLogToProto(apiCall rentalDomain.ApiCallLog) *rentalpb.ApiCallLog {
	cost := float64(0)
	if apiCall.Cost != nil {
		cost = *apiCall.Cost
	}
	
	return &rentalpb.ApiCallLog{
		Timestamp:    timestamppb.New(apiCall.Timestamp),
		Provider:     apiCall.Provider,
		Endpoint:     apiCall.Endpoint,
		Method:       apiCall.Method,
		RequestId:    apiCall.RequestID,
		ResponseTime: convertDurationToProto(apiCall.ResponseTime),
		StatusCode:   int32(apiCall.StatusCode),
		Success:      apiCall.Success,
		Cost:         cost,
		StepId:       apiCall.StepID,
	}
}

func convertReviewDecisionToProto(decision rentalDomain.ReviewDecision) rentalpb.ReviewDecision {
	switch decision {
	case rentalDomain.ReviewDecisionApprove:
		return rentalpb.ReviewDecision_REVIEW_DECISION_APPROVE
	case rentalDomain.ReviewDecisionReject:
		return rentalpb.ReviewDecision_REVIEW_DECISION_REJECT
	case rentalDomain.ReviewDecisionPending:
		return rentalpb.ReviewDecision_REVIEW_DECISION_PENDING
	default:
		return rentalpb.ReviewDecision_REVIEW_DECISION_UNSPECIFIED
	}
}

func convertErrorDetailsToProto(details rentalDomain.ErrorDetails) *rentalpb.ErrorDetails {
	detailsPb := &rentalpb.ErrorDetails{
		ErrorType:  details.ErrorType,
		ErrorCode:  details.ErrorCode,
		Message:    details.Message,
		Timestamp:  timestamppb.New(details.Timestamp),
		Retryable:  details.Retryable,
	}

	if details.StackTrace != nil {
		detailsPb.StackTrace = *details.StackTrace
	}

	// Convert context map
	detailsPb.Context = make(map[string]string)
	for k, v := range details.Context {
		if str, ok := v.(string); ok {
			detailsPb.Context[k] = str
		}
	}

	return detailsPb
}

// ==== Bulk Operation Conversions ====

func (s *RenterManagementServer) convertBulkOperationToProto(operation *BulkOperation) *rentalpb.BulkOperation {
	if operation == nil {
		return nil
	}

	operationPb := &rentalpb.BulkOperation{
		OperationId:   operation.ID,
		OperationType: operation.Type,
		OperationName: operation.Name,
		Status:        operation.Status,
		TenantId:      &commonpb.ID{Value: operation.TenantID.String()},
		RequestedBy:   &commonpb.ID{Value: operation.RequestedBy.String()},
		CreatedAt:     timestamppb.New(operation.CreatedAt),
		TotalRecords:  int32(operation.TotalRecords),
		ProcessedRecords: int32(operation.ProcessedRecords),
		SuccessfulRecords: int32(operation.SuccessfulRecords),
		FailedRecords:    int32(operation.FailedRecords),
		ProgressPercentage: operation.ProgressPercentage,
		ResultSummary:     operation.ResultSummary,
	}

	if operation.StartedAt != nil {
		operationPb.StartedAt = timestamppb.New(*operation.StartedAt)
	}
	if operation.CompletedAt != nil {
		operationPb.CompletedAt = timestamppb.New(*operation.CompletedAt)
	}

	// Convert configuration and metadata
	operationPb.Configuration = make(map[string]string)
	for k, v := range operation.Configuration {
		operationPb.Configuration[k] = v
	}

	operationPb.Metadata = make(map[string]string)
	for k, v := range operation.Metadata {
		operationPb.Metadata[k] = v
	}

	// Convert error messages
	operationPb.ErrorMessages = make([]string, len(operation.ErrorMessages))
	copy(operationPb.ErrorMessages, operation.ErrorMessages)

	return operationPb
}

func (s *RenterManagementServer) convertBulkProgressToProto(progress *BulkOperationProgress) *rentalpb.BulkOperationProgress {
	if progress == nil {
		return nil
	}

	progressPb := &rentalpb.BulkOperationProgress{
		OperationId:         progress.OperationID,
		ProgressPercentage:  progress.ProgressPercentage,
		CurrentPhase:        progress.CurrentPhase,
		RecordsProcessed:    int32(progress.RecordsProcessed),
		RecordsRemaining:    int32(progress.RecordsRemaining),
		RecordsPerMinute:    int32(progress.RecordsPerMinute),
		EstimatedCompletion: timestamppb.New(progress.EstimatedCompletion),
	}

	// Convert phase details
	progressPb.PhaseDetails = make(map[string]string)
	for k, v := range progress.PhaseDetails {
		progressPb.PhaseDetails[k] = v
	}

	return progressPb
}