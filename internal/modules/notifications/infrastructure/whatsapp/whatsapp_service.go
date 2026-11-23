// Package whatsapp sends WhatsApp messages through one platform-wide provider.
// Only the "mock" provider exists today: it delivers to the local mail catcher
// (devsink) so the flow can be tested end to end while a provider is chosen
// (WhatsApp Business Platform directly or through a provider). Any other value
// fails loudly instead of pretending to send.
package whatsapp

import (
	"context"
	"fmt"
	"strings"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/modules/notifications/infrastructure/devsink"
	"maagi/internal/shared/domain"
)

// Provider names a WhatsApp provider.
type Provider string

const (
	// ProviderMock delivers to the mail catcher as <digits>@whatsapp.local.
	ProviderMock Provider = "mock"
)

// ErrNotConfigured is returned when WHATSAPP_PROVIDER is unset.
var ErrNotConfigured = fmt.Errorf("WhatsApp is not configured (set WHATSAPP_PROVIDER)")

// Config configures the service.
type Config struct {
	Provider     Provider
	FromNumber   string // sender shown in the mock subject
	MockSMTPAddr string // mail catcher host:port for the mock provider
}

// Service implements interfaces.WhatsAppService.
type Service struct {
	cfg    Config
	logger domain.Logger
}

// NewService builds the service.
func NewService(cfg Config, logger domain.Logger) *Service {
	return &Service{cfg: cfg, logger: logger}
}

// Send sends one message.
func (s *Service) Send(ctx context.Context, msg interfaces.WhatsAppMessage) (*interfaces.WhatsAppResponse, error) {
	to := strings.TrimSpace(msg.To)
	if !strings.HasPrefix(to, "+") || len(to) < 8 {
		return nil, fmt.Errorf("WhatsApp recipient must be in international format (+<country><number>): %q", msg.To)
	}
	if strings.TrimSpace(msg.Text) == "" {
		return nil, fmt.Errorf("WhatsApp message text is empty")
	}
	switch s.cfg.Provider {
	case ProviderMock:
		id, err := devsink.Deliver(s.cfg.MockSMTPAddr, devsink.Message{Channel: "whatsapp", To: to, From: s.cfg.FromNumber, Body: msg.Text})
		if err != nil {
			return nil, err
		}
		if s.logger != nil {
			s.logger.Info("WhatsApp message delivered to the mail catcher (mock provider)",
				domain.Field{Key: "message_id", Value: id}, domain.Field{Key: "to", Value: to})
		}
		return &interfaces.WhatsAppResponse{MessageID: id, Provider: string(ProviderMock)}, nil
	case "":
		return nil, ErrNotConfigured
	default:
		return nil, fmt.Errorf("WhatsApp provider %q is not implemented yet; use WHATSAPP_PROVIDER=mock for testing", s.cfg.Provider)
	}
}
