package services

import (
	"context"
	"fmt"
	"time"

	docServices "maagi/internal/modules/documents/application/services"
	docDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// taxStatementDocumentType is the document type the owner's tax statement and tax report print as.
const taxStatementDocumentType = docDomain.TypeTaxStatement

// TaxStatementService generates tax statements and summaries for owners. All DB
// access is delegated to the reader (infrastructure), keeping this service free
// of a persistence driver; the service owns statement/summary assembly.
type TaxStatementService struct {
	reader         *repositories.TaxStatementReader
	documentGenSvc *docServices.DocumentGenerationService
	logger         sharedDomain.Logger
	// tenantCountry gives the agency's country, whose currency the statements use.
	tenantCountry TenantCountryResolver
	// ownerReport, when set, makes the owner statement print the owner's tax report (P0.5c).
	ownerReport OwnerReportBuilder
}

// SetTenantCountry supplies the lookup of the agency's country (its currency is the statements' currency).
func (s *TaxStatementService) SetTenantCountry(r TenantCountryResolver) { s.tenantCountry = r }

// NewTaxStatementService creates a new TaxStatementService
func NewTaxStatementService(
	reader *repositories.TaxStatementReader,
	documentGenSvc *docServices.DocumentGenerationService,
	logger sharedDomain.Logger,
) *TaxStatementService {
	return &TaxStatementService{
		reader:         reader,
		documentGenSvc: documentGenSvc,
		logger:         logger,
	}
}

// ============================================================================
// Request/Response DTOs
// ============================================================================

// GenerateOwnerStatementRequest contains parameters for generating owner tax statement
type GenerateOwnerStatementRequest struct {
	TenantID    sharedDomain.ID
	OwnerID     sharedDomain.ID
	OwnerCode   string
	Year        int
	Language    string // 'en' or 'fr'
	GeneratedBy sharedDomain.ID
	// Background: nobody waits for the PDF (an event); it renders as a
	// background job. Otherwise a user waits a moment for it.
	Background bool
}

// GenerateOwnerStatementResponse contains the generated statement document
type GenerateOwnerStatementResponse struct {
	DocumentID     sharedDomain.ID `json:"document_id"`
	DocumentNumber string          `json:"document_number"`
	PDFPath        string          `json:"pdf_path"`
	PDFDownloadURL string          `json:"pdf_download_url,omitempty"`
	// Status is "ready", or "rendering" while the PDF is being prepared
	// (pdf_download_url is then empty).
	Status string `json:"status"`
}

// GenerateYearlySummaryRequest contains parameters for generating yearly tax summary
type GenerateYearlySummaryRequest struct {
	TenantID    sharedDomain.ID
	Year        int
	Language    string // 'en' or 'fr'
	GeneratedBy sharedDomain.ID
}

// GenerateYearlySummaryResponse contains the generated summary document
type GenerateYearlySummaryResponse struct {
	DocumentID     sharedDomain.ID `json:"document_id"`
	DocumentNumber string          `json:"document_number"`
	PDFPath        string          `json:"pdf_path"`
	PDFDownloadURL string          `json:"pdf_download_url,omitempty"`
	// Status is "ready", or "rendering" while the PDF is being prepared
	// (pdf_download_url is then empty).
	Status string `json:"status"`
}

// OwnerStatementData contains all data needed to render an owner tax statement
type OwnerStatementData struct {
	// Header Info
	AgencyName    string `json:"agency_name"`
	AgencyAddress string `json:"agency_address"`
	AgencyPhone   string `json:"agency_phone"`
	AgencyEmail   string `json:"agency_email"`

	// Statement Info
	StatementNumber string    `json:"statement_number"`
	GeneratedDate   time.Time `json:"generated_date"`
	TaxYear         int       `json:"tax_year"`

	// Owner Info
	OwnerCode    string `json:"owner_code"`
	OwnerName    string `json:"owner_name"`
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	OwnerAddress string `json:"owner_address,omitempty"`
	OwnerEmail   string `json:"owner_email,omitempty"`
	OwnerPhone   string `json:"owner_phone,omitempty"`

	// Properties Summary
	PropertyCount int                  `json:"property_count"`
	Properties    []PropertyTaxSummary `json:"properties"`

	// Financial Summary
	TotalAssessed    string `json:"total_assessed"`    // Formatted money
	TotalPaid        string `json:"total_paid"`        // Formatted money
	TotalOutstanding string `json:"total_outstanding"` // Formatted money
	OverallStatus    string `json:"overall_status"`    // paid, partial, overdue, pending

	// Payment History
	Payments []PaymentRecord `json:"payments"`

	// Installment Details
	Installments []InstallmentRecord `json:"installments"`

	// Notes/Messages
	DueMessage string `json:"due_message,omitempty"`
	ThankYou   string `json:"thank_you,omitempty"`
}

// PropertyTaxSummary contains tax summary for a single property
type PropertyTaxSummary struct {
	PropertyCode      string `json:"property_code"`
	PropertyName      string `json:"property_name"`
	PropertyAddress   string `json:"property_address"`
	TaxCenter         string `json:"tax_center,omitempty"`
	AccountingPost    string `json:"accounting_post,omitempty"`
	AssessedAmount    string `json:"assessed_amount"`
	PaidAmount        string `json:"paid_amount"`
	OutstandingAmount string `json:"outstanding_amount"`
	Status            string `json:"status"`
}

// PaymentRecord contains a single payment record for the statement
type PaymentRecord struct {
	PaymentDate    time.Time `json:"payment_date"`
	PaymentDateStr string    `json:"payment_date_str"` // Formatted date
	PropertyCode   string    `json:"property_code"`
	Quarter        string    `json:"quarter"` // Q1, Q2, Q3, Q4
	Amount         string    `json:"amount"`  // Formatted money
	PaymentMethod  string    `json:"payment_method"`
	Reference      string    `json:"reference,omitempty"`
}

// InstallmentRecord contains installment details for the statement
type InstallmentRecord struct {
	PropertyCode string    `json:"property_code"`
	Quarter      string    `json:"quarter"`
	DueDate      time.Time `json:"due_date"`
	DueDateStr   string    `json:"due_date_str"` // Formatted date
	AmountDue    string    `json:"amount_due"`   // Formatted money
	AmountPaid   string    `json:"amount_paid"`  // Formatted money
	Balance      string    `json:"balance"`      // Formatted money
	Status       string    `json:"status"`
	IsPastDue    bool      `json:"is_past_due"`
}

// ============================================================================
// Statement Generation Methods
// ============================================================================

// GenerateOwnerStatement generates a tax statement for a specific owner
func (s *TaxStatementService) GenerateOwnerStatement(
	ctx context.Context,
	req GenerateOwnerStatementRequest,
) (*GenerateOwnerStatementResponse, error) {
	s.logger.Info("Generating owner tax statement",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "owner_code", Value: req.OwnerCode},
		sharedDomain.Field{Key: "year", Value: req.Year},
	)

	if s.ownerReport != nil && !req.OwnerID.IsEmpty() {
		report, err := s.ownerReport.Build(ctx, req.TenantID, req.OwnerID, req.Year)
		if err != nil {
			return nil, fmt.Errorf("failed to read the tax report: %w", err)
		}
		return s.RenderTaxReport(ctx, OwnerTaxReportRender{TenantID: req.TenantID, OwnerID: req.OwnerID, FiscalYear: req.Year, Language: req.Language,
			GeneratedBy: req.GeneratedBy, Data: ReportTemplateData(report, "", req.Language)})
	}

	// 1. Gather all data for the owner
	statementData, err := s.gatherOwnerStatementData(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to gather statement data: %w", err)
	}

	// 2. Convert to map for template rendering
	data := s.convertStatementToMap(statementData)
	// The owner with their title ("Mme Néné Balde"; a company's name alone).
	data["owner_name"] = sharedDomain.PartyDisplayName(statementData.OwnerName, sharedDomain.TitleIfShown(ctx, req.TenantID, statementData.OwnerSalutation), "", req.Language, false)

	// 3. Generate document using document generation service
	title := fmt.Sprintf("Tax Statement - %s - %d", statementData.OwnerName, req.Year)
	if req.Language == "fr" {
		title = fmt.Sprintf("Relevé Fiscal - %s - %d", statementData.OwnerName, req.Year)
	}

	genReq := docServices.GenerateDocumentRequest{
		TenantID:      req.TenantID,
		DocumentType:  docDomain.TypeTaxStatement,
		Title:         title,
		Description:   fmt.Sprintf("Property tax statement for owner %s, tax year %d", req.OwnerCode, req.Year),
		Language:      req.Language,
		Data:          data,
		RelatedEntity: fmt.Sprintf("owner:%s", req.OwnerID.String()),
		GeneratedBy:   req.GeneratedBy,
		// Rendered as a job: a user waits a moment for it, an event doesn't.
		RenderInJob:        !req.Background,
		RenderInBackground: req.Background,
	}

	genResp, err := s.documentGenSvc.GenerateDocument(ctx, genReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate document: %w", err)
	}

	s.logger.Info("Owner tax statement generated successfully",
		sharedDomain.Field{Key: "document_id", Value: genResp.Document.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: genResp.Document.DocumentNumber},
	)

	// Generate presigned URL for immediate download (1 hour expiry)
	var pdfDownloadURL string
	if genResp.PDFPath != "" {
		url, err := s.documentGenSvc.GetDocumentPDFURL(ctx, genResp.Document.ID, req.TenantID, time.Hour)
		if err != nil {
			s.logger.Warn("Failed to generate presigned URL for owner statement",
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			pdfDownloadURL = url
		}
	}

	return &GenerateOwnerStatementResponse{
		DocumentID:     genResp.Document.ID,
		DocumentNumber: genResp.Document.DocumentNumber,
		PDFPath:        genResp.PDFPath,
		PDFDownloadURL: pdfDownloadURL,
		Status:         renderStatus(genResp),
	}, nil
}

// GenerateYearlySummary generates a summary report for all tax accounts in a year
func (s *TaxStatementService) GenerateYearlySummary(
	ctx context.Context,
	req GenerateYearlySummaryRequest,
) (*GenerateYearlySummaryResponse, error) {
	s.logger.Info("Generating yearly tax summary",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "year", Value: req.Year},
	)

	// 1. Gather summary data
	summaryData, err := s.gatherYearlySummaryData(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to gather summary data: %w", err)
	}

	// 2. Generate document
	title := fmt.Sprintf("Tax Year Summary - %d", req.Year)
	if req.Language == "fr" {
		title = fmt.Sprintf("Résumé Fiscal Annuel - %d", req.Year)
	}

	genReq := docServices.GenerateDocumentRequest{
		TenantID:      req.TenantID,
		DocumentType:  docDomain.TypeReport,
		Title:         title,
		Description:   fmt.Sprintf("Yearly property tax summary for tax year %d", req.Year),
		Language:      req.Language,
		Data:          summaryData,
		RelatedEntity: fmt.Sprintf("tax_year:%d", req.Year),
		GeneratedBy:   req.GeneratedBy,
		// Rendered as a job the user waits a moment for.
		RenderInJob: true,
	}

	genResp, err := s.documentGenSvc.GenerateDocument(ctx, genReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate document: %w", err)
	}

	s.logger.Info("Yearly tax summary generated successfully",
		sharedDomain.Field{Key: "document_id", Value: genResp.Document.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: genResp.Document.DocumentNumber},
	)

	// Generate presigned URL for immediate download (1 hour expiry)
	var pdfDownloadURL string
	if genResp.PDFPath != "" {
		url, err := s.documentGenSvc.GetDocumentPDFURL(ctx, genResp.Document.ID, req.TenantID, time.Hour)
		if err != nil {
			s.logger.Warn("Failed to generate presigned URL for yearly summary",
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			pdfDownloadURL = url
		}
	}

	return &GenerateYearlySummaryResponse{
		DocumentID:     genResp.Document.ID,
		DocumentNumber: genResp.Document.DocumentNumber,
		PDFPath:        genResp.PDFPath,
		PDFDownloadURL: pdfDownloadURL,
		Status:         renderStatus(genResp),
	}, nil
}

// ============================================================================
// Data Gathering Methods
// ============================================================================

// gatherOwnerStatementData collects all data needed for an owner statement
func (s *TaxStatementService) gatherOwnerStatementData(
	ctx context.Context,
	req GenerateOwnerStatementRequest,
) (*OwnerStatementData, error) {
	currency := tenantCurrency(ctx, s.tenantCountry, req.TenantID)
	data := &OwnerStatementData{
		GeneratedDate: time.Now(),
		TaxYear:       req.Year,
	}

	// Get owner information
	if err := s.populateOwnerInfo(ctx, req.TenantID, req.OwnerCode, data); err != nil {
		return nil, err
	}

	// Get agency information
	if err := s.populateAgencyInfo(ctx, req.TenantID, data); err != nil {
		s.logger.Warn("Failed to get agency info, using defaults", sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	// Get tax declarations for the owner
	declarations, err := s.reader.OwnerStatementDeclarations(ctx, req.TenantID, req.OwnerCode, req.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to get declarations: %w", err)
	}

	data.PropertyCount = len(declarations)
	var totalAssessed, totalPaid int64

	// Process each declaration/property
	for _, decl := range declarations {
		// Calculate total paid from installments
		paidSum := s.reader.PaidSumByAccountYear(ctx, decl.TaxAccountID, req.Year)

		outstanding := decl.AssessedAmount - paidSum
		status := s.determineStatus(decl.AssessedAmount, paidSum, req.Year)

		propSummary := PropertyTaxSummary{
			PropertyCode:      decl.PropertyCode,
			PropertyName:      decl.PropertyName,
			PropertyAddress:   decl.PropertyAddress,
			TaxCenter:         decl.TaxCenter,
			AccountingPost:    decl.AccountingPost,
			AssessedAmount:    s.formatMoney(decl.AssessedAmount, currency),
			PaidAmount:        s.formatMoney(paidSum, currency),
			OutstandingAmount: s.formatMoney(outstanding, currency),
			Status:            status,
		}
		data.Properties = append(data.Properties, propSummary)

		totalAssessed += decl.AssessedAmount
		totalPaid += paidSum

		// Get installments for this declaration
		installments := s.reader.InstallmentsByAccountYear(ctx, decl.TaxAccountID, req.Year)

		for _, inst := range installments {
			quarterName := fmt.Sprintf("Q%d", inst.InstallmentNumber)
			balance := inst.Amount.Amount - inst.PaidAmount.Amount
			isPastDue := inst.DueDate.Before(time.Now()) && balance > 0

			instRecord := InstallmentRecord{
				PropertyCode: decl.PropertyCode,
				Quarter:      quarterName,
				DueDate:      inst.DueDate,
				DueDateStr:   inst.DueDate.Format("02/01/2006"),
				AmountDue:    s.formatMoney(inst.Amount.Amount, currency),
				AmountPaid:   s.formatMoney(inst.PaidAmount.Amount, currency),
				Balance:      s.formatMoney(balance, currency),
				Status:       string(inst.Status),
				IsPastDue:    isPastDue,
			}
			data.Installments = append(data.Installments, instRecord)
		}

		// Get payments for this declaration
		payments := s.reader.PaymentsByAccountInYear(ctx, decl.TaxAccountID,
			time.Date(req.Year, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(req.Year+1, 1, 1, 0, 0, 0, 0, time.UTC))

		for _, pmt := range payments {
			pmtRecord := PaymentRecord{
				PaymentDate:    pmt.PaymentDate,
				PaymentDateStr: pmt.PaymentDate.Format("02/01/2006"),
				PropertyCode:   decl.PropertyCode,
				Quarter:        "", // Would need to link to installment
				Amount:         s.formatMoney(pmt.Amount.Amount, currency),
				PaymentMethod:  string(pmt.PaymentMethod),
				Reference:      pmt.PaymentReference,
			}
			data.Payments = append(data.Payments, pmtRecord)
		}
	}

	// Calculate totals
	totalOutstanding := totalAssessed - totalPaid
	data.TotalAssessed = s.formatMoney(totalAssessed, currency)
	data.TotalPaid = s.formatMoney(totalPaid, currency)
	data.TotalOutstanding = s.formatMoney(totalOutstanding, currency)
	data.OverallStatus = s.determineStatus(totalAssessed, totalPaid, req.Year)

	// Add messages based on status
	if req.Language == "fr" {
		if totalOutstanding > 0 {
			data.DueMessage = "Montant restant dû. Veuillez effectuer le paiement avant la date d'échéance."
		} else {
			data.ThankYou = "Merci pour vos paiements ponctuels."
		}
	} else {
		if totalOutstanding > 0 {
			data.DueMessage = "Balance due. Please make payment before the due date."
		} else {
			data.ThankYou = "Thank you for your timely payments."
		}
	}

	return data, nil
}

// gatherYearlySummaryData collects data for a yearly summary report
func (s *TaxStatementService) gatherYearlySummaryData(
	ctx context.Context,
	req GenerateYearlySummaryRequest,
) (map[string]interface{}, error) {
	currency := tenantCurrency(ctx, s.tenantCountry, req.TenantID)

	// Get collection totals
	totals := s.reader.YearlyTotals(ctx, req.TenantID, req.Year)

	// Get quarterly breakdown
	quarterlyData := s.reader.QuarterlyBreakdown(ctx, req.TenantID, req.Year)

	// Get top delinquent accounts
	delinquents := s.reader.TopDelinquents(ctx, req.TenantID, req.Year)

	// Build data map for template - must match the report template structure
	collectionRate := float64(0)
	if totals.TotalAssessed > 0 {
		collectionRate = float64(totals.TotalCollected) / float64(totals.TotalAssessed) * 100
	}

	// Build quarterly table rows
	quarterNames := []string{"Q1", "Q2", "Q3", "Q4"}
	quarterlyRows := make([][]string, 4)
	for i := 0; i < 4; i++ {
		data := repositories.QuarterStatsRow{}
		for _, q := range quarterlyData {
			if q.Quarter == i+1 {
				data = q
				break
			}
		}
		quarterlyRows[i] = []string{
			quarterNames[i],
			s.formatMoney(data.Assessed, currency),
			s.formatMoney(data.Collected, currency),
			s.formatMoney(data.Assessed-data.Collected, currency),
		}
	}

	// Build delinquent table rows
	delinquentRows := make([][]string, len(delinquents))
	for i, d := range delinquents {
		delinquentRows[i] = []string{
			d.OwnerCode,
			d.OwnerName,
			s.formatMoney(d.AmountOwed, currency),
			fmt.Sprintf("%d days", d.DaysPastDue),
		}
	}

	// Build report title based on language
	reportTitle := fmt.Sprintf("Property Tax Collection Report - %d", req.Year)
	reportSubtitle := "Annual Tax Collection Summary"
	if req.Language == "fr" {
		reportTitle = fmt.Sprintf("Rapport de Collecte des Impôts Fonciers - %d", req.Year)
		reportSubtitle = "Résumé Annuel de la Collecte Fiscale"
	}

	// Build executive summary
	executiveSummary := fmt.Sprintf(`
		<p>This report provides a comprehensive overview of property tax collection activities for the fiscal year %d.</p>
		<p>Total properties managed: <strong>%d</strong> | Total owners: <strong>%d</strong></p>
		<p>Overall collection rate: <strong>%.1f%%</strong></p>
	`, req.Year, totals.PropertyCount, totals.OwnerCount, collectionRate)
	if req.Language == "fr" {
		executiveSummary = fmt.Sprintf(`
			<p>Ce rapport fournit un aperçu complet des activités de collecte des impôts fonciers pour l'année fiscale %d.</p>
			<p>Nombre total de propriétés gérées: <strong>%d</strong> | Nombre total de propriétaires: <strong>%d</strong></p>
			<p>Taux de collecte global: <strong>%.1f%%</strong></p>
		`, req.Year, totals.PropertyCount, totals.OwnerCount, collectionRate)
	}

	// Build sections for the report
	sections := []map[string]interface{}{
		{
			"title":   s.localizeText("Quarterly Breakdown", "Répartition Trimestrielle", req.Language),
			"content": s.localizeText("The following table shows the tax collection performance by quarter.", "Le tableau suivant montre la performance de la collecte fiscale par trimestre.", req.Language),
			"table": map[string]interface{}{
				"headers": []string{
					s.localizeText("Quarter", "Trimestre", req.Language),
					s.localizeText("Assessed", "Évalué", req.Language),
					s.localizeText("Collected", "Collecté", req.Language),
					s.localizeText("Outstanding", "Impayé", req.Language),
				},
				"rows": quarterlyRows,
			},
		},
	}

	// Add delinquent section if there are any
	if len(delinquents) > 0 {
		sections = append(sections, map[string]interface{}{
			"title":   s.localizeText("Top Delinquent Accounts", "Comptes les Plus en Retard", req.Language),
			"content": s.localizeText("The following owners have the highest outstanding balances.", "Les propriétaires suivants ont les soldes impayés les plus élevés.", req.Language),
			"table": map[string]interface{}{
				"headers": []string{
					s.localizeText("Owner Code", "Code Propriétaire", req.Language),
					s.localizeText("Owner Name", "Nom du Propriétaire", req.Language),
					s.localizeText("Amount Owed", "Montant Dû", req.Language),
					s.localizeText("Days Past Due", "Jours de Retard", req.Language),
				},
				"rows": delinquentRows,
			},
			"highlight": s.localizeText(
				fmt.Sprintf("A total of %d accounts require immediate attention.", len(delinquents)),
				fmt.Sprintf("Un total de %d comptes nécessitent une attention immédiate.", len(delinquents)),
				req.Language,
			),
		})
	}

	// Build key metrics
	keyMetrics := []map[string]interface{}{
		{
			"label": s.localizeText("Total Assessed", "Total Évalué", req.Language),
			"value": s.formatMoney(totals.TotalAssessed, currency),
		},
		{
			"label": s.localizeText("Total Collected", "Total Collecté", req.Language),
			"value": s.formatMoney(totals.TotalCollected, currency),
		},
		{
			"label": s.localizeText("Outstanding", "Impayé", req.Language),
			"value": s.formatMoney(totals.TotalAssessed-totals.TotalCollected, currency),
		},
		{
			"label": s.localizeText("Collection Rate", "Taux de Collecte", req.Language),
			"value": fmt.Sprintf("%.1f%%", collectionRate),
		},
	}

	// Build conclusions
	conclusions := []string{
		s.localizeText(
			fmt.Sprintf("Total tax revenue assessed for %d: %s", req.Year, s.formatMoney(totals.TotalAssessed, currency)),
			fmt.Sprintf("Total des recettes fiscales évaluées pour %d: %s", req.Year, s.formatMoney(totals.TotalAssessed, currency)),
			req.Language,
		),
		s.localizeText(
			fmt.Sprintf("Collection rate stands at %.1f%% of assessed amounts", collectionRate),
			fmt.Sprintf("Le taux de collecte s'élève à %.1f%% des montants évalués", collectionRate),
			req.Language,
		),
	}
	if totals.TotalAssessed-totals.TotalCollected > 0 {
		conclusions = append(conclusions, s.localizeText(
			fmt.Sprintf("Outstanding balance of %s requires follow-up", s.formatMoney(totals.TotalAssessed-totals.TotalCollected, currency)),
			fmt.Sprintf("Le solde impayé de %s nécessite un suivi", s.formatMoney(totals.TotalAssessed-totals.TotalCollected, currency)),
			req.Language,
		))
	}

	return map[string]interface{}{
		"reportTitle":      reportTitle,
		"reportSubtitle":   reportSubtitle,
		"reportPeriod":     fmt.Sprintf("%s %d", s.localizeText("Fiscal Year", "Année Fiscale", req.Language), req.Year),
		"reportDate":       time.Now(),
		"executiveSummary": executiveSummary,
		"keyMetrics":       keyMetrics,
		"sections":         sections,
		"conclusions":      conclusions,
	}, nil
}

// localizeText returns English or French text based on language
func (s *TaxStatementService) localizeText(en, fr, lang string) string {
	if lang == "fr" {
		return fr
	}
	return en
}

// ============================================================================
// Helper Methods
// ============================================================================

// populateOwnerInfo fills in owner information from the database
func (s *TaxStatementService) populateOwnerInfo(
	ctx context.Context,
	tenantID sharedDomain.ID,
	ownerCode string,
	data *OwnerStatementData,
) error {
	data.OwnerCode = ownerCode

	owner, err := s.reader.OwnerInfo(ctx, tenantID, ownerCode)
	if err != nil {
		data.OwnerName = ownerCode // Fallback to code
		return nil                 // Not critical
	}

	// Build display name
	if sharedDomain.IsOrganizationCategory(owner.OwnerType) {
		data.OwnerName = owner.CompanyName
	} else {
		data.OwnerName = fmt.Sprintf("%s %s", owner.FirstName, owner.LastName)
	}

	data.OwnerSalutation = owner.Salutation
	data.OwnerEmail = owner.Email
	data.OwnerPhone = owner.Phone
	data.OwnerAddress = owner.Address

	return nil
}

// populateAgencyInfo fills in agency information from the tenant
func (s *TaxStatementService) populateAgencyInfo(
	ctx context.Context,
	tenantID sharedDomain.ID,
	data *OwnerStatementData,
) error {
	tenant, err := s.reader.AgencyInfo(ctx, tenantID)
	if err != nil {
		return err
	}

	data.AgencyName = tenant.Name
	data.AgencyAddress = tenant.Address
	data.AgencyPhone = tenant.Phone
	data.AgencyEmail = tenant.Email

	return nil
}

// determineStatus determines the payment status based on amounts
func (s *TaxStatementService) determineStatus(assessed, paid int64, year int) string {
	if paid >= assessed {
		return "paid"
	}
	if paid > 0 {
		// Check if any installments are overdue
		now := time.Now()
		quarterDueDates := []time.Time{
			time.Date(year, 3, 15, 0, 0, 0, 0, time.UTC),
			time.Date(year, 6, 15, 0, 0, 0, 0, time.UTC),
			time.Date(year, 9, 15, 0, 0, 0, 0, time.UTC),
			time.Date(year, 12, 15, 0, 0, 0, 0, time.UTC),
		}

		for _, dueDate := range quarterDueDates {
			if dueDate.Before(now) {
				return "partial"
			}
		}
		return "partial"
	}

	// Check if we're past any due date
	now := time.Now()
	firstDue := time.Date(year, 3, 15, 0, 0, 0, 0, time.UTC)
	if firstDue.Before(now) {
		return "overdue"
	}

	return "pending"
}

// formatMoney formats a money amount for display
func (s *TaxStatementService) formatMoney(amount int64, currency string) string {
	// Amounts are in minor units; the currency says how many decimals it has (none for the CFA francs).
	return sharedDomain.NewMoneyFromMinorUnits(amount, currency).String()
}

// convertStatementToMap converts OwnerStatementData to a map for template rendering
func (s *TaxStatementService) convertStatementToMap(data *OwnerStatementData) map[string]interface{} {
	// Convert properties
	properties := make([]map[string]interface{}, len(data.Properties))
	for i, p := range data.Properties {
		properties[i] = map[string]interface{}{
			"property_code":      p.PropertyCode,
			"property_name":      p.PropertyName,
			"property_address":   p.PropertyAddress,
			"tax_center":         p.TaxCenter,
			"accounting_post":    p.AccountingPost,
			"assessed_amount":    p.AssessedAmount,
			"paid_amount":        p.PaidAmount,
			"outstanding_amount": p.OutstandingAmount,
			"status":             p.Status,
		}
	}

	// Convert payments
	payments := make([]map[string]interface{}, len(data.Payments))
	for i, p := range data.Payments {
		payments[i] = map[string]interface{}{
			"payment_date":   p.PaymentDateStr,
			"property_code":  p.PropertyCode,
			"quarter":        p.Quarter,
			"amount":         p.Amount,
			"payment_method": p.PaymentMethod,
			"reference":      p.Reference,
		}
	}

	// Convert installments
	installments := make([]map[string]interface{}, len(data.Installments))
	for i, inst := range data.Installments {
		installments[i] = map[string]interface{}{
			"property_code": inst.PropertyCode,
			"quarter":       inst.Quarter,
			"due_date":      inst.DueDateStr,
			"amount_due":    inst.AmountDue,
			"amount_paid":   inst.AmountPaid,
			"balance":       inst.Balance,
			"status":        inst.Status,
			"is_past_due":   inst.IsPastDue,
		}
	}

	return map[string]interface{}{
		// Header
		"agency_name":    data.AgencyName,
		"agency_address": data.AgencyAddress,
		"agency_phone":   data.AgencyPhone,
		"agency_email":   data.AgencyEmail,

		// Statement info
		"statement_number": data.StatementNumber,
		"generated_date":   data.GeneratedDate.Format("02/01/2006"),
		"tax_year":         data.TaxYear,

		// Owner info
		"owner_code":    data.OwnerCode,
		"owner_name":    data.OwnerName,
		"owner_address": data.OwnerAddress,
		"owner_email":   data.OwnerEmail,
		"owner_phone":   data.OwnerPhone,

		// Summaries
		"property_count":    data.PropertyCount,
		"properties":        properties,
		"total_assessed":    data.TotalAssessed,
		"total_paid":        data.TotalPaid,
		"total_outstanding": data.TotalOutstanding,
		"overall_status":    data.OverallStatus,

		// Details
		"payments":     payments,
		"installments": installments,

		// Messages
		"due_message": data.DueMessage,
		"thank_you":   data.ThankYou,
	}
}

// renderStatus is "rendering" while the document's PDF is being prepared by
// its job, "ready" otherwise.
func renderStatus(resp *docServices.GenerateDocumentResponse) string {
	if resp.Rendering {
		return "rendering"
	}
	return "ready"
}
