package services

import (
	"context"
	"fmt"
	"time"

	docServices "maagi/internal/modules/documents/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_statement_report.go — printing the owner's tax report (property tax redesign P0.5c) with the agency's
// tax_statement template. The report replaces the yearly statement read from the old declarations: when the report
// is wired, the statement endpoint prints the report too, so every print uses the same template data.

// OwnerReportBuilder reads an owner's tax report (OwnerTaxReportService.Build).
type OwnerReportBuilder interface {
	Build(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int) (*OwnerTaxReport, error)
}

// SetOwnerReport makes the yearly statement print the owner's tax report.
func (s *TaxStatementService) SetOwnerReport(b OwnerReportBuilder) { s.ownerReport = b }

var _ OwnerTaxReportRenderer = (*TaxStatementService)(nil)

// RenderTaxReport prints a report: the agency's details come with it, the document is the owner's tax_statement.
func (s *TaxStatementService) RenderTaxReport(ctx context.Context, r OwnerTaxReportRender) (*GenerateOwnerStatementResponse, error) {
	data := map[string]interface{}{}
	for k, v := range r.Data {
		data[k] = v
	}
	if info, err := s.reader.AgencyInfo(ctx, r.TenantID); err == nil {
		if data["agency_name"] == nil || data["agency_name"] == "" {
			data["agency_name"] = info.Name
		}
		data["agency_address"], data["agency_phone"], data["agency_email"] = info.Address, info.Phone, info.Email
	}
	owner, _ := data["owner_name"].(string)
	title := fmt.Sprintf("Property tax report - %s - %d", owner, r.FiscalYear)
	if r.Language != "en" {
		title = fmt.Sprintf("Rapport d'impôt foncier - %s - %d", owner, r.FiscalYear)
	}
	resp, err := s.documentGenSvc.GenerateDocument(ctx, docServices.GenerateDocumentRequest{
		TenantID: r.TenantID, DocumentType: taxStatementDocumentType, Title: title,
		Description: fmt.Sprintf("Property tax report of owner %s, tax year %d", r.OwnerID, r.FiscalYear),
		Language:    r.Language, Data: data, RelatedEntity: fmt.Sprintf("owner:%s", r.OwnerID), GeneratedBy: r.GeneratedBy,
		RenderInJob: true,
	})
	if err != nil {
		return nil, fmt.Errorf("print the tax report: %w", err)
	}
	out := &GenerateOwnerStatementResponse{DocumentID: resp.Document.ID, DocumentNumber: resp.Document.DocumentNumber, PDFPath: resp.PDFPath,
		Status: renderStatus(resp)}
	if resp.PDFPath != "" {
		if url, err := s.documentGenSvc.GetDocumentPDFURL(ctx, resp.Document.ID, r.TenantID, time.Hour); err == nil {
			out.PDFDownloadURL = url
		}
	}
	return out, nil
}

// TaxReportPDFURL links a printed report's PDF for an hour.
func (s *TaxStatementService) TaxReportPDFURL(ctx context.Context, tenantID, documentID sharedDomain.ID) (string, error) {
	return s.documentGenSvc.GetDocumentPDFURL(ctx, documentID, tenantID, time.Hour)
}

// TaxReportPDF reads a printed report's PDF (to attach it to the owner's email).
func (s *TaxStatementService) TaxReportPDF(ctx context.Context, tenantID, documentID sharedDomain.ID) ([]byte, error) {
	return s.documentGenSvc.GetDocumentPDF(ctx, documentID, tenantID)
}
