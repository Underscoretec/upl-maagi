package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockConversationRepository is a mock implementation of ConversationRepository
type MockConversationRepository struct {
	mock.Mock
}

func (m *MockConversationRepository) Create(ctx context.Context, conv *domain.Conversation) error {
	args := m.Called(ctx, conv)
	return args.Error(0)
}

func (m *MockConversationRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Conversation, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Conversation), args.Error(1)
}

func (m *MockConversationRepository) GetByUser(ctx context.Context, userID, tenantID sharedDomain.ID, filters domain.ConversationFilters) ([]domain.Conversation, int64, error) {
	args := m.Called(ctx, userID, tenantID, filters)
	return args.Get(0).([]domain.Conversation), args.Get(1).(int64), args.Error(2)
}

func (m *MockConversationRepository) Update(ctx context.Context, conv *domain.Conversation) error {
	args := m.Called(ctx, conv)
	return args.Error(0)
}

func (m *MockConversationRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, id, tenantID)
	return args.Error(0)
}

func (m *MockConversationRepository) AddParticipant(ctx context.Context, participant *domain.Participant) error {
	args := m.Called(ctx, participant)
	return args.Error(0)
}

func (m *MockConversationRepository) RemoveParticipant(ctx context.Context, conversationID, userID sharedDomain.ID) error {
	args := m.Called(ctx, conversationID, userID)
	return args.Error(0)
}

func (m *MockConversationRepository) GetParticipants(ctx context.Context, conversationID sharedDomain.ID) ([]domain.Participant, error) {
	args := m.Called(ctx, conversationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Participant), args.Error(1)
}

func (m *MockConversationRepository) GetParticipant(ctx context.Context, conversationID, userID sharedDomain.ID) (*domain.Participant, error) {
	args := m.Called(ctx, conversationID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Participant), args.Error(1)
}

func (m *MockConversationRepository) UpdateParticipant(ctx context.Context, participant *domain.Participant) error {
	args := m.Called(ctx, participant)
	return args.Error(0)
}

func (m *MockConversationRepository) GetByContext(ctx context.Context, tenantID sharedDomain.ID, contextType string, contextID sharedDomain.ID) ([]domain.Conversation, error) {
	args := m.Called(ctx, tenantID, contextType, contextID)
	return args.Get(0).([]domain.Conversation), args.Error(1)
}

func (m *MockConversationRepository) GetByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID, filters domain.ConversationFilters) ([]domain.Conversation, int64, error) {
	args := m.Called(ctx, tenantID, propertyID, filters)
	return args.Get(0).([]domain.Conversation), args.Get(1).(int64), args.Error(2)
}

// MockMessageRepository is a mock implementation of MessageRepository
type MockMessageRepository struct {
	mock.Mock
}

func (m *MockMessageRepository) Create(ctx context.Context, msg *domain.Message) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *MockMessageRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Message, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Message), args.Error(1)
}

func (m *MockMessageRepository) GetByConversation(ctx context.Context, conversationID sharedDomain.ID, pagination domain.Pagination) ([]domain.Message, int64, error) {
	args := m.Called(ctx, conversationID, pagination)
	return args.Get(0).([]domain.Message), args.Get(1).(int64), args.Error(2)
}

func (m *MockMessageRepository) Update(ctx context.Context, msg *domain.Message) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *MockMessageRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMessageRepository) MarkAsRead(ctx context.Context, conversationID, userID, upToMessageID sharedDomain.ID) error {
	args := m.Called(ctx, conversationID, userID, upToMessageID)
	return args.Error(0)
}

func (m *MockMessageRepository) GetUnreadCounts(ctx context.Context, userID, tenantID sharedDomain.ID) (map[sharedDomain.ID]int, error) {
	args := m.Called(ctx, userID, tenantID)
	return args.Get(0).(map[sharedDomain.ID]int), args.Error(1)
}

func (m *MockMessageRepository) GetLatestMessage(ctx context.Context, conversationID sharedDomain.ID) (*domain.Message, error) {
	args := m.Called(ctx, conversationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Message), args.Error(1)
}

func (m *MockMessageRepository) CountByConversation(ctx context.Context, conversationID sharedDomain.ID) (int64, error) {
	args := m.Called(ctx, conversationID)
	return args.Get(0).(int64), args.Error(1)
}

// MockEventBus is a mock implementation of EventBus
type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventBus) Subscribe(eventType string, handler sharedDomain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventBus) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestConversationService_StartConversation(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	t.Run("creates conversation successfully", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)
		mockEventBus := new(MockEventBus)

		service := NewConversationService(mockConvRepo, mockMsgRepo, mockEventBus)

		mockConvRepo.On("Create", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Conversation")).Return(nil)
		mockConvRepo.On("AddParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Participant")).Return(nil)
		mockEventBus.On("Publish", mock.MatchedBy(func(c context.Context) bool { return true }), mock.Anything).Return(nil)

		input := StartConversationInput{
			TenantID:  tenantID,
			CreatedBy: userID,
			Subject:   "Test Conversation",
			Type:      domain.ConversationTypeDirect,
		}

		conv, err := service.StartConversation(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, conv)
		assert.Equal(t, "Test Conversation", conv.Subject)
		assert.Equal(t, domain.ConversationTypeDirect, conv.Type)
		mockConvRepo.AssertExpectations(t)
	})

	t.Run("creates conversation with participants", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)
		mockEventBus := new(MockEventBus)

		service := NewConversationService(mockConvRepo, mockMsgRepo, mockEventBus)

		participantID := sharedDomain.NewID()

		mockConvRepo.On("Create", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Conversation")).Return(nil)
		mockConvRepo.On("AddParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Participant")).Return(nil)
		mockEventBus.On("Publish", mock.MatchedBy(func(c context.Context) bool { return true }), mock.Anything).Return(nil)

		input := StartConversationInput{
			TenantID:  tenantID,
			CreatedBy: userID,
			Subject:   "Group Chat",
			Type:      domain.ConversationTypeGroup,
			Participants: []ParticipantInput{
				{UserID: participantID, ParticipantType: domain.ParticipantTypeRenter, Role: domain.ParticipantRoleMember},
			},
		}

		conv, err := service.StartConversation(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, conv)
		// Should have called AddParticipant twice (creator + 1 participant)
		mockConvRepo.AssertNumberOfCalls(t, "AddParticipant", 2)
	})
}

func TestConversationService_SendMessage(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	convID := sharedDomain.NewID()

	t.Run("sends message successfully", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)
		mockEventBus := new(MockEventBus)

		service := NewConversationService(mockConvRepo, mockMsgRepo, mockEventBus)

		conv, _ := domain.NewConversation(tenantID, userID, "Test", domain.ConversationTypeDirect)
		conv.ID = convID
		participant, _ := domain.NewParticipant(convID, userID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)

		mockConvRepo.On("GetByID", mock.MatchedBy(func(c context.Context) bool { return true }), convID, tenantID).Return(conv, nil)
		mockConvRepo.On("GetParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), convID, userID).Return(participant, nil)
		mockMsgRepo.On("Create", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Message")).Return(nil)
		mockEventBus.On("Publish", mock.MatchedBy(func(c context.Context) bool { return true }), mock.Anything).Return(nil)

		input := SendMessageInput{
			ConversationID: convID,
			SenderID:       userID,
			TenantID:       tenantID,
			Content:        "Hello, World!",
			ContentType:    domain.ContentTypeText,
		}

		msg, err := service.SendMessage(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, msg)
		assert.Equal(t, "Hello, World!", msg.Content)
		mockMsgRepo.AssertExpectations(t)
	})

	t.Run("fails when conversation not active", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)
		mockEventBus := new(MockEventBus)

		service := NewConversationService(mockConvRepo, mockMsgRepo, mockEventBus)

		conv, _ := domain.NewConversation(tenantID, userID, "Test", domain.ConversationTypeDirect)
		conv.ID = convID
		conv.Status = domain.ConversationStatusArchived

		mockConvRepo.On("GetByID", mock.MatchedBy(func(c context.Context) bool { return true }), convID, tenantID).Return(conv, nil)

		input := SendMessageInput{
			ConversationID: convID,
			SenderID:       userID,
			TenantID:       tenantID,
			Content:        "Hello",
			ContentType:    domain.ContentTypeText,
		}

		_, err := service.SendMessage(ctx, input)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "inactive")
	})
}

func TestConversationService_GetMessages(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	convID := sharedDomain.NewID()

	t.Run("retrieves messages successfully", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)
		mockEventBus := new(MockEventBus)

		service := NewConversationService(mockConvRepo, mockMsgRepo, mockEventBus)

		conv, _ := domain.NewConversation(tenantID, userID, "Test", domain.ConversationTypeDirect)
		conv.ID = convID
		msg, _ := domain.NewMessage(convID, userID, "Hello", domain.ContentTypeText)

		mockConvRepo.On("GetByID", mock.MatchedBy(func(c context.Context) bool { return true }), convID, tenantID).Return(conv, nil)
		mockMsgRepo.On("GetByConversation", mock.MatchedBy(func(c context.Context) bool { return true }), convID, mock.AnythingOfType("domain.Pagination")).Return([]domain.Message{*msg}, int64(1), nil)

		pagination := domain.NewPagination()
		messages, total, err := service.GetMessages(ctx, convID, tenantID, pagination)

		require.NoError(t, err)
		assert.Len(t, messages, 1)
		assert.Equal(t, int64(1), total)
	})
}

func TestConversationService_MarkMessagesAsRead(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	convID := sharedDomain.NewID()

	t.Run("marks messages as read successfully", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)
		mockEventBus := new(MockEventBus)

		service := NewConversationService(mockConvRepo, mockMsgRepo, mockEventBus)

		conv, _ := domain.NewConversation(tenantID, userID, "Test", domain.ConversationTypeDirect)
		conv.ID = convID
		msg, _ := domain.NewMessage(convID, userID, "Hello", domain.ContentTypeText)
		participant, _ := domain.NewParticipant(convID, userID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)

		mockConvRepo.On("GetByID", mock.MatchedBy(func(c context.Context) bool { return true }), convID, tenantID).Return(conv, nil)
		mockMsgRepo.On("GetLatestMessage", mock.MatchedBy(func(c context.Context) bool { return true }), convID).Return(msg, nil)
		mockMsgRepo.On("MarkAsRead", mock.MatchedBy(func(c context.Context) bool { return true }), convID, userID, msg.ID).Return(nil)
		mockMsgRepo.On("CountByConversation", mock.MatchedBy(func(c context.Context) bool { return true }), convID).Return(int64(1), nil)
		mockConvRepo.On("GetParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), convID, userID).Return(participant, nil)
		mockConvRepo.On("UpdateParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Participant")).Return(nil)
		mockEventBus.On("Publish", mock.MatchedBy(func(c context.Context) bool { return true }), mock.Anything).Return(nil)

		err := service.MarkMessagesAsRead(ctx, convID, userID, tenantID)

		require.NoError(t, err)
		mockMsgRepo.AssertExpectations(t)
	})
}

func TestConversationService_MuteUnmute(t *testing.T) {
	ctx := context.Background()
	userID := sharedDomain.NewID()
	convID := sharedDomain.NewID()

	t.Run("mutes conversation", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)

		service := NewConversationService(mockConvRepo, mockMsgRepo, nil)

		participant, _ := domain.NewParticipant(convID, userID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)

		mockConvRepo.On("GetParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), convID, userID).Return(participant, nil)
		mockConvRepo.On("UpdateParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Participant")).Return(nil)

		err := service.MuteConversation(ctx, convID, userID)

		require.NoError(t, err)
	})

	t.Run("unmutes conversation", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockMsgRepo := new(MockMessageRepository)

		service := NewConversationService(mockConvRepo, mockMsgRepo, nil)

		participant, _ := domain.NewParticipant(convID, userID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)
		participant.IsMuted = true

		mockConvRepo.On("GetParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), convID, userID).Return(participant, nil)
		mockConvRepo.On("UpdateParticipant", mock.MatchedBy(func(c context.Context) bool { return true }), mock.AnythingOfType("*domain.Participant")).Return(nil)

		err := service.UnmuteConversation(ctx, convID, userID)

		require.NoError(t, err)
	})
}
