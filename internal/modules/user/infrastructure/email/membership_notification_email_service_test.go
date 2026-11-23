package email

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNewMembershipNotificationEmailService(t *testing.T) {
	emailSender := &MockEmailSenderTest{}
	logger := &MockLoggerTest{}
	baseURL := "https://app.maagi.com"

	svc := NewMembershipNotificationEmailService(emailSender, baseURL, logger)

	assert.NotNil(t, svc)
	assert.Equal(t, emailSender, svc.emailSender)
	assert.Equal(t, baseURL, svc.baseURL)
	assert.Equal(t, logger, svc.logger)
}

func TestMembershipNotificationEmailService_SendMembershipNotification(t *testing.T) {
	ctx := context.Background()
	baseURL := "https://app.maagi.com"

	tests := []struct {
		name             string
		email            string
		firstName        string
		organizationName string
		locale           string
		setupMocks       func(*MockEmailSenderTest, *MockLoggerTest)
		wantErr          bool
	}{
		{
			name:             "sends english notification successfully",
			email:            "user@example.com",
			firstName:        "Jane",
			organizationName: "Acme Corp",
			locale:           "en",
			setupMocks: func(sender *MockEmailSenderTest, logger *MockLoggerTest) {
				sender.On("SendHTML", ctx, "user@example.com",
					mock.MatchedBy(func(subject string) bool {
						return strings.Contains(subject, "Acme Corp")
					}),
					mock.MatchedBy(func(body string) bool {
						return strings.Contains(body, "Acme Corp") &&
							strings.Contains(body, "https://app.maagi.com/login")
					}),
				).Return(nil)
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name:             "sends french notification successfully",
			email:            "user@example.com",
			firstName:        "Pierre",
			organizationName: "Societe Exemple",
			locale:           "fr",
			setupMocks: func(sender *MockEmailSenderTest, logger *MockLoggerTest) {
				sender.On("SendHTML", ctx, "user@example.com",
					mock.MatchedBy(func(subject string) bool {
						return strings.Contains(subject, "Societe Exemple")
					}),
					mock.MatchedBy(func(body string) bool {
						return strings.Contains(body, "Societe Exemple") &&
							strings.Contains(body, "https://app.maagi.com/login")
					}),
				).Return(nil)
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name:             "defaults to english for unknown locale",
			email:            "user@example.com",
			firstName:        "Bob",
			organizationName: "My Org",
			locale:           "de",
			setupMocks: func(sender *MockEmailSenderTest, logger *MockLoggerTest) {
				sender.On("SendHTML", ctx, "user@example.com",
					mock.MatchedBy(func(subject string) bool {
						return strings.Contains(subject, "My Org")
					}),
					mock.MatchedBy(func(body string) bool {
						// English template contains "You have been added"
						return strings.Contains(body, "added") && strings.Contains(body, "My Org")
					}),
				).Return(nil)
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name:             "email sender failure returns error",
			email:            "user@example.com",
			firstName:        "Jane",
			organizationName: "Acme Corp",
			locale:           "en",
			setupMocks: func(sender *MockEmailSenderTest, logger *MockLoggerTest) {
				sender.On("SendHTML", ctx, "user@example.com",
					mock.AnythingOfType("string"),
					mock.AnythingOfType("string"),
				).Return(errors.New("SMTP unavailable"))
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sender := &MockEmailSenderTest{}
			logger := &MockLoggerTest{}
			tt.setupMocks(sender, logger)

			svc := NewMembershipNotificationEmailService(sender, baseURL, logger)
			err := svc.SendMembershipNotification(ctx, tt.email, tt.firstName, tt.organizationName, tt.locale)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			sender.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestMembershipNotificationEmailService_EnglishTemplate_ContainsLoginURL(t *testing.T) {
	ctx := context.Background()
	baseURL := "https://app.maagi.com"

	var capturedBody string
	sender := &MockEmailSenderTest{}
	sender.On("SendHTML", ctx, mock.Anything, mock.Anything,
		mock.MatchedBy(func(body string) bool {
			capturedBody = body
			return true
		}),
	).Return(nil)

	logger := &MockLoggerTest{}
	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	svc := NewMembershipNotificationEmailService(sender, baseURL, logger)
	err := svc.SendMembershipNotification(ctx, "test@example.com", "Alice", "Demo Agency", "en")

	require.NoError(t, err)
	assert.Contains(t, capturedBody, "https://app.maagi.com/login")
	assert.Contains(t, capturedBody, "Demo Agency")
	assert.Contains(t, capturedBody, "Alice")
	// English template should reference the org switcher
	assert.Contains(t, capturedBody, "organization switcher")
}

func TestMembershipNotificationEmailService_FrenchTemplate_ContainsLoginURL(t *testing.T) {
	ctx := context.Background()
	baseURL := "https://app.maagi.com"

	var capturedBody string
	sender := &MockEmailSenderTest{}
	sender.On("SendHTML", ctx, mock.Anything, mock.Anything,
		mock.MatchedBy(func(body string) bool {
			capturedBody = body
			return true
		}),
	).Return(nil)

	logger := &MockLoggerTest{}
	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	svc := NewMembershipNotificationEmailService(sender, baseURL, logger)
	err := svc.SendMembershipNotification(ctx, "test@example.com", "Alain", "Agence Demo", "fr")

	require.NoError(t, err)
	assert.Contains(t, capturedBody, "https://app.maagi.com/login")
	assert.Contains(t, capturedBody, "Agence Demo")
	assert.Contains(t, capturedBody, "Alain")
	// French template should reference the org switcher
	assert.Contains(t, capturedBody, "selecteur")
}
