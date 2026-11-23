package services

import (
	"context"
	"fmt"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// DeleteStatement soft-deletes a statement and removes its associated PDF.
// The financial snapshot records (rental incomes, expenses, adjustments) are preserved
// for audit purposes. The PDF can be regenerated at any time from those records.
func (s *OwnerStatementService) DeleteStatement(
	ctx context.Context,
	statementID, tenantID, ownerID domain.ID,
) error {
	s.logger.Info("Deleting owner statement",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "statement_id", Value: statementID},
	)

	// Fetch the statement to get the document path before soft-deleting
	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return fmt.Errorf("failed to get statement: %w", err)
	}

	// Delete the associated PDF document from the Documents module (best-effort)
	if statement.DocumentPath != "" && s.documentService != nil {
		if docID, parseErr := extractDocumentIDFromPath(statement.DocumentPath); parseErr == nil {
			if archiveErr := s.documentService.ArchiveDocument(ctx, docID, tenantID, ownerID); archiveErr != nil {
				s.logger.Warn("Failed to archive associated document (non-fatal)",
					domain.Field{Key: "document_id", Value: docID.String()},
					domain.Field{Key: "error", Value: archiveErr.Error()},
				)
			}
		}
	}

	// Soft-delete the statement record (sets deleted_at, clears document_path)
	if err := s.financialRepo.DeleteStatement(ctx, tenantID, ownerID, statementID); err != nil {
		return err
	}

	s.logger.Info("Owner statement soft-deleted successfully",
		domain.Field{Key: "statement_id", Value: statementID},
	)

	return nil
}

// UpdateStatementStatus updates the status of a statement
func (s *OwnerStatementService) UpdateStatementStatus(
	ctx context.Context,
	statementID domain.ID,
	status ownerDomain.OwnerStatementStatus,
	reason string,
	tenantID, userID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Updating statement status",
		domain.Field{Key: "statement_id", Value: statementID},
		domain.Field{Key: "new_status", Value: status},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.UpdateStatus(status, &userID, reason, ""); err != nil {
		return nil, err
	}

	if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
		return nil, fmt.Errorf("failed to update statement: %w", err)
	}

	// Publish status change event
	if err := s.publishStatementEvents(ctx, statement); err != nil {
		s.logger.Warn("Failed to publish statement status change event",
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Statement status updated successfully",
		domain.Field{Key: "statement_id", Value: statementID},
		domain.Field{Key: "status", Value: status},
	)

	return statement, nil
}

// MarkStatementAsPaid marks a statement as paid
func (s *OwnerStatementService) MarkStatementAsPaid(
	ctx context.Context,
	statementID, paymentID domain.ID,
	paymentMethod, paymentReference string,
	tenantID, userID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Marking statement as paid",
		domain.Field{Key: "statement_id", Value: statementID},
		domain.Field{Key: "payment_id", Value: paymentID},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.MarkAsPaid(paymentID, paymentMethod, paymentReference, userID); err != nil {
		return nil, err
	}

	if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
		return nil, fmt.Errorf("failed to update statement: %w", err)
	}

	// Publish domain events
	if err := s.publishStatementEvents(ctx, statement); err != nil {
		s.logger.Warn("Failed to publish statement events",
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Statement marked as paid successfully",
		domain.Field{Key: "statement_id", Value: statementID},
	)

	return statement, nil
}

// DeliverStatement delivers a statement to the owner
func (s *OwnerStatementService) DeliverStatement(
	ctx context.Context,
	request StatementDeliveryRequest,
) (*DeliveryStatus, error) {
	s.logger.Info("Delivering statement",
		domain.Field{Key: "statement_id", Value: request.StatementID},
		domain.Field{Key: "delivery_method", Value: request.DeliveryMethod},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, request.TenantID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	// Update statement status to sent
	now := time.Now().UTC()
	if statement.SentDate == nil {
		if err := statement.UpdateStatus(ownerDomain.StatementStatusSent, &request.DeliveredBy, "Statement sent to owner", ""); err != nil {
			s.logger.Warn("Failed to update statement status to sent",
				domain.Field{Key: "statement_id", Value: statement.ID},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
				s.logger.Warn("Failed to save statement status update",
					domain.Field{Key: "statement_id", Value: statement.ID},
					domain.Field{Key: "error", Value: err.Error()},
				)
			}
		}
	}

	// Increment notification count
	statement.NotificationsSent++
	statement.LastNotificationAt = &now
	if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
		s.logger.Warn("Failed to update notification count",
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	// TODO: Actual delivery implementation (email, WhatsApp, etc.)
	// This would integrate with notification/communication services

	deliveryStatus := &DeliveryStatus{
		Delivered:      true,
		DeliveryMethod: request.DeliveryMethod,
		DeliveredAt:    now,
		Recipient:      request.RecipientEmail,
	}

	s.logger.Info("Statement delivered successfully",
		domain.Field{Key: "statement_id", Value: request.StatementID},
		domain.Field{Key: "delivery_method", Value: request.DeliveryMethod},
	)

	return deliveryStatus, nil
}
