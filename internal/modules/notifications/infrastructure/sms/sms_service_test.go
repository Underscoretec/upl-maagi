package sms

import (
	"maagi/internal/modules/notifications/infrastructure/devsink/devsinktest"
	"context"
	"fmt"
	"strings"
	"testing"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/domain"
)

// MockLogger implements domain.Logger for testing
type MockLogger struct {
	logs []string
}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "INFO: "+msg)
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "WARN: "+msg)
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "ERROR: "+msg)
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "DEBUG: "+msg)
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "FATAL: "+msg)
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	return m
}

func TestNewSMSService(t *testing.T) {
	config := SMSConfig{
		Provider:   SMSProviderTwilio,
		FromNumber: "+15551234567",
	}
	logger := &MockLogger{}

	service := NewSMSService(config, logger)

	if service == nil {
		t.Fatal("NewSMSService() returned nil")
	}

	if service.config.Provider != SMSProviderTwilio {
		t.Errorf("Expected provider %v, got %v", SMSProviderTwilio, service.config.Provider)
	}

	if service.logger == nil {
		t.Error("Logger was not set correctly")
	}
}

func TestSMSService_ValidatePhoneNumber(t *testing.T) {
	// SN-scoped service — bare numbers get +221 prepended (deterministically,
	// no country guessing). Non-SN E.164 numbers pass the SN-specific
	// validation trivially (the Senegal-format checks only trigger on +221).
	service := NewSMSService(SMSConfig{
		Provider:        SMSProviderOrange,
		DefaultDialCode: "+221",
	}, nil)

	tests := []struct {
		name        string
		phone       string
		wantErr     bool
		expectedMsg string
	}{
		{
			name:  "Valid Senegal mobile number with country code",
			phone: "+221771234567",
		},
		{
			name:  "Valid Senegal mobile number without country code (uses dial code)",
			phone: "771234567",
		},
		{
			name:  "Valid Orange Senegal number (uses dial code)",
			phone: "331234567",
		},
		{
			// Non-SN E.164 number — SN validation branch doesn't apply.
			name:  "E.164 Côte d'Ivoire mobile number passes trivially",
			phone: "+2250712345678",
		},
		{
			name:  "E.164 Mali mobile number passes trivially",
			phone: "+22371234567",
		},
		{
			name:  "E.164 Guinea mobile number passes trivially",
			phone: "+224612345678",
		},
		{
			name:  "Valid phone with formatting",
			phone: "+221 77 123 45 67",
		},
		{
			name:        "Invalid Senegal number - wrong prefix",
			phone:       "+221121234567",
			wantErr:     true,
			expectedMsg: "invalid Senegal phone number prefix",
		},
		{
			name:        "Invalid Senegal number - too short",
			phone:       "+22177123456",
			wantErr:     true,
			expectedMsg: "invalid Senegal phone number length",
		},
		{
			name:        "Invalid Senegal number - too long",
			phone:       "+2217712345678",
			wantErr:     true,
			expectedMsg: "invalid Senegal phone number length",
		},
		{
			// Empty gets +221 prepended → "+221" → 3 digits → E.164 length check fails.
			name:        "Empty phone number is rejected",
			phone:       "",
			wantErr:     true,
			expectedMsg: "outside E.164 bounds",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidatePhoneNumberFormat(tt.phone)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidatePhoneNumberFormat(%q) expected error but got none", tt.phone)
					return
				}
				if tt.expectedMsg != "" && !strings.Contains(err.Error(), tt.expectedMsg) {
					t.Errorf("ValidatePhoneNumberFormat(%q) error = %v, want substring %q", tt.phone, err, tt.expectedMsg)
				}
			} else if err != nil {
				t.Errorf("ValidatePhoneNumberFormat(%q) unexpected error = %v", tt.phone, err)
			}
		})
	}
}

// TestSMSService_NormalizePhoneNumber covers the two accepted inputs
// (already-E.164 pass-through; bare local number + DefaultDialCode) and
// the failure modes. Explicitly does NOT cover country-guessing — that
// heuristic was removed because it corrupted recipients for any tenant
// whose SMS scope wasn't the two hardcoded countries (SN, CI).
func TestSMSService_NormalizePhoneNumber(t *testing.T) {
	tests := []struct {
		name        string
		dialCode    string // SMSConfig.DefaultDialCode
		phone       string
		expected    string
		wantErr     bool
		errContains string
	}{
		// ─── Path 1: E.164 pass-through (no DefaultDialCode needed) ────
		{
			name:     "E.164 Senegal number passes through",
			phone:    "+221771234567",
			expected: "+221771234567",
		},
		{
			name:     "E.164 Côte d'Ivoire number passes through",
			phone:    "+2250712345678",
			expected: "+2250712345678",
		},
		{
			name:     "E.164 France number passes through",
			phone:    "+33612345678",
			expected: "+33612345678",
		},
		{
			name:     "E.164 with spaces and dashes gets stripped",
			phone:    "+221 77-123-45-67",
			expected: "+221771234567",
		},
		{
			name:     "E.164 with parens gets stripped",
			phone:    "+1 (555) 123-4567",
			expected: "+15551234567",
		},

		// ─── Path 2: bare + DefaultDialCode ────────────────────────────
		{
			name:     "CI dial code prepends to bare number",
			dialCode: "+225",
			phone:    "0712345678",
			expected: "+225712345678", // leading trunk 0 stripped
		},
		{
			name:     "SN dial code prepends to bare number",
			dialCode: "+221",
			phone:    "771234567",
			expected: "+221771234567",
		},
		{
			name:     "Dial code strips leading zero (SN)",
			dialCode: "+221",
			phone:    "0771234567",
			expected: "+221771234567",
		},
		{
			name:     "Dial code with formatting still strips",
			dialCode: "+221",
			phone:    "77 123 45 67",
			expected: "+221771234567",
		},

		// ─── Failure modes ─────────────────────────────────────────────
		{
			name:        "Bare number without DefaultDialCode fails loud",
			phone:       "771234567",
			wantErr:     true,
			errContains: "no SMSConfig.DefaultDialCode configured",
		},
		{
			name:        "Empty string fails",
			phone:       "",
			wantErr:     true,
			errContains: "no SMSConfig.DefaultDialCode configured",
		},
		{
			name:        "Too short (< 8 digits after +)",
			phone:       "+1234567",
			wantErr:     true,
			errContains: "outside E.164 bounds",
		},
		{
			name:        "Too long (> 15 digits after +)",
			phone:       "+1234567890123456",
			wantErr:     true,
			errContains: "outside E.164 bounds",
		},
		{
			name:        "Malformed DefaultDialCode (missing +) fails",
			dialCode:    "225",
			phone:       "0712345678",
			wantErr:     true,
			errContains: "malformed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewSMSService(SMSConfig{
				Provider:        SMSProviderOrange,
				DefaultDialCode: tt.dialCode,
			}, nil)

			result, err := service.normalizePhoneNumber(tt.phone)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizePhoneNumber(%q) expected error, got nil (result=%q)", tt.phone, result)
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("normalizePhoneNumber(%q) error = %v; expected substring %q", tt.phone, err, tt.errContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizePhoneNumber(%q) unexpected error = %v", tt.phone, err)
			}
			if result != tt.expected {
				t.Errorf("normalizePhoneNumber(%q) = %q, want %q", tt.phone, result, tt.expected)
			}
		})
	}
}

// TestSMSService_FormatPhoneNumber exercises the display formatter,
// which pre-normalizes to E.164 then applies country-specific groupings.
// Uses SN DefaultDialCode so bare Senegal numbers still normalize
// deterministically — no country guessing.
func TestSMSService_FormatPhoneNumber(t *testing.T) {
	service := NewSMSService(SMSConfig{
		Provider:        SMSProviderOrange,
		DefaultDialCode: "+221",
	}, nil)

	tests := []struct {
		name     string
		phone    string
		expected string
		wantErr  bool
	}{
		{
			name:     "E.164 Senegal number renders in SN grouping",
			phone:    "+221771234567",
			expected: "+221 77 123 45 67",
		},
		{
			name:     "Bare Senegal number normalizes via dial code + renders in SN grouping",
			phone:    "771234567",
			expected: "+221 77 123 45 67",
		},
		{
			name:     "Bare Senegal 33x number renders in SN grouping",
			phone:    "331234567",
			expected: "+221 33 123 45 67",
		},
		{
			name:     "E.164 non-Senegal number passes through unchanged",
			phone:    "+33612345678",
			expected: "+33612345678",
		},
		{
			name:    "Garbage input errors out",
			phone:   "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.FormatPhoneNumber(tt.phone)

			if tt.wantErr {
				if err == nil {
					t.Errorf("FormatPhoneNumber(%q) expected error, got %q", tt.phone, result)
				}
				return
			}
			if err != nil {
				t.Fatalf("FormatPhoneNumber(%q) unexpected error = %v", tt.phone, err)
			}
			if result != tt.expected {
				t.Errorf("FormatPhoneNumber(%q) = %q, want %q", tt.phone, result, tt.expected)
			}
		})
	}
}

func TestSMSService_ValidateSMSRequest(t *testing.T) {
	service := NewSMSService(SMSConfig{Provider: SMSProviderTwilio}, nil)

	tests := []struct {
		name      string
		req       interfaces.SMSRequest
		wantErr   bool
		errField  string
	}{
		{
			name: "Valid SMS request",
			req: interfaces.SMSRequest{
				To:      "+221771234567",
				Message: "Test message",
			},
			wantErr: false,
		},
		{
			name: "Empty recipient",
			req: interfaces.SMSRequest{
				To:      "",
				Message: "Test message",
			},
			wantErr:  true,
			errField: "to",
		},
		{
			name: "Empty message",
			req: interfaces.SMSRequest{
				To:      "+221771234567",
				Message: "",
			},
			wantErr:  true,
			errField: "message",
		},
		{
			name: "Message too long",
			req: interfaces.SMSRequest{
				To:      "+221771234567",
				Message: string(make([]byte, 1601)), // 1601 characters
			},
			wantErr:  true,
			errField: "message",
		},
		{
			name: "Maximum allowed message length",
			req: interfaces.SMSRequest{
				To:      "+221771234567",
				Message: string(make([]byte, 1600)), // 1600 characters (max)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateSMSRequest(tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("validateSMSRequest() expected error but got none")
					return
				}

				if validationErr, ok := err.(*domain.ValidationError); ok {
					if tt.errField != "" && validationErr.Field != tt.errField {
						t.Errorf("validateSMSRequest() error field = %v, want %v", validationErr.Field, tt.errField)
					}
				} else if tt.errField != "" {
					t.Errorf("validateSMSRequest() expected ValidationError with field %v, got %T", tt.errField, err)
				}
			} else {
				if err != nil {
					t.Errorf("validateSMSRequest() unexpected error = %v", err)
				}
			}
		})
	}
}





func TestSMSService_SendSMS_InvalidPhoneNumber(t *testing.T) {
	service := NewSMSService(SMSConfig{Provider: SMSProviderTwilio}, nil)

	ctx := context.Background()
	req := interfaces.SMSRequest{
		To:      "invalid-phone",
		Message: "Test message",
	}

	_, err := service.SendSMS(ctx, req)

	if err == nil {
		t.Error("SendSMS() expected error for invalid phone number but got none")
	}

	expectedError := "invalid phone number"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("SendSMS() error = %v, want error containing %v", err.Error(), expectedError)
	}
}

func TestSMSService_SendSMS_UnsupportedProvider(t *testing.T) {
	service := NewSMSService(SMSConfig{Provider: "unsupported"}, nil)

	ctx := context.Background()
	req := interfaces.SMSRequest{
		To:      "+221771234567",
		Message: "Test message",
	}

	_, err := service.SendSMS(ctx, req)

	if err == nil {
		t.Error("SendSMS() expected error for unsupported provider but got none")
	}

	expectedError := "unsupported SMS provider"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("SendSMS() error = %v, want error containing %v", err.Error(), expectedError)
	}
}

func TestSMSService_GetDeliveryStatus(t *testing.T) {
	service := NewSMSService(SMSConfig{Provider: SMSProviderTwilio}, nil)

	ctx := context.Background()
	messageID := "test_message_id"

	response, err := service.GetDeliveryStatus(ctx, messageID)

	if err != nil {
		t.Errorf("GetDeliveryStatus() unexpected error = %v", err)
		return
	}

	if response == nil {
		t.Fatal("GetDeliveryStatus() returned nil response")
	}

	if response.MessageID != messageID {
		t.Errorf("GetDeliveryStatus() response MessageID = %v, want %v", response.MessageID, messageID)
	}

	if response.Status != "delivered" {
		t.Errorf("GetDeliveryStatus() response Status = %v, want %v", response.Status, "delivered")
	}

	if response.Timestamp.IsZero() {
		t.Error("GetDeliveryStatus() response missing Timestamp")
	}

	// Timestamp field is already checked above
}

func TestSMSService_GetSupportedCountries(t *testing.T) {
	service := NewSMSService(SMSConfig{Provider: SMSProviderOrange}, nil)

	countries := service.GetSupportedCountries()

	if len(countries) == 0 {
		t.Error("GetSupportedCountries() returned empty list")
	}

	// Check if West African countries are in the list
	var senegalFound bool
	for _, country := range countries {
		if country.CountryCode == "+221" {
			senegalFound = true
			if country.CountryName != "Senegal" {
				t.Errorf("GetSupportedCountries() Senegal name = %v, want %v", country.CountryName, "Senegal")
			}
			if !country.Supported {
				t.Error("GetSupportedCountries() Senegal should be supported")
			}
			if len(country.Operators) == 0 {
				t.Error("GetSupportedCountries() Senegal should have operators listed")
			}
			break
		}
	}

	if !senegalFound {
		t.Error("GetSupportedCountries() should include Senegal as part of West Africa support")
	}
}


// Helper function for generating long messages in tests
func generateLongMessage(length int) string {
	message := make([]byte, length)
	for i := range message {
		message[i] = 'A'
	}
	return string(message)
}
// Providers without a real integration fail loudly instead of reporting a send
// that never happened; no provider at all is "not configured".
func TestSMSService_SendSMS_UnimplementedProvidersFailLoudly(t *testing.T) {
	ctx := context.Background()
	req := interfaces.SMSRequest{To: "+2250707123456", Message: "hello"}
	for _, p := range []SMSProvider{SMSProviderTwilio, SMSProviderAWSSNS, SMSProviderOrange, SMSProviderMTN} {
		if _, err := NewSMSService(SMSConfig{Provider: p}, nil).SendSMS(ctx, req); err == nil {
			t.Errorf("%s: an unimplemented provider must return an error", p)
		}
	}
	if _, err := NewSMSService(SMSConfig{}, nil).SendSMS(ctx, req); err != ErrSMSNotConfigured {
		t.Errorf("no provider: want ErrSMSNotConfigured, got %v", err)
	}
}

// The mock provider delivers each SMS, with its number normalized, to the mail
// catcher as <digits>@sms.local.
func TestSMSService_SendSMS_MockDeliversToTheMailCatcher(t *testing.T) {
	sink := devsinktest.Start(t)
	service := NewSMSService(SMSConfig{
		Provider: SMSProviderMock, FromNumber: "MAAGI", DefaultDialCode: "+221", MockSMTPAddr: sink.Addr,
	}, &MockLogger{})

	numbers := []string{"+221771234567", "771234567", "77 123 45 67", "+221 77-123-45-67"}
	for i, n := range numbers {
		resp, err := service.SendSMS(context.Background(), interfaces.SMSRequest{To: n, Message: fmt.Sprintf("message %d", i)})
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if resp.Provider != "mock" || resp.MessageID == "" || resp.DeliveredAt == nil {
			t.Fatalf("%s: response = %+v", n, resp)
		}
	}
	mails := sink.Mails()
	if len(mails) != len(numbers) {
		t.Fatalf("want %d mails, got %d", len(numbers), len(mails))
	}
	for i, m := range mails {
		if len(m.To) != 1 || m.To[0] != "221771234567@sms.local" {
			t.Errorf("mail %d to %v", i, m.To)
		}
		if !strings.Contains(m.Data, fmt.Sprintf("message %d", i)) || !strings.Contains(m.Data, "SMS to +221771234567 from MAAGI") {
			t.Errorf("mail %d data = %q", i, m.Data)
		}
	}
}
