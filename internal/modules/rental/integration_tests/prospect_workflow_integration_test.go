package integration_tests

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// TestProspectDomainWorkflow tests the prospect domain entity lifecycle
func TestProspectDomainWorkflow(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("Create Prospect Successfully", func(t *testing.T) {
		// Act
		prospect, err := rentalDomain.NewProspect(
			"john.doe@example.com",
			"John",
			"Doe",
			"+2250123456789",
			tenantID,
			createdBy,
		)

		// Assert
		require.NoError(t, err)
		assert.NotNil(t, prospect)
		assert.Equal(t, "john.doe@example.com", prospect.Email)
		assert.Equal(t, "John", prospect.FirstName)
		assert.Equal(t, "Doe", prospect.LastName)
		assert.Equal(t, rentalDomain.ProspectStatusProspect, prospect.Status)
		assert.NotEmpty(t, prospect.ID)
		assert.Equal(t, tenantID, prospect.TenantID)
		assert.Len(t, prospect.StatusHistory, 1)
	})

	t.Run("Submit Application", func(t *testing.T) {
		// Arrange - Create a prospect
		prospect, err := rentalDomain.NewProspect(
			"jane.smith@example.com",
			"Jane",
			"Smith",
			"+2250123456790",
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		// Prepare application data
		dob := time.Now().AddDate(-30, 0, 0) // 30 years old
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &dob,
			Nationality: "Ivorian",
			IDType:      "passport",
			IDNumber:    "CI123456",
		}
		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			EmployerName:     "Tech Corp",
			JobTitle:         "Software Engineer",
			MonthlyIncome: &domain.Money{
				Amount:   1000000,
				Currency: "XOF",
			},
		}
		references := []rentalDomain.Reference{
			{
				Name:         "Reference Person",
				Relationship: "former_landlord",
				Phone:        "+2250123456791",
				Email:        "reference@example.com",
				YearsKnown:   3,
			},
		}

		// Act
		err = prospect.SubmitApplication(
			personalInfo,
			employmentInfo,
			references,
			true, // consent credit check
			createdBy,
		)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusApplicant, prospect.Status)
		assert.NotNil(t, prospect.ApplicationSubmittedAt)
		assert.Equal(t, "CI123456", prospect.PersonalInfo.IDNumber)
		assert.Equal(t, "Tech Corp", prospect.EmploymentInfo.EmployerName)
		assert.Len(t, prospect.References, 1)
		assert.True(t, prospect.ConsentCreditCheck)
		assert.Len(t, prospect.StatusHistory, 2) // Initial + Application submitted
	})

	t.Run("Approve Prospect", func(t *testing.T) {
		// Arrange - Create and submit application
		prospect, err := rentalDomain.NewProspect(
			"bob.jones@example.com",
			"Bob",
			"Jones",
			"+2250123456792",
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		dob := time.Now().AddDate(-25, 0, 0)
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &dob,
			Nationality: "Ivorian",
		}
		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			MonthlyIncome: &domain.Money{
				Amount:   800000,
				Currency: "XOF",
			},
		}
		references := []rentalDomain.Reference{
			{
				Name:         "Reference Person",
				Relationship: "former_landlord",
				Phone:        "+2250123456793",
				Email:        "reference@example.com",
				YearsKnown:   2,
			},
		}
		err = prospect.SubmitApplication(personalInfo, employmentInfo, references, true, createdBy)
		require.NoError(t, err)

		// Act
		err = prospect.Approve(createdBy, "All vetting checks passed")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusApproved, prospect.Status)
		assert.NotNil(t, prospect.ApprovedAt)
		assert.Len(t, prospect.StatusHistory, 3) // Initial + Application + Approved
	})

	t.Run("Reject Prospect", func(t *testing.T) {
		// Arrange - Create prospect
		prospect, err := rentalDomain.NewProspect(
			"reject.test@example.com",
			"Test",
			"Reject",
			"+2250123456794",
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		// Act
		err = prospect.Reject(createdBy, "Failed credit check")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusRejected, prospect.Status)
		assert.NotNil(t, prospect.RejectedAt)
		assert.Len(t, prospect.StatusHistory, 2) // Initial + Rejected
	})

	t.Run("Status Transition Tracking", func(t *testing.T) {
		// Arrange - Create prospect
		prospect, err := rentalDomain.NewProspect(
			"status.test@example.com",
			"Status",
			"Test",
			"+2250123456795",
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		// Assert initial status
		assert.Len(t, prospect.StatusHistory, 1)
		assert.Equal(t, rentalDomain.ProspectStatusProspect, prospect.StatusHistory[0].ToStatus)
		assert.Nil(t, prospect.StatusHistory[0].FromStatus)

		// Submit application
		dob := time.Now().AddDate(-28, 0, 0)
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &dob,
			Nationality: "Ivorian",
		}
		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			MonthlyIncome: &domain.Money{
				Amount:   700000,
				Currency: "XOF",
			},
		}
		references := []rentalDomain.Reference{
			{
				Name:         "Reference Contact",
				Relationship: "employer",
				Phone:        "+2250123456796",
				Email:        "ref@example.com",
				YearsKnown:   1,
			},
		}
		err = prospect.SubmitApplication(personalInfo, employmentInfo, references, true, createdBy)
		require.NoError(t, err)

		// Assert status after submission
		assert.Equal(t, rentalDomain.ProspectStatusApplicant, prospect.Status)
		assert.Len(t, prospect.StatusHistory, 2)
		// Verify transitions are being tracked
		assert.Equal(t, rentalDomain.ProspectStatusProspect, prospect.StatusHistory[0].ToStatus)
		assert.Nil(t, prospect.StatusHistory[0].FromStatus)

		// Second entry should be the application submission
		assert.NotNil(t, prospect.StatusHistory[1].FromStatus)

		// Approve
		err = prospect.Approve(createdBy, "Approved for testing")
		require.NoError(t, err)

		// Assert final status
		assert.Equal(t, rentalDomain.ProspectStatusApproved, prospect.Status)
		assert.Len(t, prospect.StatusHistory, 3)
		// Verify the final status is tracked
		assert.NotNil(t, prospect.StatusHistory[2].FromStatus)
	})
}

// TestProspectValidation tests validation scenarios
func TestProspectValidation(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("Create Prospect With Invalid Email", func(t *testing.T) {
		_, err := rentalDomain.NewProspect(
			"invalid-email",
			"Test",
			"User",
			"+2250123456789",
			tenantID,
			createdBy,
		)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "email")
	})

	t.Run("Create Prospect With Missing Required Fields", func(t *testing.T) {
		_, err := rentalDomain.NewProspect(
			"test@example.com",
			"", // Missing FirstName
			"User",
			"+2250123456789",
			tenantID,
			createdBy,
		)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "first name")
	})

	t.Run("Submit Application Without Consent", func(t *testing.T) {
		prospect, err := rentalDomain.NewProspect(
			"test@example.com",
			"Test",
			"User",
			"+2250123456789",
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		dob := time.Now().AddDate(-27, 0, 0)
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &dob,
			Nationality: "Ivorian",
		}
		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			MonthlyIncome: &domain.Money{Amount: 500000, Currency: "XOF"},
		}
		references := []rentalDomain.Reference{
			{
				Name:         "Test Reference",
				Relationship: "employer",
				Phone:        "+2250123456797",
				YearsKnown:   1,
			},
		}

		err = prospect.SubmitApplication(
			personalInfo,
			employmentInfo,
			references,
			false, // No consent
			createdBy,
		)
		// Consent is stored but doesn't error - test that it's false
		require.NoError(t, err)
		assert.False(t, prospect.ConsentCreditCheck)
		assert.Nil(t, prospect.ConsentGivenAt)
	})

	t.Run("Approve Prospect Before Application Submitted", func(t *testing.T) {
		prospect, err := rentalDomain.NewProspect(
			"test@example.com",
			"Test",
			"User",
			"+2250123456789",
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		err = prospect.Approve(createdBy, "Test approval")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "transition")
	})
}

// TestVettingWorkflowDomain tests vetting workflow domain entity
func TestVettingWorkflowDomain(t *testing.T) {
	tenantID := domain.NewID()
	prospectID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("Create Vetting Workflow", func(t *testing.T) {
		rules := rentalDomain.VettingRules{
			VerifyIdentity:          true,
			VerifyEmployment:        true,
			VerifyIncome:            true,
			CheckCreditHistory:      true,
			CheckBackground:         true,
			VerifyReferences:        true,
			MinimumCreditScore:      600,
			MinimumIncomeMultiplier: 3.0,
			RequiredReferences:      2,
		}

		workflow, err := rentalDomain.NewVettingWorkflow(
			prospectID,
			rentalDomain.WorkflowTypeStandard,
			rules,
			tenantID,
			createdBy,
		)

		require.NoError(t, err)
		assert.NotNil(t, workflow)
		assert.Equal(t, rentalDomain.VettingStatusPending, workflow.Status)
		assert.Equal(t, prospectID, workflow.ProspectID)
		assert.NotEmpty(t, workflow.VerificationSteps)
		assert.Equal(t, float64(0), workflow.OverallScore)
		assert.Greater(t, workflow.PassThreshold, float64(0))
	})

	t.Run("Perform Manual Review", func(t *testing.T) {
		rules := rentalDomain.VettingRules{
			CheckCreditHistory:      true,
			MinimumCreditScore:      650,
			MinimumIncomeMultiplier: 3.0,
		}

		workflow, err := rentalDomain.NewVettingWorkflow(
			prospectID,
			rentalDomain.WorkflowTypeStandard,
			rules,
			tenantID,
			createdBy,
		)
		require.NoError(t, err)

		// Mark as requiring manual review and complete
		workflow.RequiresManualReview = true
		workflow.ManualReviewRequired = true

		// Act
		err = workflow.PerformManualReview(
			rentalDomain.ReviewDecisionApprove,
			"Manual review passed all checks",
			createdBy,
		)

		// Assert
		require.NoError(t, err)
		assert.NotNil(t, workflow.ReviewedAt)
		assert.NotNil(t, workflow.ReviewDecision)
		assert.Equal(t, rentalDomain.ReviewDecisionApprove, *workflow.ReviewDecision)
	})
}

// TestMoneyValueObject tests Money value object
func TestMoneyValueObject(t *testing.T) {
	t.Run("Create Money", func(t *testing.T) {
		money := domain.Money{
			Amount:   1000000,
			Currency: "XOF",
		}

		assert.Equal(t, int64(1000000), money.Amount)
		assert.Equal(t, "XOF", money.Currency)
	})

	t.Run("Money in Employment Info", func(t *testing.T) {
		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "full_time",
			EmployerName:     "Tech Corp",
			JobTitle:         "Engineer",
			MonthlyIncome: &domain.Money{
				Amount:   1500000,
				Currency: "XOF",
			},
		}

		assert.NotNil(t, employmentInfo.MonthlyIncome)
		assert.Equal(t, int64(1500000), employmentInfo.MonthlyIncome.Amount)
		assert.Equal(t, "XOF", employmentInfo.MonthlyIncome.Currency)
	})
}

// TestBudgetRange tests MoneyRange value object
func TestBudgetRange(t *testing.T) {
	t.Run("Create Budget Range", func(t *testing.T) {
		budgetRange := rentalDomain.MoneyRange{
			Min: &domain.Money{
				Amount:   500000,
				Currency: "XOF",
			},
			Max: &domain.Money{
				Amount:   1000000,
				Currency: "XOF",
			},
			Currency: "XOF",
		}

		assert.NotNil(t, budgetRange.Min)
		assert.NotNil(t, budgetRange.Max)
		assert.Equal(t, int64(500000), budgetRange.Min.Amount)
		assert.Equal(t, int64(1000000), budgetRange.Max.Amount)
		assert.Equal(t, "XOF", budgetRange.Currency)
	})
}
