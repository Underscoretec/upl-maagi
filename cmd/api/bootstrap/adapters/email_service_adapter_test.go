package adapters

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
)

// mockEmailService implements notificationInterfaces.EmailService for testing
type mockEmailService struct {
	mock.Mock
}

func (m *mockEmailService) SendEmail(ctx context.Context, req notificationInterfaces.EmailRequest) (*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *mockEmailService) SendBulkEmail(ctx context.Context, requests []notificationInterfaces.EmailRequest) ([]*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, requests)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *mockEmailService) SendTemplatedEmail(ctx context.Context, req notificationInterfaces.TemplatedEmailRequest) (*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *mockEmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, baseTemplateID, language, subject, to, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *mockEmailService) LoadTemplate(templateID, templateContent string) error {
	args := m.Called(templateID, templateContent)
	return args.Error(0)
}

func (m *mockEmailService) LoadEmbeddedTemplates() error {
	args := m.Called()
	return args.Error(0)
}

func (m *mockEmailService) LoadDefaultTemplates() error {
	args := m.Called()
	return args.Error(0)
}

func (m *mockEmailService) GetDeliveryStatus(ctx context.Context, messageID string) (*notificationInterfaces.EmailDeliveryStatus, error) {
	args := m.Called(ctx, messageID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailDeliveryStatus), args.Error(1)
}

func (m *mockEmailService) ValidateEmail(ctx context.Context, email string) (*notificationInterfaces.EmailValidation, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailValidation), args.Error(1)
}

func TestNewUserEmailServiceAdapter_UsesConfiguredBaseURL(t *testing.T) {
	mockEmail := new(mockEmailService)
	adapter := NewUserEmailServiceAdapter(mockEmail, "https://app.example.com")

	a, ok := adapter.(*UserEmailServiceAdapter)
	assert.True(t, ok)
	assert.Equal(t, "https://app.example.com", a.frontendBaseURL)
}

func TestNewUserEmailServiceAdapter_EmptyBaseURL(t *testing.T) {
	// Empty base URL is passed through as-is; the config layer provides defaults
	mockEmail := new(mockEmailService)
	adapter := NewUserEmailServiceAdapter(mockEmail, "")

	a, ok := adapter.(*UserEmailServiceAdapter)
	assert.True(t, ok)
	assert.Equal(t, "", a.frontendBaseURL)
}

func TestSendActivationEmail_UsesConfiguredBaseURL(t *testing.T) {
	mockEmail := new(mockEmailService)
	adapter := NewUserEmailServiceAdapter(mockEmail, "https://app.example.com")
	ctx := context.Background()

	// Capture the template data to verify the activation URL
	mockEmail.On("SendLocalizedTemplatedEmail",
		ctx,
		"registration_activation",
		"en",
		mock.AnythingOfType("string"),
		"owner@test.com",
		mock.AnythingOfType("map[string]interface {}"),
	).Run(func(args mock.Arguments) {
		data := args.Get(5).(map[string]interface{})
		activationURL := data["ActivationURL"].(string)
		assert.Contains(t, activationURL, "https://app.example.com/activate")
		assert.Contains(t, activationURL, "email=owner@test.com")
		assert.Contains(t, activationURL, "code=ABC123")
	}).Return(&notificationInterfaces.EmailResponse{
		MessageID: "msg-1",
		Status:    "sent",
	}, nil)

	err := adapter.SendActivationEmail(ctx, "owner@test.com", "ABC123", "Test Agency", "John", "Doe", "en")
	assert.NoError(t, err)
	mockEmail.AssertExpectations(t)
}

func TestSendActivationEmail_FrenchLocale(t *testing.T) {
	mockEmail := new(mockEmailService)
	adapter := NewUserEmailServiceAdapter(mockEmail, "https://app.example.com")
	ctx := context.Background()

	mockEmail.On("SendLocalizedTemplatedEmail",
		ctx,
		"registration_activation",
		"fr",
		"Bienvenue chez Agence Test - Activez votre compte",
		"owner@test.com",
		mock.AnythingOfType("map[string]interface {}"),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "msg-2",
		Status:    "sent",
	}, nil)

	err := adapter.SendActivationEmail(ctx, "owner@test.com", "CODE456", "Agence Test", "Jean", "Dupont", "fr")
	assert.NoError(t, err)
	mockEmail.AssertExpectations(t)
}

func TestSendActivationEmail_PropagatesError(t *testing.T) {
	mockEmail := new(mockEmailService)
	adapter := NewUserEmailServiceAdapter(mockEmail, "https://app.example.com")
	ctx := context.Background()

	mockEmail.On("SendLocalizedTemplatedEmail",
		ctx,
		mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything,
	).Return(nil, assert.AnError)

	err := adapter.SendActivationEmail(ctx, "owner@test.com", "CODE", "Test", "A", "B", "en")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send activation email")
	mockEmail.AssertExpectations(t)
}
