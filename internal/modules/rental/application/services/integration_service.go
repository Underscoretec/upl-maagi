package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/rental/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RentalIntegrationService handles integration between rental module and other modules
type RentalIntegrationService struct {
	leaseRepo          rentalDomain.LeaseRepository
	paymentRepo        rentalDomain.RentPaymentRepository
	renterProfileRepo  rentalDomain.RenterProfileRepository
	propertyService    interfaces.PropertyServiceInterface
	paymentService     interfaces.PaymentServiceInterface
	invoiceService     interfaces.InvoiceServiceInterface
	eventBus           domain.EventBus
	logger             domain.Logger
}

// NewRentalIntegrationService creates a new rental integration service
func NewRentalIntegrationService(
	leaseRepo rentalDomain.LeaseRepository,
	paymentRepo rentalDomain.RentPaymentRepository,
	renterProfileRepo rentalDomain.RenterProfileRepository,
	propertyService interfaces.PropertyServiceInterface,
	paymentService interfaces.PaymentServiceInterface,
	invoiceService interfaces.InvoiceServiceInterface,
	eventBus domain.EventBus,
	logger domain.Logger,
) *RentalIntegrationService {
	return &RentalIntegrationService{
		leaseRepo:         leaseRepo,
		paymentRepo:       paymentRepo,
		renterProfileRepo: renterProfileRepo,
		propertyService:   propertyService,
		paymentService:    paymentService,
		invoiceService:    invoiceService,
		eventBus:          eventBus,
		logger:            logger,
	}
}

// Property Integration Methods

// HandlePropertyStatusChange handles property status change events
func (s *RentalIntegrationService) HandlePropertyStatusChange(ctx context.Context, event interfaces.PropertyStatusChangedEvent) error {
	s.logger.Info("Handling property status change",
		domain.Field{Key: "property_id", Value: event.PropertyID},
		domain.Field{Key: "old_status", Value: event.OldStatus},
		domain.Field{Key: "new_status", Value: event.NewStatus},
	)

	// Find active leases for this property
	leases, err := s.leaseRepo.FindByProperty(ctx, event.PropertyID, event.TenantID)
	if err != nil {
		return fmt.Errorf("failed to find leases for property: %w", err)
	}

	// Handle status change based on new status
	switch event.NewStatus {
	case "sold":
		// If property is sold, terminate active leases with proper notice
		for _, lease := range leases {
			if lease.IsActive() {
				// Terminate lease with property sale reason
				if err := lease.Terminate(event.ChangedBy, "Property sold", time.Now().AddDate(0, 0, 30), 30); err != nil {
					s.logger.Error("Failed to terminate lease due to property sale",
						domain.Field{Key: "lease_id", Value: lease.ID},
						domain.Field{Key: "error", Value: err.Error()},
					)
					continue
				}

				// Update lease in repository
				if err := s.leaseRepo.Update(ctx, lease); err != nil {
					s.logger.Error("Failed to update terminated lease",
						domain.Field{Key: "lease_id", Value: lease.ID},
						domain.Field{Key: "error", Value: err.Error()},
					)
				}
			}
		}

	case "under_repair":
		// Property under repair - notify active tenants
		for _, lease := range leases {
			if lease.IsActive() {
				// Create maintenance notification for tenant
				s.notifyTenantOfPropertyMaintenance(ctx, lease, "Property under repair: " + event.Reason)
			}
		}
	}

	return nil
}

// HandlePropertyOwnershipTransfer handles property ownership transfer events
func (s *RentalIntegrationService) HandlePropertyOwnershipTransfer(ctx context.Context, event interfaces.PropertyOwnershipTransferredEvent) error {
	s.logger.Info("Handling property ownership transfer",
		domain.Field{Key: "property_id", Value: event.PropertyID},
		domain.Field{Key: "old_owner", Value: event.OldOwnerID},
		domain.Field{Key: "new_owner", Value: event.NewOwnerID},
	)

	// Find active leases for this property
	leases, err := s.leaseRepo.FindByProperty(ctx, event.PropertyID, event.TenantID)
	if err != nil {
		return fmt.Errorf("failed to find leases for property: %w", err)
	}

	// Notify tenants of ownership change
	// Note: Landlord is derived from property owner, so no lease update needed
	for _, lease := range leases {
		if lease.IsActive() || lease.Status == rentalDomain.LeaseStatusPending {
			// Notify tenant of ownership change
			s.notifyTenantOfOwnershipChange(ctx, lease, event.NewOwnerID)
		}
	}

	return nil
}

// Payment Integration Methods

// HandlePaymentCompleted handles payment completion events
func (s *RentalIntegrationService) HandlePaymentCompleted(ctx context.Context, event interfaces.PaymentCompletedEvent) error {
	s.logger.Info("Handling payment completed",
		domain.Field{Key: "payment_id", Value: event.PaymentID},
		domain.Field{Key: "amount", Value: event.Amount.Amount},
		domain.Field{Key: "payment_type", Value: event.PaymentType},
	)

	// If this is a rental payment, update the corresponding rent payment record
	if event.LeaseID != nil {
		payments, err := s.paymentRepo.FindByLease(ctx, *event.LeaseID, event.TenantID)
		if err != nil {
			return fmt.Errorf("failed to find rent payments for lease: %w", err)
		}

		// Find the matching payment and mark as paid
		for _, payment := range payments {
			// Match by amount and due date (approximation)
			if payment.AmountDue.Amount == event.Amount.Amount && payment.Status == rentalDomain.PaymentStatusPending {
				if err := payment.MarkAsPaid(domain.NewID()); err != nil {
					s.logger.Error("Failed to mark rent payment as paid",
						domain.Field{Key: "rent_payment_id", Value: payment.ID},
						domain.Field{Key: "error", Value: err.Error()},
					)
					continue
				}
				// Link back to the settling financial.payments row so readers (e.g.
				// the renter portal's payment history) can recover fields — like
				// payment_method — that this handler doesn't carry over itself.
				paymentID := event.PaymentID
				payment.PaymentID = &paymentID

				if err := s.paymentRepo.Update(ctx, payment); err != nil {
					s.logger.Error("Failed to update rent payment",
						domain.Field{Key: "rent_payment_id", Value: payment.ID},
						domain.Field{Key: "error", Value: err.Error()},
					)
				}
				break
			}
		}

		// Update invoice if exists
		if event.InvoiceID != nil {
			if err := s.invoiceService.MarkInvoiceAsPaid(ctx, *event.InvoiceID, event.PaymentID, event.TenantID); err != nil {
				s.logger.Error("Failed to mark invoice as paid",
					domain.Field{Key: "invoice_id", Value: *event.InvoiceID},
					domain.Field{Key: "error", Value: err.Error()},
				)
			}
		}
	}

	return nil
}

// HandlePaymentFailed handles payment failure events
func (s *RentalIntegrationService) HandlePaymentFailed(ctx context.Context, event interfaces.PaymentFailedEvent) error {
	s.logger.Info("Handling payment failed",
		domain.Field{Key: "payment_id", Value: event.PaymentID},
		domain.Field{Key: "failure_reason", Value: event.FailureReason},
	)

	// If this is a rental payment, mark as failed and potentially trigger late fees
	if event.LeaseID != nil {
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, *event.LeaseID, event.TenantID)
		if err != nil {
			return fmt.Errorf("failed to get lease: %w", err)
		}

		// Find corresponding rent payment
		payments, err := s.paymentRepo.FindByLease(ctx, *event.LeaseID, event.TenantID)
		if err != nil {
			return fmt.Errorf("failed to find rent payments: %w", err)
		}

		for _, payment := range payments {
			if payment.AmountDue.Amount == event.Amount.Amount && payment.Status == rentalDomain.PaymentStatusPending {
				// Mark payment as failed
				payment.Status = rentalDomain.PaymentStatusFailed
				payment.FailureReason = &event.FailureReason
				payment.UpdatedAt = time.Now()

				if err := s.paymentRepo.Update(ctx, payment); err != nil {
					s.logger.Error("Failed to update failed rent payment",
						domain.Field{Key: "rent_payment_id", Value: payment.ID},
						domain.Field{Key: "error", Value: err.Error()},
					)
				}

				// Calculate and apply late fees if payment is overdue
				if time.Now().After(payment.DueDate) {
					lateFee := lease.LeaseTerms.CalculateLateFee(payment.AmountDue)
					if lateFee.Amount > 0 {
						err := payment.ApplyLateFee(lateFee, domain.NewID())
						if err != nil {
							s.logger.Error("Failed to apply late fee", 
								domain.Field{Key: "payment_id", Value: payment.ID},
								domain.Field{Key: "error", Value: err.Error()},
							)
						}

						if err := s.paymentRepo.Update(ctx, payment); err != nil {
							s.logger.Error("Failed to apply late fee",
								domain.Field{Key: "rent_payment_id", Value: payment.ID},
								domain.Field{Key: "error", Value: err.Error()},
							)
						}
					}
				}

				// Notify tenant of failed payment
				s.notifyTenantOfFailedPayment(ctx, lease, payment, event.FailureReason)
				break
			}
		}
	}

	return nil
}

// HandlePaymentRefunded handles payment refund events
func (s *RentalIntegrationService) HandlePaymentRefunded(ctx context.Context, event interfaces.PaymentRefundedEvent) error {
	s.logger.Info("Handling payment refunded",
		domain.Field{Key: "payment_id", Value: event.PaymentID},
		domain.Field{Key: "refund_amount", Value: event.RefundAmount.Amount},
	)

	// If this involves a security deposit refund, update lease records
	if event.LeaseID != nil && event.PaymentType == "deposit" {
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, *event.LeaseID, event.TenantID)
		if err != nil {
			return fmt.Errorf("failed to get lease: %w", err)
		}

		// Record security deposit refund in lease metadata
		if lease.RentalConditions.Metadata == nil {
			lease.RentalConditions.Metadata = make(map[string]interface{})
		}
		lease.RentalConditions.Metadata["security_deposit_refunded"] = true
		lease.RentalConditions.Metadata["security_deposit_refund_amount"] = event.RefundAmount.Amount
		lease.RentalConditions.Metadata["security_deposit_refund_date"] = event.RefundedAt

		if err := s.leaseRepo.Update(ctx, lease); err != nil {
			s.logger.Error("Failed to update lease with refund information",
				domain.Field{Key: "lease_id", Value: lease.ID},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	return nil
}

// Lease Lifecycle Methods

// NotifyLeaseActivated notifies other modules when a lease is activated
func (s *RentalIntegrationService) NotifyLeaseActivated(ctx context.Context, lease *rentalDomain.Lease) error {
	s.logger.Info("Notifying lease activated",
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "property_id", Value: lease.PropertyID},
	)

	// Update property status to rented
	if err := s.propertyService.ChangePropertyStatus(ctx, lease.PropertyID, "rented", "Property leased", lease.UpdatedBy, lease.TenantID); err != nil {
		s.logger.Error("Failed to update property status to rented",
			domain.Field{Key: "property_id", Value: lease.PropertyID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Don't fail the entire operation if property update fails
	}

	// Create initial rent payment schedule
	if err := s.createRentPaymentSchedule(ctx, lease); err != nil {
		s.logger.Error("Failed to create rent payment schedule",
			domain.Field{Key: "lease_id", Value: lease.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	// TODO: Implement event publishing once domain events are properly defined
	s.logger.Info("Lease activated", 
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "property_id", Value: lease.PropertyID},
	)

	return nil
}

// NotifyLeaseTerminated notifies other modules when a lease is terminated
func (s *RentalIntegrationService) NotifyLeaseTerminated(ctx context.Context, lease *rentalDomain.Lease) error {
	s.logger.Info("Notifying lease terminated",
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "property_id", Value: lease.PropertyID},
	)

	// Update property status to available
	if err := s.propertyService.ChangePropertyStatus(ctx, lease.PropertyID, "available", "Lease terminated", lease.UpdatedBy, lease.TenantID); err != nil {
		s.logger.Error("Failed to update property status to available",
			domain.Field{Key: "property_id", Value: lease.PropertyID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	// Process security deposit refund if applicable
	if err := s.processSecurityDepositRefund(ctx, lease); err != nil {
		s.logger.Error("Failed to process security deposit refund",
			domain.Field{Key: "lease_id", Value: lease.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	// TODO: Implement event publishing once domain events are properly defined
	s.logger.Info("Lease terminated", 
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "property_id", Value: lease.PropertyID},
	)

	return nil
}

// NotifyLeaseRenewed notifies other modules when a lease is renewed
func (s *RentalIntegrationService) NotifyLeaseRenewed(ctx context.Context, oldLease, newLease *rentalDomain.Lease) error {
	s.logger.Info("Notifying lease renewed",
		domain.Field{Key: "old_lease_id", Value: oldLease.ID},
		domain.Field{Key: "new_lease_id", Value: newLease.ID},
	)

	// Create payment schedule for new lease
	if err := s.createRentPaymentSchedule(ctx, newLease); err != nil {
		s.logger.Error("Failed to create rent payment schedule for renewed lease",
			domain.Field{Key: "lease_id", Value: newLease.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	// TODO: Implement event publishing once domain events are properly defined
	s.logger.Info("Lease renewed", 
		domain.Field{Key: "old_lease_id", Value: oldLease.ID},
		domain.Field{Key: "new_lease_id", Value: newLease.ID},
	)

	return nil
}

// Helper Methods

// createRentPaymentSchedule creates payment schedule for a lease
func (s *RentalIntegrationService) createRentPaymentSchedule(ctx context.Context, lease *rentalDomain.Lease) error {
	schedule := lease.GeneratePaymentSchedule()
	
	for _, scheduledPayment := range schedule.Payments {
		rentPayment, err := rentalDomain.NewRentPayment(
			lease.ID,
			scheduledPayment.Amount,
			scheduledPayment.DueDate,
			lease.TenantID,
			lease.UpdatedBy,
		)
		if err != nil {
			return fmt.Errorf("failed to create rent payment: %w", err)
		}

		if err := s.paymentRepo.Create(ctx, rentPayment); err != nil {
			return fmt.Errorf("failed to save rent payment: %w", err)
		}
	}

	return nil
}

// processSecurityDepositRefund handles security deposit refund logic
func (s *RentalIntegrationService) processSecurityDepositRefund(ctx context.Context, lease *rentalDomain.Lease) error {
	// Check if security deposit should be refunded
	if lease.SecurityDeposit.Amount > 0 {
		// In a real implementation, this would check for damages, unpaid rent, etc.
		refundAmount := lease.SecurityDeposit

		// Create refund request (placeholder - would integrate with actual payment service)
		s.logger.Info("Security deposit refund initiated",
			domain.Field{Key: "lease_id", Value: lease.ID},
			domain.Field{Key: "amount", Value: refundAmount.Amount},
		)
	}

	return nil
}

// Notification helper methods (placeholders for actual notification service integration)

func (s *RentalIntegrationService) notifyTenantOfPropertyMaintenance(ctx context.Context, lease *rentalDomain.Lease, message string) {
	s.logger.Info("Notifying renter of property maintenance",
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "renter_id", Value: lease.RenterID},
		domain.Field{Key: "message", Value: message},
	)
}

func (s *RentalIntegrationService) notifyTenantOfOwnershipChange(ctx context.Context, lease *rentalDomain.Lease, newOwnerID domain.ID) {
	s.logger.Info("Notifying renter of ownership change",
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "renter_id", Value: lease.RenterID},
		domain.Field{Key: "new_owner_id", Value: newOwnerID},
	)
}

func (s *RentalIntegrationService) notifyTenantOfFailedPayment(ctx context.Context, lease *rentalDomain.Lease, payment *rentalDomain.RentPayment, reason string) {
	s.logger.Info("Notifying tenant of failed payment",
		domain.Field{Key: "lease_id", Value: lease.ID},
		domain.Field{Key: "payment_id", Value: payment.ID},
		domain.Field{Key: "reason", Value: reason},
	)
}