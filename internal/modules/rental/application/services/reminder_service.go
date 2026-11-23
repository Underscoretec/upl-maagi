package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// ReminderType defines the type of reminder
type ReminderType string

const (
	ReminderTypeRentDue           ReminderType = "rent_due"
	ReminderTypeRentOverdue       ReminderType = "rent_overdue"
	ReminderTypeLeaseExpiring     ReminderType = "lease_expiring"
	ReminderTypeLeaseRenewal      ReminderType = "lease_renewal"
	ReminderTypeMaintenanceScheduled ReminderType = "maintenance_scheduled"
	ReminderTypeDocumentRequired  ReminderType = "document_required"
	ReminderTypePaymentReceived   ReminderType = "payment_received"
	ReminderTypeInspectionScheduled ReminderType = "inspection_scheduled"
)

// TimeProvider allows injecting time for testing
type TimeProvider interface {
	Now() time.Time
}

// DefaultTimeProvider uses system time
type DefaultTimeProvider struct{}

func (p *DefaultTimeProvider) Now() time.Time {
	return time.Now()
}

// ReminderService handles automated reminders for the rental module
type ReminderService struct {
	leaseRepo          domain.LeaseRepository
	paymentRepo        domain.RentPaymentRepository
	renterRepo         domain.RenterProfileRepository
	tenantRepo         tenantDomain.TenantRepository
	notificationService sharedDomain.NotificationService
	emailService       sharedDomain.EmailService
	eventBus           sharedDomain.EventBus
	logger             sharedDomain.Logger
	timeProvider       TimeProvider

	// Configuration
	config ReminderConfig

	// dueInvoices (IF-11 G7) sources upcoming-due / overdue invoices for
	// invoice-mode leases so their renters get rent-due + overdue reminders
	// (invoice-mode leases have no rent_payments). Optional; nil → reminders are
	// schedule-only (legacy).
	dueInvoices DueInvoicesReader
}

// InvoiceReminderRow is the invoice-native reminder source: enough to build a
// rent-due / overdue reminder without loading the full invoice.
type InvoiceReminderRow struct {
	InvoiceID sharedDomain.ID
	LeaseID   sharedDomain.ID
	DueDate   time.Time
	Amount    sharedDomain.Money
}

// DueInvoicesReader returns invoice-mode leases' upcoming-due (per lease) and
// overdue (per tenant) invoices for reminders (IF-11 G7). Wired in bootstrap to
// the financial invoice repo so this module stays free of a financial import.
type DueInvoicesReader interface {
	UpcomingDueInvoices(ctx context.Context, leaseID, tenantID sharedDomain.ID, today time.Time) ([]InvoiceReminderRow, error)
	OverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, today time.Time) ([]InvoiceReminderRow, error)
}

// WithDueInvoicesReader wires the invoice-native reminder source (IF-11 G7). Nil-safe.
func (s *ReminderService) WithDueInvoicesReader(r DueInvoicesReader) *ReminderService {
	s.dueInvoices = r
	return s
}

// syntheticInvoicePayment builds a minimal RentPayment from an invoice reminder
// row — the reminder send methods only read ID, DueDate, and AmountDue.
func syntheticInvoicePayment(row InvoiceReminderRow) *domain.RentPayment {
	return &domain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(row.InvoiceID, sharedDomain.ID{}, sharedDomain.ID{}),
		LeaseID:       row.LeaseID,
		DueDate:       row.DueDate,
		AmountDue:     row.Amount,
		Status:        domain.PaymentStatusPending,
	}
}

// ReminderConfig contains configuration for the reminder service
type ReminderConfig struct {
	RentDueReminderDays       []int // Days before due date to send reminders (e.g., [7, 3, 1])
	LeaseExpiryReminderDays   []int // Days before lease expiry to send reminders (e.g., [60, 30, 14, 7])
	OverdueReminderIntervalDays int  // Days between overdue reminders
	EnableSMSReminders        bool
	EnableEmailReminders      bool
	EnablePushNotifications   bool
	DefaultTimezone           string
	ReminderSendTime          string // Time of day to send reminders (e.g., "09:00")
}

// NewReminderService creates a new reminder service
func NewReminderService(
	leaseRepo domain.LeaseRepository,
	paymentRepo domain.RentPaymentRepository,
	renterRepo domain.RenterProfileRepository,
	tenantRepo tenantDomain.TenantRepository,
	notificationService sharedDomain.NotificationService,
	emailService sharedDomain.EmailService,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	config ReminderConfig,
) *ReminderService {
	return NewReminderServiceWithTimeProvider(
		leaseRepo,
		paymentRepo,
		renterRepo,
		tenantRepo,
		notificationService,
		emailService,
		eventBus,
		logger,
		&DefaultTimeProvider{},
		config,
	)
}

// NewReminderServiceWithTimeProvider creates a new reminder service with custom time provider (for testing)
func NewReminderServiceWithTimeProvider(
	leaseRepo domain.LeaseRepository,
	paymentRepo domain.RentPaymentRepository,
	renterRepo domain.RenterProfileRepository,
	tenantRepo tenantDomain.TenantRepository,
	notificationService sharedDomain.NotificationService,
	emailService sharedDomain.EmailService,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	timeProvider TimeProvider,
	config ReminderConfig,
) *ReminderService {
	// Set default config values if not provided
	if len(config.RentDueReminderDays) == 0 {
		config.RentDueReminderDays = []int{7, 3, 1}
	}
	if len(config.LeaseExpiryReminderDays) == 0 {
		config.LeaseExpiryReminderDays = []int{60, 30, 14, 7}
	}
	if config.OverdueReminderIntervalDays == 0 {
		config.OverdueReminderIntervalDays = 3
	}
	if config.DefaultTimezone == "" {
		config.DefaultTimezone = "UTC"
	}
	if config.ReminderSendTime == "" {
		config.ReminderSendTime = "09:00"
	}
	
	return &ReminderService{
		leaseRepo:           leaseRepo,
		paymentRepo:         paymentRepo,
		renterRepo:          renterRepo,
		tenantRepo:          tenantRepo,
		notificationService: notificationService,
		emailService:        emailService,
		eventBus:            eventBus,
		logger:              logger,
		timeProvider:        timeProvider,
		config:              config,
	}
}

// ProcessRentDueReminders processes rent due reminders for all active leases
func (s *ReminderService) ProcessRentDueReminders(ctx context.Context, tenantID sharedDomain.ID) error {
	s.logger.Info("Processing rent due reminders")
	
	// Get all active leases for the tenant
	// Note: In production, this would be paginated
	activeLeases, err := s.leaseRepo.FindActiveLeases(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get active leases: %w", err)
	}
	
	now := s.timeProvider.Now()
	remindersSent := 0
	
	for _, lease := range activeLeases {
		// Get upcoming payments for this lease. IF-11 G7 — an invoice-mode lease
		// has no rent_payments; its upcoming-due rows come from the invoice ledger
		// (as synthetic payments). billing_mode is the gate; nil reader → legacy.
		var payments []*domain.RentPayment
		if lease.BillingMode == domain.BillingModeInvoice && s.dueInvoices != nil {
			rows, ierr := s.dueInvoices.UpcomingDueInvoices(ctx, lease.ID, lease.TenantID, now)
			if ierr != nil {
				s.logger.Error("Failed to get due invoices for lease",
					sharedDomain.Field{Key: "lease_id", Value: lease.ID},
					sharedDomain.Field{Key: "error", Value: ierr.Error()},
				)
				continue
			}
			for _, row := range rows {
				payments = append(payments, syntheticInvoicePayment(row))
			}
		} else {
			var err error
			payments, err = s.paymentRepo.FindByLease(ctx, lease.ID, lease.TenantID)
			if err != nil {
				s.logger.Error("Failed to get payments for lease",
					sharedDomain.Field{Key: "lease_id", Value: lease.ID},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
				continue
			}
		}

		// Check each payment for reminder eligibility
		for _, payment := range payments {
			if payment.Status != domain.PaymentStatusPending {
				continue
			}
			
			daysUntilDue := int(payment.DueDate.Sub(now).Hours()/24 + 0.5) // Round to nearest day
			
			// Check if we should send a reminder based on configured days
			for _, reminderDay := range s.config.RentDueReminderDays {
				if daysUntilDue == reminderDay {
					if err := s.sendRentDueReminder(ctx, lease, payment, reminderDay); err != nil {
						s.logger.Error("Failed to send rent due reminder",
							sharedDomain.Field{Key: "lease_id", Value: lease.ID},
							sharedDomain.Field{Key: "payment_id", Value: payment.ID},
							sharedDomain.Field{Key: "error", Value: err.Error()},
						)
					} else {
						remindersSent++
					}
					break
				}
			}
		}
	}
	
	s.logger.Info("Rent due reminders processed",
		sharedDomain.Field{Key: "reminders_sent", Value: remindersSent},
	)
	
	return nil
}

// ProcessOverdueReminders processes overdue payment reminders
func (s *ReminderService) ProcessOverdueReminders(ctx context.Context, tenantID sharedDomain.ID) error {
	s.logger.Info("Processing overdue payment reminders")
	
	// Get all overdue payments for the tenant
	overduePayments, err := s.paymentRepo.FindOverduePayments(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get overdue payments: %w", err)
	}
	
	remindersSent := 0
	now := time.Now()
	
	for _, payment := range overduePayments {
		// Calculate days overdue
		daysOverdue := int(now.Sub(payment.DueDate).Hours() / 24)
		
		// Send reminder every N days as configured
		if daysOverdue > 0 && daysOverdue%s.config.OverdueReminderIntervalDays == 0 {
			// Get lease for this payment
			lease, err := s.leaseRepo.GetByID(ctx, payment.LeaseID)
			if err != nil {
				s.logger.Error("Failed to get lease for overdue payment",
					sharedDomain.Field{Key: "payment_id", Value: payment.ID},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
				continue
			}
			
			if err := s.sendOverdueReminder(ctx, lease, payment, daysOverdue); err != nil {
				s.logger.Error("Failed to send overdue reminder",
					sharedDomain.Field{Key: "payment_id", Value: payment.ID},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
			} else {
				remindersSent++
			}
		}
	}

	// IF-11 G7 — invoice-mode leases have no rent_payments; their overdue rent
	// lives in the invoice ledger. Process overdue invoices for invoice-mode
	// leases as synthetic payments. billing_mode is the gate; nil reader → skipped.
	if s.dueInvoices != nil {
		overdueInvoices, ierr := s.dueInvoices.OverdueInvoices(ctx, tenantID, now)
		if ierr != nil {
			s.logger.Error("Failed to get overdue invoices",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID}, sharedDomain.Field{Key: "error", Value: ierr.Error()})
		} else {
			for _, row := range overdueInvoices {
				daysOverdue := int(now.Sub(row.DueDate).Hours() / 24)
				if daysOverdue <= 0 || daysOverdue%s.config.OverdueReminderIntervalDays != 0 {
					continue
				}
				lease, err := s.leaseRepo.GetByID(ctx, row.LeaseID)
				if err != nil {
					s.logger.Error("Failed to get lease for overdue invoice",
						sharedDomain.Field{Key: "invoice_id", Value: row.InvoiceID}, sharedDomain.Field{Key: "error", Value: err.Error()})
					continue
				}
				if err := s.sendOverdueReminder(ctx, lease, syntheticInvoicePayment(row), daysOverdue); err != nil {
					s.logger.Error("Failed to send overdue reminder (invoice)",
						sharedDomain.Field{Key: "invoice_id", Value: row.InvoiceID}, sharedDomain.Field{Key: "error", Value: err.Error()})
				} else {
					remindersSent++
				}
			}
		}
	}

	s.logger.Info("Overdue reminders processed",
		sharedDomain.Field{Key: "reminders_sent", Value: remindersSent},
	)

	return nil
}

// ProcessLeaseExpiryReminders processes lease expiry reminders
func (s *ReminderService) ProcessLeaseExpiryReminders(ctx context.Context, tenantID sharedDomain.ID) error {
	s.logger.Info("Processing lease expiry reminders")
	
	activeLeases, err := s.leaseRepo.FindActiveLeases(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get active leases: %w", err)
	}
	
	now := s.timeProvider.Now()
	remindersSent := 0
	
	for _, lease := range activeLeases {
		daysUntilExpiry := int(lease.EndDate.Sub(now).Hours()/24 + 0.5) // Round to nearest day
		
		// Check if we should send a reminder based on configured days
		for _, reminderDay := range s.config.LeaseExpiryReminderDays {
			if daysUntilExpiry == reminderDay {
				if err := s.sendLeaseExpiryReminder(ctx, lease, reminderDay); err != nil {
					s.logger.Error("Failed to send lease expiry reminder",
						sharedDomain.Field{Key: "lease_id", Value: lease.ID},
						sharedDomain.Field{Key: "error", Value: err.Error()},
					)
				} else {
					remindersSent++
				}
				break
			}
		}
	}
	
	s.logger.Info("Lease expiry reminders processed",
		sharedDomain.Field{Key: "reminders_sent", Value: remindersSent},
	)
	
	return nil
}

// SendCustomReminder sends a custom reminder to a tenant
func (s *ReminderService) SendCustomReminder(ctx context.Context, tenantID sharedDomain.ID, subject, message string) error {
	tenant, err := s.renterRepo.GetByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get tenant: %w", err)
	}
	
	channels := s.getEnabledChannels()
	
	notification := sharedDomain.Notification{
		ID:       sharedDomain.NewID(),
		Type:     "custom_reminder",
		Channels: channels,
		To:       []string{tenant.Email},
		Subject:  subject,
		Body:     message,
		Data: map[string]interface{}{
			"tenant_name": tenant.FullName,
			"tenant_id":   tenantID.String(),
		},
	}
	
	return s.notificationService.SendNotification(ctx, notification)
}

// Multi-tenant wrapper methods

// ProcessRentDueRemindersForAllTenants processes rent due reminders for all active tenants
func (s *ReminderService) ProcessRentDueRemindersForAllTenants(ctx context.Context) error {
	s.logger.Info("Processing rent due reminders for all active tenants")
	
	// Get all active tenants
	activeTenants, err := s.tenantRepo.FindActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active tenants: %w", err)
	}
	
	totalProcessed := 0
	totalErrors := 0
	
	for _, tenant := range activeTenants {
		if err := s.ProcessRentDueReminders(ctx, tenant.ID); err != nil {
			s.logger.Error("Failed to process rent due reminders for tenant",
				sharedDomain.Field{Key: "tenant_id", Value: tenant.ID},
				sharedDomain.Field{Key: "tenant_name", Value: tenant.Name},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			totalErrors++
		} else {
			totalProcessed++
		}
	}
	
	s.logger.Info("Completed rent due reminders for all active tenants",
		sharedDomain.Field{Key: "total_tenants", Value: len(activeTenants)},
		sharedDomain.Field{Key: "successful", Value: totalProcessed},
		sharedDomain.Field{Key: "errors", Value: totalErrors},
	)
	
	if totalErrors > 0 && totalProcessed == 0 {
		return fmt.Errorf("failed to process rent due reminders for all %d active tenants", len(activeTenants))
	}
	
	return nil
}

// ProcessOverdueRemindersForAllTenants processes overdue payment reminders for all active tenants
func (s *ReminderService) ProcessOverdueRemindersForAllTenants(ctx context.Context) error {
	s.logger.Info("Processing overdue reminders for all active tenants")
	
	// Get all active tenants
	activeTenants, err := s.tenantRepo.FindActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active tenants: %w", err)
	}
	
	totalProcessed := 0
	totalErrors := 0
	
	for _, tenant := range activeTenants {
		if err := s.ProcessOverdueReminders(ctx, tenant.ID); err != nil {
			s.logger.Error("Failed to process overdue reminders for tenant",
				sharedDomain.Field{Key: "tenant_id", Value: tenant.ID},
				sharedDomain.Field{Key: "tenant_name", Value: tenant.Name},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			totalErrors++
		} else {
			totalProcessed++
		}
	}
	
	s.logger.Info("Completed overdue reminders for all active tenants",
		sharedDomain.Field{Key: "total_tenants", Value: len(activeTenants)},
		sharedDomain.Field{Key: "successful", Value: totalProcessed},
		sharedDomain.Field{Key: "errors", Value: totalErrors},
	)
	
	if totalErrors > 0 && totalProcessed == 0 {
		return fmt.Errorf("failed to process overdue reminders for all %d active tenants", len(activeTenants))
	}
	
	return nil
}

// ProcessLeaseExpiryRemindersForAllTenants processes lease expiry reminders for all active tenants
func (s *ReminderService) ProcessLeaseExpiryRemindersForAllTenants(ctx context.Context) error {
	s.logger.Info("Processing lease expiry reminders for all active tenants")
	
	// Get all active tenants
	activeTenants, err := s.tenantRepo.FindActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active tenants: %w", err)
	}
	
	totalProcessed := 0
	totalErrors := 0
	
	for _, tenant := range activeTenants {
		if err := s.ProcessLeaseExpiryReminders(ctx, tenant.ID); err != nil {
			s.logger.Error("Failed to process lease expiry reminders for tenant",
				sharedDomain.Field{Key: "tenant_id", Value: tenant.ID},
				sharedDomain.Field{Key: "tenant_name", Value: tenant.Name},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			totalErrors++
		} else {
			totalProcessed++
		}
	}
	
	s.logger.Info("Completed lease expiry reminders for all active tenants",
		sharedDomain.Field{Key: "total_tenants", Value: len(activeTenants)},
		sharedDomain.Field{Key: "successful", Value: totalProcessed},
		sharedDomain.Field{Key: "errors", Value: totalErrors},
	)
	
	if totalErrors > 0 && totalProcessed == 0 {
		return fmt.Errorf("failed to process lease expiry reminders for all %d active tenants", len(activeTenants))
	}
	
	return nil
}

// GetActiveTenantIDs returns a list of all active tenant IDs (utility method)
func (s *ReminderService) GetActiveTenantIDs(ctx context.Context) ([]sharedDomain.ID, error) {
	activeTenants, err := s.tenantRepo.FindActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active tenants: %w", err)
	}
	
	tenantIDs := make([]sharedDomain.ID, len(activeTenants))
	for i, tenant := range activeTenants {
		tenantIDs[i] = tenant.ID
	}
	
	return tenantIDs, nil
}

// Private helper methods

// resolveLangForLease resolves the language to use for a reminder tied to a lease.
// It looks up the tenant's primary language via the tenant repository and falls back to "en".
func (s *ReminderService) resolveLangForLease(ctx context.Context, lease *domain.Lease) string {
	if s.tenantRepo == nil {
		return i18n.ResolveLanguage("", "", "")
	}
	lang, err := s.tenantRepo.GetPrimaryLanguage(ctx, lease.TenantID)
	if err != nil {
		return i18n.ResolveLanguage("", "", "")
	}
	return i18n.ResolveLanguage("", "", lang)
}

func (s *ReminderService) sendRentDueReminder(ctx context.Context, lease *domain.Lease, payment *domain.RentPayment, daysUntilDue int) error {
	// Get renter profile (required for reminder)
	if lease.RenterID == nil {
		return fmt.Errorf("cannot send reminder: no renter assigned to lease")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, lease.TenantID)
	if err != nil {
		return fmt.Errorf("failed to get renter profile: %w", err)
	}
	tenant := renter
	lang := s.resolveLangForLease(ctx, lease)

	// Prepare reminder data
	reminderData := map[string]interface{}{
		"tenant_name":    tenant.FullName,
		"amount_due":     payment.AmountDue.String(),
		"due_date":       i18n.FormatDate(payment.DueDate, lang),
		"days_until_due": daysUntilDue,
		"property_id":    lease.PropertyID.String(),
		"payment_id":     payment.ID.String(),
	}

	subject := i18n.TPlural(lang, "ReminderSubjectDue", daysUntilDue, nil)

	// Send email reminder
	if s.config.EnableEmailReminders {
		emailBody := s.formatRentDueEmailTemplate(lang, reminderData)
		if err := s.emailService.SendEmail(ctx, []string{tenant.Email}, subject, emailBody); err != nil {
			s.logger.Error("Failed to send rent due email",
				sharedDomain.Field{Key: "tenant_email", Value: tenant.Email},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}
	
	// Send general notification
	channels := s.getEnabledChannels()
	notification := sharedDomain.Notification{
		ID:       sharedDomain.NewID(),
		Type:     string(ReminderTypeRentDue),
		Channels: channels,
		To:       []string{tenant.Email, tenant.PhoneNumber},
		Subject:  subject,
		Body:     s.formatRentDueMessage(lang, reminderData),
		Data:     reminderData,
	}
	
	if err := s.notificationService.SendNotification(ctx, notification); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}
	
	// Log reminder sent
	s.logger.Info("Rent due reminder sent",
		sharedDomain.Field{Key: "lease_id", Value: lease.ID},
		sharedDomain.Field{Key: "payment_id", Value: payment.ID},
		sharedDomain.Field{Key: "days_until_due", Value: daysUntilDue},
	)
	
	return nil
}

func (s *ReminderService) sendOverdueReminder(ctx context.Context, lease *domain.Lease, payment *domain.RentPayment, daysOverdue int) error {
	// Get renter profile (required for reminder)
	if lease.RenterID == nil {
		return fmt.Errorf("cannot send reminder: no renter assigned to lease")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, lease.TenantID)
	if err != nil {
		return fmt.Errorf("failed to get renter profile: %w", err)
	}
	tenant := renter
	overduelang := s.resolveLangForLease(ctx, lease)

	// Calculate total amount due including late fees
	totalDue := payment.GetTotalAmountDue()
	lateFeeAmount := payment.LateFeeAmount

	reminderData := map[string]interface{}{
		"tenant_name":  tenant.FullName,
		"amount_due":   payment.AmountDue.String(),
		"late_fee":     lateFeeAmount.String(),
		"total_due":    totalDue.String(),
		"due_date":     i18n.FormatDate(payment.DueDate, overduelang),
		"days_overdue": daysOverdue,
		"property_id":  lease.PropertyID.String(),
		"payment_id":   payment.ID.String(),
	}

	subject := i18n.TPlural(overduelang, "ReminderSubjectOverdue", daysOverdue, nil)
	
	// Send email reminder
	if s.config.EnableEmailReminders {
		emailBody := s.formatOverdueEmailTemplate(overduelang, reminderData)
		if err := s.emailService.SendEmail(ctx, []string{tenant.Email}, subject, emailBody); err != nil {
			s.logger.Error("Failed to send overdue email",
				sharedDomain.Field{Key: "tenant_email", Value: tenant.Email},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}
	
	// Send general notification
	channels := s.getEnabledChannels()
	notification := sharedDomain.Notification{
		ID:       sharedDomain.NewID(),
		Type:     string(ReminderTypeRentOverdue),
		Channels: channels,
		To:       []string{tenant.Email, tenant.PhoneNumber},
		Subject:  subject,
		Body:     s.formatOverdueMessage(overduelang, reminderData),
		Data:     reminderData,
		Priority: "high", // Overdue reminders are high priority
	}
	
	return s.notificationService.SendNotification(ctx, notification)
}

func (s *ReminderService) sendLeaseExpiryReminder(ctx context.Context, lease *domain.Lease, daysUntilExpiry int) error {
	// Get renter profile (required for reminder)
	if lease.RenterID == nil {
		return fmt.Errorf("cannot send reminder: no renter assigned to lease")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, lease.TenantID)
	if err != nil {
		return fmt.Errorf("failed to get renter profile: %w", err)
	}
	tenant := renter
	expirylang := s.resolveLangForLease(ctx, lease)

	reminderData := map[string]interface{}{
		"tenant_name":       tenant.FullName,
		"lease_end_date":    i18n.FormatDate(lease.EndDate, expirylang),
		"days_until_expiry": daysUntilExpiry,
		"property_id":       lease.PropertyID.String(),
		"lease_id":          lease.ID.String(),
		"renewable":         lease.LeaseTerms.Renewable,
	}

	subject := i18n.TPlural(expirylang, "ReminderSubjectExpiry", daysUntilExpiry, nil)
	
	// Send email reminder
	if s.config.EnableEmailReminders {
		emailBody := s.formatLeaseExpiryEmailTemplate(expirylang, reminderData)
		if err := s.emailService.SendEmail(ctx, []string{tenant.Email}, subject, emailBody); err != nil {
			s.logger.Error("Failed to send lease expiry email",
				sharedDomain.Field{Key: "tenant_email", Value: tenant.Email},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}
	
	// Send general notification
	channels := s.getEnabledChannels()
	notification := sharedDomain.Notification{
		ID:       sharedDomain.NewID(),
		Type:     string(ReminderTypeLeaseExpiring),
		Channels: channels,
		To:       []string{tenant.Email, tenant.PhoneNumber},
		Subject:  subject,
		Body:     s.formatLeaseExpiryMessage(expirylang, reminderData),
		Data:     reminderData,
	}
	
	return s.notificationService.SendNotification(ctx, notification)
}


func (s *ReminderService) getEnabledChannels() []string {
	channels := []string{}
	
	if s.config.EnableEmailReminders {
		channels = append(channels, "email")
	}
	if s.config.EnableSMSReminders {
		channels = append(channels, "sms")
	}
	if s.config.EnablePushNotifications {
		channels = append(channels, "push")
	}
	
	return channels
}

// Email template formatters — use i18n for locale-aware email bodies.

func (s *ReminderService) formatRentDueEmailTemplate(lang string, data map[string]interface{}) string {
	return i18n.T(lang, "EmailBodyRentDue", map[string]interface{}{
		"TenantName":   data["tenant_name"],
		"AmountDue":    data["amount_due"],
		"DueDate":      data["due_date"],
		"DaysUntilDue": data["days_until_due"],
	})
}

func (s *ReminderService) formatOverdueEmailTemplate(lang string, data map[string]interface{}) string {
	return i18n.T(lang, "EmailBodyOverdue", map[string]interface{}{
		"TenantName":   data["tenant_name"],
		"AmountDue":    data["amount_due"],
		"LateFee":      data["late_fee"],
		"TotalDue":     data["total_due"],
		"DueDate":      data["due_date"],
		"DaysOverdue":  data["days_overdue"],
	})
}

func (s *ReminderService) formatLeaseExpiryEmailTemplate(lang string, data map[string]interface{}) string {
	renewalText := ""
	if renewable, ok := data["renewable"].(bool); ok && renewable {
		renewalText = i18n.T(lang, "EmailRenewalEligible", nil)
	}

	return i18n.T(lang, "EmailBodyLeaseExpiry", map[string]interface{}{
		"TenantName":      data["tenant_name"],
		"LeaseEndDate":    data["lease_end_date"],
		"DaysUntilExpiry": data["days_until_expiry"],
		"RenewalText":     renewalText,
	})
}

func (s *ReminderService) formatRentDueMessage(lang string, data map[string]interface{}) string {
	count, _ := data["days_until_due"].(int)
	return i18n.TPlural(lang, "ReminderBodyDue", count, map[string]interface{}{
		"AmountDue": data["amount_due"],
		"DueDate":   data["due_date"],
		"Count":     count,
	})
}

func (s *ReminderService) formatOverdueMessage(lang string, data map[string]interface{}) string {
	count, _ := data["days_overdue"].(int)
	return i18n.TPlural(lang, "ReminderBodyOverdue", count, map[string]interface{}{
		"AmountDue": data["amount_due"],
		"TotalDue":  data["total_due"],
		"Count":     count,
	})
}

func (s *ReminderService) formatLeaseExpiryMessage(lang string, data map[string]interface{}) string {
	count, _ := data["days_until_expiry"].(int)
	return i18n.TPlural(lang, "ReminderBodyExpiry", count, map[string]interface{}{
		"LeaseEndDate": data["lease_end_date"],
		"Count":        count,
	})
}

// ─── Single-payment public helpers (Temporal workflow activities) ──────
//
// The batch entry points (ProcessRentDueReminders / ProcessOverdueReminders)
// iterate every relevant payment for a tenant. The PaymentCycleWorkflow
// drives its own per-payment reminder loop and needs a per-payment API
// so it can pass the exact payment_id and computed days-late at each
// tick. These wrap the existing private sender methods after fetching
// the lease + payment by ID — same behaviour as the batch loop for a
// single payment.

// SendRentDueReminderForPayment dispatches a rent-due reminder for the
// specified payment. The caller is responsible for deciding when to
// invoke (typically right before the due date). Errors are surfaced
// rather than swallowed (batch helpers log + continue; the workflow
// activity should retry via Temporal's retry policy).
func (s *ReminderService) SendRentDueReminderForPayment(ctx context.Context, tenantID, paymentID sharedDomain.ID, daysUntilDue int) error {
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID)
	if err != nil {
		return fmt.Errorf("get payment %s: %w", paymentID, err)
	}
	if payment == nil {
		return fmt.Errorf("payment %s not found for tenant %s", paymentID, tenantID)
	}
	lease, err := s.leaseRepo.GetByID(ctx, payment.LeaseID)
	if err != nil {
		return fmt.Errorf("get lease %s for payment %s: %w", payment.LeaseID, paymentID, err)
	}
	if lease == nil {
		return fmt.Errorf("lease %s not found for payment %s", payment.LeaseID, paymentID)
	}
	return s.sendRentDueReminder(ctx, lease, payment, daysUntilDue)
}

// SendOverdueReminderForPayment dispatches an overdue reminder for the
// specified payment. Same caller contract as SendRentDueReminderForPayment.
func (s *ReminderService) SendOverdueReminderForPayment(ctx context.Context, tenantID, paymentID sharedDomain.ID, daysOverdue int) error {
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID)
	if err != nil {
		return fmt.Errorf("get payment %s: %w", paymentID, err)
	}
	if payment == nil {
		return fmt.Errorf("payment %s not found for tenant %s", paymentID, tenantID)
	}
	lease, err := s.leaseRepo.GetByID(ctx, payment.LeaseID)
	if err != nil {
		return fmt.Errorf("get lease %s for payment %s: %w", payment.LeaseID, paymentID, err)
	}
	if lease == nil {
		return fmt.Errorf("lease %s not found for payment %s", payment.LeaseID, paymentID)
	}
	return s.sendOverdueReminder(ctx, lease, payment, daysOverdue)
}
