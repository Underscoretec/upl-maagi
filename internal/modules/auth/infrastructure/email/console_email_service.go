package email

import (
	"context"
	"fmt"
	"time"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/domain"
)

// ConsoleEmailService implements EmailService by logging to console
// This is useful for local development when no email service is configured
type ConsoleEmailService struct {
	logger domain.Logger
}

// NewConsoleEmailService creates a new console-based email service
func NewConsoleEmailService(logger domain.Logger) *ConsoleEmailService {
	return &ConsoleEmailService{
		logger: logger,
	}
}

// SendEmail logs the email details to console
func (s *ConsoleEmailService) SendEmail(ctx context.Context, req notificationInterfaces.EmailRequest) (*notificationInterfaces.EmailResponse, error) {
	s.logger.Info("=== CONSOLE EMAIL SERVICE ===",
		domain.Field{Key: "to", Value: req.To},
		domain.Field{Key: "subject", Value: req.Subject})

	fmt.Printf("\n")
	fmt.Printf("╔══════════════════════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║                          📧 EMAIL (Development Mode)                         ║\n")
	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ To:      %-67s ║\n", req.To)
	fmt.Printf("║ Subject: %-67s ║\n", truncate(req.Subject, 67))
	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════╣\n")
	if req.IsHTML {
		fmt.Printf("║ Body: (HTML content truncated)                                               ║\n")
	} else {
		fmt.Printf("║ Body: %-70s ║\n", truncate(req.Body, 70))
	}
	fmt.Printf("╚══════════════════════════════════════════════════════════════════════════════╝\n")
	fmt.Printf("\n")

	return &notificationInterfaces.EmailResponse{
		MessageID:    fmt.Sprintf("console-%d", time.Now().UnixNano()),
		Status:       "sent",
		Provider:     "console",
		DeliveryTime: 0,
	}, nil
}

// SendBulkEmail logs multiple emails
func (s *ConsoleEmailService) SendBulkEmail(ctx context.Context, requests []notificationInterfaces.EmailRequest) ([]*notificationInterfaces.EmailResponse, error) {
	responses := make([]*notificationInterfaces.EmailResponse, len(requests))
	for i, req := range requests {
		resp, err := s.SendEmail(ctx, req)
		if err != nil {
			return nil, err
		}
		responses[i] = resp
	}
	return responses, nil
}

// SendTemplatedEmail logs templated email
func (s *ConsoleEmailService) SendTemplatedEmail(ctx context.Context, req notificationInterfaces.TemplatedEmailRequest) (*notificationInterfaces.EmailResponse, error) {
	s.logger.Info("=== CONSOLE EMAIL SERVICE (Templated) ===",
		domain.Field{Key: "to", Value: req.To},
		domain.Field{Key: "subject", Value: req.Subject},
		domain.Field{Key: "template_id", Value: req.TemplateID})

	fmt.Printf("\n")
	fmt.Printf("╔══════════════════════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║                      📧 TEMPLATED EMAIL (Development)                        ║\n")
	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ To:       %-66s ║\n", req.To)
	fmt.Printf("║ Subject:  %-66s ║\n", truncate(req.Subject, 66))
	fmt.Printf("║ Template: %-66s ║\n", req.TemplateID)
	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ Data:                                                                        ║\n")
	for k, v := range req.Data {
		fmt.Printf("║   %-10s = %-62s ║\n", k, truncate(fmt.Sprintf("%v", v), 62))
	}
	fmt.Printf("╚══════════════════════════════════════════════════════════════════════════════╝\n")
	fmt.Printf("\n")

	return &notificationInterfaces.EmailResponse{
		MessageID:    fmt.Sprintf("console-%d", time.Now().UnixNano()),
		Status:       "sent",
		Provider:     "console",
		DeliveryTime: 0,
	}, nil
}

// SendLocalizedTemplatedEmail logs localized templated email with magic link URL prominently displayed
func (s *ConsoleEmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error) {
	s.logger.Info("=== CONSOLE EMAIL SERVICE (Localized) ===",
		domain.Field{Key: "to", Value: to},
		domain.Field{Key: "subject", Value: subject},
		domain.Field{Key: "template", Value: baseTemplateID},
		domain.Field{Key: "language", Value: language})

	fmt.Printf("\n")
	fmt.Printf("╔══════════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║                              📧 LOCALIZED EMAIL (Development Mode)                               ║\n")
	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ To:       %-85s ║\n", to)
	fmt.Printf("║ Subject:  %-85s ║\n", truncate(subject, 85))
	fmt.Printf("║ Template: %-85s ║\n", baseTemplateID)
	fmt.Printf("║ Language: %-85s ║\n", language)
	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Check for magic link URL and display it prominently
	if magicLinkURL, ok := data["MagicLinkURL"].(string); ok {
		fmt.Printf("║                                                                                                  ║\n")
		fmt.Printf("║  🔗 MAGIC LINK URL (click to sign in):                                                           ║\n")
		fmt.Printf("║                                                                                                  ║\n")
		fmt.Printf("║  %s\n", magicLinkURL)
		fmt.Printf("║                                                                                                  ║\n")
	}

	fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ Template Data:                                                                                   ║\n")
	for k, v := range data {
		if k == "MagicLinkURL" {
			continue // Already displayed above
		}
		fmt.Printf("║   %-15s = %-76s ║\n", k, truncate(fmt.Sprintf("%v", v), 76))
	}
	fmt.Printf("╚══════════════════════════════════════════════════════════════════════════════════════════════════╝\n")
	fmt.Printf("\n")

	return &notificationInterfaces.EmailResponse{
		MessageID:    fmt.Sprintf("console-%d", time.Now().UnixNano()),
		Status:       "sent",
		Provider:     "console",
		DeliveryTime: 0,
	}, nil
}

// LoadTemplate is a no-op for console service
func (s *ConsoleEmailService) LoadTemplate(templateID, templateContent string) error {
	s.logger.Info("Console email service: LoadTemplate called (no-op)",
		domain.Field{Key: "template_id", Value: templateID})
	return nil
}

// LoadEmbeddedTemplates is a no-op for console service
func (s *ConsoleEmailService) LoadEmbeddedTemplates() error {
	s.logger.Info("Console email service: LoadEmbeddedTemplates called (no-op)")
	return nil
}

// LoadDefaultTemplates is a no-op for console service
func (s *ConsoleEmailService) LoadDefaultTemplates() error {
	s.logger.Info("Console email service: LoadDefaultTemplates called (no-op)")
	return nil
}

// GetDeliveryStatus returns a mock success status
func (s *ConsoleEmailService) GetDeliveryStatus(ctx context.Context, messageID string) (*notificationInterfaces.EmailDeliveryStatus, error) {
	return &notificationInterfaces.EmailDeliveryStatus{
		MessageID: messageID,
		Status:    "delivered",
		Timestamp: time.Now(),
	}, nil
}

// ValidateEmail performs basic email validation
func (s *ConsoleEmailService) ValidateEmail(ctx context.Context, email string) (*notificationInterfaces.EmailValidation, error) {
	// Basic validation - check if it looks like an email
	isValid := len(email) > 3 && contains(email, "@") && contains(email, ".")
	return &notificationInterfaces.EmailValidation{
		Email:   email,
		IsValid: isValid,
	}, nil
}

// Helper function to truncate strings
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
