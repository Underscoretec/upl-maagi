package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/repositories"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// RenterPortalRepo is the interface the service requires from the portal repository.
// Declaring this interface here keeps the service decoupled from the concrete
// *repositories.RenterPortalRepository so that unit tests can substitute a mock.
type RenterPortalRepo interface {
	GetRenterDashboard(ctx context.Context, renterID, tenantID domain.ID) (*repositories.RenterDashboardData, error)
	GetRenterLeases(ctx context.Context, renterID, tenantID domain.ID, filters repositories.LeaseFilters) (*repositories.PaginatedRenterLeases, error)
	GetRenterPayments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.PaymentFilters) (*repositories.PaginatedRenterPayments, error)
	GetRenterMessages(ctx context.Context, renterUserID, tenantID domain.ID, filters repositories.MessageFilters) (*repositories.PaginatedRenterMessages, error)
	GetAgencyAdminForTenant(ctx context.Context, tenantID domain.ID) (domain.ID, error)
	CreateMessage(ctx context.Context, input repositories.CreateMessageInput) (string, error)
	GetRenterDocuments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.DocumentFilters) (*repositories.PaginatedRenterDocuments, error)
	GetDocumentDownloadURL(ctx context.Context, renterID, tenantID domain.ID, documentID string, documentType string) (string, error)
}

// RenterPortalService is a thin application layer that delegates renter portal
// operations to the repository while adding logging and input validation.
type RenterPortalService struct {
	portalRepo RenterPortalRepo
	renterRepo rentalDomain.RenterProfileRepository
	logger     domain.Logger

	// arrears + featureFlags re-point the dashboard's current outstanding onto
	// the billing-mode-routed source (IF-7). Both optional; when either is
	// unset, or the invoice-generation flag is OFF, the dashboard keeps its
	// legacy rent_payments-derived TotalOutstanding unchanged.
	arrears      *LeaseArrearsResolver
	featureFlags *config.FeatureFlags
	// invoiceFigures (IF-11 G2) re-points the account-summary money fields
	// (current-month due/paid, arrears) onto the invoice ledger for invoice-mode
	// leases. Optional; nil → only TotalOutstanding is re-pointed (via arrears).
	invoiceFigures LeaseInvoiceFiguresReader
	// invoicePayments (IF-11 G2b) sources the renter's payment-history list from
	// invoices when the renter has no rent_payments rows (all-invoice case).
	// Optional; nil → rent_payments path (legacy).
	invoicePayments RenterInvoicePaymentsReader
	// invoiceDashboard (IF-11 G2c) sources the dashboard next/recent payment
	// cards from invoices when the schedule path yields none (all-invoice case).
	// Optional; nil → rent_payments path (legacy).
	invoiceDashboard RenterInvoiceDashboardReader
}

// RenterInvoicePaymentsReader returns a renter's invoice-mode leases' invoices as
// a paginated payment-history page (IF-11 G2b). Wired in bootstrap to the
// financial invoice repo so this module stays free of a financial import.
type RenterInvoicePaymentsReader interface {
	RenterPayments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.PaymentFilters) (*repositories.PaginatedRenterPayments, error)
}

// RenterInvoiceDashboardReader returns the renter's invoice-native next-due and
// recent payment cards for the dashboard (IF-11 G2c). Wired in bootstrap to the
// financial invoice repo so this module stays free of a financial import.
type RenterInvoiceDashboardReader interface {
	DashboardPayments(ctx context.Context, renterID, tenantID domain.ID) (*repositories.NextPaymentInfo, []repositories.RecentPaymentInfo, error)
}

// SetInvoicePaymentsReader wires the invoice-native renter payment-history reader
// (IF-11 G2b). Nil-safe.
func (s *RenterPortalService) SetInvoicePaymentsReader(r RenterInvoicePaymentsReader) {
	s.invoicePayments = r
}

// SetInvoiceDashboardReader wires the invoice-native dashboard payment-cards
// reader (IF-11 G2c). Nil-safe.
func (s *RenterPortalService) SetInvoiceDashboardReader(r RenterInvoiceDashboardReader) {
	s.invoiceDashboard = r
}

// SetArrearsResolver wires the billing-mode-routed arrears resolver (IF-7).
func (s *RenterPortalService) SetArrearsResolver(r *LeaseArrearsResolver) {
	s.arrears = r
}

// SetInvoiceFiguresReader wires the per-lease invoice figures reader used to
// re-point the account-summary money fields for invoice-mode leases (IF-11 G2).
func (s *RenterPortalService) SetInvoiceFiguresReader(r LeaseInvoiceFiguresReader) {
	s.invoiceFigures = r
}

// SetFeatureFlags wires the feature-flag snapshot that gates the invoice-native
// outstanding re-point.
func (s *RenterPortalService) SetFeatureFlags(flags *config.FeatureFlags) {
	s.featureFlags = flags
}

// invoiceOutstandingActive reports whether the dashboard should read outstanding
// from the billing-mode-routed resolver (flag ON + resolver wired).
func (s *RenterPortalService) invoiceOutstandingActive() bool {
	return s.arrears != nil && s.featureFlags != nil && s.featureFlags.IsInvoiceGenerationEnabled()
}

// NewRenterPortalService creates a new RenterPortalService.
func NewRenterPortalService(
	portalRepo RenterPortalRepo,
	renterRepo rentalDomain.RenterProfileRepository,
	logger domain.Logger,
) *RenterPortalService {
	return &RenterPortalService{
		portalRepo: portalRepo,
		renterRepo: renterRepo,
		logger:     logger,
	}
}

// field creates a domain.Field for logging.
func field(key string, value interface{}) domain.Field {
	return domain.Field{Key: key, Value: value}
}

// GetRenterDashboard returns aggregated home dashboard data for the renter.
func (s *RenterPortalService) GetRenterDashboard(ctx context.Context, renterID, tenantID domain.ID) (*repositories.RenterDashboardData, error) {
	if renterID.IsEmpty() || tenantID.IsEmpty() {
		return nil, fmt.Errorf("renterID and tenantID are required")
	}
	data, err := s.portalRepo.GetRenterDashboard(ctx, renterID, tenantID)
	if err != nil {
		s.logger.Error("RenterPortalService.GetRenterDashboard failed",
			field("renter_id", renterID.String()),
			field("error", err.Error()),
		)
		return nil, err
	}

	// IF-7 — re-point the dashboard's current outstanding onto the
	// billing-mode-routed source: an invoice-mode lease's outstanding comes from
	// the invoice ledger, a schedule-mode lease's from rent_payments. Summed
	// over the renter's active leases (each read once, no double count). Only
	// when the flag is ON and the resolver is wired — otherwise the legacy
	// rent_payments figure is left exactly as the repository computed it.
	if s.invoiceOutstandingActive() && data.AccountSummary != nil {
		s.repointOutstanding(ctx, tenantID, data)
	}

	// IF-11 G2c — an all-invoice renter has no rent_payments, so the schedule
	// SQL leaves the next/recent payment cards empty. Populate them from invoices.
	// A mixed renter (any schedule payment cards) keeps the schedule cards; the
	// merge for mixed renters is a documented fast-follow.
	if s.invoiceDashboard != nil && data.NextPayment == nil && len(data.RecentPayments) == 0 {
		next, recent, derr := s.invoiceDashboard.DashboardPayments(ctx, renterID, tenantID)
		if derr != nil {
			s.logger.Error("RenterPortalService.GetRenterDashboard invoice cards failed",
				field("renter_id", renterID.String()),
				field("error", derr.Error()),
			)
		} else {
			data.NextPayment = next
			if len(recent) > 0 {
				data.RecentPayments = recent
			}
		}
	}
	return data, nil
}

// repointOutstanding recomputes AccountSummary.TotalOutstanding (and the urgency
// banner mirror) from the arrears resolver over the renter's active leases.
// Best-effort: a lease whose outstanding can't be resolved is skipped and logged
// rather than failing the whole dashboard.
func (s *RenterPortalService) repointOutstanding(ctx context.Context, tenantID domain.ID, data *repositories.RenterDashboardData) {
	var total int64
	// IF-11 G2 — for invoice-mode leases the schedule SQL contributes 0 to the
	// account-summary money fields (no rent_payments). Add their invoice-ledger
	// figures for the current month so the renter sees real due/paid/arrears, not
	// zero. Accumulated across the renter's active invoice-mode leases.
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0).Add(-time.Nanosecond)
	var invDue, invPaid, invArrears int64
	invActive := false

	for _, lease := range data.Leases {
		if lease.Status != "active" {
			continue
		}
		leaseID, perr := domain.ParseID(lease.LeaseID)
		if perr != nil {
			continue
		}
		m, rerr := s.arrears.OutstandingForLease(ctx, leaseID, tenantID)
		if rerr != nil {
			s.logger.Warn("RenterPortalService: arrears re-point skipped a lease",
				field("lease_id", lease.LeaseID), field("error", rerr.Error()))
			continue
		}
		total += m.Amount

		if lease.BillingMode == string(rentalDomain.BillingModeInvoice) && s.invoiceFigures != nil {
			arrears, rentDue, recovered, _, ferr := s.invoiceFigures.FiguresForLease(ctx, leaseID, tenantID, monthStart, monthEnd)
			if ferr != nil {
				s.logger.Warn("RenterPortalService: invoice figures re-point skipped a lease",
					field("lease_id", lease.LeaseID), field("error", ferr.Error()))
			} else {
				invDue += rentDue
				invPaid += recovered
				invArrears += arrears
				invActive = true
			}
		}
	}
	data.AccountSummary.TotalOutstanding = float64(total)
	if data.UrgencyBanner != nil {
		data.UrgencyBanner.TotalOutstanding = float64(total)
	}
	// Add invoice-mode figures to the (schedule-only) summary scalars.
	if invActive {
		data.AccountSummary.CurrentMonthDue += float64(invDue)
		data.AccountSummary.CurrentMonthPaid += float64(invPaid)
		data.AccountSummary.TotalArrears += float64(invArrears)
	}
}

// GetRenterLeases returns paginated leases for the renter.
func (s *RenterPortalService) GetRenterLeases(ctx context.Context, renterID, tenantID domain.ID, filters repositories.LeaseFilters) (*repositories.PaginatedRenterLeases, error) {
	if renterID.IsEmpty() || tenantID.IsEmpty() {
		return nil, fmt.Errorf("renterID and tenantID are required")
	}
	result, err := s.portalRepo.GetRenterLeases(ctx, renterID, tenantID, filters)
	if err != nil {
		s.logger.Error("RenterPortalService.GetRenterLeases failed",
			field("renter_id", renterID.String()),
			field("error", err.Error()),
		)
		return nil, err
	}
	return result, nil
}

// GetRenterPayments returns paginated payment history for the renter.
func (s *RenterPortalService) GetRenterPayments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.PaymentFilters) (*repositories.PaginatedRenterPayments, error) {
	if renterID.IsEmpty() || tenantID.IsEmpty() {
		return nil, fmt.Errorf("renterID and tenantID are required")
	}
	result, err := s.portalRepo.GetRenterPayments(ctx, renterID, tenantID, filters)
	if err != nil {
		s.logger.Error("RenterPortalService.GetRenterPayments failed",
			field("renter_id", renterID.String()),
			field("error", err.Error()),
		)
		return nil, err
	}

	// IF-11 G2b — an all-invoice renter has no rent_payments rows, so the
	// schedule query returns empty. Serve the history from invoices instead.
	// A mixed renter (any rent_payments rows) keeps the schedule-only list; the
	// schedule+invoice merge for mixed renters is a documented fast-follow.
	if result != nil && result.Total == 0 && s.invoicePayments != nil {
		invResult, invErr := s.invoicePayments.RenterPayments(ctx, renterID, tenantID, filters)
		if invErr != nil {
			s.logger.Error("RenterPortalService.GetRenterPayments invoice source failed",
				field("renter_id", renterID.String()),
				field("error", invErr.Error()),
			)
			return result, nil // fall back to the (empty) schedule result
		}
		if invResult != nil {
			return invResult, nil
		}
	}

	return result, nil
}

// GetRenterMessages returns paginated messages for the renter.
func (s *RenterPortalService) GetRenterMessages(ctx context.Context, renterUserID, tenantID domain.ID, filters repositories.MessageFilters) (*repositories.PaginatedRenterMessages, error) {
	if renterUserID.IsEmpty() || tenantID.IsEmpty() {
		return nil, fmt.Errorf("renterUserID and tenantID are required")
	}
	result, err := s.portalRepo.GetRenterMessages(ctx, renterUserID, tenantID, filters)
	if err != nil {
		s.logger.Error("RenterPortalService.GetRenterMessages failed",
			field("user_id", renterUserID.String()),
			field("error", err.Error()),
		)
		return nil, err
	}
	return result, nil
}

// SendMessage sends a message from the renter to the agency.
func (s *RenterPortalService) SendMessage(ctx context.Context, renterUserID, tenantID domain.ID, topic, messageText string, propertyID *domain.ID) (string, error) {
	if messageText == "" {
		return "", fmt.Errorf("message_text is required")
	}
	if topic == "" {
		return "", fmt.Errorf("topic is required")
	}

	recipientID, err := s.portalRepo.GetAgencyAdminForTenant(ctx, tenantID)
	if err != nil {
		s.logger.Error("RenterPortalService.SendMessage could not find agency admin",
			field("tenant_id", tenantID.String()),
			field("error", err.Error()),
		)
		return "", fmt.Errorf("could not find agency recipient: %w", err)
	}

	id, err := s.portalRepo.CreateMessage(ctx, repositories.CreateMessageInput{
		TenantID:    tenantID,
		SenderID:    renterUserID,
		RecipientID: recipientID,
		Topic:       topic,
		MessageText: messageText,
		PropertyID:  propertyID,
	})
	if err != nil {
		s.logger.Error("RenterPortalService.SendMessage failed",
			field("user_id", renterUserID.String()),
			field("error", err.Error()),
		)
		return "", err
	}
	return id, nil
}

// GetRenterDocuments returns paginated documents (invoices, receipts, lease agreements) for the renter.
func (s *RenterPortalService) GetRenterDocuments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.DocumentFilters) (*repositories.PaginatedRenterDocuments, error) {
	if renterID.IsEmpty() || tenantID.IsEmpty() {
		return nil, fmt.Errorf("renterID and tenantID are required")
	}
	result, err := s.portalRepo.GetRenterDocuments(ctx, renterID, tenantID, filters)
	if err != nil {
		s.logger.Error("RenterPortalService.GetRenterDocuments failed",
			field("renter_id", renterID.String()),
			field("error", err.Error()),
		)
		return nil, err
	}
	return result, nil
}

// GetDocumentDownloadURL returns the download URL for a specific renter document.
func (s *RenterPortalService) GetDocumentDownloadURL(ctx context.Context, renterID, tenantID domain.ID, documentID string, documentType string) (string, error) {
	if renterID.IsEmpty() || tenantID.IsEmpty() {
		return "", fmt.Errorf("renterID and tenantID are required")
	}
	if documentID == "" {
		return "", fmt.Errorf("document_id is required")
	}
	url, err := s.portalRepo.GetDocumentDownloadURL(ctx, renterID, tenantID, documentID, documentType)
	if err != nil {
		s.logger.Error("RenterPortalService.GetDocumentDownloadURL failed",
			field("renter_id", renterID.String()),
			field("document_id", documentID),
			field("error", err.Error()),
		)
		return "", err
	}
	return url, nil
}
