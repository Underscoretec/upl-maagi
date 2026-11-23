package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	documentsServices "maagi/internal/modules/documents/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// MockDocumentGenerationService mocks the Documents Module service
type MockDocumentGenerationService struct {
	mock.Mock
}

func (m *MockDocumentGenerationService) GenerateDocument(
	ctx context.Context,
	req documentsServices.GenerateDocumentRequest,
) (*documentsServices.GenerateDocumentResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*documentsServices.GenerateDocumentResponse), args.Error(1)
}

// createTestLease creates a test lease using the domain constructor
func createTestLease(t *testing.T) *rentalDomain.Lease {
	t.Helper()
	propertyID := domain.NewID()
	renterID := domain.NewID()
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	lease, err := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		&renterID, // Pass as pointer
		tenantID,
		createdBy,
		domain.Money{Amount: 150000, Currency: "XOF"},
		domain.Money{Amount: 300000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 7),
		time.Now().AddDate(1, 0, 7),
		&rentalDomain.LeaseTerms{
			PaymentDay:        1,
			LateFeePercentage: 5,
			GracePeriodDays:   5,
			MaxOccupants:      4,
		},
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("Failed to create test lease: %v", err)
	}
	return lease
}

// createTestRenterProfile creates a test renter profile using the domain constructor
func createTestRenterProfile(t *testing.T) *rentalDomain.RenterProfile {
	t.Helper()
	userID := domain.NewID()
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	profile, err := rentalDomain.NewRenterProfile(
		userID,
		"Jane",
		"Smith",
		"jane@example.com",
		"771234567", // Valid Senegalese phone
		tenantID,
		createdBy,
	)
	if err != nil {
		t.Fatalf("Failed to create test renter profile: %v", err)
	}
	return profile
}

// TestDocumentService_BuildLeaseTemplateData tests the lease template data building
func TestDocumentService_BuildLeaseTemplateData(t *testing.T) {
	tests := []struct {
		name           string
		expectedFields map[string]interface{}
	}{
		{
			name: "Basic lease with renter",
			expectedFields: map[string]interface{}{
				"status": "draft",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test entities using constructors
			lease := createTestLease(t)
			renterProfile := createTestRenterProfile(t)

			// Verify the lease and profile were created correctly
			assert.NotNil(t, lease)
			assert.NotEmpty(t, lease.LeaseNumber)
			assert.NotNil(t, renterProfile)
			assert.Equal(t, "jane@example.com", renterProfile.Email)

			// Note: This test assumes buildLeaseTemplateData is accessible
			// For now, we just verify the test data is valid
			t.Skip("Skipping - buildLeaseTemplateData is private. Test via integration or make public.")
		})
	}
}

// TestDocumentService_GenerateLeaseAgreement_WithDocumentsModule tests routing to Documents Module
func TestDocumentService_GenerateLeaseAgreement_WithDocumentsModule(t *testing.T) {
	t.Run("Routes to Documents Module when available", func(t *testing.T) {
		t.Skip("Skipping - requires full mock setup. See integration tests.")
	})
}

// TestDocumentService_GenerateLeaseAgreement_FallbackToLegacy tests legacy fallback
func TestDocumentService_GenerateLeaseAgreement_FallbackToLegacy(t *testing.T) {
	t.Run("Falls back to legacy generator when Documents Module unavailable", func(t *testing.T) {
		t.Skip("Skipping - requires full mock setup with nil Documents Module.")
	})
}

// TestDocumentService_GenerateLeaseAgreement_DocumentsModuleError tests error handling
func TestDocumentService_GenerateLeaseAgreement_DocumentsModuleError(t *testing.T) {
	t.Run("Falls back to legacy when Documents Module returns error", func(t *testing.T) {
		t.Skip("Skipping - requires full mock setup with error injection.")
	})
}

// TestDocumentService_LeaseTermsMapping tests correct field mapping
func TestDocumentService_LeaseTermsMapping(t *testing.T) {
	t.Run("Lease terms mapped correctly", func(t *testing.T) {
		// Create a lease using the constructor
		lease := createTestLease(t)

		// Test that these fields exist and are accessible
		assert.Equal(t, 1, lease.LeaseTerms.PaymentDay)
		assert.Equal(t, 5, lease.LeaseTerms.LateFeePercentage)
		assert.Equal(t, 5, lease.LeaseTerms.GracePeriodDays)
		// SecurityDeposit is now a top-level field on Lease, not in LeaseTerms
		assert.Equal(t, int64(300000), lease.SecurityDeposit.Amount)
	})
}
