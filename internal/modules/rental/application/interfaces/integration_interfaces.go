package interfaces

import (
	"context"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// UserLookupService provides user display name resolution for audit fields
type UserLookupService interface {
	GetUserDisplayNames(ctx context.Context, userIDs []domain.ID) (map[domain.ID]string, error)
}

// ReceiptGenerator generates a receipt document for a processed payment.
// Implemented by the documents module and wired via dependency injection.
type ReceiptGenerator interface {
	GenerateReceipt(ctx context.Context, tenantID domain.ID, leaseID domain.ID, paymentID domain.ID) error
}

// StageDocumentGenerator generates documents configured on a workflow stage.
// Called synchronously during prospect status transitions so that the transition
// fails if document generation fails (atomic transition + document).
type StageDocumentGenerator interface {
	GenerateStageDocuments(ctx context.Context, tenantID domain.ID, workflowType, stageID, entityRef string, generatedBy domain.ID) error
}

// LeaseAgreementGenerator generates the unsigned lease agreement contract
// document (document_type "lease") for a lease, from the real lease entity.
// Implemented by the documents module and wired via dependency injection.
// Called synchronously at the create_lease prospect transition — best-effort:
// callers must treat a failure as a warning, not a transition failure (the
// draft lease + renter already persisted are not undone by a document
// generation failure).
type LeaseAgreementGenerator interface {
	GenerateLeaseAgreement(ctx context.Context, tenantID, leaseID, generatedBy domain.ID) error
}

// FirstInvoiceDraftGenerator generates the pre-activation DRAFT First Invoice
// (billing_role=first, status=draft — ledger-neutral: no invoice.created
// event, nothing posts to the ledger) for a newly-created draft lease at the
// create_lease prospect transition (Phase 2 — prospect-to-renter migration).
// Implemented by the financial module and wired via dependency injection.
// Called synchronously right after AssociateRenter (so lease.RenterID — the
// invoice's client_id — is set) — best-effort: callers must treat a failure
// as a warning, never a transition failure (the draft lease + renter +
// contract already persisted are not undone by a draft-invoice generation
// failure). No-op for schedule-mode leases and when invoice generation is
// flag-disabled — the same gates FirstInvoiceOnActivation applies at
// sign/activation.
type FirstInvoiceDraftGenerator interface {
	GenerateFirstInvoiceDraft(ctx context.Context, tenantID, leaseID, generatedBy domain.ID) error
}

// PropertyServiceInterface defines the interface for property module integration
type PropertyServiceInterface interface {
	// Property operations needed by rental module
	GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*PropertyInfo, error)
	ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status PropertyStatus, reason string, userID, tenantID domain.ID) error
	ValidatePropertyAvailability(ctx context.Context, propertyID domain.ID, tenantID domain.ID) (*PropertyAvailability, error)
	GetPropertyDetails(ctx context.Context, propertyID domain.ID, tenantID domain.ID) (*PropertyDetails, error)
	ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) ([]*PropertyInfo, int64, error)
}

// PaymentServiceInterface defines the interface for financial module integration
type PaymentServiceInterface interface {
	// Payment operations needed by rental module
	InitiateRentPayment(ctx context.Context, request RentPaymentRequest, tenantID, userID domain.ID) (*PaymentResponse, error)
	ProcessSecurityDepositPayment(ctx context.Context, request SecurityDepositRequest, tenantID, userID domain.ID) (*PaymentResponse, error)
	GetPaymentStatus(ctx context.Context, paymentID, tenantID domain.ID) (*PaymentInfo, error)
	RefundSecurityDeposit(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string) (*PaymentResponse, error)
	GetPaymentsByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*PaymentInfo, error)
	GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*PaymentInfo, error)
}

// InvoiceServiceInterface defines the interface for invoice operations
type InvoiceServiceInterface interface {
	// Invoice operations for rent billing
	CreateRentInvoice(ctx context.Context, request RentInvoiceRequest, tenantID, createdBy domain.ID) (*InvoiceResponse, error)
	MarkInvoiceAsPaid(ctx context.Context, invoiceID, paymentID, tenantID domain.ID) error
	GetInvoicesByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*InvoiceInfo, error)
	GetOverdueInvoices(ctx context.Context, tenantID domain.ID) ([]*InvoiceInfo, error)
}

// RentalIntegrationService defines the interface for rental module integration
type RentalIntegrationService interface {
	// Property integration
	HandlePropertyStatusChange(ctx context.Context, event PropertyStatusChangedEvent) error
	HandlePropertyOwnershipTransfer(ctx context.Context, event PropertyOwnershipTransferredEvent) error

	// Payment integration
	HandlePaymentCompleted(ctx context.Context, event PaymentCompletedEvent) error
	HandlePaymentFailed(ctx context.Context, event PaymentFailedEvent) error
	HandlePaymentRefunded(ctx context.Context, event PaymentRefundedEvent) error

	// Lease lifecycle events
	NotifyLeaseActivated(ctx context.Context, lease *rentalDomain.Lease) error
	NotifyLeaseTerminated(ctx context.Context, lease *rentalDomain.Lease) error
	NotifyLeaseRenewed(ctx context.Context, oldLease, newLease *rentalDomain.Lease) error
}

// Data Transfer Objects for integration

// PropertyInfo represents property information for rental module
type PropertyInfo struct {
	ID               domain.ID                              `json:"id"`
	Title            string                                 `json:"title"`
	PropertyType     propertyDomain.PropertyType            `json:"property_type"`
	Status           propertyDomain.PropertyStatus          `json:"status"`
	Address          domain.Address                         `json:"address"`
	OwnerID          domain.ID                              `json:"owner_id"`
	MonthlyRentRange *MoneyRange                            `json:"monthly_rent_range,omitempty"`
	Characteristics  propertyDomain.PropertyCharacteristics `json:"characteristics"`
	Features         propertyDomain.PropertyFeatures        `json:"features"`
	Images           []PropertyImageInfo                    `json:"images"`
}

// PropertyStatus represents simplified property status for rental operations
type PropertyStatus string

const (
	PropertyStatusAvailable   PropertyStatus = "available"
	PropertyStatusRented      PropertyStatus = "rented"
	PropertyStatusUnavailable PropertyStatus = "unavailable"
)

// PropertyAvailability represents property availability information
type PropertyAvailability struct {
	IsAvailable       bool       `json:"is_available"`
	AvailableFrom     *time.Time `json:"available_from,omitempty"`
	CurrentLeaseID    *domain.ID `json:"current_lease_id,omitempty"`
	ReasonUnavailable string     `json:"reason_unavailable,omitempty"`
}

// PropertyDetails represents detailed property information
type PropertyDetails struct {
	PropertyInfo
	LegalInfo       propertyDomain.PropertyLegalInfo `json:"legal_info"`
	MaintenanceInfo PropertyMaintenanceInfo          `json:"maintenance_info"`
	Documents       []PropertyDocumentInfo           `json:"documents"`
}

// PropertyImageInfo represents property image information
type PropertyImageInfo struct {
	ID           domain.ID                `json:"id"`
	ImageType    propertyDomain.ImageType `json:"image_type"`
	Title        string                   `json:"title"`
	ImageURL     string                   `json:"image_url"`
	ThumbnailURL string                   `json:"thumbnail_url"`
	IsPrimary    bool                     `json:"is_primary"`
}

// PropertyDocumentInfo represents property document information
type PropertyDocumentInfo struct {
	ID           domain.ID                   `json:"id"`
	DocumentType propertyDomain.DocumentType `json:"document_type"`
	Title        string                      `json:"title"`
	FileURL      string                      `json:"file_url"`
	IsVerified   bool                        `json:"is_verified"`
	UploadedAt   time.Time                   `json:"uploaded_at"`
}

// PropertyMaintenanceInfo represents property maintenance information
type PropertyMaintenanceInfo struct {
	LastInspectionAt  *time.Time   `json:"last_inspection_at,omitempty"`
	PendingRequests   int          `json:"pending_requests"`
	CompletedRequests int          `json:"completed_requests"`
	MaintenanceCost   domain.Money `json:"maintenance_cost"`
}

// MoneyRange represents a range of monetary values
type MoneyRange struct {
	Min      domain.Money `json:"min"`
	Max      domain.Money `json:"max"`
	Currency string       `json:"currency"`
}

// Payment Integration DTOs

// RentPaymentRequest represents a request to initiate rent payment
type RentPaymentRequest struct {
	LeaseID       domain.ID                     `json:"lease_id"`
	PaymentAmount domain.Money                  `json:"payment_amount"`
	PaymentType   rentalDomain.PaymentType      `json:"payment_type"`
	PaymentMethod financialDomain.PaymentMethod `json:"payment_method"`
	Provider      string                        `json:"provider"`
	DueDate       time.Time                     `json:"due_date"`
	Description   string                        `json:"description"`
	PayerInfo     PayerInfo                     `json:"payer_info"`
	ReturnURL     string                        `json:"return_url,omitempty"`
	CancelURL     string                        `json:"cancel_url,omitempty"`
}

// SecurityDepositRequest represents a request to process security deposit
type SecurityDepositRequest struct {
	LeaseID       domain.ID                     `json:"lease_id"`
	Amount        domain.Money                  `json:"amount"`
	PaymentMethod financialDomain.PaymentMethod `json:"payment_method"`
	Provider      string                        `json:"provider"`
	Description   string                        `json:"description"`
	PayerInfo     PayerInfo                     `json:"payer_info"`
}

// PayerInfo represents information about the payer
type PayerInfo struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone,omitempty"`
	Address     string `json:"address,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}

// PaymentResponse represents payment operation response
type PaymentResponse struct {
	PaymentID    domain.ID                     `json:"payment_id"`
	Reference    string                        `json:"reference"`
	Status       financialDomain.PaymentStatus `json:"status"`
	Amount       domain.Money                  `json:"amount"`
	RedirectURL  string                        `json:"redirect_url,omitempty"`
	QRCode       string                        `json:"qr_code,omitempty"`
	Instructions string                        `json:"instructions,omitempty"`
}

// PaymentInfo represents payment information
type PaymentInfo struct {
	ID                domain.ID                     `json:"id"`
	Reference         string                        `json:"reference"`
	ExternalReference string                        `json:"external_reference,omitempty"`
	Amount            domain.Money                  `json:"amount"`
	Status            financialDomain.PaymentStatus `json:"status"`
	PaymentMethod     financialDomain.PaymentMethod `json:"payment_method"`
	Provider          string                        `json:"provider"`
	PaymentType       financialDomain.PaymentType   `json:"payment_type"`
	PropertyID        *domain.ID                    `json:"property_id,omitempty"`
	InitiatedAt       time.Time                     `json:"initiated_at"`
	CompletedAt       *time.Time                    `json:"completed_at,omitempty"`
	FailureReason     string                        `json:"failure_reason,omitempty"`
}

// Invoice Integration DTOs

// RentInvoiceRequest represents a request to create rent invoice
type RentInvoiceRequest struct {
	LeaseID     domain.ID         `json:"lease_id"`
	TenantID    domain.ID         `json:"tenant_id"`
	PropertyID  domain.ID         `json:"property_id"`
	Amount      domain.Money      `json:"amount"`
	DueDate     time.Time         `json:"due_date"`
	Description string            `json:"description"`
	LineItems   []InvoiceLineItem `json:"line_items"`
	BillingInfo BillingInfo       `json:"billing_info"`
}

// InvoiceLineItem represents a line item in an invoice
type InvoiceLineItem struct {
	Description string       `json:"description"`
	Quantity    int          `json:"quantity"`
	UnitPrice   domain.Money `json:"unit_price"`
	TotalPrice  domain.Money `json:"total_price"`
	ItemType    string       `json:"item_type"` // rent, fee, utility, etc.
}

// BillingInfo represents billing information for invoices
type BillingInfo struct {
	TenantName      string         `json:"tenant_name"`
	TenantEmail     string         `json:"tenant_email"`
	TenantPhone     string         `json:"tenant_phone,omitempty"`
	BillingAddress  domain.Address `json:"billing_address"`
	PropertyAddress domain.Address `json:"property_address"`
}

// InvoiceResponse represents invoice creation response
type InvoiceResponse struct {
	InvoiceID     domain.ID    `json:"invoice_id"`
	InvoiceNumber string       `json:"invoice_number"`
	Amount        domain.Money `json:"amount"`
	DueDate       time.Time    `json:"due_date"`
	Status        string       `json:"status"`
	DownloadURL   string       `json:"download_url,omitempty"`
}

// InvoiceInfo represents invoice information
type InvoiceInfo struct {
	ID            domain.ID    `json:"id"`
	InvoiceNumber string       `json:"invoice_number"`
	Amount        domain.Money `json:"amount"`
	PaidAmount    domain.Money `json:"paid_amount"`
	Status        string       `json:"status"`
	DueDate       time.Time    `json:"due_date"`
	CreatedAt     time.Time    `json:"created_at"`
	PaidAt        *time.Time   `json:"paid_at,omitempty"`
	PropertyID    domain.ID    `json:"property_id"`
	LeaseID       domain.ID    `json:"lease_id"`
}

// Event DTOs for cross-module communication

// PropertyStatusChangedEvent represents property status change event
type PropertyStatusChangedEvent struct {
	PropertyID domain.ID                     `json:"property_id"`
	TenantID   domain.ID                     `json:"tenant_id"`
	OldStatus  propertyDomain.PropertyStatus `json:"old_status"`
	NewStatus  propertyDomain.PropertyStatus `json:"new_status"`
	Reason     string                        `json:"reason"`
	ChangedBy  domain.ID                     `json:"changed_by"`
	ChangedAt  time.Time                     `json:"changed_at"`
}

// PropertyOwnershipTransferredEvent represents property ownership transfer event
type PropertyOwnershipTransferredEvent struct {
	PropertyID    domain.ID `json:"property_id"`
	TenantID      domain.ID `json:"tenant_id"`
	OldOwnerID    domain.ID `json:"old_owner_id"`
	NewOwnerID    domain.ID `json:"new_owner_id"`
	TransferredBy domain.ID `json:"transferred_by"`
	Reason        string    `json:"reason"`
	TransferredAt time.Time `json:"transferred_at"`
}

// PaymentCompletedEvent represents payment completion event
type PaymentCompletedEvent struct {
	PaymentID   domain.ID                   `json:"payment_id"`
	TenantID    domain.ID                   `json:"tenant_id"`
	Amount      domain.Money                `json:"amount"`
	PaymentType financialDomain.PaymentType `json:"payment_type"`
	PropertyID  *domain.ID                  `json:"property_id,omitempty"`
	LeaseID     *domain.ID                  `json:"lease_id,omitempty"`
	InvoiceID   *domain.ID                  `json:"invoice_id,omitempty"`
	CompletedAt time.Time                   `json:"completed_at"`
}

// PaymentFailedEvent represents payment failure event
type PaymentFailedEvent struct {
	PaymentID     domain.ID                   `json:"payment_id"`
	TenantID      domain.ID                   `json:"tenant_id"`
	Amount        domain.Money                `json:"amount"`
	PaymentType   financialDomain.PaymentType `json:"payment_type"`
	PropertyID    *domain.ID                  `json:"property_id,omitempty"`
	LeaseID       *domain.ID                  `json:"lease_id,omitempty"`
	InvoiceID     *domain.ID                  `json:"invoice_id,omitempty"`
	FailureReason string                      `json:"failure_reason"`
	FailedAt      time.Time                   `json:"failed_at"`
}

// PaymentRefundedEvent represents payment refund event
type PaymentRefundedEvent struct {
	PaymentID    domain.ID                   `json:"payment_id"`
	TenantID     domain.ID                   `json:"tenant_id"`
	RefundAmount domain.Money                `json:"refund_amount"`
	PaymentType  financialDomain.PaymentType `json:"payment_type"`
	PropertyID   *domain.ID                  `json:"property_id,omitempty"`
	LeaseID      *domain.ID                  `json:"lease_id,omitempty"`
	RefundReason string                      `json:"refund_reason"`
	RefundedBy   domain.ID                   `json:"refunded_by"`
	RefundedAt   time.Time                   `json:"refunded_at"`
}

// LeaseActivatedEvent represents lease activation event
type LeaseActivatedEvent struct {
	LeaseID      domain.ID    `json:"lease_id"`
	TenantID     domain.ID    `json:"tenant_id"`
	PropertyID   domain.ID    `json:"property_id"`
	TenantUserID domain.ID    `json:"tenant_user_id"`
	LandlordID   domain.ID    `json:"landlord_id"`
	MonthlyRent  domain.Money `json:"monthly_rent"`
	StartDate    time.Time    `json:"start_date"`
	EndDate      time.Time    `json:"end_date"`
	ActivatedBy  domain.ID    `json:"activated_by"`
	ActivatedAt  time.Time    `json:"activated_at"`
}

// LeaseTerminatedEvent represents lease termination event
type LeaseTerminatedEvent struct {
	LeaseID           domain.ID `json:"lease_id"`
	TenantID          domain.ID `json:"tenant_id"`
	PropertyID        domain.ID `json:"property_id"`
	TenantUserID      domain.ID `json:"tenant_user_id"`
	LandlordID        domain.ID `json:"landlord_id"`
	TerminationReason string    `json:"termination_reason"`
	TerminationDate   time.Time `json:"termination_date"`
	TerminatedBy      domain.ID `json:"terminated_by"`
	TerminatedAt      time.Time `json:"terminated_at"`
}

// LeaseRenewedEvent represents lease renewal event
type LeaseRenewedEvent struct {
	OldLeaseID   domain.ID `json:"old_lease_id"`
	NewLeaseID   domain.ID `json:"new_lease_id"`
	TenantID     domain.ID `json:"tenant_id"`
	PropertyID   domain.ID `json:"property_id"`
	TenantUserID domain.ID `json:"tenant_user_id"`
	LandlordID   domain.ID `json:"landlord_id"`
	NewEndDate   time.Time `json:"new_end_date"`
	RenewedBy    domain.ID `json:"renewed_by"`
	RenewedAt    time.Time `json:"renewed_at"`
}
