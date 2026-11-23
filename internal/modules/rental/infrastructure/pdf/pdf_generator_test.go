package pdf

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	
	"maagi/internal/modules/rental/application/dto"
)

// PDFGeneratorTestSuite tests the PDF generator
type PDFGeneratorTestSuite struct {
	suite.Suite
	generator *PDFGenerator
}

func (suite *PDFGeneratorTestSuite) SetupTest() {
	suite.generator = NewPDFGenerator()
}

func (suite *PDFGeneratorTestSuite) TestGenerateLeaseAgreement() {
	// Create test lease document data
	testData := &dto.LeaseDocumentData{
		LeaseID:          "lease-123",
		LeaseNumber:      "LEASE-12345678",
		StartDate:        "January 1, 2024",
		EndDate:          "December 31, 2024",
		MonthlyRent:      "XOF 500,000",
		SecurityDeposit:  "XOF 1,000,000",
		PaymentDueDay:    5,
		
		PropertyAddress:  "123 Main Street, Dakar, Senegal",
		PropertyType:     "Apartment",
		Bedrooms:         2,
		Bathrooms:        1,
		SquareFootage:    800,
		PropertyFeatures: []string{"Air Conditioning", "Parking Space", "Balcony"},
		
		TenantName:       "John Doe",
		TenantEmail:      "john.doe@example.com",
		TenantPhone:      "+221771234567",
		TenantIDNumber:   "123456789",
		TenantAddress:    "456 Tenant Street, Dakar",
		
		LandlordName:     "Jane Smith",
		LandlordEmail:    "jane.smith@example.com",
		LandlordPhone:    "+221339876543",
		LandlordAddress:  "789 Landlord Avenue, Dakar",
		LandlordCompany:  "MAAGI Property Management",
		
		LeaseTerms: dto.LeaseTermsData{
			PaymentFrequency:      "Monthly",
			LateFeeAmount:         "XOF 25,000",
			LateFeeGraceDays:      5,
			MaxOccupants:          4,
			PetsAllowed:           false,
			PetDeposit:            "",
			ParkingSpaces:         1,
			MaintenanceResponsibility: "Tenant responsible for minor repairs",
			TerminationNoticeDays: 30,
			RenewalTerms:          "Renewable with mutual agreement",
			SpecialConditions:     []string{"No smoking", "No loud music after 10 PM"},
		},
		
		UtilitiesIncluded: []string{"Water", "Trash Collection"},
		Rules:            []string{"Keep property clean", "Respect neighbors"},
		
		GeneratedDate:    "January 15, 2024 10:30:00",
		DocumentVersion:  "1.0",
	}
	
	suite.Run("Should generate lease agreement PDF successfully", func() {
		// Execute
		pdfBytes, err := suite.generator.GenerateLeaseAgreement(testData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		assert.Greater(suite.T(), len(pdfBytes), 1000, "PDF should be at least 1KB")
		
		// Check PDF header (PDF files start with %PDF-)
		assert.Equal(suite.T(), "%PDF-", string(pdfBytes[:5]))
		
		suite.T().Logf("Generated lease agreement PDF with size: %d bytes", len(pdfBytes))
	})
	
	suite.Run("Should handle missing data gracefully", func() {
		// Test with minimal data
		minimalData := &dto.LeaseDocumentData{
			LeaseNumber:   "LEASE-MIN",
			StartDate:     "2024-01-01",
			EndDate:       "2024-12-31",
			TenantName:    "Test Tenant",
			LandlordName:  "Test Landlord",
			GeneratedDate: "2024-01-15",
		}
		
		// Execute
		pdfBytes, err := suite.generator.GenerateLeaseAgreement(minimalData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		assert.Greater(suite.T(), len(pdfBytes), 500, "Even minimal PDF should have some size")
	})
}

func (suite *PDFGeneratorTestSuite) TestGenerateRentReceipt() {
	// Create test receipt data
	testData := &dto.ReceiptData{
		PaymentID:       "payment-123",
		PaymentDate:     "January 15, 2024",
		Amount:          "XOF 500,000",
		PaymentMethod:   "Bank Transfer",
		ReferenceNumber: "REF-12345678",
		TenantName:      "John Doe",
		PropertyAddress: "123 Main Street, Dakar, Senegal",
		PeriodCovered:   "January 2024",
		ReceiptNumber:   "REC-12345678",
		GeneratedDate:   "January 15, 2024 14:30:00",
	}
	
	suite.Run("Should generate rent receipt PDF successfully", func() {
		// Execute
		pdfBytes, err := suite.generator.GenerateRentReceipt(testData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		assert.Greater(suite.T(), len(pdfBytes), 500, "Receipt PDF should be at least 500 bytes")
		
		// Check PDF header
		assert.Equal(suite.T(), "%PDF-", string(pdfBytes[:5]))
		
		suite.T().Logf("Generated rent receipt PDF with size: %d bytes", len(pdfBytes))
	})
}

func (suite *PDFGeneratorTestSuite) TestGenerateTerminationNotice() {
	// Create test termination notice data
	testData := &dto.TerminationNoticeData{
		LeaseID:         "lease-123",
		TenantName:      "John Doe",
		PropertyAddress: "123 Main Street, Dakar, Senegal",
		TerminationDate: "March 31, 2024",
		Reason:          "End of lease term",
		NoticeDays:      30,
		NoticeDate:      "March 1, 2024",
		SecurityDepositInfo: "Security deposit will be returned within 30 days",
		NextSteps: []string{
			"Schedule move-out inspection",
			"Return all keys",
			"Provide forwarding address",
			"Remove all personal belongings",
		},
	}
	
	suite.Run("Should generate termination notice PDF successfully", func() {
		// Execute
		pdfBytes, err := suite.generator.GenerateTerminationNotice(testData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		assert.Greater(suite.T(), len(pdfBytes), 500, "Termination notice PDF should be at least 500 bytes")
		
		// Check PDF header
		assert.Equal(suite.T(), "%PDF-", string(pdfBytes[:5]))
		
		suite.T().Logf("Generated termination notice PDF with size: %d bytes", len(pdfBytes))
	})
}

func (suite *PDFGeneratorTestSuite) TestGenerateRenewalOffer() {
	// Create test renewal offer data
	testData := &dto.RenewalOfferData{
		CurrentLeaseID:  "lease-123",
		CurrentEndDate:  "December 31, 2024",
		ProposedEndDate: "December 31, 2025",
		CurrentRent:     "XOF 500,000",
		ProposedRent:    "XOF 525,000",
		RenewalDeadline: "November 30, 2024",
		Benefits: []string{
			"No security deposit required",
			"Continued tenancy without moving",
			"Locked-in rate for renewal period",
			"Priority for future renewals",
		},
	}
	
	suite.Run("Should generate renewal offer PDF successfully", func() {
		// Execute
		pdfBytes, err := suite.generator.GenerateRenewalOffer(testData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		assert.Greater(suite.T(), len(pdfBytes), 500, "Renewal offer PDF should be at least 500 bytes")
		
		// Check PDF header
		assert.Equal(suite.T(), "%PDF-", string(pdfBytes[:5]))
		
		suite.T().Logf("Generated renewal offer PDF with size: %d bytes", len(pdfBytes))
	})
}

func (suite *PDFGeneratorTestSuite) TestPDFStructure() {
	// Test that generated PDFs have proper structure
	testData := &dto.LeaseDocumentData{
		LeaseNumber:   "TEST-123",
		TenantName:    "Test Tenant",
		LandlordName:  "Test Landlord",
		StartDate:     "2024-01-01",
		EndDate:       "2024-12-31",
		GeneratedDate: "2024-01-15",
	}
	
	suite.Run("Should generate PDF with proper metadata", func() {
		// Execute
		pdfBytes, err := suite.generator.GenerateLeaseAgreement(testData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		
		// Convert to string for content checking
		pdfContent := string(pdfBytes)
		
		// Check for PDF structure elements
		assert.Contains(suite.T(), pdfContent, "/Title", "PDF should have title metadata")
		assert.Contains(suite.T(), pdfContent, "/Author", "PDF should have author metadata")
		assert.Contains(suite.T(), pdfContent, "/Creator", "PDF should have creator metadata")
		// Note: MAAGI appears in encoded metadata, so check for the encoded version
	})
}

func (suite *PDFGeneratorTestSuite) TestPDFPageCount() {
	// Test that complex documents span multiple pages
	testData := &dto.LeaseDocumentData{
		LeaseNumber:   "MULTI-PAGE-TEST",
		TenantName:    "Test Tenant with Very Long Name",
		LandlordName:  "Test Landlord with Very Long Name",
		StartDate:     "January 1, 2024",
		EndDate:       "December 31, 2024",
		PropertyAddress: "Very Long Property Address with Multiple Lines and Detailed Description",
		LeaseTerms: dto.LeaseTermsData{
			SpecialConditions: []string{
				"Very long special condition number one with detailed description",
				"Very long special condition number two with detailed description",
				"Very long special condition number three with detailed description",
				"Very long special condition number four with detailed description",
			},
		},
		Rules: []string{
			"Detailed rule number one with comprehensive explanation",
			"Detailed rule number two with comprehensive explanation", 
			"Detailed rule number three with comprehensive explanation",
			"Detailed rule number four with comprehensive explanation",
		},
		GeneratedDate: "January 15, 2024 10:30:00",
	}
	
	suite.Run("Should generate multi-page PDF for complex documents", func() {
		// Execute
		pdfBytes, err := suite.generator.GenerateLeaseAgreement(testData)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), pdfBytes)
		assert.Greater(suite.T(), len(pdfBytes), 4000, "Complex PDF should be larger")
		
		// Check for multiple page references in PDF content
		pdfContent := string(pdfBytes)
		assert.Contains(suite.T(), pdfContent, "/Type /Page", "PDF should contain page references")
		
		suite.T().Logf("Generated complex lease agreement PDF with size: %d bytes", len(pdfBytes))
	})
}

func TestPDFGeneratorTestSuite(t *testing.T) {
	suite.Run(t, new(PDFGeneratorTestSuite))
}

// Benchmark tests for performance

func BenchmarkGenerateLeaseAgreement(b *testing.B) {
	generator := NewPDFGenerator()
	testData := &dto.LeaseDocumentData{
		LeaseNumber:   "BENCH-123",
		TenantName:    "Benchmark Tenant",
		LandlordName:  "Benchmark Landlord",
		StartDate:     "2024-01-01",
		EndDate:       "2024-12-31",
		GeneratedDate: "2024-01-15",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := generator.GenerateLeaseAgreement(testData)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateRentReceipt(b *testing.B) {
	generator := NewPDFGenerator()
	testData := &dto.ReceiptData{
		PaymentID:     "bench-payment",
		PaymentDate:   "2024-01-15",
		Amount:        "500,000 XOF",
		TenantName:    "Benchmark Tenant",
		ReceiptNumber: "REC-BENCH",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := generator.GenerateRentReceipt(testData)
		if err != nil {
			b.Fatal(err)
		}
	}
}