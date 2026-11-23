package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/presentation"
)

// channel_status_handler.go — how the platform delivers messages (email, SMS,
// WhatsApp), for the agency's Integrations screen. Read-only and secret-free:
// provider names and whether each channel is configured or in test mode. The
// providers are platform-wide (environment), not per agency.

// ChannelStatus is one channel's delivery setup.
type ChannelStatus struct {
	Channel    string `json:"channel"`
	Provider   string `json:"provider"`
	Configured bool   `json:"configured"`
	TestMode   bool   `json:"test_mode"`
}

// ChannelStatusHandler reports the platform's message channels.
type ChannelStatusHandler struct {
	channels []ChannelStatus
}

// NewChannelStatusHandler builds the report from the platform configuration:
// the SMTP host, and the SMS and WhatsApp provider names ("mock" = test mode).
func NewChannelStatusHandler(smtpHost, smtpPort, smsProvider, whatsAppProvider string) *ChannelStatusHandler {
	host := strings.ToLower(strings.TrimSpace(smtpHost))
	emailTest := host == "" || host == "localhost" || host == "127.0.0.1" || strings.Contains(host, "mailhog") || smtpPort == "1025"
	phone := func(channel, provider string) ChannelStatus {
		p := strings.TrimSpace(provider)
		return ChannelStatus{Channel: channel, Provider: p, Configured: p != "", TestMode: p == "mock"}
	}
	return &ChannelStatusHandler{channels: []ChannelStatus{
		{Channel: "email", Provider: "smtp", Configured: host != "", TestMode: emailTest},
		phone("sms", smsProvider),
		phone("whatsapp", whatsAppProvider),
	}}
}

// GetChannels handles GET /api/v1/notifications/channels.
func (h *ChannelStatusHandler) GetChannels(c *gin.Context) {
	presentation.SendSuccessResponse(c, http.StatusOK, "Message channels", gin.H{"items": h.channels})
}
