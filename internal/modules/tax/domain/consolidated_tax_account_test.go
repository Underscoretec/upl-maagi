package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestNewTaxAccount(t *testing.T) {
	tests := []struct {
		name              string
		propertyID        sharedDomain.ID
		ownerID           sharedDomain.ID
		tenantID          sharedDomain.ID
		createdBy         sharedDomain.ID
		taxIdentifier     string
		country           string
		paymentSchedule   domain.PaymentScheduleType
		yearlyTaxAmount   sharedDomain.Money
		taxYear           int
		propertyManagerID *sharedDomain.ID
		wantErr           bool
		errMsg            string
	}{
		{
			name:            "valid tax account creation",
			propertyID:      sharedDomain.NewID(),
			ownerID:         sharedDomain.NewID(),
			tenantID:        sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-001",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleQuarterly,
			yearlyTaxAmount: sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			taxYear:         2024,
			wantErr:         false,
		},
		{
			name:            "with property manager",
			propertyID:      sharedDomain.NewID(),
			ownerID:         sharedDomain.NewID(),
			tenantID:        sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-002",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleAnnual,
			yearlyTaxAmount: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
			taxYear:         2024,
			propertyManagerID: func() *sharedDomain.ID { id := sharedDomain.NewID(); return &id }(),
			wantErr:         false,
		},
		{
			name:            "missing property ID",
			ownerID:         sharedDomain.NewID(),
			tenantID:        sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-003",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleQuarterly,
			yearlyTaxAmount: sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			taxYear:         2024,
			wantErr:         true,
			errMsg:          "property ID is required",
		},
		{
			name:            "missing owner ID",
			propertyID:      sharedDomain.NewID(),
			tenantID:        sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-004",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleQuarterly,
			yearlyTaxAmount: sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			taxYear:         2024,
			wantErr:         true,
			errMsg:          "owner ID is required",
		},
		{
			name:            "missing tenant ID",
			propertyID:      sharedDomain.NewID(),
			ownerID:         sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-005",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleQuarterly,
			yearlyTaxAmount: sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			taxYear:         2024,
			wantErr:         true,
			errMsg:          "tenant ID is required for multi-tenant application",
		},
		{
			name:            "invalid tax year",
			propertyID:      sharedDomain.NewID(),
			ownerID:         sharedDomain.NewID(),
			tenantID:        sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-006",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleQuarterly,
			yearlyTaxAmount: sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			taxYear:         2019,
			wantErr:         true,
			errMsg:          "invalid tax year",
		},
		{
			name:            "negative tax amount",
			propertyID:      sharedDomain.NewID(),
			ownerID:         sharedDomain.NewID(),
			tenantID:        sharedDomain.NewID(),
			createdBy:       sharedDomain.NewID(),
			taxIdentifier:   "TAX-2024-007",
			country:         "SN",
			paymentSchedule: domain.PaymentScheduleQuarterly,
			yearlyTaxAmount: sharedDomain.Money{Amount: -1000, Currency: "XOF"},
			taxYear:         2024,
			wantErr:         true,
			errMsg:          "yearly tax amount must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := domain.NewTaxAccount(
				tt.propertyID,
				tt.ownerID,
				tt.tenantID,
				tt.createdBy,
				tt.taxIdentifier,
				tt.country,
				tt.paymentSchedule,
				tt.yearlyTaxAmount,
				tt.taxYear,
				tt.propertyManagerID,
			)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				assert.Nil(t, account)
			} else {
				require.NoError(t, err)
				require.NotNil(t, account)
				
				// Verify fields
				assert.Equal(t, tt.propertyID, account.PropertyID)
				assert.Equal(t, tt.ownerID, account.OwnerID)
				assert.Equal(t, tt.tenantID, account.TenantID)
				assert.Equal(t, tt.taxIdentifier, account.TaxIdentifier)
				assert.Equal(t, tt.country, account.Country)
				assert.Equal(t, tt.paymentSchedule, account.PaymentSchedule)
				assert.Equal(t, tt.yearlyTaxAmount, account.YearlyTaxAmount)
				assert.Equal(t, tt.taxYear, account.CurrentTaxYear)
				assert.Equal(t, domain.TaxAccountStatusActive, account.Status)
				
				if tt.propertyManagerID != nil {
					assert.Equal(t, tt.propertyManagerID, account.PropertyManagerID)
				}
			}
		})
	}
}

func TestPropertyTaxAssessment_Creation(t *testing.T) {
	// Create a tax account first
	taxAccount, err := domain.NewTaxAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"TAX-2024-001",
		"SN",
		domain.PaymentScheduleQuarterly,
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		2024,
		nil,
	)
	require.NoError(t, err)

	// Create a property tax assessment
	now := time.Now()
	dueDate := now.AddDate(0, 3, 0) // 3 months from now
	assessment, err := domain.NewPropertyTaxAssessment(
		taxAccount.ID,
		taxAccount.PropertyID,
		taxAccount.TenantID,
		sharedDomain.NewID(),
		"ASSESS-2024-001",
		2024,
		domain.TaxPeriodAnnual,
		sharedDomain.Money{Amount: 10000000, Currency: "XOF"},
		0.015,
		"Municipal Tax Authority",
		now,      // assessmentDate
		now,      // issuedDate
		dueDate,  // dueDate
		nil,      // ownerID
	)

	require.NoError(t, err)
	require.NotNil(t, assessment)
	
	// Verify fields
	assert.Equal(t, taxAccount.ID, assessment.TaxAccountID)
	assert.Equal(t, taxAccount.PropertyID, assessment.PropertyID)
	assert.Equal(t, "ASSESS-2024-001", assessment.AssessmentNumber)
	assert.Equal(t, 2024, assessment.TaxYear)
	assert.Equal(t, domain.TaxPeriodAnnual, assessment.TaxPeriod)
	assert.Equal(t, int64(10000000), assessment.AssessedValue.Amount)
	assert.Equal(t, 0.015, assessment.TaxRate)
	assert.Equal(t, int64(150000), assessment.TaxAmount.Amount) // 10000000 * 0.015
	assert.Equal(t, domain.TaxPaymentStatusPending, assessment.PaymentStatus)
}

func TestPropertyTaxAssessment_RecordPayment(t *testing.T) {
	now := time.Now()
	dueDate := now.AddDate(0, 3, 0)
	assessment, err := domain.NewPropertyTaxAssessment(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"ASSESS-2024-001",
		2024,
		domain.TaxPeriodAnnual,
		sharedDomain.Money{Amount: 10000000, Currency: "XOF"},
		0.015,
		"Municipal Tax Authority",
		now,
		now,
		dueDate,
		nil,
	)
	require.NoError(t, err)

	tests := []struct {
		name          string
		paymentAmount int64
		expectedStatus domain.TaxPaymentStatus
		expectedBalance int64
	}{
		{
			name:          "partial payment",
			paymentAmount: 50000,
			expectedStatus: domain.TaxPaymentStatusPartial,
			expectedBalance: 100000, // 150000 - 50000
		},
		{
			name:          "full payment",
			paymentAmount: 100000,
			expectedStatus: domain.TaxPaymentStatusPaid,
			expectedBalance: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := assessment.RecordPayment(tt.paymentAmount, sharedDomain.NewID())
			require.NoError(t, err)

			assert.Equal(t, tt.expectedStatus, assessment.PaymentStatus)
			assert.Equal(t, tt.expectedBalance, assessment.BalanceDue.Amount)
		})
	}
}

func TestPropertyTaxAssessment_ApplyExemption(t *testing.T) {
	now := time.Now()
	dueDate := now.AddDate(0, 3, 0)
	assessment, err := domain.NewPropertyTaxAssessment(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"ASSESS-2024-001",
		2024,
		domain.TaxPeriodAnnual,
		sharedDomain.Money{Amount: 10000000, Currency: "XOF"},
		0.015,
		"Municipal Tax Authority",
		now,
		now,
		dueDate,
		nil,
	)
	require.NoError(t, err)

	originalTaxAmount := assessment.FinalTaxAmount.Amount

	// Apply a 20% exemption (pass as percentage value, will be divided by 100 in ApplyExemption)
	exemptionRate := 20.0
	err = assessment.ApplyExemption(
		"age_exemption",
		nil,
		&exemptionRate,
	)
	require.NoError(t, err)

	// Verify exemption was applied (expected is 20% of original tax amount)
	expectedExemption := int64(float64(originalTaxAmount) * 0.20)
	assert.Equal(t, expectedExemption, assessment.ExemptionAmount.Amount)
	assert.Equal(t, originalTaxAmount-expectedExemption, assessment.FinalTaxAmount.Amount)
}

func TestTaxAccount_HasOverduePayments(t *testing.T) {
	account, err := domain.NewTaxAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"TAX-2024-001",
		"SN",
		domain.PaymentScheduleQuarterly,
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		2024,
		nil,
	)
	require.NoError(t, err)

	// Initially no overdue payments
	assert.False(t, account.HasOverduePayments())

	// Add an overdue assessment
	assessment := &domain.PropertyTaxAssessment{
		PaymentStatus: domain.TaxPaymentStatusOverdue,
	}
	account.PropertyAssessments = append(account.PropertyAssessments, *assessment)

	// Now should have overdue payments
	assert.True(t, account.HasOverduePayments())
}

func TestTaxAccount_AssignPropertyManager(t *testing.T) {
	account, err := domain.NewTaxAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"TAX-2024-001",
		"SN",
		domain.PaymentScheduleQuarterly,
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		2024,
		nil,
	)
	require.NoError(t, err)

	// Initially no property manager
	assert.Nil(t, account.PropertyManagerID)

	// Assign a property manager
	propertyManagerID := sharedDomain.NewID()
	err = account.AssignPropertyManager(propertyManagerID, sharedDomain.NewID())
	require.NoError(t, err)

	assert.NotNil(t, account.PropertyManagerID)
	assert.Equal(t, propertyManagerID, *account.PropertyManagerID)
}

func TestMultiTenantIsolation(t *testing.T) {
	tenant1 := sharedDomain.NewID()
	tenant2 := sharedDomain.NewID()

	// Create accounts for different tenants
	account1, err := domain.NewTaxAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		tenant1,
		sharedDomain.NewID(),
		"TAX-T1-001",
		"SN",
		domain.PaymentScheduleQuarterly,
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		2024,
		nil,
	)
	require.NoError(t, err)

	account2, err := domain.NewTaxAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		tenant2,
		sharedDomain.NewID(),
		"TAX-T2-001",
		"SN",
		domain.PaymentScheduleQuarterly,
		sharedDomain.Money{Amount: 2000000, Currency: "XOF"},
		2024,
		nil,
	)
	require.NoError(t, err)

	// Verify tenant isolation
	assert.Equal(t, tenant1, account1.TenantID)
	assert.Equal(t, tenant2, account2.TenantID)
	assert.NotEqual(t, account1.TenantID, account2.TenantID)
}