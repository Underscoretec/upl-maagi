package notifications

import (
	"context"
	"fmt"
	"strings"

	"maagi/internal/modules/messaging/application/events"
	messagingDomain "maagi/internal/modules/messaging/domain"
	notifInterfaces "maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/domain"
	sharedRepos "maagi/internal/shared/repositories"
)

// LeaseRenterReader is messaging's consumer-owned port over the rental module
// (WS F). The email adapter only needs the set of active renter IDs for a property
// to fan out announcement notifications; the rental→messaging adapter wired in
// bootstrap implements it, keeping this package free of any rental/domain import.
type LeaseRenterReader interface {
	ActiveRenterIDsForProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]domain.ID, error)
}

// EmailNotificationAdapter implements the NotificationAdapter interface
// and connects to the actual email and SMS services for sending notifications
type EmailNotificationAdapter struct {
	emailService    notifInterfaces.EmailService
	smsService      notifInterfaces.SMSService
	userRepository  sharedRepos.UserRepository
	leaseReader     LeaseRenterReader
	logger          domain.Logger
	frontendBaseURL string
}

// NewEmailNotificationAdapter creates a new email notification adapter
func NewEmailNotificationAdapter(
	emailService notifInterfaces.EmailService,
	userRepository sharedRepos.UserRepository,
	leaseReader LeaseRenterReader,
	logger domain.Logger,
	frontendBaseURL string,
) *EmailNotificationAdapter {
	return &EmailNotificationAdapter{
		emailService:    emailService,
		userRepository:  userRepository,
		leaseReader:     leaseReader,
		logger:          logger,
		frontendBaseURL: frontendBaseURL,
	}
}

// WithSMSService adds SMS service support to the adapter
func (a *EmailNotificationAdapter) WithSMSService(smsService notifInterfaces.SMSService) *EmailNotificationAdapter {
	a.smsService = smsService
	return a
}

// SendMessageNotification sends a notification about a new message
func (a *EmailNotificationAdapter) SendMessageNotification(ctx context.Context, req events.MessageNotificationRequest) error {
	// Only send email if the delivery channel is email
	if req.Channel != messagingDomain.DeliveryChannelEmail {
		return nil
	}

	// Get recipient details
	for _, recipientID := range req.RecipientIDs {
		user, err := a.userRepository.FindByID(ctx, recipientID)
		if err != nil {
			if a.logger != nil {
				a.logger.Warn("Failed to get user for message notification",
					domain.Field{Key: "user_id", Value: recipientID.String()},
					domain.Field{Key: "error", Value: err.Error()})
			}
			continue
		}

		// Skip if user doesn't have an email
		if user.Email.IsEmpty() {
			continue
		}

		// Build email request
		emailReq := notifInterfaces.EmailRequest{
			To:      user.Email.String(),
			Subject: fmt.Sprintf("New Message from %s", req.SenderName),
			Body:    a.buildMessageEmailBody(req.SenderName, req.MessagePreview),
			IsHTML:  true,
		}

		// Send email
		if _, err := a.emailService.SendEmail(ctx, emailReq); err != nil {
			if a.logger != nil {
				a.logger.Error("Failed to send message notification email",
					domain.Field{Key: "recipient", Value: user.Email.String()},
					domain.Field{Key: "error", Value: err.Error()})
			}
			// Continue to next recipient
		}
	}

	return nil
}

// SendAnnouncementNotification sends a notification about a new announcement
func (a *EmailNotificationAdapter) SendAnnouncementNotification(ctx context.Context, req events.AnnouncementNotificationRequest) error {
	// Check which channels are included
	hasEmailChannel := false
	hasSMSChannel := false
	for _, ch := range req.Channels {
		if ch == messagingDomain.DeliveryChannelEmail {
			hasEmailChannel = true
		}
		if ch == messagingDomain.DeliveryChannelSMS {
			hasSMSChannel = true
		}
	}

	if a.logger != nil {
		a.logger.Info("Processing announcement notification",
			domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()},
			domain.Field{Key: "channels", Value: req.Channels},
			domain.Field{Key: "has_email", Value: hasEmailChannel},
			domain.Field{Key: "has_sms", Value: hasSMSChannel})
	}

	// Get recipients based on target audience (we need user objects for both email and SMS)
	users, err := a.getAnnouncementRecipientUsers(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to get announcement recipients: %w", err)
	}

	if len(users) == 0 {
		if a.logger != nil {
			a.logger.Info("No recipients found for announcement",
				domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()})
		}
		return nil
	}

	// Send email notifications
	if hasEmailChannel && a.emailService != nil {
		if err := a.sendAnnouncementEmails(ctx, req, users); err != nil {
			if a.logger != nil {
				a.logger.Error("Failed to send announcement emails",
					domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()},
					domain.Field{Key: "error", Value: err.Error()})
			}
			// Don't fail completely, try SMS
		}
	}

	// Send SMS notifications
	if hasSMSChannel && a.smsService != nil {
		if err := a.sendAnnouncementSMS(ctx, req, users); err != nil {
			if a.logger != nil {
				a.logger.Error("Failed to send announcement SMS",
					domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()},
					domain.Field{Key: "error", Value: err.Error()})
			}
		}
	} else if hasSMSChannel && a.smsService == nil {
		if a.logger != nil {
			a.logger.Warn("SMS channel requested but SMS service not configured",
				domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()})
		}
	}

	return nil
}

// sendAnnouncementEmails sends email notifications for an announcement
func (a *EmailNotificationAdapter) sendAnnouncementEmails(ctx context.Context, req events.AnnouncementNotificationRequest, users []recipientUser) error {
	subject := a.buildAnnouncementSubject(req.Title, req.Priority)
	body := a.buildAnnouncementEmailBody(req)

	var emailRequests []notifInterfaces.EmailRequest
	for _, user := range users {
		if user.Email != "" {
			emailRequests = append(emailRequests, notifInterfaces.EmailRequest{
				To:      user.Email,
				Subject: subject,
				Body:    body,
				IsHTML:  true,
			})
		}
	}

	if len(emailRequests) == 0 {
		return nil
	}

	if _, err := a.emailService.SendBulkEmail(ctx, emailRequests); err != nil {
		return err
	}

	if a.logger != nil {
		a.logger.Info("Announcement notification emails sent",
			domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()},
			domain.Field{Key: "recipient_count", Value: len(emailRequests)})
	}

	return nil
}

// sendAnnouncementSMS sends SMS notifications for an announcement
func (a *EmailNotificationAdapter) sendAnnouncementSMS(ctx context.Context, req events.AnnouncementNotificationRequest, users []recipientUser) error {
	// Build SMS message (keep it short for SMS)
	message := a.buildAnnouncementSMSMessage(req)

	sentCount := 0
	failedCount := 0

	for _, user := range users {
		if user.Phone == "" {
			continue
		}

		smsReq := notifInterfaces.SMSRequest{
			To:      user.Phone,
			Message: message,
		}

		if _, err := a.smsService.SendSMS(ctx, smsReq); err != nil {
			if a.logger != nil {
				a.logger.Warn("Failed to send SMS to recipient",
					domain.Field{Key: "phone", Value: user.Phone},
					domain.Field{Key: "error", Value: err.Error()})
			}
			failedCount++
		} else {
			sentCount++
		}
	}

	if a.logger != nil {
		a.logger.Info("Announcement SMS notifications completed",
			domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()},
			domain.Field{Key: "sent_count", Value: sentCount},
			domain.Field{Key: "failed_count", Value: failedCount})
	}

	return nil
}

// buildAnnouncementSMSMessage builds a short SMS message for an announcement
func (a *EmailNotificationAdapter) buildAnnouncementSMSMessage(req events.AnnouncementNotificationRequest) string {
	prefix := ""
	switch req.Priority {
	case messagingDomain.AnnouncementPriorityUrgent:
		prefix = "URGENT: "
	case messagingDomain.AnnouncementPriorityImportant:
		prefix = "Important: "
	}

	// Keep message short for SMS (max ~160 characters)
	title := req.Title
	if len(title) > 80 {
		title = title[:77] + "..."
	}

	return fmt.Sprintf("%s%s. View details at %s/announcements", prefix, title, a.frontendBaseURL)
}

// recipientUser holds user info for notifications
type recipientUser struct {
	ID    domain.ID
	Email string
	Phone string
}

// getAnnouncementRecipientUsers gets user objects for announcement recipients
func (a *EmailNotificationAdapter) getAnnouncementRecipientUsers(ctx context.Context, req events.AnnouncementNotificationRequest) ([]recipientUser, error) {
	var users []recipientUser

	// If specific recipient IDs are provided (custom target audience), use those
	if len(req.RecipientIDs) > 0 {
		for _, userID := range req.RecipientIDs {
			user, err := a.userRepository.FindByID(ctx, userID)
			if err != nil {
				if a.logger != nil {
					a.logger.Warn("Failed to get user for announcement",
						domain.Field{Key: "user_id", Value: userID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				continue
			}
			users = append(users, recipientUser{
				ID:    user.ID,
				Email: user.Email.String(),
				Phone: user.Phone.String(),
			})
		}
		return users, nil
	}

	// Handle tenant-wide announcements based on target audience type
	switch req.TargetAudienceType {
	case "all":
		return a.getAllTenantUsers(ctx, req.TenantID)
	case "all_renters":
		return a.getUsersByRole(ctx, req.TenantID, "tenant")
	case "all_owners":
		return a.getUsersByRole(ctx, req.TenantID, "property_owner")
	case "specific_properties":
		return a.getUsersByPropertyIDs(ctx, req.TenantID, req.PropertyIDs)
	default:
		if a.logger != nil {
			a.logger.Warn("Unknown target audience type for announcement",
				domain.Field{Key: "announcement_id", Value: req.AnnouncementID.String()},
				domain.Field{Key: "target_audience_type", Value: req.TargetAudienceType})
		}
		return users, nil
	}
}

// getAllTenantUsers gets all users for a specific tenant
func (a *EmailNotificationAdapter) getAllTenantUsers(ctx context.Context, tenantID domain.ID) ([]recipientUser, error) {
	tenantUsers, err := a.userRepository.FindByTenantID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant users: %w", err)
	}

	var users []recipientUser
	for _, user := range tenantUsers {
		users = append(users, recipientUser{
			ID:    user.ID,
			Email: user.Email.String(),
			Phone: user.Phone.String(),
		})
	}

	if a.logger != nil {
		a.logger.Info("Retrieved tenant users for announcement",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "user_count", Value: len(users)})
	}

	return users, nil
}

// getUsersByRole gets users with a specific role in a tenant
func (a *EmailNotificationAdapter) getUsersByRole(ctx context.Context, tenantID domain.ID, roleSlug string) ([]recipientUser, error) {
	tenantUsers, err := a.userRepository.FindByTenantID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant users: %w", err)
	}

	targetUIProfile := ""
	switch roleSlug {
	case "tenant":
		targetUIProfile = "renter_portal"
	case "property_owner":
		targetUIProfile = "owner_portal"
	}

	var users []recipientUser
	for _, user := range tenantUsers {
		matched := false

		if user.PrimaryRole != nil {
			if user.PrimaryRole.Slug == roleSlug || user.PrimaryRole.UIProfile == targetUIProfile {
				matched = true
			}
		}

		if !matched {
			for _, role := range user.Roles {
				if role.Slug == roleSlug || role.UIProfile == targetUIProfile {
					matched = true
					break
				}
			}
		}

		if matched {
			users = append(users, recipientUser{
				ID:    user.ID,
				Email: user.Email.String(),
				Phone: user.Phone.String(),
			})
		}
	}

	if a.logger != nil {
		a.logger.Info("Retrieved users by role for announcement",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "role_slug", Value: roleSlug},
			domain.Field{Key: "matching_users", Value: len(users)})
	}

	return users, nil
}

// getUsersByPropertyIDs gets users associated with specific properties via active leases
func (a *EmailNotificationAdapter) getUsersByPropertyIDs(ctx context.Context, tenantID domain.ID, propertyIDs []string) ([]recipientUser, error) {
	if a.leaseReader == nil {
		if a.logger != nil {
			a.logger.Warn("LeaseRepository not available for property-specific announcements")
		}
		return nil, nil
	}

	if len(propertyIDs) == 0 {
		return nil, nil
	}

	userIDMap := make(map[string]struct{})

	for _, propertyIDStr := range propertyIDs {
		propertyID, err := domain.ParseID(propertyIDStr)
		if err != nil {
			continue
		}

		renterIDs, err := a.leaseReader.ActiveRenterIDsForProperty(ctx, propertyID, tenantID)
		if err != nil {
			continue
		}

		for _, renterID := range renterIDs {
			// Collect the renter's ID for notifications.
			userIDMap[renterID.String()] = struct{}{}
		}
	}

	var users []recipientUser
	for userIDStr := range userIDMap {
		userID, err := domain.ParseID(userIDStr)
		if err != nil {
			continue
		}

		user, err := a.userRepository.FindByID(ctx, userID)
		if err != nil {
			continue
		}

		users = append(users, recipientUser{
			ID:    user.ID,
			Email: user.Email.String(),
			Phone: user.Phone.String(),
		})
	}

	if a.logger != nil {
		a.logger.Info("Retrieved users by property IDs for announcement",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "property_count", Value: len(propertyIDs)},
			domain.Field{Key: "matching_users", Value: len(users)})
	}

	return users, nil
}

// Legacy method for backward compatibility - returns just email strings
func (a *EmailNotificationAdapter) getAnnouncementRecipients(ctx context.Context, req events.AnnouncementNotificationRequest) ([]string, error) {
	users, err := a.getAnnouncementRecipientUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	var emails []string
	for _, user := range users {
		if user.Email != "" {
			emails = append(emails, user.Email)
		}
	}
	return emails, nil
}

// SendBulkNotifications sends multiple notifications in batch
func (a *EmailNotificationAdapter) SendBulkNotifications(ctx context.Context, requests []events.NotificationRequest) (*events.BulkNotificationResult, error) {
	result := &events.BulkNotificationResult{
		TotalSent:   0,
		TotalFailed: 0,
		Errors:      make([]error, 0),
	}

	for _, req := range requests {
		// Only process email channel
		if req.Channel != "email" {
			continue
		}

		user, err := a.userRepository.FindByID(ctx, req.RecipientID)
		if err != nil {
			result.TotalFailed++
			result.Errors = append(result.Errors, err)
			continue
		}

		if user.Email.IsEmpty() {
			continue
		}

		emailReq := notifInterfaces.EmailRequest{
			To:      user.Email.String(),
			Subject: req.Title,
			Body:    req.Message,
			IsHTML:  true,
		}

		if _, err := a.emailService.SendEmail(ctx, emailReq); err != nil {
			result.TotalFailed++
			result.Errors = append(result.Errors, err)
		} else {
			result.TotalSent++
		}
	}

	return result, nil
}

// buildAnnouncementSubject builds the email subject based on priority
func (a *EmailNotificationAdapter) buildAnnouncementSubject(title string, priority messagingDomain.AnnouncementPriority) string {
	switch priority {
	case messagingDomain.AnnouncementPriorityUrgent:
		return fmt.Sprintf("🚨 URGENT: %s", title)
	case messagingDomain.AnnouncementPriorityImportant:
		return fmt.Sprintf("⚠️ Important: %s", title)
	default:
		return fmt.Sprintf("📢 %s", title)
	}
}

// buildAnnouncementEmailBody builds the HTML email body for an announcement
func (a *EmailNotificationAdapter) buildAnnouncementEmailBody(req events.AnnouncementNotificationRequest) string {
	priorityColor := "#007bff" // blue for normal
	priorityLabel := "Announcement"

	switch req.Priority {
	case messagingDomain.AnnouncementPriorityUrgent:
		priorityColor = "#dc3545" // red
		priorityLabel = "Urgent Announcement"
	case messagingDomain.AnnouncementPriorityImportant:
		priorityColor = "#ffc107" // yellow
		priorityLabel = "Important Announcement"
	}

	ackNote := ""
	if req.RequiresAck {
		ackNote = `
		<div style="background-color: #fff3cd; border-left: 4px solid #ffc107; padding: 15px; margin: 20px 0;">
			<strong>Action Required:</strong> Please acknowledge that you have read this announcement by logging into your account.
		</div>`
	}

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>%s</title>
</head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="border-left: 4px solid %s; padding-left: 20px;">
        <div style="font-size: 12px; color: %s; text-transform: uppercase; letter-spacing: 1px; margin-bottom: 10px;">
            %s
        </div>
        <h1 style="color: #2c3e50; margin-bottom: 20px;">%s</h1>
    </div>

    <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
        <p style="margin: 0; line-height: 1.6;">
            A new announcement has been published. Please log in to your MAAGI account to view the full details.
        </p>
    </div>

    %s

    <div style="text-align: center; margin: 30px 0;">
        <a href="%s/inbox" style="background-color: #007bff; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; display: inline-block;">View Announcement</a>
    </div>

    <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6; font-size: 12px; color: #6c757d;">
        <p>This is an automated notification from MAAGI. Please do not reply to this email.</p>
    </div>
</body>
</html>`, req.Title, priorityColor, priorityColor, priorityLabel, req.Title, ackNote, a.frontendBaseURL)
}

// buildMessageEmailBody builds the HTML email body for a message notification
func (a *EmailNotificationAdapter) buildMessageEmailBody(senderName, messagePreview string) string {
	// Truncate message preview if too long
	if len(messagePreview) > 200 {
		messagePreview = messagePreview[:200] + "..."
	}

	// Escape HTML in message preview
	messagePreview = strings.ReplaceAll(messagePreview, "<", "&lt;")
	messagePreview = strings.ReplaceAll(messagePreview, ">", "&gt;")

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>New Message</title>
</head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
    <h1 style="color: #2c3e50;">New Message from %s</h1>

    <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #007bff;">
        <p style="margin: 0; line-height: 1.6; font-style: italic;">
            "%s"
        </p>
    </div>

    <div style="text-align: center; margin: 30px 0;">
        <a href="%s/communication" style="background-color: #007bff; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; display: inline-block;">View Message</a>
    </div>

    <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6; font-size: 12px; color: #6c757d;">
        <p>This is an automated notification from MAAGI. Please do not reply to this email.</p>
    </div>
</body>
</html>`, senderName, messagePreview, a.frontendBaseURL)
}
