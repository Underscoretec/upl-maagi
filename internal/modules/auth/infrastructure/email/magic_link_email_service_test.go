package email

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// MockEmailService is a mock implementation of the EmailService interface
type MockEmailService struct {
	mock.Mock
}

func (m *MockEmailService) SendEmail(ctx context.Context, req notificationInterfaces.EmailRequest) (*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *MockEmailService) SendBulkEmail(ctx context.Context, requests []notificationInterfaces.EmailRequest) ([]*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, requests)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *MockEmailService) SendTemplatedEmail(ctx context.Context, req notificationInterfaces.TemplatedEmailRequest) (*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *MockEmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error) {
	args := m.Called(ctx, baseTemplateID, language, subject, to, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailResponse), args.Error(1)
}

func (m *MockEmailService) LoadTemplate(templateID, templateContent string) error {
	args := m.Called(templateID, templateContent)
	return args.Error(0)
}

func (m *MockEmailService) GetDeliveryStatus(ctx context.Context, messageID string) (*notificationInterfaces.EmailDeliveryStatus, error) {
	args := m.Called(ctx, messageID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailDeliveryStatus), args.Error(1)
}

func (m *MockEmailService) ValidateEmail(ctx context.Context, email string) (*notificationInterfaces.EmailValidation, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*notificationInterfaces.EmailValidation), args.Error(1)
}

func (m *MockEmailService) LoadEmbeddedTemplates() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockEmailService) LoadDefaultTemplates() error {
	args := m.Called()
	return args.Error(0)
}

// MockUserRepository is a mock implementation of the UserRepository interface
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	return nil, nil
}

// MockLogger is a mock implementation of the Logger interface
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	args := m.Called(fields)
	return args.Get(0).(domain.Logger)
}

// Test helper function to create a user with a specific language preference
func createTestUser(email string, language string) *userDomain.User {
	emailVO, _ := domain.NewEmail(email)
	userID := domain.NewID()
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	user := &userDomain.User{
		AggregateRoot:     domain.NewAggregateRoot(userID, tenantID, createdBy),
		Email:             emailVO,
		FirstName:         "Test",
		LastName:          "User",
		PreferredLanguage: language,
		Status:            userDomain.UserStatusActive,
	}

	return user
}

// TestSendMagicLinkEmail_EnglishUser tests sending magic link to a user with English preference
func TestSendMagicLinkEmail_EnglishUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewMagicLinkEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.com"
	magicLinkURL := "https://app.maagi.com/auth/verify?token=abc123"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "en")

	// Setup expectations
	mockLogger.On("Info", "Sending magic link email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"magic_link",
		"en",
		"Your Magic Link to Access MAAGI",
		testEmail,
		mock.MatchedBy(func(data map[string]interface{}) bool {
			return data["MagicLinkURL"] == magicLinkURL &&
				data["ExpiresIn"] == "15 minutes"
		}),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Magic link email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendMagicLinkEmail(ctx, testEmail, magicLinkURL)

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendMagicLinkEmail_FrenchUser tests sending magic link to a user with French preference
func TestSendMagicLinkEmail_FrenchUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewMagicLinkEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.fr"
	magicLinkURL := "https://app.maagi.com/auth/verify?token=xyz789"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "fr")

	// Setup expectations
	mockLogger.On("Info", "Sending magic link email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"magic_link",
		"fr",
		"Votre lien magique pour accéder à MAAGI",
		testEmail,
		mock.MatchedBy(func(data map[string]interface{}) bool {
			return data["MagicLinkURL"] == magicLinkURL &&
				data["ExpiresIn"] == "15 minutes"
		}),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-fr",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Magic link email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendMagicLinkEmail(ctx, testEmail, magicLinkURL)

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendMagicLinkEmail_NewUser tests sending magic link to a new user (defaults to English)
func TestSendMagicLinkEmail_NewUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewMagicLinkEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "newuser@example.com"
	magicLinkURL := "https://app.maagi.com/auth/verify?token=new123"
	emailVO, _ := domain.NewEmail(testEmail)

	// Setup expectations - user not found
	mockLogger.On("Info", "Sending magic link email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(nil, errors.New("user not found"))
	mockLogger.On("Info", "No user language preference found, using default", mock.Anything).Return()

	// Should default to English
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"magic_link",
		"en",
		"Your Magic Link to Access MAAGI",
		testEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-new",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Magic link email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendMagicLinkEmail(ctx, testEmail, magicLinkURL)

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendMagicLinkEmail_InvalidEmail tests handling of invalid email address
func TestSendMagicLinkEmail_InvalidEmail(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewMagicLinkEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	invalidEmail := "not-an-email"
	magicLinkURL := "https://app.maagi.com/auth/verify?token=test123"

	// Setup expectations
	mockLogger.On("Info", "Sending magic link email", mock.Anything).Return()
	mockLogger.On("Warn", "Invalid email format for language detection, using default", mock.Anything).Return()

	// Should still attempt to send with default language
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"magic_link",
		"en",
		"Your Magic Link to Access MAAGI",
		invalidEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-invalid",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Magic link email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendMagicLinkEmail(ctx, invalidEmail, magicLinkURL)

	// Assert
	assert.NoError(t, err)
	mockLogger.AssertExpectations(t)
}

// TestSendMagicLinkEmail_EmailServiceFailure tests handling of email service failure
func TestSendMagicLinkEmail_EmailServiceFailure(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewMagicLinkEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.com"
	magicLinkURL := "https://app.maagi.com/auth/verify?token=fail123"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "en")

	expectedError := errors.New("email service unavailable")

	// Setup expectations
	mockLogger.On("Info", "Sending magic link email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"magic_link",
		"en",
		"Your Magic Link to Access MAAGI",
		testEmail,
		mock.Anything,
	).Return(nil, expectedError)

	mockLogger.On("Error", "Failed to send magic link email", mock.Anything).Return()

	// Act
	err := service.SendMagicLinkEmail(ctx, testEmail, magicLinkURL)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send email")
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendMagicLinkEmail_UserWithoutLanguagePreference tests user with empty language preference
func TestSendMagicLinkEmail_UserWithoutLanguagePreference(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewMagicLinkEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "nolang@example.com"
	magicLinkURL := "https://app.maagi.com/auth/verify?token=nolang123"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "") // Empty language preference

	// Setup expectations
	mockLogger.On("Info", "Sending magic link email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "No user language preference found, using default", mock.Anything).Return()

	// Should default to English
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"magic_link",
		"en",
		"Your Magic Link to Access MAAGI",
		testEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-nolang",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Magic link email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendMagicLinkEmail(ctx, testEmail, magicLinkURL)

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestGetLocalizedSubject tests the localized subject generation
func TestGetLocalizedSubject(t *testing.T) {
	tests := []struct {
		name     string
		language string
		expected string
	}{
		{
			name:     "English subject",
			language: "en",
			expected: "Your Magic Link to Access MAAGI",
		},
		{
			name:     "French subject",
			language: "fr",
			expected: "Votre lien magique pour accéder à MAAGI",
		},
		{
			name:     "Unknown language defaults to English",
			language: "es",
			expected: "Your Magic Link to Access MAAGI",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockEmailService := new(MockEmailService)
			mockUserRepo := new(MockUserRepository)
			mockLogger := new(MockLogger)

			service := NewMagicLinkEmailService(
				mockEmailService,
				mockUserRepo,
				mockLogger,
				"https://app.maagi.com",
			)

			// Act
			result := service.getLocalizedSubject(tt.language)

			// Assert
			assert.Equal(t, tt.expected, result)
		})
	}
}
