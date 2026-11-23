package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	notifInterfaces "maagi/internal/modules/notifications/application/interfaces"
	realtimeHub "maagi/internal/modules/realtime/hub"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	sharedRepos "maagi/internal/shared/repositories"
)

// TaxNotificationHandler handles tax reminder and escalation events
// to send notifications to property owners
type TaxNotificationHandler struct {
	emailService   notifInterfaces.EmailService
	smsService     notifInterfaces.SMSService
	userRepository sharedRepos.UserRepository
	realtimeHub    *realtimeHub.Hub
	logger         sharedDomain.Logger
	inboxStore     inbox.Store
	frontendURL    string
}

// NewTaxNotificationHandler creates a new tax notification handler
func NewTaxNotificationHandler(
	emailService notifInterfaces.EmailService,
	userRepository sharedRepos.UserRepository,
	realtimeHub *realtimeHub.Hub,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
	frontendURL string,
) *TaxNotificationHandler {
	return &TaxNotificationHandler{
		emailService:   emailService,
		userRepository: userRepository,
		realtimeHub:    realtimeHub,
		logger:         logger,
		inboxStore:     inboxStore,
		frontendURL:    frontendURL,
	}
}

// WithSMSService adds SMS service support
func (h *TaxNotificationHandler) WithSMSService(smsService notifInterfaces.SMSService) *TaxNotificationHandler {
	h.smsService = smsService
	return h
}

// Handle routes events to appropriate handlers
func (h *TaxNotificationHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	switch e := event.(type) {
	case domain.TaxPaymentReminderEvent:
		return h.HandlePaymentReminder(ctx, e)
	case domain.TaxPaymentOverdueEscalationEvent:
		return h.HandleOverdueEscalation(ctx, e)
	default:
		return fmt.Errorf("unhandled event type: %s", event.GetEventType())
	}
}

// GetEventType returns the event type pattern this handler processes
func (h *TaxNotificationHandler) GetEventType() string {
	return "tax.payment.reminder.*"
}

// HandlePaymentReminder processes tax payment reminder events
func (h *TaxNotificationHandler) HandlePaymentReminder(ctx context.Context, event domain.TaxPaymentReminderEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "TaxNotificationHandler.HandlePaymentReminder"

	// Marshal payload for idempotency
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing TaxPaymentReminderEvent",
				sharedDomain.Field{Key: "tax_account_id", Value: event.TaxAccountID.String()},
				sharedDomain.Field{Key: "installment_id", Value: event.InstallmentID.String()},
				sharedDomain.Field{Key: "reminder_type", Value: string(event.ReminderType)},
				sharedDomain.Field{Key: "days_until_due", Value: event.DaysUntilDue})

			// Get owner user details for notification
			owner, err := h.userRepository.FindByID(ctx, event.OwnerID)
			if err != nil {
				h.logger.Warn("Failed to find owner for tax reminder",
					sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
				return nil // Don't fail the whole event processing
			}

			// Send email notification
			if h.emailService != nil && !owner.Email.IsEmpty() {
				emailReq := h.buildReminderEmailRequest(owner.Email.String(), owner.FirstName, event)
				if _, err := h.emailService.SendEmail(ctx, emailReq); err != nil {
					h.logger.Error("Failed to send tax reminder email",
						sharedDomain.Field{Key: "email", Value: owner.Email.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()})
				} else {
					h.logger.Info("Sent tax reminder email",
						sharedDomain.Field{Key: "email", Value: owner.Email.String()},
						sharedDomain.Field{Key: "reminder_type", Value: string(event.ReminderType)})
				}
			}

			// Send SMS notification for urgent reminders (1 day before or overdue)
			if h.smsService != nil && !owner.Phone.IsEmpty() {
				if event.ReminderType == domain.ReminderType1Day ||
					event.ReminderType == domain.ReminderTypeDueDay ||
					event.ReminderType == domain.ReminderTypeOverdue {
					smsReq := h.buildReminderSMSRequest(owner.Phone.String(), event)
					if _, err := h.smsService.SendSMS(ctx, smsReq); err != nil {
						h.logger.Warn("Failed to send tax reminder SMS",
							sharedDomain.Field{Key: "phone", Value: owner.Phone.String()},
							sharedDomain.Field{Key: "error", Value: err.Error()})
					}
				}
			}

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "tax_reminders",
					Data: map[string]interface{}{
						"type":           "TAX_PAYMENT_REMINDER",
						"tax_account_id": event.TaxAccountID.String(),
						"installment_id": event.InstallmentID.String(),
						"reminder_type":  string(event.ReminderType),
						"days_until_due": event.DaysUntilDue,
						"due_date":       event.DueDate.Format("2006-01-02"),
						"amount_due":     event.Amount.Amount - event.PaidAmount.Amount,
						"currency":       event.Amount.Currency,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			return nil
		},
	)
}

// HandleOverdueEscalation processes tax payment overdue escalation events
func (h *TaxNotificationHandler) HandleOverdueEscalation(ctx context.Context, event domain.TaxPaymentOverdueEscalationEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "TaxNotificationHandler.HandleOverdueEscalation"

	// Marshal payload for idempotency
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing TaxPaymentOverdueEscalationEvent",
				sharedDomain.Field{Key: "tax_account_id", Value: event.TaxAccountID.String()},
				sharedDomain.Field{Key: "installment_id", Value: event.InstallmentID.String()},
				sharedDomain.Field{Key: "days_overdue", Value: event.DaysOverdue},
				sharedDomain.Field{Key: "escalation_level", Value: event.EscalationLevel})

			// Get owner user details
			owner, err := h.userRepository.FindByID(ctx, event.OwnerID)
			if err != nil {
				h.logger.Warn("Failed to find owner for escalation",
					sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
				return nil
			}

			// Send escalation email
			if h.emailService != nil && !owner.Email.IsEmpty() {
				emailReq := h.buildEscalationEmailRequest(owner.Email.String(), owner.FirstName, event)
				if _, err := h.emailService.SendEmail(ctx, emailReq); err != nil {
					h.logger.Error("Failed to send escalation email",
						sharedDomain.Field{Key: "email", Value: owner.Email.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()})
				} else {
					h.logger.Info("Sent tax escalation email",
						sharedDomain.Field{Key: "email", Value: owner.Email.String()},
						sharedDomain.Field{Key: "escalation_level", Value: event.EscalationLevel})
				}
			}

			// Send SMS for all escalation levels
			if h.smsService != nil && !owner.Phone.IsEmpty() {
				smsReq := h.buildEscalationSMSRequest(owner.Phone.String(), event)
				if _, err := h.smsService.SendSMS(ctx, smsReq); err != nil {
					h.logger.Warn("Failed to send escalation SMS",
						sharedDomain.Field{Key: "phone", Value: owner.Phone.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()})
				}
			}

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "tax_escalations",
					Data: map[string]interface{}{
						"type":             "TAX_PAYMENT_ESCALATION",
						"tax_account_id":   event.TaxAccountID.String(),
						"installment_id":   event.InstallmentID.String(),
						"days_overdue":     event.DaysOverdue,
						"escalation_level": event.EscalationLevel,
						"overdue_amount":   event.OverdueAmount.Amount,
						"penalty_amount":   event.PenaltyAmount.Amount,
						"currency":         event.OverdueAmount.Currency,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			return nil
		},
	)
}

// buildReminderEmailRequest creates an email request for a payment reminder
func (h *TaxNotificationHandler) buildReminderEmailRequest(
	email, firstName string,
	event domain.TaxPaymentReminderEvent,
) notifInterfaces.EmailRequest {
	subject := h.getReminderSubject(event.ReminderType, event.DaysUntilDue)
	body := h.buildReminderEmailBody(firstName, event)

	return notifInterfaces.EmailRequest{
		To:      email,
		Subject: subject,
		Body:    body,
		IsHTML:  true,
	}
}

// getReminderSubject returns the appropriate email subject based on reminder type
func (h *TaxNotificationHandler) getReminderSubject(reminderType domain.ReminderType, daysUntilDue int) string {
	switch reminderType {
	case domain.ReminderType7Days:
		return "📅 Tax Payment Due in 7 Days"
	case domain.ReminderType3Days:
		return "⚠️ Tax Payment Due in 3 Days"
	case domain.ReminderType1Day:
		return "🚨 Tax Payment Due Tomorrow"
	case domain.ReminderTypeDueDay:
		return "🚨 Tax Payment Due Today"
	case domain.ReminderTypeOverdue:
		return fmt.Sprintf("❌ Tax Payment Overdue by %d Days", -daysUntilDue)
	default:
		return "Tax Payment Reminder"
	}
}

// buildReminderEmailBody creates the HTML email body for a reminder
func (h *TaxNotificationHandler) buildReminderEmailBody(firstName string, event domain.TaxPaymentReminderEvent) string {
	urgencyColor := "#007bff" // blue
	urgencyMessage := "Your tax payment is coming up."

	switch event.ReminderType {
	case domain.ReminderType7Days:
		urgencyColor = "#17a2b8" // info blue
		urgencyMessage = "Your tax payment is due in 7 days."
	case domain.ReminderType3Days:
		urgencyColor = "#ffc107" // warning yellow
		urgencyMessage = "Your tax payment is due in 3 days."
	case domain.ReminderType1Day:
		urgencyColor = "#fd7e14" // orange
		urgencyMessage = "Your tax payment is due tomorrow."
	case domain.ReminderTypeDueDay:
		urgencyColor = "#dc3545" // red
		urgencyMessage = "Your tax payment is due today."
	case domain.ReminderTypeOverdue:
		urgencyColor = "#dc3545" // red
		urgencyMessage = fmt.Sprintf("Your tax payment is overdue by %d days.", -event.DaysUntilDue)
	}

	amountDue := event.Amount.Amount - event.PaidAmount.Amount

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Tax Payment Reminder</title>
</head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="border-left: 4px solid %s; padding-left: 20px;">
        <h1 style="color: #2c3e50;">Tax Payment Reminder</h1>
        <p style="color: %s; font-weight: bold;">%s</p>
    </div>

    <p>Hello %s,</p>

    <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
        <table style="width: 100%%;">
            <tr>
                <td style="padding: 8px 0;"><strong>Tax Year:</strong></td>
                <td style="padding: 8px 0;">%d</td>
            </tr>
            <tr>
                <td style="padding: 8px 0;"><strong>Installment:</strong></td>
                <td style="padding: 8px 0;">Q%d</td>
            </tr>
            <tr>
                <td style="padding: 8px 0;"><strong>Due Date:</strong></td>
                <td style="padding: 8px 0;">%s</td>
            </tr>
            <tr>
                <td style="padding: 8px 0;"><strong>Amount Due:</strong></td>
                <td style="padding: 8px 0; font-weight: bold; color: %s;">%.2f %s</td>
            </tr>
        </table>
    </div>

    <p>Please ensure your payment is made on time to avoid penalties and late fees.</p>

    <div style="text-align: center; margin: 30px 0;">
        <a href="%s/property-tax" style="background-color: %s; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; display: inline-block;">View Tax Details</a>
    </div>

    <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6; font-size: 12px; color: #6c757d;">
        <p>This is an automated notification from MAAGI. Please do not reply to this email.</p>
    </div>
</body>
</html>`,
		urgencyColor, urgencyColor, urgencyMessage,
		firstName,
		event.TaxYear, event.Quarter,
		event.DueDate.Format("January 2, 2006"),
		urgencyColor, float64(amountDue)/100.0, event.Amount.Currency,
		h.frontendURL, urgencyColor)
}

// buildReminderSMSRequest creates an SMS request for a payment reminder
func (h *TaxNotificationHandler) buildReminderSMSRequest(phone string, event domain.TaxPaymentReminderEvent) notifInterfaces.SMSRequest {
	amountDue := event.Amount.Amount - event.PaidAmount.Amount
	var message string

	switch event.ReminderType {
	case domain.ReminderType1Day:
		message = fmt.Sprintf("MAAGI: Tax payment of %.2f %s due TOMORROW (%s). Pay now to avoid penalties.",
			float64(amountDue)/100.0, event.Amount.Currency, event.DueDate.Format("Jan 2"))
	case domain.ReminderTypeDueDay:
		message = fmt.Sprintf("MAAGI: Tax payment of %.2f %s due TODAY. Pay now to avoid penalties.",
			float64(amountDue)/100.0, event.Amount.Currency)
	case domain.ReminderTypeOverdue:
		message = fmt.Sprintf("MAAGI: Tax payment of %.2f %s is OVERDUE by %d days. Pay immediately to avoid further penalties.",
			float64(amountDue)/100.0, event.Amount.Currency, -event.DaysUntilDue)
	default:
		message = fmt.Sprintf("MAAGI: Tax payment reminder - %.2f %s due on %s.",
			float64(amountDue)/100.0, event.Amount.Currency, event.DueDate.Format("Jan 2"))
	}

	return notifInterfaces.SMSRequest{
		To:      phone,
		Message: message,
	}
}

// buildEscalationEmailRequest creates an email request for an overdue escalation
func (h *TaxNotificationHandler) buildEscalationEmailRequest(
	email, firstName string,
	event domain.TaxPaymentOverdueEscalationEvent,
) notifInterfaces.EmailRequest {
	subject := h.getEscalationSubject(event.EscalationLevel)
	body := h.buildEscalationEmailBody(firstName, event)

	return notifInterfaces.EmailRequest{
		To:      email,
		Subject: subject,
		Body:    body,
		IsHTML:  true,
	}
}

// getEscalationSubject returns the email subject based on escalation level
func (h *TaxNotificationHandler) getEscalationSubject(level int) string {
	switch level {
	case 1:
		return "⚠️ First Warning: Tax Payment Overdue"
	case 2:
		return "🚨 Second Notice: Immediate Payment Required"
	case 3:
		return "❌ Final Notice: Legal Action May Be Taken"
	default:
		return "Tax Payment Overdue Notice"
	}
}

// buildEscalationEmailBody creates the HTML email body for an escalation
func (h *TaxNotificationHandler) buildEscalationEmailBody(firstName string, event domain.TaxPaymentOverdueEscalationEvent) string {
	severityColor := "#dc3545" // red
	var warningTitle, warningMessage string

	switch event.EscalationLevel {
	case 1:
		severityColor = "#ffc107"
		warningTitle = "First Warning"
		warningMessage = "This is a reminder that your tax payment is overdue. Please make payment as soon as possible to avoid additional penalties."
	case 2:
		severityColor = "#fd7e14"
		warningTitle = "Second Notice - Urgent"
		warningMessage = "Your tax payment remains unpaid. Immediate payment is required to avoid further escalation and potential legal proceedings."
	case 3:
		severityColor = "#dc3545"
		warningTitle = "Final Notice - Legal Action"
		warningMessage = "This is your final notice. If payment is not received promptly, legal proceedings may be initiated to recover the outstanding amount."
	}

	totalDue := event.OverdueAmount.Amount + event.PenaltyAmount.Amount

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Tax Payment Overdue</title>
</head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="background-color: %s; color: white; padding: 15px 20px; border-radius: 5px 5px 0 0;">
        <h1 style="margin: 0;">%s</h1>
    </div>

    <div style="border: 1px solid %s; border-top: none; padding: 20px; border-radius: 0 0 5px 5px;">
        <p>Hello %s,</p>

        <p style="font-weight: bold;">%s</p>

        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <table style="width: 100%%;">
                <tr>
                    <td style="padding: 8px 0;"><strong>Tax Year:</strong></td>
                    <td style="padding: 8px 0;">%d</td>
                </tr>
                <tr>
                    <td style="padding: 8px 0;"><strong>Installment:</strong></td>
                    <td style="padding: 8px 0;">Q%d</td>
                </tr>
                <tr>
                    <td style="padding: 8px 0;"><strong>Original Due Date:</strong></td>
                    <td style="padding: 8px 0;">%s</td>
                </tr>
                <tr>
                    <td style="padding: 8px 0;"><strong>Days Overdue:</strong></td>
                    <td style="padding: 8px 0; color: #dc3545; font-weight: bold;">%d days</td>
                </tr>
                <tr>
                    <td style="padding: 8px 0;"><strong>Principal Amount:</strong></td>
                    <td style="padding: 8px 0;">%.2f %s</td>
                </tr>
                <tr>
                    <td style="padding: 8px 0;"><strong>Penalty Amount:</strong></td>
                    <td style="padding: 8px 0; color: #dc3545;">%.2f %s</td>
                </tr>
                <tr style="border-top: 2px solid #dee2e6;">
                    <td style="padding: 12px 0;"><strong>Total Due:</strong></td>
                    <td style="padding: 12px 0; font-size: 1.2em; font-weight: bold; color: #dc3545;">%.2f %s</td>
                </tr>
            </table>
        </div>

        <div style="text-align: center; margin: 30px 0;">
            <a href="%s/property-tax" style="background-color: %s; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; display: inline-block;">Make Payment Now</a>
        </div>

        <p style="font-size: 12px; color: #6c757d;">
            If you have already made this payment, please disregard this notice.
            For questions or payment arrangements, please contact our office.
        </p>
    </div>

    <div style="margin-top: 20px; font-size: 12px; color: #6c757d;">
        <p>This is an automated notification from MAAGI. Please do not reply to this email.</p>
    </div>
</body>
</html>`,
		severityColor, warningTitle, severityColor,
		firstName, warningMessage,
		event.TaxYear, event.Quarter,
		event.OriginalDueDate.Format("January 2, 2006"),
		event.DaysOverdue,
		float64(event.OverdueAmount.Amount)/100.0, event.OverdueAmount.Currency,
		float64(event.PenaltyAmount.Amount)/100.0, event.PenaltyAmount.Currency,
		float64(totalDue)/100.0, event.OverdueAmount.Currency,
		h.frontendURL, severityColor)
}

// buildEscalationSMSRequest creates an SMS request for an overdue escalation
func (h *TaxNotificationHandler) buildEscalationSMSRequest(phone string, event domain.TaxPaymentOverdueEscalationEvent) notifInterfaces.SMSRequest {
	totalDue := event.OverdueAmount.Amount + event.PenaltyAmount.Amount
	var message string

	switch event.EscalationLevel {
	case 1:
		message = fmt.Sprintf("MAAGI: Tax payment of %.2f %s is %d days overdue. Pay now to avoid further penalties.",
			float64(totalDue)/100.0, event.OverdueAmount.Currency, event.DaysOverdue)
	case 2:
		message = fmt.Sprintf("MAAGI URGENT: Tax payment of %.2f %s is %d days overdue. Immediate payment required.",
			float64(totalDue)/100.0, event.OverdueAmount.Currency, event.DaysOverdue)
	case 3:
		message = fmt.Sprintf("MAAGI FINAL NOTICE: Tax payment of %.2f %s is %d days overdue. Legal action may be taken.",
			float64(totalDue)/100.0, event.OverdueAmount.Currency, event.DaysOverdue)
	default:
		message = fmt.Sprintf("MAAGI: Tax payment overdue. Total due: %.2f %s. Please pay immediately.",
			float64(totalDue)/100.0, event.OverdueAmount.Currency)
	}

	return notifInterfaces.SMSRequest{
		To:      phone,
		Message: message,
	}
}
