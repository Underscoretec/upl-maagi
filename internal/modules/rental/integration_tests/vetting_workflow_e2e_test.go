package integration_tests

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// TestVettingWorkflowEndToEnd tests the complete prospect-to-renter vetting workflow
// This simulates a real-world scenario where a prospect submits an application,
// goes through automated and manual vetting, and is either approved or rejected
func TestVettingWorkflowEndToEnd(t *testing.T) {
	tenantID := domain.NewID()
	agencyUserID := domain.NewID()

	t.Run("Complete Vetting Workflow - Approval Path", func(t *testing.T) {
		// Step 1: Create a new prospect
		prospect, err := rentalDomain.NewProspect(
			"qualified.applicant@example.com",
			"Sarah",
			"Johnson",
			"+2250123456700",
			tenantID,
			agencyUserID,
		)
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusProspect, prospect.Status)

		// Step 2: Prospect submits a comprehensive application
		dob := time.Now().AddDate(-32, 0, 0) // 32 years old
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth:  &dob,
			Nationality:  "Ivorian",
			IDType:       "passport",
			IDNumber:     "CI987654",
			MaritalStatus: "married",
			NumberOfChildren: 2,
		}

		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			EmployerName:     "Acme Corporation",
			JobTitle:         "Senior Manager",
			EmploymentType:   "full_time",
			YearsEmployed:    5,
			MonthlyIncome: &domain.Money{
				Amount:   2500000, // 2.5M XOF
				Currency: "XOF",
			},
			IncomeVerified: true,
		}

		references := []rentalDomain.Reference{
			{
				Name:         "Previous Landlord",
				Relationship: "former_landlord",
				Phone:        "+2250123456701",
				Email:        "landlord@example.com",
				YearsKnown:   3,
			},
			{
				Name:         "Employment Reference",
				Relationship: "employer",
				Phone:        "+2250123456702",
				Email:        "hr@acme.com",
				YearsKnown:   5,
			},
		}

		err = prospect.SubmitApplication(
			personalInfo,
			employmentInfo,
			references,
			true, // Consent to credit check
			agencyUserID,
		)
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusApplicant, prospect.Status)
		assert.True(t, prospect.ConsentCreditCheck)
		assert.NotNil(t, prospect.ApplicationSubmittedAt)

		// Step 3: Create vetting workflow with comprehensive rules
		vettingRules := rentalDomain.VettingRules{
			VerifyIdentity:          true,
			VerifyEmployment:        true,
			VerifyIncome:            true,
			CheckCreditHistory:      true,
			CheckBackground:         true,
			VerifyReferences:        true,
			CheckRentalHistory:      true,
			MinimumCreditScore:      650,
			MinimumIncomeMultiplier: 3.0, // Rent should be < 1/3 of income
			MaximumDelinquencies:    2,
			RequiredReferences:      2,
			StepTimeoutMinutes:      30,
			WorkflowTimeoutHours:    48,
		}

		vettingWorkflow, err := rentalDomain.NewVettingWorkflow(
			prospect.ID,
			rentalDomain.WorkflowTypeComprehensive,
			vettingRules,
			tenantID,
			agencyUserID,
		)
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.VettingStatusPending, vettingWorkflow.Status)
		assert.Greater(t, vettingWorkflow.TotalSteps, 0)

		// Step 4: Start the vetting workflow
		err = vettingWorkflow.Start(agencyUserID)
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.VettingStatusInProgress, vettingWorkflow.Status)
		assert.NotNil(t, vettingWorkflow.StartedAt)

		// Step 5: Simulate automated verification steps
		// Each step represents an automated check completing

		// Identity Verification
		identityScore := 95.0
		err = vettingWorkflow.CompleteStep(
			"identity_verification",
			true,
			&identityScore,
			map[string]interface{}{
				"verified": true,
				"confidence": 0.95,
				"method": "document_scan",
			},
			"identity_provider",
			agencyUserID,
		)
		require.NoError(t, err)

		// Employment Verification
		employmentScore := 90.0
		err = vettingWorkflow.CompleteStep(
			"employment_verification",
			true,
			&employmentScore,
			map[string]interface{}{
				"verified": true,
				"employer": "Acme Corporation",
				"position": "Senior Manager",
			},
			"employment_verifier",
			agencyUserID,
		)
		require.NoError(t, err)

		// Income Verification
		incomeScore := 85.0
		err = vettingWorkflow.CompleteStep(
			"income_verification",
			true,
			&incomeScore,
			map[string]interface{}{
				"verified": true,
				"monthly_income": 2500000,
				"stability": "stable",
			},
			"income_verifier",
			agencyUserID,
		)
		require.NoError(t, err)

		// Credit Check
		creditScore := 88.0
		err = vettingWorkflow.CompleteStep(
			"credit_check",
			true,
			&creditScore,
			map[string]interface{}{
				"score": 720,
				"delinquencies": 0,
				"rating": "excellent",
			},
			"credit_bureau",
			agencyUserID,
		)
		require.NoError(t, err)

		// Background Check
		backgroundScore := 92.0
		err = vettingWorkflow.CompleteStep(
			"background_check",
			true,
			&backgroundScore,
			map[string]interface{}{
				"passed": true,
				"criminal_history": false,
				"evictions": 0,
			},
			"background_checker",
			agencyUserID,
		)
		require.NoError(t, err)

		// Reference Check
		referenceScore := 87.0
		err = vettingWorkflow.CompleteStep(
			"reference_check",
			true,
			&referenceScore,
			map[string]interface{}{
				"contacted": 2,
				"verified": 2,
				"average_rating": 4.5,
			},
			"reference_verifier",
			agencyUserID,
		)
		require.NoError(t, err)

		// Rental History Check
		rentalHistoryScore := 90.0
		err = vettingWorkflow.CompleteStep(
			"rental_history_check",
			true,
			&rentalHistoryScore,
			map[string]interface{}{
				"verified_entries": 2,
				"late_payments": 0,
				"landlord_rating": 5.0,
			},
			"rental_history_provider",
			agencyUserID,
		)
		require.NoError(t, err)

		// Step 6: Verify workflow completion
		assert.True(t, vettingWorkflow.IsCompleted())
		assert.Equal(t, rentalDomain.VettingStatusCompleted, vettingWorkflow.Status)
		assert.NotNil(t, vettingWorkflow.CompletedAt)
		assert.Equal(t, vettingWorkflow.TotalSteps, vettingWorkflow.CompletedSteps)

		// Verify overall score is calculated
		assert.Greater(t, vettingWorkflow.OverallScore, float64(0))
		assert.GreaterOrEqual(t, vettingWorkflow.OverallScore, vettingWorkflow.PassThreshold)

		// Step 7: Perform manual review (mark as requiring review first)
		vettingWorkflow.RequiresManualReview = true
		vettingWorkflow.ManualReviewRequired = true

		err = vettingWorkflow.PerformManualReview(
			rentalDomain.ReviewDecisionApprove,
			"All automated checks passed. Applicant has excellent credit, stable employment, and positive references.",
			agencyUserID,
		)
		require.NoError(t, err)
		assert.NotNil(t, vettingWorkflow.ReviewedAt)
		assert.NotNil(t, vettingWorkflow.ReviewDecision)
		assert.Equal(t, rentalDomain.ReviewDecisionApprove, *vettingWorkflow.ReviewDecision)

		// Step 8: Approve the prospect based on vetting results
		err = prospect.Approve(agencyUserID, "Vetting workflow completed successfully - approved")
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusApproved, prospect.Status)
		assert.NotNil(t, prospect.ApprovedAt)

		// Verify the complete journey
		assert.Len(t, prospect.StatusHistory, 3) // Prospect -> Applicant -> Approved
		assert.Equal(t, rentalDomain.ProspectStatusApproved, prospect.Status)
		assert.True(t, vettingWorkflow.IsPassed())
	})

	t.Run("Complete Vetting Workflow - Rejection Path", func(t *testing.T) {
		// Step 1: Create prospect with red flags
		prospect, err := rentalDomain.NewProspect(
			"risky.applicant@example.com",
			"John",
			"Smith",
			"+2250123456710",
			tenantID,
			agencyUserID,
		)
		require.NoError(t, err)

		// Step 2: Submit application
		dob := time.Now().AddDate(-25, 0, 0)
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &dob,
			Nationality: "Ivorian",
		}

		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "contract",
			EmployerName:     "Small Startup",
			JobTitle:         "Freelancer",
			MonthlyIncome: &domain.Money{
				Amount:   400000, // Lower income
				Currency: "XOF",
			},
		}

		references := []rentalDomain.Reference{
			{
				Name:         "Friend",
				Relationship: "friend",
				Phone:        "+2250123456711",
				YearsKnown:   1,
			},
		}

		err = prospect.SubmitApplication(personalInfo, employmentInfo, references, true, agencyUserID)
		require.NoError(t, err)

		// Step 3: Create basic vetting workflow
		vettingRules := rentalDomain.VettingRules{
			CheckCreditHistory:      true,
			CheckBackground:         true,
			MinimumCreditScore:      650,
			MinimumIncomeMultiplier: 3.0,
		}

		vettingWorkflow, err := rentalDomain.NewVettingWorkflow(
			prospect.ID,
			rentalDomain.WorkflowTypeStandard,
			vettingRules,
			tenantID,
			agencyUserID,
		)
		require.NoError(t, err)

		err = vettingWorkflow.Start(agencyUserID)
		require.NoError(t, err)

		// Step 4: Simulate failed credit check
		creditScore := 45.0
		err = vettingWorkflow.CompleteStep(
			"credit_check",
			false, // Failed
			&creditScore,
			map[string]interface{}{
				"score": 550, // Below minimum
				"delinquencies": 4,
				"rating": "poor",
				"error_message": "Credit score below minimum threshold",
			},
			"credit_bureau",
			agencyUserID,
		)
		require.NoError(t, err)

		// Add critical issue
		issueID := vettingWorkflow.AddCriticalIssue(
			"low_credit_score",
			"Credit Score Below Minimum",
			"Applicant's credit score of 550 is below the required minimum of 650",
			"critical",
			"credit_check",
			"blocking",
			"Consider requiring a co-signer or higher security deposit",
			map[string]interface{}{
				"actual_score": 550,
				"required_score": 650,
			},
		)
		assert.NotEmpty(t, issueID)

		// Step 5: Mark workflow as failed due to critical issue
		err = vettingWorkflow.Fail("Failed credit check - score below minimum", agencyUserID)
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.VettingStatusFailed, vettingWorkflow.Status)

		// Step 6: Perform manual review with rejection
		vettingWorkflow.RequiresManualReview = true
		vettingWorkflow.ManualReviewRequired = true

		err = vettingWorkflow.PerformManualReview(
			rentalDomain.ReviewDecisionReject,
			"Credit score too low and insufficient income verification. Recommend rejection.",
			agencyUserID,
		)
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ReviewDecisionReject, *vettingWorkflow.ReviewDecision)

		// Step 7: Reject the prospect
		err = prospect.Reject(agencyUserID, "Vetting workflow failed - insufficient creditworthiness")
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusRejected, prospect.Status)
		assert.NotNil(t, prospect.RejectedAt)

		// Verify complete rejection flow
		assert.False(t, vettingWorkflow.IsPassed())
		assert.True(t, vettingWorkflow.HasCriticalIssues())
	})

	t.Run("Vetting Workflow - Partial Completion with Manual Override", func(t *testing.T) {
		// Test scenario where some automated checks fail but manual review overrides
		prospect, err := rentalDomain.NewProspect(
			"borderline.applicant@example.com",
			"Maria",
			"Garcia",
			"+2250123456720",
			tenantID,
			agencyUserID,
		)
		require.NoError(t, err)

		dob := time.Now().AddDate(-29, 0, 0)
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &dob,
			Nationality: "Ivorian",
		}

		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			EmployerName:     "Reliable Company",
			MonthlyIncome: &domain.Money{
				Amount:   1200000,
				Currency: "XOF",
			},
		}

		references := []rentalDomain.Reference{
			{
				Name:         "Previous Landlord",
				Relationship: "former_landlord",
				Phone:        "+2250123456721",
				YearsKnown:   2,
			},
		}

		err = prospect.SubmitApplication(personalInfo, employmentInfo, references, true, agencyUserID)
		require.NoError(t, err)

		// Create workflow
		vettingRules := rentalDomain.VettingRules{
			CheckCreditHistory: true,
			VerifyEmployment:   true,
			MinimumCreditScore: 650,
		}

		vettingWorkflow, err := rentalDomain.NewVettingWorkflow(
			prospect.ID,
			rentalDomain.WorkflowTypeStandard,
			vettingRules,
			tenantID,
			agencyUserID,
		)
		require.NoError(t, err)

		err = vettingWorkflow.Start(agencyUserID)
		require.NoError(t, err)

		// Good employment verification
		employmentScore := 85.0
		err = vettingWorkflow.CompleteStep(
			"employment_verification",
			true,
			&employmentScore,
			map[string]interface{}{"verified": true},
			"employment_verifier",
			agencyUserID,
		)
		require.NoError(t, err)

		// Borderline credit check (just below threshold)
		creditScore := 62.0
		err = vettingWorkflow.CompleteStep(
			"credit_check",
			true,
			&creditScore,
			map[string]interface{}{
				"score": 640, // Slightly below 650
				"delinquencies": 1,
				"notes": "Recent improvement in credit score",
			},
			"credit_bureau",
			agencyUserID,
		)
		require.NoError(t, err)

		// Add warning instead of critical issue
		vettingWorkflow.AddWarning(
			"borderline_credit",
			"Credit score slightly below threshold but showing improvement",
			"medium",
			"credit_check",
			map[string]interface{}{
				"current_score": 640,
				"trend": "improving",
			},
		)

		// Mark as requiring manual review
		vettingWorkflow.RequiresManualReview = true
		vettingWorkflow.ManualReviewRequired = true

		// Manual review approves despite borderline credit
		err = vettingWorkflow.PerformManualReview(
			rentalDomain.ReviewDecisionApprove,
			"Credit score slightly below threshold but applicant has stable employment, "+
				"good rental history, and score is improving. Approved with conditions.",
			agencyUserID,
		)
		require.NoError(t, err)

		// Approve prospect based on manual override
		err = prospect.Approve(agencyUserID, "Approved based on manual review - borderline case")
		require.NoError(t, err)

		assert.Equal(t, rentalDomain.ProspectStatusApproved, prospect.Status)
		assert.Equal(t, rentalDomain.ReviewDecisionApprove, *vettingWorkflow.ReviewDecision)
		assert.Len(t, vettingWorkflow.Warnings, 1)
	})
}
