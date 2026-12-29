package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/documentrender"
	"maagi/internal/shared/domain"
)

// GetStatement retrieves a statement by ID with tenant validation.
// When the aggregator is wired, both RentalIncomes[] and Expenses[] are
// projected on demand from a single aggregator.Aggregate call — F10 (rental
// incomes) and F3 (expenses). Scalars loaded from the DB row are preserved;
// only the line-item slices are replaced.
func (s *OwnerStatementService) GetStatement(
	ctx context.Context,
	statementID, tenantID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return nil, err
	}

	if s.stmtAggregator == nil {
		return statement, nil
	}

	// One aggregator call supplies both rental incomes and expenses.
	snap, err := s.runAggregatorForStatement(ctx, statement)
	if err != nil {
		// Non-fatal: fall back to whatever GetStatementByID loaded.
		s.logger.Warn("aggregator projection failed in GetStatement — using cached data",
			domain.Field{Key: "statement_id", Value: statementID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return statement, nil
	}

	statement.RentalIncomes = projectIncomesFromSnapshot(snap, statement)
	statement.Expenses = projectExpensesFromSnapshot(snap, statement)
	return statement, nil
}

// GetOwnerStatements retrieves all statements for a specific owner
func (s *OwnerStatementService) GetOwnerStatements(
	ctx context.Context,
	ownerID, tenantID domain.ID,
	filters ownerDomain.StatementFilters,
) (*ownerDomain.PaginatedStatements, error) {
	return s.financialRepo.GetStatementsByOwner(ctx, tenantID, ownerID, filters)
}

// StatementOwnerID returns the owner a statement belongs to, without rebuilding
// its lines. Handlers use it to check ownership before changing the statement.
func (s *OwnerStatementService) StatementOwnerID(
	ctx context.Context,
	statementID, tenantID domain.ID,
) (domain.ID, error) {
	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return domain.ID{}, err
	}
	return statement.OwnerID, nil
}

// GetStatementsByPeriod retrieves all statements for a specific period
func (s *OwnerStatementService) GetStatementsByPeriod(
	ctx context.Context,
	tenantID domain.ID,
	period ownerDomain.StatementPeriod,
) ([]ownerDomain.OwnerStatement, error) {
	return s.financialRepo.GetStatementsByPeriod(ctx, tenantID, period)
}

// GetPendingStatements retrieves all pending statements
func (s *OwnerStatementService) GetPendingStatements(
	ctx context.Context,
	tenantID domain.ID,
) ([]ownerDomain.OwnerStatement, error) {
	return s.financialRepo.GetPendingStatements(ctx, tenantID)
}

// GetStatementPDFURL returns a presigned URL for the statement PDF.
// It first tries to use the existing document referenced by DocumentPath.
// If the document is missing or no path is stored, it regenerates the PDF synchronously,
// updates the statement record, and returns a presigned URL for the new document.
// The returned URL is a short-lived presigned S3/storage URL suitable for redirect.
func (s *OwnerStatementService) GetStatementPDFURL(ctx context.Context, statementID, tenantID domain.ID) (string, error) {
	if s.documentService == nil {
		return "", fmt.Errorf("document service not configured")
	}

	// Fetch the statement to get the stored DocumentPath
	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return "", fmt.Errorf("failed to get statement: %w", err)
	}

	// Try existing document if DocumentPath is set and references a document ID
	if statement.DocumentPath != "" {
		if docID, parseErr := extractDocumentIDFromPath(statement.DocumentPath); parseErr == nil {
			url, urlErr := s.documentService.GetDocumentPDFURL(ctx, docID, tenantID, time.Hour)
			if urlErr == nil {
				return url, nil
			}
			if errors.Is(urlErr, documentrender.ErrRenderPending) {
				return "", urlErr // its job is preparing it; nothing to regenerate
			}
			s.logger.Warn("Existing document unavailable, will regenerate",
				domain.Field{Key: "statement_id", Value: statementID},
				domain.Field{Key: "document_path", Value: statement.DocumentPath},
				domain.Field{Key: "error", Value: urlErr.Error()},
			)
		}
	}

	// Regenerate the PDF using entity-driven assembly for full property data,
	// as a job the request waits a moment for (inside a render job, there).
	entityRef := fmt.Sprintf("owner:%s", statement.OwnerID.String())
	periodOption := statement.Period.MonthKey()

	doc, err := s.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:     statement.TenantID,
		DocumentType: documentsDomain.TypeStatement,
		Title:        fmt.Sprintf("Owner Statement - %s", statement.StatementNumber),
		Description:  fmt.Sprintf("Financial statement for %s", statement.OwnerName),
		Language:     s.statementDocumentLanguage(ctx, statement.TenantID),
		Data:         s.statementDocumentData(ctx, statement, periodOption),
		EntityRef:     &entityRef,
		RelatedEntity: fmt.Sprintf("owner_statement:%s", statement.ID.String()),
		GeneratedBy:   statement.CreatedBy,
		RenderInJob:   true,
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate statement PDF: %w", err)
	}

	// Update the statement record with the new document path (best-effort)
	downloadURL := fmt.Sprintf("/api/v1/documents/%s/download", doc.Document.ID.String())
	s.updateStatementWithPDFInfo(ctx, statement.TenantID, statement.ID, downloadURL)

	// Return the presigned URL for the new document
	url, err := s.documentService.GetDocumentPDFURL(ctx, doc.Document.ID, tenantID, time.Hour)
	if err != nil {
		return "", fmt.Errorf("failed to get presigned URL for regenerated PDF: %w", err)
	}

	s.logger.Info("Statement PDF (re)generated and presigned URL obtained",
		domain.Field{Key: "statement_id", Value: statementID},
		domain.Field{Key: "document_id", Value: doc.Document.ID},
	)

	return url, nil
}

// statementPreviewRequest is the document request for an owner's statement
// over the period, shared by the PDF and the on-screen (HTML) preview.
func (s *OwnerStatementService) statementPreviewRequest(ctx context.Context, tenantID, ownerID domain.ID, period PreviewPeriod, language string) (documentsServices.GenerateDocumentRequest, error) {
	if _, err := period.aggregatorPeriod(); err != nil {
		return documentsServices.GenerateDocumentRequest{}, err
	}
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return documentsServices.GenerateDocumentRequest{}, domain.NewNotFoundError("owner", ownerID.String())
	}
	if s.documentService == nil {
		return documentsServices.GenerateDocumentRequest{}, fmt.Errorf("statement preview: document service not configured")
	}
	if language != "en" {
		language = "fr"
	}
	entityRef := fmt.Sprintf("owner:%s", ownerID.String())
	return documentsServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: documentsDomain.TypeStatement,
		Title:        fmt.Sprintf("Owner Statement Preview - %s", owner.GetFullName()),
		Language:     language,
		Data: map[string]interface{}{
			"period_start": period.Start.Format("2006-01-02"),
			"period_end":   period.End.Format("2006-01-02"),
		},
		EntityRef: &entityRef,
	}, nil
}

// PreviewStatementPDF renders the preview as a PDF marked PREVIEW on every
// page, with no statement number. Nothing is saved or stored.
func (s *OwnerStatementService) PreviewStatementPDF(ctx context.Context, tenantID, ownerID domain.ID, period PreviewPeriod, language string) ([]byte, error) {
	req, err := s.statementPreviewRequest(ctx, tenantID, ownerID, period, language)
	if err != nil {
		return nil, err
	}
	return s.documentService.PreviewDocumentPDF(ctx, req, statementPreviewMark)
}

// PreviewStatementHTML renders the statement template for the period as HTML
// (marked PREVIEW), for on-screen review. Nothing is saved or stored.
func (s *OwnerStatementService) PreviewStatementHTML(ctx context.Context, tenantID, ownerID domain.ID, period PreviewPeriod, language string) (string, error) {
	req, err := s.statementPreviewRequest(ctx, tenantID, ownerID, period, language)
	if err != nil {
		return "", err
	}
	return s.documentService.PreviewDocumentHTMLWithMark(ctx, req, statementPreviewMark)
}

// statementDocumentData is the generation data for a saved statement's PDF: its
// month, and for a corrected revision the details the template's revision
// header names (when the sent statement it replaces was issued and replaced).
func (s *OwnerStatementService) statementDocumentData(ctx context.Context, statement *ownerDomain.OwnerStatement, period string) map[string]interface{} {
	data := map[string]interface{}{"period": period}
	if statement.RevisionNumber <= 1 || statement.SupersedesStatementID == nil {
		return data
	}
	data["revision_number"] = statement.RevisionNumber
	if original, err := s.financialRepo.GetStatementByID(ctx, statement.TenantID, *statement.SupersedesStatementID); err == nil {
		data["supersedes_created_at"] = original.CreatedAt.Format("02/01/2006")
		if original.SupersededAt != nil {
			data["superseded_at"] = original.SupersededAt.Format("02/01/2006")
		}
	}
	return data
}
