package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf/v2"
	"maagi/internal/modules/rental/application/dto"
)

// PDFGenerator handles PDF document generation
type PDFGenerator struct {
	defaultFont     string
	defaultFontSize float64
}

// NewPDFGenerator creates a new PDF generator
func NewPDFGenerator() *PDFGenerator {
	return &PDFGenerator{
		defaultFont:     "Arial",
		defaultFontSize: 11,
	}
}

// GenerateLeaseAgreement generates a PDF lease agreement
func (g *PDFGenerator) GenerateLeaseAgreement(data *dto.LeaseDocumentData) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	
	// Add metadata
	pdf.SetTitle("Lease Agreement - " + data.LeaseNumber, true)
	pdf.SetAuthor("MAAGI Real Estate Management System", true)
	pdf.SetCreator("MAAGI", true)
	pdf.SetSubject("Residential Lease Agreement", true)
	
	// Add first page
	pdf.AddPage()
	
	// Add header with logo placeholder
	g.addHeader(pdf, "RESIDENTIAL LEASE AGREEMENT")
	
	// Add lease information section
	g.addLeaseInfo(pdf, data)
	
	// Add parties section
	g.addPartiesSection(pdf, data)
	
	// Add property details
	g.addPropertySection(pdf, data)
	
	// Add lease terms
	pdf.AddPage()
	g.addLeaseTermsSection(pdf, data)
	
	// Add payment terms
	g.addPaymentTermsSection(pdf, data)
	
	// Add utilities and maintenance
	g.addUtilitiesSection(pdf, data)
	
	// Add rules and regulations
	pdf.AddPage()
	g.addRulesSection(pdf, data)
	
	// Add termination clause
	g.addTerminationSection(pdf, data)
	
	// Add signature section
	pdf.AddPage()
	g.addSignatureSection(pdf, data)
	
	// Add footer on all pages
	g.addFooter(pdf)
	
	// Generate PDF bytes
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}
	
	return buf.Bytes(), nil
}

// GenerateRentReceipt generates a PDF rent receipt
func (g *PDFGenerator) GenerateRentReceipt(data *dto.ReceiptData) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	
	// Add metadata
	pdf.SetTitle("Rent Receipt - " + data.ReceiptNumber, true)
	pdf.SetAuthor("MAAGI Real Estate Management System", true)
	
	// Add page
	pdf.AddPage()
	
	// Add header
	g.addHeader(pdf, "RENT PAYMENT RECEIPT")
	
	// Add receipt box
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.5)
	pdf.Rect(20, 50, 170, 120, "D")
	
	// Receipt details
	pdf.SetXY(25, 55)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Receipt Number:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.ReceiptNumber)
	
	pdf.SetXY(25, 65)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Date:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.PaymentDate)
	
	pdf.SetXY(25, 75)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Received From:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.TenantName)
	
	pdf.SetXY(25, 85)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Amount:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.Amount)
	
	pdf.SetXY(25, 95)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Payment Method:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.PaymentMethod)
	
	pdf.SetXY(25, 105)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "For:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.PeriodCovered)
	
	pdf.SetXY(25, 115)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Property:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.MultiCell(120, 5, data.PropertyAddress, "", "", false)
	
	pdf.SetXY(25, 130)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "Reference:")
	pdf.SetFont(g.defaultFont, "", 12)
	pdf.Cell(60, 10, data.ReferenceNumber)
	
	// Add signature line
	pdf.SetXY(25, 150)
	pdf.SetFont(g.defaultFont, "I", 10)
	pdf.Cell(160, 10, "This receipt is computer generated and valid without signature")
	
	// Add watermark for paid status
	pdf.SetFont(g.defaultFont, "B", 48)
	pdf.SetTextColor(200, 200, 200)
	pdf.SetXY(60, 100)
	pdf.TransformBegin()
	pdf.TransformRotate(45, 105, 100)
	pdf.Cell(50, 20, "PAID")
	pdf.TransformEnd()
	pdf.SetTextColor(0, 0, 0)
	
	// Add footer
	g.addFooter(pdf)
	
	// Generate PDF bytes
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate receipt PDF: %w", err)
	}
	
	return buf.Bytes(), nil
}

// GenerateTerminationNotice generates a PDF termination notice
func (g *PDFGenerator) GenerateTerminationNotice(data *dto.TerminationNoticeData) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	
	// Add metadata
	pdf.SetTitle("Lease Termination Notice", true)
	pdf.SetAuthor("MAAGI Real Estate Management System", true)
	
	// Add page
	pdf.AddPage()
	
	// Add header
	g.addHeader(pdf, "LEASE TERMINATION NOTICE")
	
	// Add date
	pdf.SetXY(20, 50)
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(40, 10, "Date: "+data.NoticeDate)
	
	// Add recipient
	pdf.SetXY(20, 65)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 10, "To: "+data.TenantName)
	
	pdf.SetXY(20, 75)
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.MultiCell(170, 5, "Property: "+data.PropertyAddress, "", "", false)
	
	// Add notice content
	pdf.SetXY(20, 90)
	pdf.SetFont(g.defaultFont, "", 11)
	content := fmt.Sprintf(`
Dear Tenant,

This letter serves as official notice that your lease agreement for the above-mentioned property will be terminated on %s.

Reason for termination: %s

As per your lease agreement, you are required to provide %d days notice before termination. This notice period begins from the date of this letter.

%s

Please ensure that you:
`, data.TerminationDate, data.Reason, data.NoticeDays, data.SecurityDepositInfo)
	
	pdf.MultiCell(170, 6, content, "", "", false)
	
	// Add next steps
	currentY := pdf.GetY()
	for i, step := range data.NextSteps {
		pdf.SetXY(25, currentY+float64(i*7))
		pdf.Cell(10, 6, fmt.Sprintf("%d.", i+1))
		pdf.Cell(150, 6, step)
	}
	
	// Add contact information
	pdf.SetXY(20, currentY+float64(len(data.NextSteps)*7)+10)
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.MultiCell(170, 6, `
If you have any questions regarding this notice, please contact our office immediately.

Sincerely,
Property Management Team`, "", "", false)
	
	// Add footer
	g.addFooter(pdf)
	
	// Generate PDF bytes
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate termination notice PDF: %w", err)
	}
	
	return buf.Bytes(), nil
}

// GenerateRenewalOffer generates a PDF renewal offer
func (g *PDFGenerator) GenerateRenewalOffer(data *dto.RenewalOfferData) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	
	// Add metadata
	pdf.SetTitle("Lease Renewal Offer", true)
	pdf.SetAuthor("MAAGI Real Estate Management System", true)
	
	// Add page
	pdf.AddPage()
	
	// Add header
	g.addHeader(pdf, "LEASE RENEWAL OFFER")
	
	// Add offer details
	pdf.SetXY(20, 50)
	pdf.SetFont(g.defaultFont, "B", 14)
	pdf.Cell(170, 10, "Exclusive Renewal Opportunity")
	
	pdf.SetXY(20, 65)
	pdf.SetFont(g.defaultFont, "", 11)
	content := fmt.Sprintf(`
Dear Valued Tenant,

We are pleased to offer you the opportunity to renew your lease agreement.

Current Lease Details:
- Lease ID: %s
- Current End Date: %s
- Current Monthly Rent: %s

Proposed Renewal Terms:
- New End Date: %s
- Proposed Monthly Rent: %s
- Renewal Deadline: %s

Benefits of Renewal:
`, data.CurrentLeaseID, data.CurrentEndDate, data.CurrentRent, 
   data.ProposedEndDate, data.ProposedRent, data.RenewalDeadline)
	
	pdf.MultiCell(170, 6, content, "", "", false)
	
	// Add benefits
	currentY := pdf.GetY()
	for i, benefit := range data.Benefits {
		pdf.SetXY(25, currentY+float64(i*7))
		pdf.Cell(10, 6, "•")
		pdf.Cell(150, 6, benefit)
	}
	
	// Add call to action
	pdf.SetXY(20, currentY+float64(len(data.Benefits)*7)+10)
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.MultiCell(170, 6, `
To accept this renewal offer, please contact our office before the renewal deadline. 
We value your tenancy and look forward to continuing our relationship.

Thank you for being a great tenant!

Sincerely,
Property Management Team`, "", "", false)
	
	// Add footer
	g.addFooter(pdf)
	
	// Generate PDF bytes
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate renewal offer PDF: %w", err)
	}
	
	return buf.Bytes(), nil
}

// Helper methods for PDF generation

func (g *PDFGenerator) addHeader(pdf *gofpdf.Fpdf, title string) {
	// Add company name/logo area
	pdf.SetFont(g.defaultFont, "B", 16)
	pdf.Cell(190, 10, "MAAGI Real Estate Management")
	pdf.Ln(8)
	
	// Add title
	pdf.SetFont(g.defaultFont, "B", 14)
	pdf.Cell(190, 10, title)
	pdf.Ln(12)
	
	// Add line separator
	pdf.SetDrawColor(200, 200, 200)
	pdf.Line(20, 35, 190, 35)
}

func (g *PDFGenerator) addFooter(pdf *gofpdf.Fpdf) {
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetFont(g.defaultFont, "I", 8)
		pdf.SetTextColor(128, 128, 128)
		pdf.CellFormat(0, 10, fmt.Sprintf("Page %d - Generated on %s", 
			pdf.PageNo(), time.Now().Format("January 2, 2006")), 
			"", 0, "C", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	})
}

func (g *PDFGenerator) addLeaseInfo(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetXY(20, 40)
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "LEASE INFORMATION")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Lease Number:")
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(60, 6, data.LeaseNumber)
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Document Version:")
	pdf.Cell(60, 6, data.DocumentVersion)
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Generated Date:")
	pdf.Cell(60, 6, data.GeneratedDate)
	pdf.Ln(10)
}

func (g *PDFGenerator) addPartiesSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "PARTIES TO THE AGREEMENT")
	pdf.Ln(10)
	
	// Landlord information
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(30, 6, "LANDLORD:")
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.LandlordName)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.LandlordCompany)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.LandlordEmail)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.LandlordPhone)
	pdf.Ln(10)
	
	// Tenant information
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(30, 6, "TENANT:")
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.TenantName)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.TenantEmail)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, data.TenantPhone)
	pdf.Ln(6)
	pdf.Cell(20, 6, "")
	pdf.Cell(100, 6, "ID: "+data.TenantIDNumber)
	pdf.Ln(10)
}

func (g *PDFGenerator) addPropertySection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "PROPERTY DETAILS")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Property Address:")
	pdf.MultiCell(120, 6, data.PropertyAddress, "", "", false)
	
	pdf.Cell(50, 6, "Property Type:")
	pdf.Cell(60, 6, data.PropertyType)
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Bedrooms:")
	pdf.Cell(60, 6, fmt.Sprintf("%d", data.Bedrooms))
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Bathrooms:")
	pdf.Cell(60, 6, fmt.Sprintf("%d", data.Bathrooms))
	pdf.Ln(6)
	
	if data.SquareFootage > 0 {
		pdf.Cell(50, 6, "Square Footage:")
		pdf.Cell(60, 6, fmt.Sprintf("%.0f sq ft", data.SquareFootage))
		pdf.Ln(6)
	}
}

func (g *PDFGenerator) addLeaseTermsSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "LEASE TERMS")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Lease Start Date:")
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(60, 6, data.StartDate)
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Lease End Date:")
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(60, 6, data.EndDate)
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Maximum Occupants:")
	pdf.Cell(60, 6, fmt.Sprintf("%d", data.LeaseTerms.MaxOccupants))
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Pets Allowed:")
	if data.LeaseTerms.PetsAllowed {
		pdf.Cell(60, 6, "Yes")
		if data.LeaseTerms.PetDeposit != "" {
			pdf.Ln(6)
			pdf.Cell(50, 6, "Pet Deposit:")
			pdf.Cell(60, 6, data.LeaseTerms.PetDeposit)
		}
	} else {
		pdf.Cell(60, 6, "No")
	}
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Termination Notice:")
	pdf.Cell(60, 6, fmt.Sprintf("%d days", data.LeaseTerms.TerminationNoticeDays))
	pdf.Ln(10)
}

func (g *PDFGenerator) addPaymentTermsSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "PAYMENT TERMS")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Monthly Rent:")
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(60, 6, data.MonthlyRent)
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Security Deposit:")
	pdf.SetFont(g.defaultFont, "B", 11)
	pdf.Cell(60, 6, data.SecurityDeposit)
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(50, 6, "Payment Due Date:")
	pdf.Cell(60, 6, fmt.Sprintf("%d%s of each month", data.PaymentDueDay, getOrdinalSuffix(data.PaymentDueDay)))
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Payment Frequency:")
	pdf.Cell(60, 6, data.LeaseTerms.PaymentFrequency)
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Late Fee:")
	pdf.Cell(60, 6, data.LeaseTerms.LateFeeAmount)
	pdf.Ln(6)
	
	pdf.Cell(50, 6, "Grace Period:")
	pdf.Cell(60, 6, fmt.Sprintf("%d days", data.LeaseTerms.LateFeeGraceDays))
	pdf.Ln(10)
}

func (g *PDFGenerator) addUtilitiesSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "UTILITIES & MAINTENANCE")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	if len(data.UtilitiesIncluded) > 0 {
		pdf.Cell(50, 6, "Utilities Included:")
		pdf.Cell(100, 6, strings.Join(data.UtilitiesIncluded, ", "))
		pdf.Ln(6)
	}
	
	pdf.Cell(50, 6, "Maintenance:")
	pdf.MultiCell(120, 6, data.LeaseTerms.MaintenanceResponsibility, "", "", false)
	pdf.Ln(6)
}

func (g *PDFGenerator) addRulesSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "RULES AND REGULATIONS")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	rules := []string{
		"1. Tenant shall maintain the property in good condition",
		"2. No alterations without written permission from landlord",
		"3. Quiet hours must be observed between 10 PM and 7 AM",
		"4. No subletting without written consent",
		"5. Property must be returned in the same condition as received",
	}
	
	for _, rule := range rules {
		pdf.MultiCell(170, 6, rule, "", "", false)
	}
	
	if len(data.Rules) > 0 {
		pdf.Ln(6)
		pdf.SetFont(g.defaultFont, "B", 11)
		pdf.Cell(40, 6, "Additional Rules:")
		pdf.Ln(6)
		pdf.SetFont(g.defaultFont, "", 11)
		for _, rule := range data.Rules {
			pdf.Cell(10, 6, "•")
			pdf.MultiCell(160, 6, rule, "", "", false)
		}
	}
}

func (g *PDFGenerator) addTerminationSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "TERMINATION CLAUSE")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	terminationText := fmt.Sprintf(`Either party may terminate this lease agreement by providing written notice 
at least %d days before the intended termination date. The tenant agrees to return 
the property in the same condition as received, subject to normal wear and tear.

The security deposit will be returned within 30 days of lease termination, minus 
any deductions for damages or unpaid rent.`, data.LeaseTerms.TerminationNoticeDays)
	
	pdf.MultiCell(170, 6, terminationText, "", "", false)
	pdf.Ln(10)
}

func (g *PDFGenerator) addSignatureSection(pdf *gofpdf.Fpdf, data *dto.LeaseDocumentData) {
	pdf.SetFont(g.defaultFont, "B", 12)
	pdf.Cell(40, 8, "SIGNATURES")
	pdf.Ln(10)
	
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(170, 6, "By signing below, all parties acknowledge and agree to the terms of this lease agreement.")
	pdf.Ln(15)
	
	// Landlord signature
	pdf.Cell(85, 6, "LANDLORD")
	pdf.Cell(85, 6, "TENANT")
	pdf.Ln(20)
	
	pdf.Cell(85, 0, "_______________________________")
	pdf.Cell(85, 0, "_______________________________")
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 10)
	pdf.Cell(85, 6, data.LandlordName)
	pdf.Cell(85, 6, data.TenantName)
	pdf.Ln(6)
	
	pdf.Cell(85, 6, "Date: _________________")
	pdf.Cell(85, 6, "Date: _________________")
	pdf.Ln(20)
	
	// Witness section
	pdf.SetFont(g.defaultFont, "", 11)
	pdf.Cell(85, 6, "WITNESS")
	pdf.Ln(20)
	
	pdf.Cell(85, 0, "_______________________________")
	pdf.Ln(6)
	
	pdf.SetFont(g.defaultFont, "", 10)
	pdf.Cell(85, 6, "Name: _____________________")
	pdf.Ln(6)
	pdf.Cell(85, 6, "Date: _________________")
}

// Utility functions

func getOrdinalSuffix(n int) string {
	if n%100 >= 11 && n%100 <= 13 {
		return "th"
	}
	switch n % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}