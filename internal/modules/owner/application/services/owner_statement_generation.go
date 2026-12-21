package services

import (
	"context"
	"fmt"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// GenerateStatement generates a financial statement for a specific owner
func (s *OwnerStatementService) GenerateStatement(
	ctx context.Context,
	request GenerateStatementRequest,
) (*GenerateStatementResponse, error) {
	s.logger.Info("Generating owner statement",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "statement_type", Value: request.StatementType},
	)

	// Validate request
	if err := s.validateGenerateRequest(request); err != nil {
		return nil, err
	}

	// Get owner details
	owner, err := s.ownerRepo.GetByID(ctx, request.TenantID, request.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner: %w", err)
	}

	// Set defaults
	currency := request.Currency
	if currency == "" {
		currency = s.config.DefaultCurrency
	}

	// Create the statement
	statement := ownerDomain.NewOwnerStatement(
		request.OwnerID,
		request.TenantID,
		request.GeneratedBy,
		fmt.Sprintf("%s %s", owner.FirstName, owner.LastName),
		owner.Email,
		request.StatementType,
		request.Period,
		currency,
	)

	// Set tax management preferences
	if request.TaxManagement != "" {
		statement.TaxManagement = request.TaxManagement
	} else {
		statement.TaxManagement = ownerDomain.TaxManagementPreference(owner.TaxManagementPreference)
	}

	if request.TaxRate != nil {
		statement.TaxRate = *request.TaxRate
	}

	// Add notes if provided
	if request.Notes != "" {
		statement.Notes = request.Notes
	}

	// P9: link to payment batch when supplied (batch-triggered statements)
	if request.PaymentBatchID != nil {
		statement.PaymentBatchID = request.PaymentBatchID
	}

	// Populate statement with rental incomes, expenses, and adjustments
	if err := s.populateStatementData(ctx, statement, request); err != nil {
		return nil, fmt.Errorf("failed to populate statement data: %w", err)
	}

	// Save the statement. GAP A: the statement number is reserved gap-free,
	// inside the same transaction as the persist, via persistNewStatement.
	if err := s.persistNewStatement(ctx, statement, func(ctx context.Context) error {
		return s.financialRepo.CreateStatement(ctx, statement)
	}); err != nil {
		return nil, fmt.Errorf("failed to create statement: %w", err)
	}

	// Publish domain events
	if err := s.publishStatementEvents(ctx, statement); err != nil {
		s.logger.Warn("Failed to publish statement events",
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Owner statement generated successfully",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "statement_number", Value: statement.StatementNumber},
		domain.Field{Key: "amount_due", Value: statement.AmountDue.Amount},
	)

	// Review by exception: the new draft is finalized (ready to send) when no
	// review rule trips, else held for review with its reasons. It used to be
	// set to the legacy status 'issued' here, which the review step refuses,
	// so no generated statement was ever settled.
	reasons, settleErr := s.settleGenerated(ctx, statement, request.GeneratedBy)
	if settled, err := s.financialRepo.GetStatementByID(ctx, statement.TenantID, statement.ID); err == nil {
		statement = settled
	}

	// The PDF renders in a background render job (bounded concurrency). Without
	// a render queue, or if queuing fails, it renders in a goroutine as before:
	// the document service self-scopes each read/write to the statement's tenant,
	// so the goroutine needs no ambient RLS context of its own.
	if s.documentService != nil && !s.queueStatementPDF(ctx, statement) {
		go func() {
			s.generateStatementPDF(context.Background(), statement)
		}()
	}

	response := &GenerateStatementResponse{
		Statement:     statement,
		ReviewReasons: reasons,
	}

	if settleErr != nil {
		// The statement exists as a draft; the agency reviews it by hand.
		s.logger.Error("Owner statement generated but not settled; it stays a draft",
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "error", Value: settleErr.Error()},
		)
		return response, fmt.Errorf("%w: %v", ErrStatementNotSettled, settleErr)
	}

	return response, nil
}

// GenerateBulkStatements generates statements for multiple owners
func (s *OwnerStatementService) GenerateBulkStatements(
	ctx context.Context,
	request BulkGenerateStatementRequest,
) (*BulkGenerateStatementResponse, error) {
	s.logger.Info("Generating bulk owner statements",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_count", Value: len(request.OwnerIDs)},
		domain.Field{Key: "statement_type", Value: request.StatementType},
	)

	response := &BulkGenerateStatementResponse{
		TotalRequested: len(request.OwnerIDs),
		Statements:     make([]*ownerDomain.OwnerStatement, 0),
		Errors:         make([]StatementError, 0),
	}

	// Generate statement for each owner
	for _, ownerID := range request.OwnerIDs {
		statementReq := GenerateStatementRequest{
			OwnerID:        ownerID,
			StatementType:  request.StatementType,
			Period:         request.Period,
			IncludeOptions: request.IncludeOptions,
			TenantID:       request.TenantID,
			GeneratedBy:    request.GeneratedBy,
			IncludeEmpty:   request.IncludeEmpty,
			PaymentBatchID: request.PaymentBatchID,
		}

		result, err := s.GenerateStatement(ctx, statementReq)
		if err != nil {
			s.logger.Warn("Failed to generate statement for owner",
				domain.Field{Key: "owner_id", Value: ownerID},
				domain.Field{Key: "error", Value: err.Error()},
			)
			response.Errors = append(response.Errors, StatementError{
				OwnerID: ownerID,
				Error:   err.Error(),
			})
			response.TotalFailed++
			continue
		}

		response.Statements = append(response.Statements, result.Statement)
		response.TotalGenerated++
	}

	s.logger.Info("Bulk statement generation completed",
		domain.Field{Key: "total_requested", Value: response.TotalRequested},
		domain.Field{Key: "total_generated", Value: response.TotalGenerated},
		domain.Field{Key: "total_failed", Value: response.TotalFailed},
	)

	return response, nil
}

// StatementExistsForBatchAndOwner returns true when a statement linked to
// (batch_id, owner_id) with a period_start in the given month already exists.
// Used by the P7 auto-statement hook to skip duplicate generation when
// MarkBatchCompleted is called more than once (operator retry or system replay).
//
// The query runs against owner.owner_statements directly via GORM; it is
// read-only and cannot modify data (per project memory rule: no data mutation
// during debugging / idempotency checks).
func (s *OwnerStatementService) StatementExistsForBatchAndOwner(
	ctx context.Context,
	tenantID domain.ID,
	batchID domain.ID,
	ownerID domain.ID,
	periodStart time.Time,
) (bool, error) {
	return s.stmtReader.StatementExistsForBatchAndOwner(ctx, tenantID, batchID, ownerID, periodStart)
}
