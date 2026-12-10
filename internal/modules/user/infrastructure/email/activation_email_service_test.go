package email

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// Mock implementations for testing

type MockEmailSenderTest struct {
	mock.Mock
}

func (m *MockEmailSenderTest) SendHTML(ctx context.Context, to, subject, htmlBody string) error {
	args := m.Called(ctx, to, subject, htmlBody)
	return args.Error(0)
}

type MockLoggerTest struct {
	mock.Mock
}

func (m *MockLoggerTest) Debug(message string, fields ...domain.Field) {
	m.Called(message, fields)
}

func (m *MockLoggerTest) Info(message string, fields ...domain.Field) {
	m.Called(message, fields)
}

func (m *MockLoggerTest) Warn(message string, fields ...domain.Field) {
	m.Called(message, fields)
}

func (m *MockLoggerTest) Error(message string, fields ...domain.Field) {
	m.Called(message, fields)
}

func (m *MockLoggerTest) Fatal(message string, fields ...domain.Field) {
	m.Called(message, fields)
}

func (m *MockLoggerTest) With(fields ...domain.Field) domain.Logger {
	args := m.Called(fields)
	return args.Get(0).(domain.Logger)
}

func TestNewActivationEmailService(t *testing.T) {
	emailSender := &MockEmailSenderTest{}
	logger := &MockLoggerTest{}
	baseURL := "https://example.com"

	service := NewActivationEmailService(emailSender, logger, baseURL)

	assert.NotNil(t, service)
	assert.Equal(t, emailSender, service.emailSender)
	assert.Equal(t, logger, service.logger)
	assert.Equal(t, baseURL, service.baseURL)
}

func TestActivationEmailService_SendActivationEmail(t *testing.T) {
	// The template falls back to the default support address; a SUPPORT_EMAIL
	// exported in the shell must not change what this test expects.
	t.Setenv("SUPPORT_EMAIL", "")
	ctx := context.Background()
	baseURL := "https://app.maagi.com"

	tests := []struct {
		name           string
		email          string
		activationCode string
		tenantName     string
		firstName      string
		lastName       string
		setupMocks     func(*MockEmailSenderTest, *MockLoggerTest)
		wantErr        bool
		expectedErr    string
		validateEmail  func(*testing.T, string, string, string) // to, subject, htmlBody
	}{
		{
			name:           "successful email sending",
			email:          "john.doe@example.com",
			activationCode: "ABCD1234",
			tenantName:     "Test Real Estate",
			firstName:      "John",
			lastName:       "Doe",
			setupMocks: func(emailSender *MockEmailSenderTest, logger *MockLoggerTest) {
				// Expect info logs
				logger.On("Info", "Sending activation email", mock.Anything).Return()
				logger.On("Info", "Successfully sent activation email", mock.Anything).Return()

				// Expect email to be sent
				emailSender.On("SendHTML", ctx, "john.doe@example.com", mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(nil)
			},
			wantErr: false,
			validateEmail: func(t *testing.T, to, subject, htmlBody string) {
				// Validate email recipient
				assert.Equal(t, "john.doe@example.com", to)

				// Validate subject
				assert.Equal(t, "Welcome to Test Real Estate - Activate Your Account", subject)

				// Validate HTML body content
				assert.Contains(t, htmlBody, "John Doe") // Full name
				assert.Contains(t, htmlBody, "Test Real Estate") // Tenant name
				assert.Contains(t, htmlBody, "ABCD-1234") // Formatted activation code
				// HTML encodes & as &amp; in href attributes
				assert.Contains(t, htmlBody, "https://app.maagi.com/activate?email=john.doe@example.com&amp;code=ABCD1234&amp;locale=en") // Activation URL with locale
				assert.Contains(t, htmlBody, "support@maagi.com") // Support email
				assert.Contains(t, htmlBody, "MAAGI") // Brand name
				assert.Contains(t, htmlBody, "Real Estate Management Platform") // Platform description
				assert.Contains(t, htmlBody, "24 hours") // Expiration notice
				assert.Contains(t, htmlBody, "<!DOCTYPE html>") // Valid HTML
				assert.Contains(t, htmlBody, "</html>") // Valid HTML closing
			},
		},
		{
			name:           "email sender fails",
			email:          "test@example.com",
			activationCode: "EFGH5678",
			tenantName:     "Failed Tenant",
			firstName:      "Test",
			lastName:       "User",
			setupMocks: func(emailSender *MockEmailSenderTest, logger *MockLoggerTest) {
				logger.On("Info", "Sending activation email", mock.Anything).Return()

				// Email sending fails
				emailSender.On("SendHTML", ctx, "test@example.com", mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(errors.New("SMTP connection failed"))

				// Error should be logged
				logger.On("Error", "Failed to send activation email", mock.Anything).Return()
			},
			wantErr:     true,
			expectedErr: "failed to send activation email",
		},
		{
			name:           "empty values handled gracefully",
			email:          "empty@example.com",
			activationCode: "EMPTY123",
			tenantName:     "",
			firstName:      "",
			lastName:       "",
			setupMocks: func(emailSender *MockEmailSenderTest, logger *MockLoggerTest) {
				logger.On("Info", "Sending activation email", mock.Anything).Return()
				logger.On("Info", "Successfully sent activation email", mock.Anything).Return()
				emailSender.On("SendHTML", ctx, "empty@example.com", mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(nil)
			},
			wantErr: false,
			validateEmail: func(t *testing.T, to, subject, htmlBody string) {
				// Should handle empty tenant name gracefully (note the double space)
				assert.Contains(t, subject, "Activate Your Account")

				// Should still contain activation code and URL with locale parameter
				assert.Contains(t, htmlBody, "EMPT-Y123") // Formatted code (groups of 4)
				assert.Contains(t, htmlBody, "https://app.maagi.com/activate?email=empty@example.com&amp;code=EMPTY123&amp;locale=en")
			},
		},
		{
			name:           "baseURL with trailing slash handled correctly",
			email:          "slash@example.com",
			activationCode: "SLASH123",
			tenantName:     "Slash Tenant",
			firstName:      "Slash",
			lastName:       "User",
			setupMocks: func(emailSender *MockEmailSenderTest, logger *MockLoggerTest) {
				logger.On("Info", "Sending activation email", mock.Anything).Return()
				logger.On("Info", "Successfully sent activation email", mock.Anything).Return()
				emailSender.On("SendHTML", ctx, "slash@example.com", mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(nil)
			},
			wantErr: false,
			validateEmail: func(t *testing.T, to, subject, htmlBody string) {
				// URL should not have double slashes and must include locale parameter
				assert.Contains(t, htmlBody, "https://app.maagi.com/activate?email=slash@example.com&amp;code=SLASH123&amp;locale=en")
				assert.NotContains(t, htmlBody, "https://app.maagi.com//activate")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emailSender := &MockEmailSenderTest{}
			logger := &MockLoggerTest{}

			// Use baseURL with trailing slash for one test case
			testBaseURL := baseURL
			if tt.name == "baseURL with trailing slash handled correctly" {
				testBaseURL = baseURL + "/"
			}

			tt.setupMocks(emailSender, logger)

			service := NewActivationEmailService(emailSender, logger, testBaseURL)

			err := service.SendActivationEmail(ctx, tt.email, tt.activationCode, tt.tenantName, tt.firstName, tt.lastName, "en")

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)

				// If we have email validation, extract the call arguments
				if tt.validateEmail != nil {
					emailSender.AssertCalled(t, "SendHTML", ctx, tt.email, mock.AnythingOfType("string"), mock.AnythingOfType("string"))

					// Get the actual call arguments
					calls := emailSender.Calls
					require.Len(t, calls, 1)
					require.Len(t, calls[0].Arguments, 4)

					to := calls[0].Arguments[1].(string)
					subject := calls[0].Arguments[2].(string)
					htmlBody := calls[0].Arguments[3].(string)

					tt.validateEmail(t, to, subject, htmlBody)
				}
			}

			// Verify all expectations
			emailSender.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestActivationEmailService_generateActivationEmailHTML(t *testing.T) {
	emailSender := &MockEmailSenderTest{}
	logger := &MockLoggerTest{}
	baseURL := "https://test.com"

	service := NewActivationEmailService(emailSender, logger, baseURL)

	tests := []struct {
		name         string
		templateData interface{}
		wantErr      bool
		expectedErr  string
		validateHTML func(*testing.T, string)
	}{
		{
			name: "valid template data",
			templateData: struct {
				FirstName       string
				LastName        string
				TenantName      string
				ActivationCode  string
				ActivationURL   string
				SupportEmail    string
				BaseURL         string
			}{
				FirstName:      "Jane",
				LastName:       "Smith",
				TenantName:     "Smith Properties",
				ActivationCode: "JANE-1234",
				ActivationURL:  "https://test.com/activate?email=jane@example.com&code=JANE1234",
				SupportEmail:   "help@test.com",
				BaseURL:        "https://test.com",
			},
			wantErr: false,
			validateHTML: func(t *testing.T, html string) {
				// Check that all template variables are populated
				assert.Contains(t, html, "Jane Smith")
				assert.Contains(t, html, "Smith Properties")
				assert.Contains(t, html, "JANE-1234")
				// HTML encodes & as &amp; in href attributes
				assert.Contains(t, html, "https://test.com/activate?email=jane@example.com&amp;code=JANE1234")
				assert.Contains(t, html, "help@test.com")

				// Check HTML structure
				assert.Contains(t, html, "<!DOCTYPE html>")
				assert.Contains(t, html, "<html lang=\"en\">")
				assert.Contains(t, html, "</html>")
				assert.Contains(t, html, "MAAGI")
				assert.Contains(t, html, "Real Estate Management Platform")

				// Check CSS styling is included
				assert.Contains(t, html, "<style>")
				assert.Contains(t, html, "font-family:")
				assert.Contains(t, html, "background:")

				// Check key sections
				assert.Contains(t, html, "Welcome to Smith Properties!")
				assert.Contains(t, html, "Your Activation Code:")
				assert.Contains(t, html, "Activate Your Account")
				assert.Contains(t, html, "Activation Instructions:")
				assert.Contains(t, html, "Security Note:")
				assert.Contains(t, html, "24 hours")
			},
		},
		{
			name: "empty template data",
			templateData: struct {
				FirstName       string
				LastName        string
				TenantName      string
				ActivationCode  string
				ActivationURL   string
				SupportEmail    string
				BaseURL         string
			}{
				FirstName:      "",
				LastName:       "",
				TenantName:     "",
				ActivationCode: "",
				ActivationURL:  "",
				SupportEmail:   "",
				BaseURL:        "",
			},
			wantErr: false,
			validateHTML: func(t *testing.T, html string) {
				// Should still generate valid HTML even with empty data
				assert.Contains(t, html, "<!DOCTYPE html>")
				assert.Contains(t, html, "</html>")
				assert.Contains(t, html, "MAAGI")

				// Empty values should be handled gracefully (just check structure)
				// The exact format may vary, but should have key structure elements
			},
		},
		{
			name:         "invalid template data type",
			templateData: "invalid data type",
			wantErr:      true, // Template execution fails with wrong data type
			expectedErr:  "failed to execute email template",
			validateHTML: nil, // No HTML validation since it should error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html, err := service.generateActivationEmailHTML(tt.templateData, "en")

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
				assert.Empty(t, html)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, html)

				if tt.validateHTML != nil {
					tt.validateHTML(t, html)
				}
			}
		})
	}
}

func TestMockEmailSender(t *testing.T) {
	ctx := context.Background()
	logger := &MockLoggerTest{}

	// Set up logger expectations - Info receives (message, ...fields)
	logger.On("Info", "Mock email sent", mock.Anything).Return()

	mockSender := NewMockEmailSender(logger)

	err := mockSender.SendHTML(ctx, "test@example.com", "Test Subject", "<html><body>Test Body</body></html>")

	assert.NoError(t, err)
	logger.AssertExpectations(t)
}

func TestSMTPEmailSender(t *testing.T) {
	ctx := context.Background()
	logger := &MockLoggerTest{}

	// Set up logger expectations for SMTP sender
	logger.On("Info", "Sending SMTP email", mock.Anything).Return()
	// Expect Error log when TLS connection fails (test environment)
	logger.On("Error", mock.Anything, mock.Anything).Return().Maybe()

	smtpSender := NewSMTPEmailSender("smtp.gmail.com", 587, "user", "pass", "noreply@maagi.com", true, logger)

	assert.NotNil(t, smtpSender)
	assert.Equal(t, "smtp.gmail.com", smtpSender.host)
	assert.Equal(t, 587, smtpSender.port)
	assert.Equal(t, "user", smtpSender.username)
	assert.Equal(t, "pass", smtpSender.password)
	assert.Equal(t, "noreply@maagi.com", smtpSender.from)

	// Note: SendHTML will fail in test environment without real SMTP server
	// We just test that it doesn't panic
	_ = smtpSender.SendHTML(ctx, "test@example.com", "Test Subject", "<html><body>Test Body</body></html>")

	logger.AssertExpectations(t)
}

func TestActivationEmailService_URLGeneration(t *testing.T) {
	tests := []struct {
		name           string
		baseURL        string
		email          string
		activationCode string
		expectedURL    string
	}{
		{
			name:           "standard URL generation",
			baseURL:        "https://app.maagi.com",
			email:          "user@example.com",
			activationCode: "ABCD1234",
			expectedURL:    "https://app.maagi.com/activate?email=user@example.com&amp;code=ABCD1234&amp;locale=en", // HTML templates escape & as &amp;
		},
		{
			name:           "baseURL with trailing slash",
			baseURL:        "https://app.maagi.com/",
			email:          "user@example.com",
			activationCode: "ABCD1234",
			expectedURL:    "https://app.maagi.com/activate?email=user@example.com&amp;code=ABCD1234&amp;locale=en", // HTML templates escape & as &amp;
		},
		{
			name:           "local development URL",
			baseURL:        "http://localhost:3000",
			email:          "dev@example.com",
			activationCode: "DEV12345",
			expectedURL:    "http://localhost:3000/activate?email=dev@example.com&amp;code=DEV12345&amp;locale=en", // HTML templates escape & as &amp;
		},
		{
			name:           "email with special characters",
			baseURL:        "https://app.maagi.com",
			email:          "user+test@example.com",
			activationCode: "SPEC1234",
			expectedURL:    "https://app.maagi.com/activate?email=user&#43;test@example.com&amp;code=SPEC1234&amp;locale=en", // HTML templates escape + and &
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emailSender := &MockEmailSenderTest{}
			logger := &MockLoggerTest{}

			// Set up mocks
			logger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
			emailSender.On("SendHTML", mock.Anything, mock.Anything, mock.Anything, mock.AnythingOfType("string")).Return(nil)

			service := NewActivationEmailService(emailSender, logger, tt.baseURL)

			err := service.SendActivationEmail(context.Background(), tt.email, tt.activationCode, "Test Tenant", "Test", "User", "en")
			require.NoError(t, err)

			// Verify the generated URL is in the email body
			calls := emailSender.Calls
			require.Len(t, calls, 1)
			htmlBody := calls[0].Arguments[3].(string)

			assert.Contains(t, htmlBody, tt.expectedURL)
		})
	}
}

func TestActivationEmailService_CodeFormatting(t *testing.T) {
	tests := []struct {
		name           string
		activationCode string
		expectedFormat string
	}{
		{
			name:           "8-character code",
			activationCode: "ABCD1234",
			expectedFormat: "ABCD-1234",
		},
		{
			name:           "different 8-character code",
			activationCode: "XYZA9876",
			expectedFormat: "XYZA-9876",
		},
		{
			name:           "code with mixed case",
			activationCode: "AbCd1234",
			expectedFormat: "AbCd-1234",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emailSender := &MockEmailSenderTest{}
			logger := &MockLoggerTest{}

			// Set up mocks
			logger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
			emailSender.On("SendHTML", mock.Anything, mock.Anything, mock.Anything, mock.AnythingOfType("string")).Return(nil)

			service := NewActivationEmailService(emailSender, logger, "https://example.com")

			err := service.SendActivationEmail(context.Background(), "test@example.com", tt.activationCode, "Test", "Test", "User", "en")
			require.NoError(t, err)

			// Verify the formatted code is in the email body
			calls := emailSender.Calls
			require.Len(t, calls, 1)
			htmlBody := calls[0].Arguments[3].(string)

			assert.Contains(t, htmlBody, tt.expectedFormat)
		})
	}
}

func TestActivationEmailService_HTMLValidation(t *testing.T) {
	emailSender := &MockEmailSenderTest{}
	logger := &MockLoggerTest{}

	// Set up mocks
	logger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	emailSender.On("SendHTML", mock.Anything, mock.Anything, mock.Anything, mock.AnythingOfType("string")).Return(nil)

	service := NewActivationEmailService(emailSender, logger, "https://example.com")

	err := service.SendActivationEmail(context.Background(), "test@example.com", "TEST1234", "Test Tenant", "John", "Doe", "en")
	require.NoError(t, err)

	// Get the generated HTML
	calls := emailSender.Calls
	require.Len(t, calls, 1)
	htmlBody := calls[0].Arguments[3].(string)

	// Validate HTML structure (HTML template has leading whitespace)
	assert.True(t, strings.Contains(htmlBody, "<!DOCTYPE html>"))
	assert.True(t, strings.HasSuffix(strings.TrimSpace(htmlBody), "</html>"))

	// Check required HTML elements
	requiredElements := []string{
		"<html lang=\"en\">",
		"<head>",
		"<meta charset=\"UTF-8\">",
		"<meta name=\"viewport\"",
		"<title>",
		"<style>",
		"<body>",
		"<div class=\"container\">",
		"<div class=\"header\">",
		"<div class=\"logo\">MAAGI</div>",
		"<h1>",
		"<div class=\"activation-code\">",
		"<div class=\"code\">",
		"<a href=",
		"class=\"button\"",
		"<div class=\"instructions\">",
		"<div class=\"security-note\">",
		"<div class=\"footer\">",
	}

	for _, element := range requiredElements {
		assert.Contains(t, htmlBody, element, "Missing HTML element: %s", element)
	}

	// Check CSS classes are defined
	cssClasses := []string{
		".container",
		".header",
		".logo",
		".activation-code",
		".code",
		".button",
		".instructions",
		".security-note",
		".footer",
	}

	for _, class := range cssClasses {
		assert.Contains(t, htmlBody, class, "Missing CSS class: %s", class)
	}
}