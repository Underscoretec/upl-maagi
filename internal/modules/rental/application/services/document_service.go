package services

import (
	"context"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/rental/application/dto"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/pdf"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// DocumentService handles lease document generation and management
type DocumentService struct {
	leaseRepo       rentalDomain.LeaseRepository
	renterRepo      rentalDomain.RenterProfileRepository
	fileStorage     sharedDomain.FileStorageService
	pdfGenerator    *pdf.PDFGenerator                            // Legacy - to be removed
	documentService *documentsServices.DocumentGenerationService // NEW: Documents Module
	logger          sharedDomain.Logger
	tenantRepo      tenantDomain.TenantRepository // Optional: used to resolve tenant primary language
}

// SetTenantRepo wires the tenant repository for language resolution.
// This is an optional dependency — if not set, language defaults to "en".
func (s *DocumentService) SetTenantRepo(r tenantDomain.TenantRepository) {
	s.tenantRepo = r
}

// resolveTenantOrgLang returns the tenant organization's (agency's) primary language, or "" if unavailable.
// Note: "tenant" here refers to the organization/agency, NOT the renter/locataire.
func (s *DocumentService) resolveTenantOrgLang(ctx context.Context, tenantID sharedDomain.ID) string {
	if s.tenantRepo == nil {
		return ""
	}
	lang, err := s.tenantRepo.GetPrimaryLanguage(ctx, tenantID)
	if err != nil {
		return ""
	}
	return lang
}

// NewDocumentService creates a new document service
func NewDocumentService(
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	fileStorage sharedDomain.FileStorageService,
	documentService *documentsServices.DocumentGenerationService, // NEW: Documents Module
	logger sharedDomain.Logger,
) *DocumentService {
	return &DocumentService{
		leaseRepo:       leaseRepo,
		renterRepo:      renterRepo,
		fileStorage:     fileStorage,
		pdfGenerator:    pdf.NewPDFGenerator(), // Legacy - kept for backward compatibility
		documentService: documentService,
		logger:          logger,
	}
}

// Type aliases for backward compatibility
type LeaseDocumentData = dto.LeaseDocumentData
type LeaseTermsData = dto.LeaseTermsData

// GenerateLeaseAgreement generates a PDF lease agreement
func (s *DocumentService) GenerateLeaseAgreement(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*DocumentResponse, error) {
	s.logger.Info("Generating lease agreement",
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Use Documents Module if available, otherwise fall back to legacy PDF generator
	if s.documentService != nil {
		return s.generateLeaseAgreementViaDocumentsModule(ctx, leaseID, tenantID)
	}

	// LEGACY PATH (to be removed)
	s.logger.Warn("Using legacy PDF generator for lease agreement",
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})

	// Get lease data
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lease: %w", err)
	}

	// Get renter profile (required for document generation)
	if lease.RenterID == nil {
		return nil, fmt.Errorf("cannot generate lease agreement: no renter assigned to lease")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get renter profile: %w", err)
	}
	tenantProfile := renter

	// Prepare document data
	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))
	docData := s.prepareLeaseDocumentData(lease, tenantProfile, lang)

	// Generate PDF using the PDF generator
	pdfBytes, err := s.pdfGenerator.GenerateLeaseAgreement(docData)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	// Generate filename
	filename := fmt.Sprintf("lease_%s_%s.pdf", lease.ID.String(), time.Now().Format("20060102_150405"))

	// Upload to storage
	url, err := s.fileStorage.Upload(ctx, filename, pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to upload document: %w", err)
	}

	// Update lease with document URL
	lease.SignedContractURL = &url
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		s.logger.Error("Failed to update lease with document URL",
			sharedDomain.Field{Key: "lease_id", Value: leaseID},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Lease agreement generated successfully (legacy)",
		sharedDomain.Field{Key: "lease_id", Value: leaseID},
		sharedDomain.Field{Key: "filename", Value: filename},
	)

	return &DocumentResponse{
		DocumentID:   sharedDomain.NewID().String(),
		DocumentType: "lease_agreement",
		FileName:     filename,
		URL:          url,
		Size:         len(pdfBytes),
		ContentType:  "application/pdf",
		GeneratedAt:  time.Now(),
	}, nil
}

// generateLeaseAgreementViaDocumentsModule generates lease PDF using Documents Module
func (s *DocumentService) generateLeaseAgreementViaDocumentsModule(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*DocumentResponse, error) {
	// Get lease data
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lease: %w", err)
	}

	// Get renter profile (required for document generation)
	if lease.RenterID == nil {
		return nil, fmt.Errorf("cannot generate lease agreement: no renter assigned to lease")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get renter profile: %w", err)
	}
	tenantProfile := renter

	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	// Build template data
	templateData := s.buildLeaseTemplateData(lease, tenantProfile, lang)

	// Generate document via Documents Module
	doc, err := s.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  documentsDomain.TypeLease,
		TemplateID:    nil, // Use default lease template
		Title:         i18n.T(lang, "LeaseAgreementTitle", map[string]interface{}{"ID": lease.ID.String()[:8]}),
		Description:   i18n.T(lang, "LeaseAgreementDescription", map[string]interface{}{"ID": lease.PropertyID.String()[:8]}),
		Language:      lang,
		Data:          templateData,
		RelatedEntity: fmt.Sprintf("lease:%s", lease.ID.String()),
		GeneratedBy:   lease.CreatedBy,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to generate document: %w", err)
	}

	// Update lease with document URL
	lease.SignedContractURL = &doc.PDFPath
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		s.logger.Error("Failed to update lease with document URL",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	s.logger.Info("Lease agreement generated successfully via Documents Module",
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
		sharedDomain.Field{Key: "pdf_path", Value: doc.PDFPath})

	return &DocumentResponse{
		DocumentID:   doc.Document.ID.String(),
		DocumentType: "lease_agreement",
		FileName:     doc.PDFPath,
		URL:          doc.PDFPath,
		Size:         0, // Size not available from Documents Module response
		ContentType:  "application/pdf",
		GeneratedAt:  doc.Document.GeneratedAt,
	}, nil
}

// buildLeaseTemplateData builds the data structure for lease template rendering
func (s *DocumentService) buildLeaseTemplateData(lease *rentalDomain.Lease, tenantProfile *rentalDomain.RenterProfile, lang string) map[string]interface{} {
	return map[string]interface{}{
		"data": map[string]interface{}{
			"leaseNumber":     lease.ID.String()[:8],
			"startDate":       lease.StartDate.Format("2006-01-02"),
			"endDate":         lease.EndDate.Format("2006-01-02"),
			"monthlyRent":     lease.MonthlyRent.Amount,
			"securityDeposit": lease.SecurityDeposit.Amount,
			"currency":        lease.MonthlyRent.Currency,
			"propertyId":      lease.PropertyID.String(),
			"status":          string(lease.Status),
			"tenant": map[string]interface{}{
				"name":  tenantProfile.FullName,
				"email": tenantProfile.Email,
				"phone": tenantProfile.PhoneNumber,
			},
			// Note: Landlord info is derived from property owner
			"terms": map[string]interface{}{
				"paymentDay":            lease.LeaseTerms.PaymentDay,
				"paymentFrequency":      string(lease.LeaseTerms.PaymentFrequency),
				"gracePeriodDays":       lease.LeaseTerms.GracePeriodDays,
				"lateFeePercentage":     lease.LeaseTerms.LateFeePercentage,
				"terminationNoticeDays": lease.LeaseTerms.TerminationNoticeDays,
				"autoRenewal":           lease.LeaseTerms.AutoRenewal,
				"petsAllowed":           lease.LeaseTerms.PetsAllowed,
				"smokingAllowed":        lease.LeaseTerms.SmokingAllowed,
				"maxOccupants":          lease.LeaseTerms.MaxOccupants,
			},
		},
		"metadata": map[string]interface{}{
			"generatedAt": time.Now().Format(time.RFC3339),
			"language":    lang,
			"source":      "rental_module",
		},
	}
}

// GenerateRentReceipt generates a rent payment receipt
func (s *DocumentService) GenerateRentReceipt(ctx context.Context, paymentID, tenantID sharedDomain.ID) (*DocumentResponse, error) {
	// TODO: Get payment data from payment repository
	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	// For now, create basic receipt data
	receiptData := &dto.ReceiptData{
		PaymentID:       paymentID.String(),
		PaymentDate:     i18n.FormatDate(time.Now(), lang),
		Amount:          "500,000 XOF", // Will be populated from payment
		PaymentMethod:   "Bank Transfer",
		ReferenceNumber: fmt.Sprintf("REF-%s", paymentID.String()[:8]),
		TenantName:      "Tenant Name",      // Will be populated from tenant profile
		PropertyAddress: "Property Address", // Will be populated from property service
		PeriodCovered:   "January 2024",
		ReceiptNumber:   fmt.Sprintf("REC-%s", paymentID.String()[:8]),
		GeneratedDate:   i18n.FormatDateTime(time.Now(), lang),
	}

	// Generate PDF using the PDF generator
	pdfBytes, err := s.pdfGenerator.GenerateRentReceipt(receiptData)
	if err != nil {
		return nil, fmt.Errorf("failed to generate receipt PDF: %w", err)
	}

	// Generate filename
	filename := fmt.Sprintf("receipt_%s_%s.pdf", paymentID.String()[:8], time.Now().Format("20060102"))

	// Upload to storage
	url, err := s.fileStorage.Upload(ctx, filename, pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to upload receipt: %w", err)
	}

	return &DocumentResponse{
		DocumentID:   sharedDomain.NewID().String(),
		DocumentType: "rent_receipt",
		FileName:     filename,
		URL:          url,
		Size:         len(pdfBytes),
		ContentType:  "application/pdf",
		GeneratedAt:  time.Now(),
	}, nil
}

// GenerateTerminationNotice generates a lease termination notice
func (s *DocumentService) GenerateTerminationNotice(ctx context.Context, leaseID, tenantID sharedDomain.ID, reason string, terminationDate time.Time) (*DocumentResponse, error) {
	// Get lease data
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lease: %w", err)
	}

	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	noticeData := &dto.TerminationNoticeData{
		LeaseID:             leaseID.String(),
		TenantName:          "Tenant Name",      // TODO: Get from tenant profile
		PropertyAddress:     "Property Address", // TODO: Get from property service
		TerminationDate:     i18n.FormatDate(terminationDate, lang),
		Reason:              reason,
		NoticeDays:          lease.LeaseTerms.TerminationNoticeDays,
		NoticeDate:          i18n.FormatDate(time.Now(), lang),
		SecurityDepositInfo: "Your security deposit will be processed according to the lease terms.",
		NextSteps: []string{
			"Schedule a move-out inspection",
			"Return all keys and access cards",
			"Provide forwarding address for deposit return",
			"Clear all personal belongings by termination date",
		},
	}

	// Generate PDF using the PDF generator
	pdfBytes, err := s.pdfGenerator.GenerateTerminationNotice(noticeData)
	if err != nil {
		return nil, fmt.Errorf("failed to generate notice PDF: %w", err)
	}

	// Generate filename
	filename := fmt.Sprintf("termination_notice_%s_%s.pdf", leaseID.String()[:8], time.Now().Format("20060102"))

	// Upload to storage
	url, err := s.fileStorage.Upload(ctx, filename, pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to upload notice: %w", err)
	}

	return &DocumentResponse{
		DocumentID:   sharedDomain.NewID().String(),
		DocumentType: "termination_notice",
		FileName:     filename,
		URL:          url,
		Size:         len(pdfBytes),
		ContentType:  "application/pdf",
		GeneratedAt:  time.Now(),
	}, nil
}

// GenerateRenewalOffer generates a lease renewal offer document
func (s *DocumentService) GenerateRenewalOffer(ctx context.Context, leaseID, tenantID sharedDomain.ID, newTerms *rentalDomain.LeaseTerms, newEndDate time.Time) (*DocumentResponse, error) {
	// Get current lease data
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lease: %w", err)
	}

	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	renewalData := &dto.RenewalOfferData{
		CurrentLeaseID:  leaseID.String(),
		CurrentEndDate:  i18n.FormatDate(lease.EndDate, lang),
		ProposedEndDate: i18n.FormatDate(newEndDate, lang),
		CurrentRent:     lease.MonthlyRent.String(),
		ProposedRent:    lease.MonthlyRent.String(), // Default to current rent
		RenewalDeadline: i18n.FormatDate(lease.EndDate.AddDate(0, 0, -30), lang),
		Benefits: []string{
			"No security deposit required",
			"Continued tenancy without moving",
			"Locked-in rate for renewal period",
		},
	}

	// Generate PDF using the PDF generator
	pdfBytes, err := s.pdfGenerator.GenerateRenewalOffer(renewalData)
	if err != nil {
		return nil, fmt.Errorf("failed to generate renewal PDF: %w", err)
	}

	// Generate filename
	filename := fmt.Sprintf("renewal_offer_%s_%s.pdf", leaseID.String()[:8], time.Now().Format("20060102"))

	// Upload to storage
	url, err := s.fileStorage.Upload(ctx, filename, pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to upload renewal offer: %w", err)
	}

	return &DocumentResponse{
		DocumentID:   sharedDomain.NewID().String(),
		DocumentType: "renewal_offer",
		FileName:     filename,
		URL:          url,
		Size:         len(pdfBytes),
		ContentType:  "application/pdf",
		GeneratedAt:  time.Now(),
	}, nil
}

// Helper methods

func (s *DocumentService) prepareLeaseDocumentData(lease *rentalDomain.Lease, tenant *rentalDomain.RenterProfile, lang string) *dto.LeaseDocumentData {
	data := &dto.LeaseDocumentData{
		LeaseID:         lease.ID.String(),
		LeaseNumber:     fmt.Sprintf("LEASE-%s", lease.ID.String()[:8]),
		StartDate:       i18n.FormatDate(lease.StartDate, lang),
		EndDate:         i18n.FormatDate(lease.EndDate, lang),
		MonthlyRent:     lease.MonthlyRent.String(),
		SecurityDeposit: lease.SecurityDeposit.String(),
		PaymentDueDay:   5, // Default to 5th of each month

		// Property details would come from property service integration
		PropertyAddress: "Property Address (from property service)",
		PropertyType:    "Apartment",

		// Tenant Information
		TenantName:     tenant.FullName,
		TenantEmail:    tenant.Email,
		TenantPhone:    tenant.PhoneNumber,
		TenantIDNumber: tenant.GovernmentID,

		// Landlord information would come from user/property service
		LandlordName:    "Landlord Name (from property service)",
		LandlordCompany: "Property Management Company",

		// Terms
		LeaseTerms: dto.LeaseTermsData{
			PaymentFrequency:      string(lease.LeaseTerms.PaymentFrequency),
			LateFeeAmount:         s.formatLateFeeAmount(&lease.LeaseTerms),
			LateFeeGraceDays:      lease.LeaseTerms.LateFeeGraceDays,
			MaxOccupants:          lease.LeaseTerms.MaxOccupants,
			PetsAllowed:           lease.LeaseTerms.PetsAllowed,
			TerminationNoticeDays: lease.LeaseTerms.TerminationNoticeDays,
		},

		// Metadata
		GeneratedDate:   i18n.FormatDateTime(time.Now(), lang),
		DocumentVersion: "1.0",
	}

	// Add utilities if present
	if lease.RentalConditions.UtilitiesIncluded != nil {
		data.UtilitiesIncluded = lease.RentalConditions.UtilitiesIncluded
	}

	// Add signed date if lease is signed
	if lease.SignedDate != nil {
		data.SignedDate = i18n.FormatDate(*lease.SignedDate, lang)
	}

	return data
}

// formatLateFeeAmount safely formats the late fee amount from lease terms
func (s *DocumentService) formatLateFeeAmount(terms *rentalDomain.LeaseTerms) string {
	if terms.LateFeeAmount != nil {
		return terms.LateFeeAmount.String()
	}
	if terms.LateFeePercentage > 0 {
		return fmt.Sprintf("%.1f%% of rent", float64(terms.LateFeePercentage)/100.0)
	}
	return "No late fee specified"
}

// Helper method to prepare lease document data
func (s *DocumentService) preparePropertyInfo(lease *rentalDomain.Lease) (string, string, int, int) {
	// TODO: Integrate with property service to get actual property details
	// For now, return placeholder data
	return "Property Address (from property service)", "Apartment", 2, 1
}

// Helper method to prepare landlord info
func (s *DocumentService) prepareLandlordInfo(lease *rentalDomain.Lease) (string, string, string, string, string) {
	// TODO: Integrate with user service to get actual landlord details
	// For now, return placeholder data
	return "Landlord Name", "landlord@example.com", "+221771234567", "Landlord Address", "Property Management Company"
}

// Type aliases for document DTOs
type DocumentResponse = dto.DocumentResponse
type ReceiptData = dto.ReceiptData
type TerminationNoticeData = dto.TerminationNoticeData
type RenewalOfferData = dto.RenewalOfferData
