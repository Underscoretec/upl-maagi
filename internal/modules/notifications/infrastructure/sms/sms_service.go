package sms

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/modules/notifications/infrastructure/devsink"
	"maagi/internal/shared/domain"
)

// SMSProvider represents different SMS service providers
type SMSProvider string

const (
	SMSProviderTwilio  SMSProvider = "twilio"
	SMSProviderAWSSNS  SMSProvider = "aws_sns"
	SMSProviderOrange  SMSProvider = "orange"  // Orange SMS for West Africa
	SMSProviderMTN     SMSProvider = "mtn"     // MTN SMS for West Africa
	// SMSProviderMock delivers every SMS to the local mail catcher (MailHog) as a
	// plain-text email to <digits>@sms.local. Development and live tests only.
	SMSProviderMock SMSProvider = "mock"
)

// ErrSMSNotConfigured is returned when no SMS provider is configured
// (SMS_PROVIDER unset): sending fails loudly instead of pretending.
var ErrSMSNotConfigured = fmt.Errorf("SMS is not configured (set SMS_PROVIDER)")

// errProviderNotImplemented is returned by providers that have no real
// integration yet, so a configuration naming them fails loudly.
func errProviderNotImplemented(p SMSProvider) error {
	return fmt.Errorf("SMS provider %q is not implemented yet; use SMS_PROVIDER=mock for testing", p)
}

// SMSConfig holds SMS service configuration
type SMSConfig struct {
	Provider    SMSProvider `json:"provider"`
	AccountSID  string      `json:"account_sid,omitempty"`  // Twilio
	AuthToken   string      `json:"auth_token,omitempty"`   // Twilio
	FromNumber  string      `json:"from_number"`            // Sender number
	Region      string      `json:"region,omitempty"`       // AWS region
	AccessKeyID string      `json:"access_key_id,omitempty"` // AWS
	SecretKey   string      `json:"secret_key,omitempty"`   // AWS
	APIKey      string      `json:"api_key,omitempty"`      // Orange/Other
	APISecret   string      `json:"api_secret,omitempty"`   // Orange/Other
	BaseURL     string      `json:"base_url,omitempty"`     // Custom API base URL

	// DefaultDialCode is the E.164 dial code (e.g. "+225" for Côte
	// d'Ivoire, "+221" for Senegal) prepended to bare recipient numbers
	// that arrive without a country code. Empty ⇒ recipients MUST be in
	// full E.164 form (leading +) or SendSMS returns an error.
	//
	// Set explicitly per deployment / tenant SMS scope — this deliberately
	// replaces the earlier "guess the country by digit-length pattern"
	// heuristic which silently rewrote e.g. an 8-digit bare number to
	// Mali and a 9-digit one to Senegal, corrupting recipients for any
	// tenant outside those two countries.
	DefaultDialCode string `json:"default_dial_code,omitempty"`

	// MockSMTPAddr is the mail catcher (host:port) the mock provider delivers to.
	MockSMTPAddr string `json:"mock_smtp_addr,omitempty"`
}

// SMSService implements SMS notification delivery
type SMSService struct {
	config SMSConfig
	logger domain.Logger
}

// NewSMSService creates a new SMS service instance
func NewSMSService(config SMSConfig, logger domain.Logger) *SMSService {
	return &SMSService{
		config: config,
		logger: logger,
	}
}

// SendSMS implements the SMSService interface
func (s *SMSService) SendSMS(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
	// Validate request
	if err := s.validateSMSRequest(req); err != nil {
		return nil, err
	}

	// Normalize phone number
	normalizedPhone, err := s.normalizePhoneNumber(req.To)
	if err != nil {
		return nil, fmt.Errorf("invalid phone number: %w", err)
	}

	// Log the attempt
	if s.logger != nil {
		s.logger.Info("Sending SMS",
			domain.Field{Key: "provider", Value: string(s.config.Provider)},
			domain.Field{Key: "to", Value: normalizedPhone},
			domain.Field{Key: "message_length", Value: len(req.Message)})
	}

	// Route to appropriate provider. Providers without a real integration fail
	// loudly rather than report a send that never happened.
	switch s.config.Provider {
	case SMSProviderMock:
		return s.sendViaMock(normalizedPhone, req)
	case "":
		return nil, ErrSMSNotConfigured
	case SMSProviderTwilio, SMSProviderAWSSNS, SMSProviderOrange, SMSProviderMTN:
		return nil, errProviderNotImplemented(s.config.Provider)
	default:
		return nil, fmt.Errorf("unsupported SMS provider: %s", s.config.Provider)
	}
}

// validateSMSRequest validates the SMS request
func (s *SMSService) validateSMSRequest(req interfaces.SMSRequest) error {
	if req.To == "" {
		return domain.NewValidationError("to", "recipient phone number is required")
	}

	if req.Message == "" {
		return domain.NewValidationError("message", "message content is required")
	}

	// Check message length (SMS standard limit is 160 characters for GSM, 70 for Unicode)
	if len(req.Message) > 1600 { // Allow up to 10 SMS parts
		return domain.NewValidationError("message", "message too long (max 1600 characters)")
	}

	return nil
}

// normalizePhoneNumber normalizes a phone number to E.164 format.
//
// Two accepted inputs:
//  1. Already-E.164 form (starts with `+`): formatting characters
//     (spaces, dashes, parens) are stripped; length is validated.
//  2. Bare local number: only accepted when SMSConfig.DefaultDialCode
//     is set. A leading `0` (national trunk prefix) is stripped and the
//     dial code is prepended.
//
// Bare numbers with no configured DefaultDialCode fail loud. This
// deliberately replaces the previous behaviour, which guessed the
// country from digit-length patterns and silently rewrote bare 8-digit
// numbers to Mali (+223) and bare 9-digit ones to Senegal (+221) —
// corrupting recipients for any tenant whose SMS scope wasn't SN/CI.
func (s *SMSService) normalizePhoneNumber(phone string) (string, error) {
	// Strip everything but digits and a leading `+`.
	reg := regexp.MustCompile(`[^\d+]`)
	normalized := reg.ReplaceAllString(phone, "")

	if !strings.HasPrefix(normalized, "+") {
		if s.config.DefaultDialCode == "" {
			return "", fmt.Errorf(
				"phone number %q must be in E.164 format (start with + and country code): "+
					"no SMSConfig.DefaultDialCode configured to fall back to",
				phone,
			)
		}
		dial := s.config.DefaultDialCode
		if !strings.HasPrefix(dial, "+") {
			return "", fmt.Errorf(
				"SMSConfig.DefaultDialCode %q is malformed: must start with + (e.g. \"+225\")",
				dial,
			)
		}
		// Strip a single leading national trunk prefix `0`, common across
		// West Africa and Europe. If the local numbering plan doesn't use
		// a trunk zero, callers pass the number without one and this is
		// a no-op.
		if len(normalized) > 0 && normalized[0] == '0' {
			normalized = normalized[1:]
		}
		normalized = dial + normalized
	}

	// E.164 spec: total digit count 8..15 after the leading +.
	digits := normalized[1:] // safe: we just guaranteed a leading +
	if len(digits) < 8 || len(digits) > 15 {
		return "", fmt.Errorf(
			"phone number %q length %d outside E.164 bounds (8..15 digits after +)",
			normalized, len(digits),
		)
	}
	return normalized, nil
}





// ValidatePhoneNumberFormat validates phone number format for Senegal (helper method)
func (s *SMSService) ValidatePhoneNumberFormat(phone string) error {
	normalized, err := s.normalizePhoneNumber(phone)
	if err != nil {
		return err
	}

	// Validate Senegal phone numbers specifically
	if strings.HasPrefix(normalized, "+221") {
		// Remove country code
		number := normalized[4:]
		
		// Senegal mobile numbers start with 7 (Sonatel) or 3 (other operators)
		// and are 9 digits long
		if len(number) != 9 {
			return fmt.Errorf("invalid Senegal phone number length")
		}
		
		if number[0] != '7' && number[0] != '3' {
			return fmt.Errorf("invalid Senegal phone number prefix")
		}
	}

	return nil
}

// FormatPhoneNumber formats phone number for display
func (s *SMSService) FormatPhoneNumber(phone string) (string, error) {
	normalized, err := s.normalizePhoneNumber(phone)
	if err != nil {
		return "", err
	}

	// Format Senegal numbers as +221 XX XXX XX XX
	if strings.HasPrefix(normalized, "+221") {
		number := normalized[4:]
		if len(number) == 9 {
			return fmt.Sprintf("+221 %s %s %s %s",
				number[0:2], number[2:5], number[5:7], number[7:9]), nil
		}
	}

	return normalized, nil
}

// GetBalance gets the current account balance (interface implementation).
//
// The billing currency depends on the provider — Twilio bills in USD by
// default, Orange bills XOF for West African subscriptions, MTN varies.
// The real implementation should query the provider's API and receive
// the currency from that response. Since this is currently a mock, we
// return an empty Currency ("") rather than a misleading fixed value —
// callers rendering the balance should either fetch from a real provider
// or treat empty as "billing currency unknown".
func (s *SMSService) GetBalance(ctx context.Context) (*interfaces.SMSBalance, error) {
	// Mock implementation - in real implementation this would query the provider's API
	return &interfaces.SMSBalance{
		Balance:  100.50, // Mock balance
		Currency: "",     // Provider-specific; real impl reads from the provider API
		Provider: string(s.config.Provider),
	}, nil
}

// SendBulkSMS sends multiple SMS messages (interface implementation)
func (s *SMSService) SendBulkSMS(ctx context.Context, requests []interfaces.SMSRequest) ([]*interfaces.SMSResponse, error) {
	responses := make([]*interfaces.SMSResponse, 0, len(requests))
	
	for _, req := range requests {
		response, err := s.SendSMS(ctx, req)
		if err != nil {
			// For bulk operations, we continue even if individual messages fail
			responses = append(responses, &interfaces.SMSResponse{
				MessageID:    "",
				Status:       "failed",
				Provider:     string(s.config.Provider),
				ErrorMessage: err.Error(),
			})
		} else {
			responses = append(responses, response)
		}
	}
	
	return responses, nil
}

// GetDeliveryStatus gets the delivery status of an SMS (interface implementation)
func (s *SMSService) GetDeliveryStatus(ctx context.Context, messageID string) (*interfaces.SMSDeliveryStatus, error) {
	// Mock implementation - in real implementation this would query the provider's API
	return &interfaces.SMSDeliveryStatus{
		MessageID: messageID,
		Status:    "delivered",
		Timestamp: time.Now(),
	}, nil
}

// ValidatePhoneNumber validates a phone number (interface implementation)
func (s *SMSService) ValidatePhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.PhoneValidation, error) {
	normalized, err := s.normalizePhoneNumber(phoneNumber)
	if err != nil {
		return &interfaces.PhoneValidation{
			PhoneNumber: phoneNumber,
			IsValid:     false,
			Error:       err.Error(),
		}, nil
	}

	// Determine country and carrier info
	var countryCode, carrierName string
	if strings.HasPrefix(normalized, "+221") {
		countryCode = "+221"
		// Determine carrier based on number pattern
		number := normalized[4:]
		if len(number) >= 2 {
			switch number[0:2] {
			case "77", "78":
				carrierName = "Sonatel (Orange)"
			case "76":
				carrierName = "MTN"
			case "70":
				carrierName = "Expresso"
			default:
				carrierName = "Unknown"
			}
		}
	}

	return &interfaces.PhoneValidation{
		PhoneNumber: normalized,
		IsValid:     true,
		CountryCode: countryCode,
		CarrierName: carrierName,
		PhoneType:   "mobile",
	}, nil
}

// GetSupportedCountries returns list of supported countries in West Africa
func (s *SMSService) GetSupportedCountries() []interfaces.CountryInfo {
	return []interfaces.CountryInfo{
		{
			CountryCode: "+221",
			CountryName: "Senegal",
			Operators:   []string{"Sonatel (Orange)", "MTN", "Expresso"},
			Supported:   true,
		},
		{
			CountryCode: "+225",
			CountryName: "Côte d'Ivoire",
			Operators:   []string{"Orange CI", "MTN CI", "Moov"},
			Supported:   true,
		},
		{
			CountryCode: "+223",
			CountryName: "Mali",
			Operators:   []string{"Orange Mali", "Malitel"},
			Supported:   true,
		},
		{
			CountryCode: "+224",
			CountryName: "Guinea",
			Operators:   []string{"Orange Guinea", "MTN Guinea", "Cellcom"},
			Supported:   true,
		},
	}
}
// sendViaMock delivers the SMS to the mail catcher (see devsink).
func (s *SMSService) sendViaMock(to string, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
	from := req.From
	if from == "" {
		from = s.config.FromNumber
	}
	id, err := devsink.Deliver(s.config.MockSMTPAddr, devsink.Message{Channel: "sms", To: to, From: from, Body: req.Message})
	if err != nil {
		return nil, err
	}
	if s.logger != nil {
		s.logger.Info("SMS delivered to the mail catcher (mock provider)",
			domain.Field{Key: "message_id", Value: id}, domain.Field{Key: "to", Value: to})
	}
	now := time.Now()
	return &interfaces.SMSResponse{MessageID: id, Status: "delivered", Provider: string(SMSProviderMock), DeliveredAt: &now}, nil
}
