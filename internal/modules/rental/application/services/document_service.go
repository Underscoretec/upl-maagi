package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/rental/application/dto"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// DocumentGenerator is the documents-module entry point every PDF goes
// through (templates, rendering, storage, document record).
type DocumentGenerator interface {
	GenerateDocument(ctx context.Context, req documentsServices.GenerateDocumentRequest) (*documentsServices.GenerateDocumentResponse, error)
}

// PaymentReceiptRenderer renders the receipt PDF of a payment through the
// documents module (the same receipt the financial module issues) and returns
// its document id.
type PaymentReceiptRenderer interface {
	RenderPaymentReceipt(ctx context.Context, tenantID, paymentID sharedDomain.ID) (sharedDomain.ID, error)
}

// DocumentService generates the lease documents of the rental document routes
// (agreement, termination notice, renewal offer, receipt). Every one goes
// through the documents module: the agency's template or the platform default,
// the shared renderer, storage and the document record.
type DocumentService struct {
	leaseRepo  rentalDomain.LeaseRepository
	renterRepo rentalDomain.RenterProfileRepository
	documents  DocumentGenerator
	receipts   PaymentReceiptRenderer
	logger     sharedDomain.Logger
	tenantRepo tenantDomain.TenantRepository // Optional: used to resolve tenant primary language
}

// SetTenantRepo wires the tenant repository for language resolution.
// This is an optional dependency — if not set, language defaults to "en".
func (s *DocumentService) SetTenantRepo(r tenantDomain.TenantRepository) {
	s.tenantRepo = r
}

// SetPaymentReceiptRenderer wires the receipt rendering of GenerateRentReceipt.
func (s *DocumentService) SetPaymentReceiptRenderer(r PaymentReceiptRenderer) {
	s.receipts = r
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

// NewDocumentService creates a new document service.
func NewDocumentService(
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	documents DocumentGenerator,
	logger sharedDomain.Logger,
) *DocumentService {
	if g, ok := documents.(*documentsServices.DocumentGenerationService); ok && g == nil {
		documents = nil
	}
	return &DocumentService{
		leaseRepo:  leaseRepo,
		renterRepo: renterRepo,
		documents:  documents,
		logger:     logger,
	}
}

// Type aliases for backward compatibility
type LeaseDocumentData = dto.LeaseDocumentData
type LeaseTermsData = dto.LeaseTermsData

var errDocumentsUnavailable = fmt.Errorf("document generation is not available")

// documentDownloadURL is the API path that serves a generated document.
func documentDownloadURL(documentID sharedDomain.ID) string {
	return fmt.Sprintf("/api/v1/documents/%s/download", documentID.String())
}

func documentResponse(doc *documentsServices.GenerateDocumentResponse, documentType string) *DocumentResponse {
	return &DocumentResponse{
		DocumentID:   doc.Document.ID.String(),
		DocumentType: documentType,
		FileName:     doc.PDFPath,
		URL:          doc.PDFPath,
		ContentType:  "application/pdf",
		GeneratedAt:  doc.Document.GeneratedAt,
	}
}

// loadLeaseAndRenter loads the lease and its renter, which every lease document needs.
func (s *DocumentService) loadLeaseAndRenter(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*rentalDomain.Lease, *rentalDomain.RenterProfile, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get lease: %w", err)
	}
	if lease.RenterID == nil {
		return nil, nil, fmt.Errorf("cannot generate the document: no renter assigned to lease")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get renter profile: %w", err)
	}
	return lease, renter, nil
}

// GenerateLeaseAgreement generates the lease agreement PDF and records it on the lease.
func (s *DocumentService) GenerateLeaseAgreement(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*DocumentResponse, error) {
	if s.documents == nil {
		return nil, errDocumentsUnavailable
	}
	lease, renter, err := s.loadLeaseAndRenter(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}
	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	doc, err := s.documents.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  documentsDomain.TypeLease,
		Title:         i18n.T(lang, "LeaseAgreementTitle", map[string]interface{}{"ID": lease.ID.String()[:8]}),
		Description:   i18n.T(lang, "LeaseAgreementDescription", map[string]interface{}{"ID": lease.PropertyID.String()[:8]}),
		Language:      lang,
		Data:          s.buildLeaseTemplateData(lease, renter, lang),
		RelatedEntity: fmt.Sprintf("lease:%s", lease.ID.String()),
		GeneratedBy:   lease.CreatedBy,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate document: %w", err)
	}

	lease.SignedContractURL = &doc.PDFPath
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		s.logger.Error("Failed to update lease with document URL",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
	s.logger.Info("Lease agreement generated",
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
		sharedDomain.Field{Key: "pdf_path", Value: doc.PDFPath})
	return documentResponse(doc, "lease_agreement"), nil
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

// GenerateRentReceipt renders the receipt of a payment: the same documents-module
// receipt the financial module issues (lease receipt template).
func (s *DocumentService) GenerateRentReceipt(ctx context.Context, paymentID, tenantID sharedDomain.ID) (*DocumentResponse, error) {
	if s.receipts == nil {
		return nil, errDocumentsUnavailable
	}
	docID, err := s.receipts.RenderPaymentReceipt(ctx, tenantID, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate receipt: %w", err)
	}
	url := documentDownloadURL(docID)
	return &DocumentResponse{
		DocumentID:   docID.String(),
		DocumentType: "rent_receipt",
		FileName:     url,
		URL:          url,
		ContentType:  "application/pdf",
		GeneratedAt:  time.Now(),
	}, nil
}

// leasePropertyLabel is the property line printed on lease letters: the
// property name and unit the lease reader joins in.
func leasePropertyLabel(lease *rentalDomain.Lease) string {
	parts := make([]string, 0, 2)
	if lease.PropertyName != nil && strings.TrimSpace(*lease.PropertyName) != "" {
		parts = append(parts, strings.TrimSpace(*lease.PropertyName))
	}
	if lease.UnitNumber != nil && strings.TrimSpace(*lease.UnitNumber) != "" {
		parts = append(parts, strings.TrimSpace(*lease.UnitNumber))
	}
	return strings.Join(parts, " - ")
}

// GenerateTerminationNotice generates a lease termination notice (platform
// template "Termination Notice - Default", English and French).
func (s *DocumentService) GenerateTerminationNotice(ctx context.Context, leaseID, tenantID sharedDomain.ID, reason string, terminationDate time.Time) (*DocumentResponse, error) {
	if s.documents == nil {
		return nil, errDocumentsUnavailable
	}
	lease, renter, err := s.loadLeaseAndRenter(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}
	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	doc, err := s.documents.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: documentsDomain.TypeNotice,
		Title:        i18n.T(lang, "TerminationNoticeTitle", map[string]interface{}{"ID": lease.ID.String()[:8]}),
		Language:     lang,
		Data: map[string]interface{}{
			"title":               i18n.T(lang, "TerminationNoticeTitle", map[string]interface{}{"ID": lease.ID.String()[:8]}),
			"tenantName":          renter.TitledName(lang, sharedDomain.PartyTitlesShown(ctx, tenantID)),
			"propertyAddress":     leasePropertyLabel(lease),
			"terminationDate":     terminationDate.Format(time.RFC3339),
			"reason":              reason,
			"noticeDays":          lease.LeaseTerms.TerminationNoticeDays,
			"securityDepositInfo": i18n.T(lang, "TerminationNoticeDepositInfo", nil),
		},
		RelatedEntity: fmt.Sprintf("lease:%s", lease.ID.String()),
		NewVersion:    true,
		GeneratedBy:   lease.CreatedBy,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate termination notice: %w", err)
	}
	return documentResponse(doc, "termination_notice"), nil
}

// renewalOfferVariant selects the renewal offer letter template (platform
// default "Lease Renewal Offer - Default", English and French; an agency can
// add its own letter template with this variant).
const renewalOfferVariant = "renewal_offer"

// GenerateRenewalOffer generates a lease renewal offer letter.
func (s *DocumentService) GenerateRenewalOffer(ctx context.Context, leaseID, tenantID sharedDomain.ID, newTerms *rentalDomain.LeaseTerms, newEndDate time.Time) (*DocumentResponse, error) {
	if s.documents == nil {
		return nil, errDocumentsUnavailable
	}
	lease, renter, err := s.loadLeaseAndRenter(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}
	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	body := i18n.T(lang, "RenewalOfferBody", map[string]interface{}{
		"CurrentEnd":  i18n.FormatDate(lease.EndDate, lang),
		"ProposedEnd": i18n.FormatDate(newEndDate, lang),
		"Rent":        lease.MonthlyRent.String(),
		"Deadline":    i18n.FormatDate(lease.EndDate.AddDate(0, 0, -30), lang),
	})
	doc, err := s.documents.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: documentsDomain.TypeLetter,
		Variant:      renewalOfferVariant,
		Title:        i18n.T(lang, "RenewalOfferTitle", map[string]interface{}{"ID": lease.ID.String()[:8]}),
		Language:     lang,
		// The letter template reads these as data.subject, data.body, … (the
		// engine exposes Data both at the top level and under "data").
		Data: map[string]interface{}{
			"letterDate": time.Now().Format(time.RFC3339),
			"subject":    i18n.T(lang, "RenewalOfferSubject", nil),
			"body":       body,
			"recipient": map[string]interface{}{
				"name":    renter.TitledName(lang, sharedDomain.PartyTitlesShown(ctx, tenantID)),
				"address": leasePropertyLabel(lease),
				// Who the letter greets: the titled person, or a company's contact.
				"addressedAs": renter.AddressedAs(lang, sharedDomain.PartyTitlesShown(ctx, tenantID)),
			},
		},
		RelatedEntity: fmt.Sprintf("lease:%s", lease.ID.String()),
		NewVersion:    true,
		GeneratedBy:   lease.CreatedBy,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate renewal offer: %w", err)
	}
	return documentResponse(doc, "renewal_offer"), nil
}

// Type aliases for document DTOs
type DocumentResponse = dto.DocumentResponse
type ReceiptData = dto.ReceiptData
type TerminationNoticeData = dto.TerminationNoticeData
type RenewalOfferData = dto.RenewalOfferData
