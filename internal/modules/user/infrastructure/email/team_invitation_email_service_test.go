package email

import (
	"context"
	"errors"
	"testing"
	"time"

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

func (m *MockEmailService) LoadEmbeddedTemplates() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockEmailService) LoadDefaultTemplates() error {
	args := m.Called()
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

// TestSendInvitationEmail_EnglishUser tests sending invitation to a user with English preference
func TestSendInvitationEmail_EnglishUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=abc123"
	inviterName := "John Doe"
	agencyName := "MAAGI Real Estate"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "en")

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	expectedSubject := "John Doe invited you to join MAAGI Real Estate on MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"en",
		expectedSubject,
		testEmail,
		mock.MatchedBy(func(data map[string]interface{}) bool {
			return data["InvitationURL"] == invitationURL &&
				data["InviterName"] == inviterName &&
				data["AgencyName"] == agencyName &&
				data["ExpiresIn"] == "7 days"
		}),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendInvitationEmail_FrenchUser tests sending invitation to a user with French preference
func TestSendInvitationEmail_FrenchUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.fr"
	invitationURL := "https://app.maagi.com/invitations/accept?token=xyz789"
	inviterName := "Marie Dubois"
	agencyName := "MAAGI Immobilier"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "fr")

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	expectedSubject := "Marie Dubois vous a invité à rejoindre MAAGI Immobilier sur MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"fr",
		expectedSubject,
		testEmail,
		mock.MatchedBy(func(data map[string]interface{}) bool {
			return data["InvitationURL"] == invitationURL &&
				data["InviterName"] == inviterName &&
				data["AgencyName"] == agencyName &&
				data["ExpiresIn"] == "7 jours"
		}),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-fr",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendInvitationEmail_NewUser tests sending invitation to a new user (defaults to English)
func TestSendInvitationEmail_NewUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "newuser@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=new123"
	inviterName := "Jane Smith"
	agencyName := "Smith Properties"
	emailVO, _ := domain.NewEmail(testEmail)

	// Setup expectations - user not found
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(nil, errors.New("user not found"))
	mockLogger.On("Info", "No user language preference found, using default", mock.Anything).Return()

	// Should default to English
	expectedSubject := "Jane Smith invited you to join Smith Properties on MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"en",
		expectedSubject,
		testEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-new",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendInvitationEmail_InvalidEmail tests handling of invalid email address
func TestSendInvitationEmail_InvalidEmail(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	invalidEmail := "not-an-email"
	invitationURL := "https://app.maagi.com/invitations/accept?token=test123"
	inviterName := "Test User"
	agencyName := "Test Agency"

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockLogger.On("Warn", "Invalid email format for language detection, using default", mock.Anything).Return()

	// Should still attempt to send with default language
	expectedSubject := "Test User invited you to join Test Agency on MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"en",
		expectedSubject,
		invalidEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-invalid",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, invalidEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.NoError(t, err)
	mockLogger.AssertExpectations(t)
}

// TestSendInvitationEmail_EmailServiceFailure tests handling of email service failure
func TestSendInvitationEmail_EmailServiceFailure(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=fail123"
	inviterName := "Failure Test"
	agencyName := "Test Agency"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "en")

	expectedError := errors.New("email service unavailable")

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"en",
		mock.Anything,
		testEmail,
		mock.Anything,
	).Return(nil, expectedError)

	mockLogger.On("Error", "Failed to send team invitation email", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send email")
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestSendInvitationEmail_UserWithoutLanguagePreference tests user with empty language preference
func TestSendInvitationEmail_UserWithoutLanguagePreference(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "nolang@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=nolang123"
	inviterName := "No Lang Test"
	agencyName := "Test Agency"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "") // Empty language preference

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "No user language preference found, using default", mock.Anything).Return()

	// Should default to English
	expectedSubject := "No Lang Test invited you to join Test Agency on MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"en",
		expectedSubject,
		testEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-nolang",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

// TestGetLocalizedSubject tests the localized subject generation for team invitations
func TestGetLocalizedSubject(t *testing.T) {
	tests := []struct {
		name        string
		language    string
		inviterName string
		agencyName  string
		expected    string
	}{
		{
			name:        "English subject",
			language:    "en",
			inviterName: "John Doe",
			agencyName:  "ABC Properties",
			expected:    "John Doe invited you to join ABC Properties on MAAGI",
		},
		{
			name:        "French subject",
			language:    "fr",
			inviterName: "Marie Dubois",
			agencyName:  "Immobilier XYZ",
			expected:    "Marie Dubois vous a invité à rejoindre Immobilier XYZ sur MAAGI",
		},
		{
			name:        "Unknown language defaults to English",
			language:    "es",
			inviterName: "Test User",
			agencyName:  "Test Agency",
			expected:    "Test User invited you to join Test Agency on MAAGI",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockEmailService := new(MockEmailService)
			mockUserRepo := new(MockUserRepository)
			mockLogger := new(MockLogger)

			service := NewTeamInvitationEmailService(
				mockEmailService,
				mockUserRepo,
				mockLogger,
				"https://app.maagi.com",
			)

			// Act
			result := service.getLocalizedSubject(tt.language, tt.inviterName, tt.agencyName)

			// Assert
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestSendInvitationEmail_ExplicitLocaleOverridesUserPreference tests that explicit locale takes precedence over DB user preference
func TestSendInvitationEmail_ExplicitLocaleOverridesUserPreference(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "english-user@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=locale123"
	inviterName := "Marie Dubois"
	agencyName := "MAAGI Immobilier"

	// Setup expectations - user repo should NOT be called when explicit locale is provided
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()

	// French locale explicitly set, should send French email without DB lookup
	expectedSubject := "Marie Dubois vous a invité à rejoindre MAAGI Immobilier sur MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"fr",
		expectedSubject,
		testEmail,
		mock.MatchedBy(func(data map[string]interface{}) bool {
			return data["InvitationURL"] == invitationURL &&
				data["InviterName"] == inviterName &&
				data["AgencyName"] == agencyName
		}),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-locale-override",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act - pass "fr" as explicit locale
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "fr")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	// User repo should NOT have been called - explicit locale skips DB lookup
	mockUserRepo.AssertNotCalled(t, "FindByEmailGlobal", mock.Anything, mock.Anything)
}

// TestSendInvitationEmail_ExplicitEnglishOverridesFrenchUser tests explicit English locale overrides French user preference
func TestSendInvitationEmail_ExplicitEnglishOverridesFrenchUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "french-user@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=enoverride123"
	inviterName := "John Smith"
	agencyName := "Smith Properties"

	// Setup expectations - explicit locale "en" should skip DB lookup
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()

	expectedSubject := "John Smith invited you to join Smith Properties on MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"en",
		expectedSubject,
		testEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-en-override",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act - explicitly pass "en" locale (user in DB has "fr" but we don't even check)
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "en")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "FindByEmailGlobal", mock.Anything, mock.Anything)
}

// TestSendInvitationEmail_ExplicitFrenchLocaleNewUser tests explicit French locale for a new user (no DB record)
func TestSendInvitationEmail_ExplicitFrenchLocaleNewUser(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "brand-new@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=newfrench123"
	inviterName := "Marie Dubois"
	agencyName := "Agence Québécoise"

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()

	expectedSubject := "Marie Dubois vous a invité à rejoindre Agence Québécoise sur MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"fr",
		expectedSubject,
		testEmail,
		mock.Anything,
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-new-french",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act - new user, but explicit "fr" locale means no DB lookup needed
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "fr")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "FindByEmailGlobal", mock.Anything, mock.Anything)
}

// TestLocalizeRoleName tests role name translation
func TestLocalizeRoleName(t *testing.T) {
	tests := []struct {
		name     string
		roleName string
		language string
		expected string
	}{
		{"English stays English", "Leasing Agent", "en", "Leasing Agent"},
		{"French translation", "Leasing Agent", "fr", "Agent de location"},
		{"Property Manager in French", "Property Manager", "fr", "Gestionnaire immobilier"},
		{"Unknown role passes through", "Custom Role", "fr", "Custom Role"},
		{"Agency Admin in French", "Agency Administrator", "fr", "Administrateur d'agence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := localizeRoleName(tt.roleName, tt.language)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestLocalizeDate tests date localization
func TestLocalizeDate(t *testing.T) {
	date := time.Date(2026, time.March, 16, 0, 0, 0, 0, time.UTC)

	enResult := localizeDate(date, "en")
	assert.Equal(t, "March 16, 2026", enResult)

	frResult := localizeDate(date, "fr")
	assert.Equal(t, "16 mars 2026", frResult)
}

// TestLocalizeExpiresIn tests expiry duration localization
func TestLocalizeExpiresIn(t *testing.T) {
	assert.Equal(t, "7 days", localizeExpiresIn("en"))
	assert.Equal(t, "7 jours", localizeExpiresIn("fr"))
}

// TestSendInvitationEmail_SpecialCharactersInNames tests handling of special characters
func TestSendInvitationEmail_SpecialCharactersInNames(t *testing.T) {
	// Arrange
	ctx := context.Background()
	mockEmailService := new(MockEmailService)
	mockUserRepo := new(MockUserRepository)
	mockLogger := new(MockLogger)

	service := NewTeamInvitationEmailService(
		mockEmailService,
		mockUserRepo,
		mockLogger,
		"https://app.maagi.com",
	)

	testEmail := "test@example.com"
	invitationURL := "https://app.maagi.com/invitations/accept?token=special123"
	inviterName := "François O'Brien"
	agencyName := "L'Agence Immobilière"
	emailVO, _ := domain.NewEmail(testEmail)
	testUser := createTestUser(testEmail, "fr")

	// Setup expectations
	mockLogger.On("Info", "Sending team invitation email", mock.Anything).Return()
	mockUserRepo.On("FindByEmailGlobal", ctx, emailVO).Return(testUser, nil)
	mockLogger.On("Info", "Using user's preferred language", mock.Anything).Return()

	expectedSubject := "François O'Brien vous a invité à rejoindre L'Agence Immobilière sur MAAGI"
	mockEmailService.On("SendLocalizedTemplatedEmail",
		ctx,
		"team_invitation",
		"fr",
		expectedSubject,
		testEmail,
		mock.MatchedBy(func(data map[string]interface{}) bool {
			return data["InviterName"] == inviterName &&
				data["AgencyName"] == agencyName
		}),
	).Return(&notificationInterfaces.EmailResponse{
		MessageID: "test-message-id-special",
		Status:    "sent",
	}, nil)

	mockLogger.On("Info", "Team invitation email sent successfully", mock.Anything).Return()

	// Act
	err := service.SendInvitationEmail(ctx, testEmail, invitationURL, inviterName, agencyName, "Team Member", "")

	// Assert
	assert.NoError(t, err)
	mockEmailService.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}
