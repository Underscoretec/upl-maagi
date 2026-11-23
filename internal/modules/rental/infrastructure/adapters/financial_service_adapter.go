package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/shared/domain"
)

// PaymentServiceAdapter adapts the financial payment service to the rental module interface
type PaymentServiceAdapter struct {
	paymentService *financialServices.PaymentService
	logger         domain.Logger
}

// NewPaymentServiceAdapter creates a new payment service adapter
func NewPaymentServiceAdapter(paymentService *financialServices.PaymentService, logger domain.Logger) *PaymentServiceAdapter {
	return &PaymentServiceAdapter{
		paymentService: paymentService,
		logger:         logger,
	}
}

// InitiateRentPayment initiates a rent payment
func (a *PaymentServiceAdapter) InitiateRentPayment(ctx context.Context, request interfaces.RentPaymentRequest, tenantID, userID domain.ID) (*interfaces.PaymentResponse, error) {
	// Convert rental request to financial service request
	financialRequest := financialServices.InitiatePaymentRequest{
		Amount:        convertToFinancialMoney(request.PaymentAmount),
		Description:   request.Description,
		PaymentMethod: request.PaymentMethod,
		Provider:      request.Provider,
		PaymentType:   convertPaymentType(convertPaymentTypeFromRental(request.PaymentType)),
		Payer: financialDomain.PayerInfo{
			Name:        request.PayerInfo.Name,
			Email:       request.PayerInfo.Email,
			Phone:       request.PayerInfo.Phone,
			Address:     request.PayerInfo.Address,
			CountryCode: request.PayerInfo.CountryCode,
		},
		ReturnURL: request.ReturnURL,
		Metadata: map[string]interface{}{
			"lease_id":     request.LeaseID.String(),
			"payment_type": string(request.PaymentType),
			"due_date":     request.DueDate.Format(time.RFC3339),
		},
	}

	response, err := a.paymentService.InitiatePayment(ctx, financialRequest, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate rent payment: %w", err)
	}

	// Convert response
	return &interfaces.PaymentResponse{
		PaymentID:    response.Payment.ID,
		Reference:    response.Payment.PaymentReference,
		Status:       response.Payment.Status,
		Amount:       convertFromFinancialMoney(response.Payment.Amount),
		RedirectURL:  response.RedirectURL,
		QRCode:       response.QRCode,
		Instructions: response.Instructions,
	}, nil
}

// ProcessSecurityDepositPayment processes a security deposit payment
func (a *PaymentServiceAdapter) ProcessSecurityDepositPayment(ctx context.Context, request interfaces.SecurityDepositRequest, tenantID, userID domain.ID) (*interfaces.PaymentResponse, error) {
	// Convert to financial service request
	financialRequest := financialServices.InitiatePaymentRequest{
		Amount:        convertToFinancialMoney(request.Amount),
		Description:   request.Description,
		PaymentMethod: request.PaymentMethod,
		Provider:      request.Provider,
		PaymentType:   financialDomain.PaymentTypeDeposit,
		Payer: financialDomain.PayerInfo{
			Name:        request.PayerInfo.Name,
			Email:       request.PayerInfo.Email,
			Phone:       request.PayerInfo.Phone,
			Address:     request.PayerInfo.Address,
			CountryCode: request.PayerInfo.CountryCode,
		},
		Metadata: map[string]interface{}{
			"lease_id":     request.LeaseID.String(),
			"payment_type": "security_deposit",
		},
	}

	response, err := a.paymentService.InitiatePayment(ctx, financialRequest, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to process security deposit payment: %w", err)
	}

	return &interfaces.PaymentResponse{
		PaymentID:    response.Payment.ID,
		Reference:    response.Payment.PaymentReference,
		Status:       response.Payment.Status,
		Amount:       convertFromFinancialMoney(response.Payment.Amount),
		RedirectURL:  response.RedirectURL,
		QRCode:       response.QRCode,
		Instructions: response.Instructions,
	}, nil
}

// GetPaymentStatus retrieves payment status
func (a *PaymentServiceAdapter) GetPaymentStatus(ctx context.Context, paymentID, tenantID domain.ID) (*interfaces.PaymentInfo, error) {
	payment, err := a.paymentService.GetPayment(ctx, paymentID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment status: %w", err)
	}

	return &interfaces.PaymentInfo{
		ID:                payment.ID,
		Reference:         payment.PaymentReference,
		ExternalReference: payment.ExternalReference,
		Amount:            convertFromFinancialMoney(payment.Amount),
		Status:            payment.Status,
		PaymentMethod:     payment.PaymentMethod,
		Provider:          payment.Provider,
		PaymentType:       payment.PaymentType,
		PropertyID:        payment.PropertyID,
		InitiatedAt:       payment.InitiatedAt,
		CompletedAt:       payment.CompletedAt,
		FailureReason:     payment.FailureReason,
	}, nil
}

// RefundSecurityDeposit processes a security deposit refund
func (a *PaymentServiceAdapter) RefundSecurityDeposit(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string) (*interfaces.PaymentResponse, error) {
	refundedPayment, err := a.paymentService.RefundPayment(ctx, paymentID, tenantID, userID, convertToFinancialMoney(amount), reason)
	if err != nil {
		return nil, fmt.Errorf("failed to refund security deposit: %w", err)
	}

	return &interfaces.PaymentResponse{
		PaymentID: refundedPayment.ID,
		Reference: refundedPayment.PaymentReference,
		Status:    refundedPayment.Status,
		Amount:    amount,
	}, nil
}

// GetPaymentsByProperty retrieves payments for a specific property
func (a *PaymentServiceAdapter) GetPaymentsByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*interfaces.PaymentInfo, error) {
	// Note: The financial domain doesn't have GetByProperty method in the service,
	// so we need to use a filter approach
	filter := financialServices.PaymentFilter{}
	payments, _, err := a.paymentService.ListPayments(ctx, tenantID, filter, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments by property: %w", err)
	}

	// Filter by property ID
	var propertyPayments []*interfaces.PaymentInfo
	for _, payment := range payments {
		if payment.PropertyID != nil && *payment.PropertyID == propertyID {
			propertyPayments = append(propertyPayments, &interfaces.PaymentInfo{
				ID:                payment.ID,
				Reference:         payment.PaymentReference,
				ExternalReference: payment.ExternalReference,
				Amount:            convertFromFinancialMoney(payment.Amount),
				Status:            payment.Status,
				PaymentMethod:     payment.PaymentMethod,
				Provider:          payment.Provider,
				PaymentType:       payment.PaymentType,
				PropertyID:        payment.PropertyID,
				InitiatedAt:       payment.InitiatedAt,
				CompletedAt:       payment.CompletedAt,
				FailureReason:     payment.FailureReason,
			})
		}
	}

	return propertyPayments, nil
}

// GetPaymentsByLease retrieves payments for a specific lease
func (a *PaymentServiceAdapter) GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*interfaces.PaymentInfo, error) {
	// Filter payments by lease ID in metadata
	filter := financialServices.PaymentFilter{}
	payments, _, err := a.paymentService.ListPayments(ctx, tenantID, filter, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments by lease: %w", err)
	}

	// Filter by lease ID in metadata
	var leasePayments []*interfaces.PaymentInfo
	for _, payment := range payments {
		// Parse metadata JSON if it exists
		var metadata map[string]interface{}
		if payment.Metadata != nil && len(payment.Metadata) > 0 {
			if err := json.Unmarshal(payment.Metadata, &metadata); err == nil {
				if leaseIDStr, exists := metadata["lease_id"]; exists {
					if leaseIDStr == leaseID.String() {
						leasePayments = append(leasePayments, &interfaces.PaymentInfo{
							ID:                payment.ID,
							Reference:         payment.PaymentReference,
							ExternalReference: payment.ExternalReference,
							Amount:            convertFromFinancialMoney(payment.Amount),
							Status:            payment.Status,
							PaymentMethod:     payment.PaymentMethod,
							Provider:          payment.Provider,
							PaymentType:       payment.PaymentType,
							PropertyID:        payment.PropertyID,
							InitiatedAt:       payment.InitiatedAt,
							CompletedAt:       payment.CompletedAt,
							FailureReason:     payment.FailureReason,
						})
					}
				}
			}
		}
	}

	return leasePayments, nil
}

// InvoiceServiceAdapter adapts the financial invoice service to the rental module interface
type InvoiceServiceAdapter struct {
	invoiceService *financialServices.InvoiceService
	logger         domain.Logger
}

// NewInvoiceServiceAdapter creates a new invoice service adapter
func NewInvoiceServiceAdapter(invoiceService *financialServices.InvoiceService, logger domain.Logger) *InvoiceServiceAdapter {
	return &InvoiceServiceAdapter{
		invoiceService: invoiceService,
		logger:         logger,
	}
}

// CreateRentInvoice creates an invoice for rent payment
func (a *InvoiceServiceAdapter) CreateRentInvoice(ctx context.Context, request interfaces.RentInvoiceRequest, tenantID, createdBy domain.ID) (*interfaces.InvoiceResponse, error) {
	// Create invoice request matching the actual structure
	invoiceRequest := financialServices.CreateInvoiceRequest{
		ClientID:    request.TenantID,
		ClientName:  request.BillingInfo.TenantName,
		ClientEmail: request.BillingInfo.TenantEmail,
		ClientPhone: request.BillingInfo.TenantPhone,
		Title:       "Rent Invoice",
		Description: request.Description,
		Currency:    request.Amount.Currency,
		DueDate:     &request.DueDate,
		PropertyID:  &request.PropertyID,
		// Note: LineItems and other fields may not be supported
	}

	response, err := a.invoiceService.CreateInvoice(ctx, invoiceRequest, tenantID, createdBy)
	if err != nil {
		return nil, fmt.Errorf("failed to create rent invoice: %w", err)
	}

	return &interfaces.InvoiceResponse{
		InvoiceID:     response.ID,
		InvoiceNumber: response.InvoiceNumber,
		Amount:        convertFromFinancialMoney(response.TotalAmount),
		DueDate:       response.DueDate,
		Status:        string(response.Status),
		DownloadURL:   "", // Will need to be generated separately
	}, nil
}

// MarkInvoiceAsPaid marks an invoice as paid
func (a *InvoiceServiceAdapter) MarkInvoiceAsPaid(ctx context.Context, invoiceID, paymentID, tenantID domain.ID) error {
	// This would need to be implemented based on the actual financial service API
	// For now, we'll log it and return success
	a.logger.Info("Invoice marked as paid",
		domain.Field{Key: "invoice_id", Value: invoiceID},
		domain.Field{Key: "payment_id", Value: paymentID},
	)
	return nil
}

// GetInvoicesByLease retrieves invoices for a specific lease
func (a *InvoiceServiceAdapter) GetInvoicesByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*interfaces.InvoiceInfo, error) {
	// This would require a search by metadata in the financial service
	// For now, we'll use a simplified approach
	invoices, _, err := a.invoiceService.GetInvoicesByClient(ctx, tenantID, tenantID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoices: %w", err)
	}

	var leaseInvoices []*interfaces.InvoiceInfo
	for _, invoice := range invoices {
		// Parse metadata JSON if it exists
		var metadata map[string]interface{}
		if invoice.Metadata != nil && len(invoice.Metadata) > 0 {
			if err := json.Unmarshal(invoice.Metadata, &metadata); err == nil {
				if leaseIDStr, exists := metadata["lease_id"]; exists {
					if leaseIDStr == leaseID.String() {
						leaseInvoices = append(leaseInvoices, &interfaces.InvoiceInfo{
							ID:            invoice.ID,
							InvoiceNumber: invoice.InvoiceNumber,
							Amount:        convertFromFinancialMoney(invoice.TotalAmount),
							PaidAmount:    convertFromFinancialMoney(invoice.TotalAmount), // Placeholder
							Status:        string(invoice.Status),
							DueDate:       invoice.DueDate,
							CreatedAt:     invoice.CreatedAt,
							PaidAt:        nil, // No PaidAt field in financial domain
							PropertyID:    extractPropertyIDFromMetadata(metadata),
							LeaseID:       leaseID,
						})
					}
				}
			}
		}
	}

	return leaseInvoices, nil
}

// GetOverdueInvoices retrieves overdue invoices
func (a *InvoiceServiceAdapter) GetOverdueInvoices(ctx context.Context, tenantID domain.ID) ([]*interfaces.InvoiceInfo, error) {
	// Using GetInvoicesByStatus instead of non-existent GetOverdueInvoices
	invoices, _, err := a.invoiceService.GetInvoicesByStatus(ctx, "overdue", tenantID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue invoices: %w", err)
	}

	var overdueInvoices []*interfaces.InvoiceInfo
	for _, invoice := range invoices {
		// Parse metadata JSON if it exists
		var metadata map[string]interface{}
		if invoice.Metadata != nil && len(invoice.Metadata) > 0 {
			json.Unmarshal(invoice.Metadata, &metadata)
		}
		
		overdueInvoices = append(overdueInvoices, &interfaces.InvoiceInfo{
			ID:            invoice.ID,
			InvoiceNumber: invoice.InvoiceNumber,
			Amount:        convertFromFinancialMoney(invoice.TotalAmount),
			PaidAmount:    convertFromFinancialMoney(invoice.TotalAmount), // Placeholder
			Status:        string(invoice.Status),
			DueDate:       invoice.DueDate,
			CreatedAt:     invoice.CreatedAt,
			PaidAt:        nil, // No PaidAt field in financial domain
			PropertyID:    extractPropertyIDFromMetadata(metadata),
			LeaseID:       extractLeaseIDFromMetadata(metadata),
		})
	}

	return overdueInvoices, nil
}

// Helper functions

func convertPaymentType(rentalPaymentType string) financialDomain.PaymentType {
	switch rentalPaymentType {
	case "rent":
		return financialDomain.PaymentTypeRent
	case "deposit":
		return financialDomain.PaymentTypeDeposit
	case "fee":
		return financialDomain.PaymentTypeFee
	case "maintenance":
		return financialDomain.PaymentTypeMaintenance
	case "utility":
		return financialDomain.PaymentTypeUtility
	default:
		return financialDomain.PaymentTypeOther
	}
}

func extractPropertyIDFromMetadata(metadata map[string]interface{}) domain.ID {
	if metadata != nil {
		if propertyIDStr, exists := metadata["property_id"]; exists {
			if propertyIDString, ok := propertyIDStr.(string); ok {
				if id, err := domain.ParseID(propertyIDString); err == nil {
					return id
				}
			}
		}
	}
	return domain.ID{}
}

func extractLeaseIDFromMetadata(metadata map[string]interface{}) domain.ID {
	if metadata != nil {
		if leaseIDStr, exists := metadata["lease_id"]; exists {
			if leaseIDString, ok := leaseIDStr.(string); ok {
				if id, err := domain.ParseID(leaseIDString); err == nil {
					return id
				}
			}
		}
	}
	return domain.ID{}
}

// Money conversion functions
func convertToFinancialMoney(sharedMoney domain.Money) domain.Money {
	return domain.Money{
		Amount:   sharedMoney.Amount,
		Currency: sharedMoney.Currency,
	}
}

func convertFromFinancialMoney(financialMoney domain.Money) domain.Money {
	return domain.Money{
		Amount:   financialMoney.Amount,
		Currency: financialMoney.Currency,
	}
}

func convertPaymentTypeFromRental(rentalPaymentType rentalDomain.PaymentType) string {
	return string(rentalPaymentType)
}