package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// assembleInvoice validates the request and builds a fully-computed but NOT
// persisted invoice — defaults, optional fields, related entities, metadata, and
// line items (totals recalculated by AddItem). Shared by CreateInvoice and the
// draft/proforma HTML preview so both produce an identical invoice ("what you
// preview is what gets issued").
func (s *InvoiceService) assembleInvoice(request CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (*domain.Invoice, error) {
	if err := s.validateCreateRequest(request); err != nil {
		return nil, err
	}

	currency := request.Currency
	if currency == "" {
		currency = s.config.DefaultCurrency
	}

	dueDate := time.Now().UTC().AddDate(0, 0, s.config.DefaultDueDays)
	if request.DueDate != nil {
		dueDate = *request.DueDate
	}

	invoiceType := domain.InvoiceTypeRental
	if request.Type != "" {
		invoiceType = domain.InvoiceType(request.Type)
	}

	invoice := domain.NewInvoice(
		request.ClientID,
		tenantID,
		createdBy,
		request.ClientName,
		request.Title,
		dueDate,
		currency,
		invoiceType,
	)

	if request.Description != "" {
		invoice.Description = request.Description
	}
	if request.ClientEmail != "" {
		invoice.ClientEmail = request.ClientEmail
	}
	if request.ClientPhone != "" {
		invoice.ClientPhone = request.ClientPhone
	}
	if request.PaymentTerms != "" {
		invoice.PaymentTerms = request.PaymentTerms
	} else {
		invoice.PaymentTerms = s.config.DefaultPaymentTerms
	}
	if request.Template != "" {
		invoice.Template = request.Template
	} else {
		invoice.Template = s.config.DefaultTemplate
	}
	if request.Language != "" {
		invoice.Language = request.Language
	} else if s.config.DefaultLanguage != "" {
		invoice.Language = s.config.DefaultLanguage
	}
	if request.Notes != "" {
		invoice.Notes = request.Notes
	}
	if request.Terms != "" {
		invoice.Terms = request.Terms
	}
	if request.TaxRate > 0 {
		invoice.TaxRate = request.TaxRate
	}
	if request.TaxType != "" {
		invoice.TaxType = request.TaxType
	}

	invoice.PropertyID = request.PropertyID
	invoice.ContractID = request.ContractID
	if request.LeaseID != nil && !request.LeaseID.IsEmpty() {
		// A lease invoice is read through lease_id (payments, ledger posting,
		// notices); contract_id is kept in step for the readers that still use it.
		invoice.LeaseID = request.LeaseID
		if invoice.ContractID == nil {
			invoice.ContractID = request.LeaseID
		}
	}
	invoice.PeriodStart = request.PeriodStart
	invoice.PeriodEnd = request.PeriodEnd
	invoice.ProjectID = request.ProjectID

	invoice.RecurringScheduleID = request.RecurringScheduleID
	invoice.ScheduleOccurrence = request.ScheduleOccurrence

	if request.Tags != nil {
		invoice.Tags = request.Tags
	}
	if request.Metadata != nil {
		if jsonBytes, err := json.Marshal(request.Metadata); err == nil {
			invoice.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}

	for _, itemRequest := range request.Items {
		if err := invoice.AddItem(
			itemRequest.Description,
			itemRequest.Quantity,
			itemRequest.UnitPrice,
			itemRequest.TaxRate,
		); err != nil {
			return nil, fmt.Errorf("failed to add invoice item: %w", err)
		}
		if itemRequest.Kind != "" {
			invoice.Items[len(invoice.Items)-1].Kind = itemRequest.Kind
		}
	}

	return invoice, nil
}

// CreateInvoice creates a new invoice
func (s *InvoiceService) CreateInvoice(
	ctx context.Context,
	request CreateInvoiceRequest,
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
) (*domain.Invoice, error) {
	s.logger.Info("Creating new invoice",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "client_id", Value: request.ClientID},
		sharedDomain.Field{Key: "title", Value: request.Title},
	)

	// Assemble the invoice (validate + defaults + line items). Shared with the
	// draft/proforma HTML preview so "what you preview is what gets issued".
	invoice, err := s.assembleInvoice(request, tenantID, createdBy)
	if err != nil {
		return nil, err
	}

	// Persist the invoice + its numbering reservation + its outbox events
	// atomically. When the sqlc pilot write path is on, this runs on ONE pgx
	// RunInTenantTx; otherwise the unchanged GORM transaction below.
	// Persist the invoice + its numbering reservation + its outbox events
	// atomically on ONE pgx RunInTenantTx (Phase 0 — §5.5a; the GORM write path
	// was retired). Preview (assembleInvoice without CreateInvoice) never reaches
	// here, so previewing does not consume a sequence number.
	err = s.createInvoiceOnPgx(ctx, invoice, request, tenantID)

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	// If this invoice is for a transaction, link them (external operation)
	if request.TransactionID != nil {
		if err := s.linkInvoiceToTransaction(ctx, invoice.ID, *request.TransactionID); err != nil {
			s.logger.Warn("Failed to link invoice to transaction",
				sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
				sharedDomain.Field{Key: "transaction_id", Value: *request.TransactionID},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	s.logger.Info("Invoice created successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
		sharedDomain.Field{Key: "invoice_number", Value: invoice.InvoiceNumber},
		sharedDomain.Field{Key: "total_amount", Value: invoice.TotalAmount.Amount},
	)

	// PDF rendering is event-driven (Option A): the invoice.created event emitted
	// in the transaction above is consumed by the financial InvoicePDFEventHandler,
	// which renders idempotently via the Documents path with inbox-idempotency +
	// NATS retry + DLQ. The former fire-and-forget goroutine here was removed to
	// make rendering single-path and resilient (no double-render, no lost PDF on
	// transient failure).

	return invoice, nil
}

// createInvoiceOnPgx is the driver-agnostic WRITE path: it assigns the number,
// persists the invoice + line items, and emits the outbox events (the aggregate
// events + invoice.created) on ONE TxManager.WithinTenantTx (its own RLS
// context), so they commit atomically and a rollback releases the reserved
// number (gap-free). The client code is a cross-module GORM/RLS read, so it is
// resolved BEFORE the tx; only the counter reservation, invoice/item inserts,
// and outbox inserts run in-tx (the writer, numberer, and outbox resolve the
// transaction from ctx).
func (s *InvoiceService) createInvoiceOnPgx(
	ctx context.Context,
	invoice *domain.Invoice,
	request CreateInvoiceRequest,
	tenantID sharedDomain.ID,
) error {
	clientCode := s.numberer.ResolveClientCode(ctx, tenantID, invoice.ClientID)

	if err := s.tx.WithinTenantTx(ctx, tenantID.String(),
		func(ctx context.Context) error {
			number, err := s.numberer.Next(ctx, tenantID, clientCode, docRef(invoice.LeaseID, invoice.PropertyID, nil))
			if err != nil {
				return fmt.Errorf("failed to assign invoice number (pgx): %w", err)
			}
			invoice.InvoiceNumber = number

			if err := s.pgxWriter.CreateInvoice(ctx, invoice); err != nil {
				return fmt.Errorf("failed to create invoice (pgx): %w", err)
			}

			// Aggregate events + invoice.created ride the same tx (the outbox
			// resolves it from ctx), so nothing is emitted for an uncommitted
			// invoice — matching the GORM path exactly.
			for _, event := range invoice.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox (pgx): %w", err)
				}
			}
			createdEvent := BuildInvoiceCreatedEvent(invoice, request.AutoSend)
			if err := s.outboxStore.SaveEventCtx(ctx, createdEvent); err != nil {
				return fmt.Errorf("failed to save invoice.created event to outbox (pgx): %w", err)
			}
			return nil
		}); err != nil {
		return err
	}

	// Marker so a soak can confirm the pgx write path actually ran (the number
	// alone can't — numbering yields a scheme number on both paths).
	s.logger.Info("Created invoice via pgx write path",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
		sharedDomain.Field{Key: "invoice_number", Value: invoice.InvoiceNumber},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})
	return nil
}

// updateInvoiceAndEventsOnPgx persists an already-mutated invoice (status
// transition: send/mark-paid/cancel) plus the domain events it accumulated, on
// ONE TxManager.WithinTenantTx — the driver-agnostic equivalent of the GORM
// RunInTransaction+outboxStore.SaveEvent pattern these call sites used before
// (Phase B, Bundle 4; mirrors createInvoiceOnPgx's shape). Self-contained: no
// ledger/account write shares this tx (see InvoiceRepository.Save's doc
// comment for the one call path — PaymentCorrelationService — that still does,
// and is out of scope here).
func (s *InvoiceService) updateInvoiceAndEventsOnPgx(ctx context.Context, invoice *domain.Invoice, tenantID sharedDomain.ID) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(),
		func(ctx context.Context) error {
			if err := s.pgxWriter.UpdateInvoice(ctx, invoice); err != nil {
				return fmt.Errorf("failed to update invoice (pgx): %w", err)
			}
			for _, event := range invoice.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox (pgx): %w", err)
				}
			}
			return nil
		})
}

// UpdateInvoiceStatus updates the status of an invoice
func (s *InvoiceService) UpdateInvoiceStatus(
	ctx context.Context,
	invoiceID sharedDomain.ID,
	status domain.InvoiceStatus,
	notes string,
	tenantID, userID sharedDomain.ID,
) (*domain.Invoice, error) {
	s.logger.Info("Updating invoice status",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "new_status", Value: status},
		sharedDomain.Field{Key: "changed_by", Value: userID},
	)

	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Validate tenant ownership
	if invoice.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found or access denied")
	}

	if err := invoice.UpdateStatus(status, &userID, notes, ""); err != nil {
		return nil, err
	}

	if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
		return nil, fmt.Errorf("failed to update invoice: %w", err)
	}

	if status == domain.InvoiceStatusCancelled {
		s.releaseCancelledCharge(ctx, invoice, tenantID, userID)
	}

	// Publish status change event
	if err := s.publishStatusChangeEvent(ctx, invoice, status, userID); err != nil {
		s.logger.Warn("Failed to publish invoice status change event",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Invoice status updated successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "status", Value: status},
	)

	return invoice, nil
}

// SendInvoice sends an invoice to the specified recipient
func (s *InvoiceService) SendInvoice(
	ctx context.Context,
	invoiceID sharedDomain.ID,
	recipientEmail string,
	message string,
	sendCopy bool,
	tenantID, userID sharedDomain.ID,
) (*domain.Invoice, error) {
	s.logger.Info("Sending invoice",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "recipient", Value: recipientEmail},
	)

	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Validate tenant ownership
	if invoice.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found or access denied")
	}

	// Update status to sent
	if err := invoice.Send(time.Now(), recipientEmail, userID); err != nil {
		return nil, err
	}

	// Persist the update + its events atomically on ONE pgx tx (Phase B, Bundle
	// 4 — the GORM transaction wrapper was retired; see updateInvoiceAndEventsOnPgx).
	if err := s.updateInvoiceAndEventsOnPgx(ctx, invoice, tenantID); err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	// Auto-post charge to renter's ledger account (non-blocking)
	go s.autoPostChargeForInvoice(invoice, tenantID, userID)

	s.logger.Info("Invoice sent successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
	)

	return invoice, nil
}

// MarkInvoicePaid marks an invoice as paid
func (s *InvoiceService) MarkInvoicePaid(
	ctx context.Context,
	invoiceID sharedDomain.ID,
	paymentMethod string,
	paymentReference string,
	paymentDate time.Time,
	notes string,
	metadata sharedDomain.JSONMap,
	tenantID, userID sharedDomain.ID,
) (*domain.Invoice, error) {
	s.logger.Info("Marking invoice as paid",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "payment_method", Value: paymentMethod},
		sharedDomain.Field{Key: "payment_reference", Value: paymentReference},
	)

	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Validate tenant ownership
	if invoice.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found or access denied")
	}

	// Record a real payment (payment row, allocation, ledger post, receipt) when
	// the settlement service is wired. Flipping the status alone left the renter
	// account in arrears with no payment against the charge.
	if s.settler != nil {
		return s.markPaidThroughSettlement(ctx, invoice, paymentMethod, paymentReference, paymentDate, notes, tenantID, userID)
	}

	// Mark as paid with payment details
	if err := invoice.MarkAsPaid(paymentDate, paymentMethod, paymentReference, userID); err != nil {
		return nil, err
	}

	// Add notes if provided
	if notes != "" {
		invoice.Notes = notes
	}

	// Add metadata if provided
	if metadata != nil {
		if jsonBytes, err := json.Marshal(metadata); err == nil {
			invoice.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}

	// Persist the update + its events atomically on ONE pgx tx (Phase B, Bundle
	// 4 — the GORM transaction wrapper was retired; see updateInvoiceAndEventsOnPgx).
	if err := s.updateInvoiceAndEventsOnPgx(ctx, invoice, tenantID); err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Invoice marked as paid successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "status", Value: invoice.Status},
	)

	return invoice, nil
}

// CancelInvoice cancels an invoice
func (s *InvoiceService) CancelInvoice(
	ctx context.Context,
	invoiceID sharedDomain.ID,
	tenantID, userID sharedDomain.ID,
) (*domain.Invoice, error) {
	s.logger.Info("Cancelling invoice",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "cancelled_by", Value: userID},
	)

	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Validate tenant ownership
	if invoice.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found or access denied")
	}

	if err := invoice.Cancel("User requested cancellation", userID); err != nil {
		return nil, err
	}

	// Persist the update + its events atomically on ONE pgx tx (Phase B, Bundle
	// 4 — the GORM transaction wrapper was retired; see updateInvoiceAndEventsOnPgx).
	if err := s.updateInvoiceAndEventsOnPgx(ctx, invoice, tenantID); err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.releaseCancelledCharge(ctx, invoice, tenantID, userID)

	s.logger.Info("Invoice cancelled successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
	)

	return invoice, nil
}

// ProcessOverdueInvoices automatically marks invoices as overdue
func (s *InvoiceService) ProcessOverdueInvoices(ctx context.Context, tenantID, userID sharedDomain.ID) (*ProcessOverdueResult, error) {
	s.logger.Info("Processing overdue invoices",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "user_id", Value: userID},
	)

	result := &ProcessOverdueResult{
		ProcessedInvoiceIDs: []sharedDomain.ID{},
		Errors:              []string{},
	}

	if !s.config.AutoMarkOverdue {
		s.logger.Debug("Auto mark overdue is disabled")
		return result, nil
	}

	// Get sent invoices that might be overdue
	sentInvoices, _, err := s.invoiceRepo.GetByStatus(ctx, domain.InvoiceStatusSent, tenantID, 1000, 0)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to get sent invoices: %v", err))
		return result, nil
	}

	partialInvoices, _, err := s.invoiceRepo.GetByStatus(ctx, domain.InvoiceStatusPartial, tenantID, 1000, 0)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to get partial invoices: %v", err))
		return result, nil
	}

	allInvoices := append(sentInvoices, partialInvoices...)

	for _, invoice := range allInvoices {
		if invoice.IsOverdue() {
			if err := invoice.MarkAsOverdue(); err != nil {
				errMsg := fmt.Sprintf("Failed to mark invoice %s as overdue: %v", invoice.ID.String(), err)
				result.Errors = append(result.Errors, errMsg)
				s.logger.Warn(errMsg)
				continue
			}

			if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
				errMsg := fmt.Sprintf("Failed to update overdue invoice %s: %v", invoice.ID.String(), err)
				result.Errors = append(result.Errors, errMsg)
				s.logger.Error(errMsg)
				continue
			}

			result.ProcessedCount++
			result.ProcessedInvoiceIDs = append(result.ProcessedInvoiceIDs, invoice.ID)

			// Send notification (placeholder logic)
			if s.config.AutoSendReminders {
				result.NotificationsSent++
			}
		}
	}

	s.logger.Info("Processed overdue invoices",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "processed_count", Value: result.ProcessedCount},
		sharedDomain.Field{Key: "notifications_sent", Value: result.NotificationsSent},
	)

	return result, nil
}

// InvoiceSettler records a received payment against an invoice (payment row,
// allocation, ledger post, receipt). Satisfied by *InvoicePaymentService.
type InvoiceSettler interface {
	RecordInvoicePayment(ctx context.Context, in RecordInvoicePaymentInput) (RecordInvoicePaymentResult, error)
}

// SetInvoiceSettler wires the settlement service used by MarkInvoicePaid.
func (s *InvoiceService) SetInvoiceSettler(settler InvoiceSettler) {
	s.settler = settler
}

// markPaidThroughSettlement settles the invoice's outstanding balance by
// recording a payment, then returns the reloaded invoice. A cheque or bank
// payment may be staged for clearance, in which case the invoice stays unpaid
// until it clears.
func (s *InvoiceService) markPaidThroughSettlement(
	ctx context.Context,
	invoice *domain.Invoice,
	paymentMethod, paymentReference string,
	paymentDate time.Time,
	notes string,
	tenantID, userID sharedDomain.ID,
) (*domain.Invoice, error) {
	switch invoice.Status {
	case domain.InvoiceStatusCancelled:
		return nil, sharedDomain.NewDomainError("cannot_pay_cancelled", "Cannot mark cancelled invoice as paid")
	case domain.InvoiceStatusPaid:
		return nil, sharedDomain.NewDomainError("already_paid", "Invoice is already paid")
	}
	if invoice.ClientID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invoice_has_no_client", "Invoice has no client to record a payment for")
	}

	outstanding := invoice.TotalAmount.Amount - invoice.PaidAmount.Amount
	if outstanding <= 0 {
		return nil, sharedDomain.NewDomainError("nothing_outstanding", "Invoice has no outstanding balance")
	}

	invoiceID := invoice.ID
	in := RecordInvoicePaymentInput{
		TenantID:        tenantID,
		ClientID:        invoice.ClientID,
		By:              userID,
		Amount:          sharedDomain.Money{Amount: outstanding, Currency: invoice.TotalAmount.Currency},
		Method:          paymentMethod,
		ReceiptRef:      paymentReference,
		Description:     notes,
		PaidAt:          paymentDate,
		InvoiceID:       &invoiceID,
		GenerateReceipt: true,
	}
	if _, err := s.settler.RecordInvoicePayment(ctx, in); err != nil {
		return nil, err
	}

	updated, err := s.invoiceRepo.GetByID(ctx, invoice.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload invoice after payment: %w", err)
	}
	s.logger.Info("Invoice settled through a recorded payment",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
		sharedDomain.Field{Key: "status", Value: updated.Status},
	)
	return updated, nil
}

// InvoiceChargeReverser releases the unpaid part of a cancelled invoice's charge
// on the renter account. Satisfied by *InvoiceLedgerPoster.
type InvoiceChargeReverser interface {
	ReverseUnpaidCharge(ctx context.Context, invoice *domain.Invoice, tenantID, postedBy sharedDomain.ID) error
}

// SetInvoiceChargeReverser wires the ledger release used when an invoice is cancelled.
func (s *InvoiceService) SetInvoiceChargeReverser(r InvoiceChargeReverser) {
	s.chargeReverser = r
}

// releaseCancelledCharge is best-effort: the cancellation is already saved, so a
// ledger problem is logged rather than failing the request.
func (s *InvoiceService) releaseCancelledCharge(ctx context.Context, invoice *domain.Invoice, tenantID, userID sharedDomain.ID) {
	if s.chargeReverser == nil {
		return
	}
	if err := s.chargeReverser.ReverseUnpaidCharge(ctx, invoice, tenantID, userID); err != nil {
		s.logger.Warn("Failed to release the renter charge of a cancelled invoice",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}
