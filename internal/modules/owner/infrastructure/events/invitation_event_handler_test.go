package events

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	ownerDomain "maagi/internal/modules/owner/domain"
	userDomain "maagi/internal/modules/user/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockOwnerRepository is a mock implementation of OwnerRepository
// Only implements the methods used by InvitationEventHandler: GetByID and Update
type MockOwnerRepository struct {
	mock.Mock
}

// Owner CRUD operations
func (m *MockOwnerRepository) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	args := m.Called(ctx, owner)
	return args.Error(0)
}

func (m *MockOwnerRepository) GetByID(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.Owner, error) {
	args := m.Called(ctx, tenantID, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ownerDomain.Owner), args.Error(1)
}

func (m *MockOwnerRepository) GetByEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	args := m.Called(ctx, tenantID, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ownerDomain.Owner), args.Error(1)
}

func (m *MockOwnerRepository) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	args := m.Called(ctx, owner)
	return args.Error(0)
}

func (m *MockOwnerRepository) Delete(ctx context.Context, tenantID, ownerID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID, ownerID)
	return args.Error(0)
}

func (m *MockOwnerRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	args := m.Called(ctx, tenantID, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ownerDomain.PaginatedOwners), args.Error(1)
}

// Bank account operations
func (m *MockOwnerRepository) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	args := m.Called(ctx, bankAccount)
	return args.Error(0)
}

func (m *MockOwnerRepository) UpdateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	args := m.Called(ctx, bankAccount)
	return args.Error(0)
}

func (m *MockOwnerRepository) DeleteBankAccount(ctx context.Context, tenantID, accountID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID, accountID)
	return args.Error(0)
}

func (m *MockOwnerRepository) GetBankAccounts(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.BankAccount, error) {
	args := m.Called(ctx, tenantID, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.BankAccount), args.Error(1)
}

func (m *MockOwnerRepository) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID, ownerID, accountID)
	return args.Error(0)
}

// Property ownership operations
func (m *MockOwnerRepository) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	args := m.Called(ctx, propertyOwner)
	return args.Error(0)
}

func (m *MockOwnerRepository) UpdatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	args := m.Called(ctx, propertyOwner)
	return args.Error(0)
}

func (m *MockOwnerRepository) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID, propertyOwnershipID)
	return args.Error(0)
}

func (m *MockOwnerRepository) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.PropertyOwner, error) {
	args := m.Called(ctx, tenantID, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.PropertyOwner), args.Error(1)
}

func (m *MockOwnerRepository) GetOwnersByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]ownerDomain.Owner, error) {
	args := m.Called(ctx, tenantID, propertyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.Owner), args.Error(1)
}

// Insurance operations
func (m *MockOwnerRepository) CreateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	args := m.Called(ctx, insurance)
	return args.Error(0)
}

func (m *MockOwnerRepository) UpdateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	args := m.Called(ctx, insurance)
	return args.Error(0)
}

func (m *MockOwnerRepository) DeleteInsurance(ctx context.Context, tenantID, insuranceID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID, insuranceID)
	return args.Error(0)
}

func (m *MockOwnerRepository) GetInsurances(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.Insurance, error) {
	args := m.Called(ctx, tenantID, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.Insurance), args.Error(1)
}

func (m *MockOwnerRepository) GetExpiringInsurances(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Insurance, error) {
	args := m.Called(ctx, tenantID, days)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.Insurance), args.Error(1)
}

// Document operations
func (m *MockOwnerRepository) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	args := m.Called(ctx, document)
	return args.Error(0)
}

func (m *MockOwnerRepository) UpdateDocument(ctx context.Context, document *ownerDomain.Document) error {
	args := m.Called(ctx, document)
	return args.Error(0)
}

func (m *MockOwnerRepository) DeleteDocument(ctx context.Context, tenantID, documentID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID, documentID)
	return args.Error(0)
}

func (m *MockOwnerRepository) GetDocuments(ctx context.Context, tenantID, ownerID sharedDomain.ID, documentType string) ([]ownerDomain.Document, error) {
	args := m.Called(ctx, tenantID, ownerID, documentType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.Document), args.Error(1)
}

func (m *MockOwnerRepository) GetExpiringDocuments(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Document, error) {
	args := m.Called(ctx, tenantID, days)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ownerDomain.Document), args.Error(1)
}

// MockLogger is a mock implementation of Logger
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Info(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Fatal(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

func TestInvitationEventHandler_GetEventType(t *testing.T) {
	handler := NewInvitationEventHandler(nil, nil, nil, nil)

	assert.Equal(t, "user.invitation.accepted", handler.GetEventType())
}

func TestInvitationEventHandler_Handle_WithoutOwnerMetadata(t *testing.T) {
	// Setup
	mockLogger := new(MockLogger)
	mockLogger.On("Debug", mock.Anything, mock.Anything).Return()

	handler := &InvitationEventHandler{
		ownerRepo: nil,
		logger:    mockLogger,
		pilotPool: nil,
	}

	// Create an event without owner metadata
	invitationID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()

	event := userDomain.NewTeamInvitationAcceptedEvent(
		invitationID,
		"user@example.com",
		"agency_manager", // Not a property_owner
		userID,
		tenantID,
	)

	// Handle the event
	err := handler.Handle(context.Background(), event)

	// Should succeed without doing anything (no owner_id in metadata)
	assert.NoError(t, err)
}

func TestInvitationEventHandler_HandleJSON_WithoutOwnerMetadata(t *testing.T) {
	// Setup
	mockLogger := new(MockLogger)
	mockLogger.On("Debug", mock.Anything, mock.Anything).Return()

	handler := &InvitationEventHandler{
		ownerRepo: nil,
		logger:    mockLogger,
		pilotPool: nil,
	}

	// Create JSON payload without owner metadata
	payload := []byte(`{
		"invitation_id": "550e8400-e29b-41d4-a716-446655440001",
		"email": "user@example.com",
		"role": "agency_manager",
		"user_id": "550e8400-e29b-41d4-a716-446655440002",
		"tenant_id": "550e8400-e29b-41d4-a716-446655440003",
		"accepted_at": "2025-11-29T10:00:00Z"
	}`)

	// Handle JSON - should succeed without doing anything
	err := handler.HandleJSON(context.Background(), "user.invitation.accepted", payload)

	assert.NoError(t, err)
}

func TestInvitationEventHandler_HandleJSON_WrongEventType(t *testing.T) {
	handler := &InvitationEventHandler{
		ownerRepo: nil,
		logger:    nil,
		pilotPool: nil,
	}

	// Handle JSON with wrong event type
	err := handler.HandleJSON(context.Background(), "some.other.event", []byte(`{}`))

	// Should return nil for wrong event type
	assert.NoError(t, err)
}

func TestInvitationEventHandler_HandleJSON_InvalidJSON(t *testing.T) {
	mockLogger := new(MockLogger)

	handler := &InvitationEventHandler{
		ownerRepo: nil,
		logger:    mockLogger,
		pilotPool: nil,
	}

	// Handle invalid JSON
	err := handler.HandleJSON(context.Background(), "user.invitation.accepted", []byte(`{invalid`))

	// Should return error for invalid JSON
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal")
}

func TestInvitationEventHandler_HandleJSON_EmptyMetadata(t *testing.T) {
	// Setup
	mockLogger := new(MockLogger)
	mockLogger.On("Debug", mock.Anything, mock.Anything).Return()

	handler := &InvitationEventHandler{
		ownerRepo: nil,
		logger:    mockLogger,
		pilotPool: nil,
	}

	// Create JSON payload with empty metadata
	payload := []byte(`{
		"invitation_id": "550e8400-e29b-41d4-a716-446655440001",
		"email": "owner@example.com",
		"role": "property_owner",
		"user_id": "550e8400-e29b-41d4-a716-446655440002",
		"tenant_id": "550e8400-e29b-41d4-a716-446655440003",
		"accepted_at": "2025-11-29T10:00:00Z",
		"metadata": {}
	}`)

	// Handle JSON - should succeed because no owner_id in metadata
	err := handler.HandleJSON(context.Background(), "user.invitation.accepted", payload)

	assert.NoError(t, err)
}

func TestInvitationEventHandler_HandleJSON_InvalidOwnerID(t *testing.T) {
	mockLogger := new(MockLogger)
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	handler := &InvitationEventHandler{
		ownerRepo: nil,
		logger:    mockLogger,
		pilotPool: nil,
	}

	// Create JSON payload with invalid owner_id
	payload := []byte(`{
		"invitation_id": "550e8400-e29b-41d4-a716-446655440001",
		"email": "owner@example.com",
		"role": "property_owner",
		"user_id": "550e8400-e29b-41d4-a716-446655440002",
		"tenant_id": "550e8400-e29b-41d4-a716-446655440003",
		"accepted_at": "2025-11-29T10:00:00Z",
		"metadata": {
			"owner_id": "not-a-valid-uuid",
			"owner_type": "individual"
		}
	}`)

	// Handle JSON - should return error for invalid UUID
	err := handler.HandleJSON(context.Background(), "user.invitation.accepted", payload)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid owner_id")
}
