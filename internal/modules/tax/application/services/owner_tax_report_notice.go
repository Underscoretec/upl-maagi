package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"maagi/internal/modules/tax/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_report_notice.go — the owner's message carrying their tax report (property tax redesign P0.5c): the year,
// what remains to pay and the next due date, the PDF attached to the email when it is printed, and the link to the
// owner portal where the report is shown live. It goes once per report and channel (the owner tax notice log).

// OwnerTaxReportPDFs reads a printed report's PDF.
type OwnerTaxReportPDFs interface {
	TaxReportPDF(ctx context.Context, tenantID, documentID sharedDomain.ID) ([]byte, error)
}

// WithReportPDFs adds reading the printed reports, to attach them to the email.
func (s *OwnerTaxNoticeService) WithReportPDFs(p OwnerTaxReportPDFs) *OwnerTaxNoticeService {
	s.reportPDFs = p
	return s
}

var _ OwnerTaxReportNotifier = (*OwnerTaxNoticeService)(nil)

// NotifyTaxReport sends the owner their report; it returns where it went (the email, else the phone).
func (s *OwnerTaxNoticeService) NotifyTaxReport(ctx context.Context, n OwnerTaxReportNotice) (string, error) {
	agencyName, lang, contact, err := s.audience(ctx, n.TenantID, n.OwnerID)
	if err != nil {
		return "", err
	}
	var attachments []OwnerTaxAttachment
	if n.DocumentID != nil && s.reportPDFs != nil {
		if pdf, err := s.reportPDFs.TaxReportPDF(ctx, n.TenantID, *n.DocumentID); err == nil && len(pdf) > 0 {
			name := fmt.Sprintf("rapport-impot-foncier-%d.pdf", n.FiscalYear)
			if lang == "en" {
				name = fmt.Sprintf("property-tax-report-%d.pdf", n.FiscalYear)
			}
			attachments = []OwnerTaxAttachment{{Filename: name, ContentType: "application/pdf", Content: pdf}}
		} else if err != nil {
			s.warn("tax report notice: PDF not read, the email goes without it", n.TenantID, n.ReportID, "", err)
		}
	}
	next := ""
	if n.NextDue != nil {
		next = noticeDate(*n.NextDue, lang)
	}
	data := map[string]interface{}{
		"agency": map[string]interface{}{"name": agencyName},
		"owner":  map[string]interface{}{"addressedAs": contact.AddressedAs},
		"report": map[string]interface{}{"year": strconv.Itoa(n.FiscalYear), "remaining": noticeMoney(n.Remaining, n.Currency),
			"hasRemaining": n.Remaining > 0, "nextDue": next, "attached": len(attachments) > 0},
		"links": map[string]interface{}{"taxCenter": s.portal},
	}
	if err := s.deliver(ctx, n.TenantID, interfaces.OwnerTaxReportNotice, n.OwnerID, n.ReportID, lang, contact, data, attachments); err != nil {
		return "", err
	}
	if strings.TrimSpace(contact.Email) != "" {
		return contact.Email, nil
	}
	return contact.Phone, nil
}
