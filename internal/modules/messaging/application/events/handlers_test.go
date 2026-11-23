package events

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

// MockAnnouncementRepository is a mock implementation of AnnouncementRepository
type MockAnnouncementRepository struct {
	mock.Mock
}

func (m *MockAnnouncementRepository) Create(ctx context.Context, ann *domain.Announcement) error {
	args := m.Called(ctx, ann)
	return args.Error(0)
}

func (m *MockAnnouncementRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Announcement, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Announcement), args.Error(1)
}

func (m *MockAnnouncementRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters domain.AnnouncementFilters) ([]domain.Announcement, int64, error) {
	args := m.Called(ctx, tenantID, filters)
	return args.Get(0).([]domain.Announcement), args.Get(1).(int64), args.Error(2)
}

func (m *MockAnnouncementRepository) Update(ctx context.Context, ann *domain.Announcement) error {
	args := m.Called(ctx, ann)
	return args.Error(0)
}

func (m *MockAnnouncementRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, id, tenantID)
	return args.Error(0)
}

func (m *MockAnnouncementRepository) GetScheduledForPublishing(ctx context.Context) ([]domain.Announcement, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Announcement), args.Error(1)
}

func (m *MockAnnouncementRepository) GetExpiredPublished(ctx context.Context) ([]domain.Announcement, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Announcement), args.Error(1)
}

func (m *MockAnnouncementRepository) AddAcknowledgment(ctx context.Context, ack *domain.Acknowledgment) error {
	args := m.Called(ctx, ack)
	return args.Error(0)
}

func (m *MockAnnouncementRepository) GetAcknowledgment(ctx context.Context, announcementID, userID sharedDomain.ID) (*domain.Acknowledgment, error) {
	args := m.Called(ctx, announcementID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Acknowledgment), args.Error(1)
}

func (m *MockAnnouncementRepository) GetAcknowledgments(ctx context.Context, announcementID sharedDomain.ID) ([]domain.Acknowledgment, error) {
	args := m.Called(ctx, announcementID)
	return args.Get(0).([]domain.Acknowledgment), args.Error(1)
}

func (m *MockAnnouncementRepository) HasUserAcknowledged(ctx context.Context, announcementID, userID sharedDomain.ID) (bool, error) {
	args := m.Called(ctx, announcementID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockAnnouncementRepository) GetForUser(ctx context.Context, userID, tenantID sharedDomain.ID, filters domain.AnnouncementFilters) ([]domain.Announcement, int64, error) {
	args := m.Called(ctx, userID, tenantID, filters)
	return args.Get(0).([]domain.Announcement), args.Get(1).(int64), args.Error(2)
}

// MockNotificationAdapter is a mock implementation of NotificationAdapter
type MockNotificationAdapter struct {
	mock.Mock
}

func (m *MockNotificationAdapter) SendMessageNotification(ctx context.Context, req MessageNotificationRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockNotificationAdapter) SendAnnouncementNotification(ctx context.Context, req AnnouncementNotificationRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockNotificationAdapter) SendBulkNotifications(ctx context.Context, requests []NotificationRequest) (*BulkNotificationResult, error) {
	args := m.Called(ctx, requests)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*BulkNotificationResult), args.Error(1)
}

// MockRealtimeAdapter is a mock implementation of RealtimeAdapter
type MockRealtimeAdapter struct {
	mock.Mock
}

func (m *MockRealtimeAdapter) BroadcastToUser(ctx context.Context, tenantID, userID sharedDomain.ID, event RealtimeEvent) error {
	args := m.Called(ctx, tenantID, userID, event)
	return args.Error(0)
}

func (m *MockRealtimeAdapter) BroadcastToTenant(ctx context.Context, tenantID sharedDomain.ID, event RealtimeEvent) error {
	args := m.Called(ctx, tenantID, event)
	return args.Error(0)
}

func (m *MockRealtimeAdapter) BroadcastToConversation(ctx context.Context, tenantID sharedDomain.ID, conversationID sharedDomain.ID, event RealtimeEvent) error {
	args := m.Called(ctx, tenantID, conversationID, event)
	return args.Error(0)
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

// TestMessageNotificationHandler tests
func TestMessageNotificationHandler_Handle(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()
	conversationID := sharedDomain.NewID()
	messageID := sharedDomain.NewID()
	recipientID := sharedDomain.NewID()

	t.Run("sends notifications to participants", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockNotifAdapter := new(MockNotificationAdapter)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewMessageNotificationHandler(mockConvRepo, mockNotifAdapter, mockRealtimeAdapter, mockLogger, nil)

		// Create test event
		event := domain.NewMessageSentEvent(messageID, conversationID, tenantID, &senderID, domain.SenderTypeUser, "Hello world", false)

		// Create participant (not sender, not muted)
		participant, _ := domain.NewParticipant(conversationID, recipientID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)

		// Set up mocks
		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockLogger.On("Debug", mock.Anything, mock.Anything).Return()
		mockConvRepo.On("GetParticipants", ctx, conversationID).Return([]domain.Participant{*participant}, nil)
		mockNotifAdapter.On("SendMessageNotification", ctx, mock.AnythingOfType("MessageNotificationRequest")).Return(nil)
		mockRealtimeAdapter.On("BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		mockNotifAdapter.AssertCalled(t, "SendMessageNotification", ctx, mock.AnythingOfType("MessageNotificationRequest"))
		mockRealtimeAdapter.AssertCalled(t, "BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent"))
	})

	t.Run("skips muted participants", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockNotifAdapter := new(MockNotificationAdapter)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewMessageNotificationHandler(mockConvRepo, mockNotifAdapter, mockRealtimeAdapter, mockLogger, nil)

		event := domain.NewMessageSentEvent(messageID, conversationID, tenantID, &senderID, domain.SenderTypeUser, "Hello world", false)

		// Create muted participant
		participant, _ := domain.NewParticipant(conversationID, recipientID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)
		participant.IsMuted = true

		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockLogger.On("Debug", mock.Anything, mock.Anything).Return()
		mockConvRepo.On("GetParticipants", ctx, conversationID).Return([]domain.Participant{*participant}, nil)
		mockRealtimeAdapter.On("BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		// Notification adapter should not be called since all participants are muted
		mockNotifAdapter.AssertNotCalled(t, "SendMessageNotification", mock.Anything, mock.Anything)
	})

	t.Run("returns correct event type", func(t *testing.T) {
		handler := NewMessageNotificationHandler(nil, nil, nil, nil, nil)
		assert.Equal(t, "messaging.message.sent", handler.GetEventType())
	})
}

// TestAnnouncementDeliveryHandler tests
func TestAnnouncementDeliveryHandler_Handle(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	announcementID := sharedDomain.NewID()

	t.Run("delivers announcement to tenant", func(t *testing.T) {
		mockAnnRepo := new(MockAnnouncementRepository)
		mockNotifAdapter := new(MockNotificationAdapter)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewAnnouncementDeliveryHandler(mockAnnRepo, mockNotifAdapter, mockRealtimeAdapter, mockLogger, nil)

		// Create test announcement
		ann, _ := domain.NewAnnouncement(tenantID, userID, "Important Notice", "Please read this.", domain.AnnouncementPriorityImportant)
		ann.ID = announcementID
		ann.DeliveryChannels = []domain.DeliveryChannel{domain.DeliveryChannelInApp, domain.DeliveryChannelEmail}

		// Create test event
		event := domain.NewAnnouncementPublishedEvent(announcementID, tenantID, userID, ann.TargetAudience, ann.DeliveryChannels)

		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockAnnRepo.On("GetByID", ctx, announcementID, tenantID).Return(ann, nil)
		mockNotifAdapter.On("SendAnnouncementNotification", ctx, mock.AnythingOfType("AnnouncementNotificationRequest")).Return(nil)
		mockRealtimeAdapter.On("BroadcastToTenant", ctx, tenantID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		mockNotifAdapter.AssertCalled(t, "SendAnnouncementNotification", ctx, mock.AnythingOfType("AnnouncementNotificationRequest"))
		mockRealtimeAdapter.AssertCalled(t, "BroadcastToTenant", ctx, tenantID, mock.AnythingOfType("RealtimeEvent"))
	})

	t.Run("delivers to specific users when targeted", func(t *testing.T) {
		mockAnnRepo := new(MockAnnouncementRepository)
		mockNotifAdapter := new(MockNotificationAdapter)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewAnnouncementDeliveryHandler(mockAnnRepo, mockNotifAdapter, mockRealtimeAdapter, mockLogger, nil)

		targetUserID := sharedDomain.NewID()

		// Create targeted announcement
		ann, _ := domain.NewAnnouncement(tenantID, userID, "Targeted Notice", "For you only.", domain.AnnouncementPriorityNormal)
		ann.ID = announcementID
		ann.TargetAudience = domain.TargetAudience{
			Type:    domain.TargetAudienceCustom,
			UserIDs: []string{targetUserID.String()},
		}
		ann.DeliveryChannels = []domain.DeliveryChannel{domain.DeliveryChannelInApp}

		event := domain.NewAnnouncementPublishedEvent(announcementID, tenantID, userID, ann.TargetAudience, ann.DeliveryChannels)

		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockAnnRepo.On("GetByID", ctx, announcementID, tenantID).Return(ann, nil)
		mockNotifAdapter.On("SendAnnouncementNotification", ctx, mock.AnythingOfType("AnnouncementNotificationRequest")).Return(nil)
		mockRealtimeAdapter.On("BroadcastToUser", ctx, tenantID, targetUserID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		mockRealtimeAdapter.AssertCalled(t, "BroadcastToUser", ctx, tenantID, targetUserID, mock.AnythingOfType("RealtimeEvent"))
		mockRealtimeAdapter.AssertNotCalled(t, "BroadcastToTenant", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("returns correct event type", func(t *testing.T) {
		handler := NewAnnouncementDeliveryHandler(nil, nil, nil, nil, nil)
		assert.Equal(t, "messaging.announcement.published", handler.GetEventType())
	})
}

// TestRealtimeMessageHandler tests
func TestRealtimeMessageHandler_Handle(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	conversationID := sharedDomain.NewID()

	t.Run("broadcasts read receipt", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewRealtimeMessageHandler(mockConvRepo, mockRealtimeAdapter, mockLogger, nil)

		event := domain.NewMessageReadEvent(conversationID, tenantID, userID, 5)

		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockLogger.On("Debug", mock.Anything, mock.Anything).Return()
		mockRealtimeAdapter.On("BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		mockRealtimeAdapter.AssertCalled(t, "BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent"))
	})

	t.Run("broadcasts conversation archived", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewRealtimeMessageHandler(mockConvRepo, mockRealtimeAdapter, mockLogger, nil)

		event := domain.NewConversationArchivedEvent(conversationID, tenantID, userID)

		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockRealtimeAdapter.On("BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		mockRealtimeAdapter.AssertCalled(t, "BroadcastToConversation", ctx, tenantID, conversationID, mock.AnythingOfType("RealtimeEvent"))
	})

	t.Run("broadcasts new conversation to participants", func(t *testing.T) {
		mockConvRepo := new(MockConversationRepository)
		mockRealtimeAdapter := new(MockRealtimeAdapter)
		mockLogger := new(MockLogger)

		handler := NewRealtimeMessageHandler(mockConvRepo, mockRealtimeAdapter, mockLogger, nil)

		participantID := sharedDomain.NewID()
		participant, _ := domain.NewParticipant(conversationID, participantID, domain.ParticipantTypeStaff, domain.ParticipantRoleMember)

		event := domain.NewConversationStartedEvent(conversationID, tenantID, userID, domain.ConversationTypeDirect, "Test Conversation")

		mockLogger.On("Info", mock.Anything, mock.Anything).Return()
		mockConvRepo.On("GetParticipants", ctx, conversationID).Return([]domain.Participant{*participant}, nil)
		mockRealtimeAdapter.On("BroadcastToUser", ctx, tenantID, participantID, mock.AnythingOfType("RealtimeEvent")).Return(nil)

		err := handler.Handle(ctx, &event)

		require.NoError(t, err)
		mockRealtimeAdapter.AssertCalled(t, "BroadcastToUser", ctx, tenantID, participantID, mock.AnythingOfType("RealtimeEvent"))
	})

	t.Run("returns correct event types", func(t *testing.T) {
		handler := NewRealtimeMessageHandler(nil, nil, nil, nil)
		eventTypes := handler.GetEventTypes()

		assert.Contains(t, eventTypes, "messaging.message.read")
		assert.Contains(t, eventTypes, "messaging.conversation.archived")
		assert.Contains(t, eventTypes, "messaging.conversation.started")
	})
}

// TestNoOpAdapters tests
func TestNoOpAdapters(t *testing.T) {
	ctx := context.Background()

	t.Run("NoOpNotificationAdapter works", func(t *testing.T) {
		adapter := &NoOpNotificationAdapter{}

		err := adapter.SendMessageNotification(ctx, MessageNotificationRequest{})
		assert.NoError(t, err)

		err = adapter.SendAnnouncementNotification(ctx, AnnouncementNotificationRequest{})
		assert.NoError(t, err)

		result, err := adapter.SendBulkNotifications(ctx, []NotificationRequest{{}, {}})
		assert.NoError(t, err)
		assert.Equal(t, 2, result.TotalSent)
	})

	t.Run("NoOpRealtimeAdapter works", func(t *testing.T) {
		adapter := &NoOpRealtimeAdapter{}
		tenantID := sharedDomain.NewID()
		userID := sharedDomain.NewID()
		conversationID := sharedDomain.NewID()

		err := adapter.BroadcastToUser(ctx, tenantID, userID, RealtimeEvent{})
		assert.NoError(t, err)

		err = adapter.BroadcastToTenant(ctx, tenantID, RealtimeEvent{})
		assert.NoError(t, err)

		err = adapter.BroadcastToConversation(ctx, tenantID, conversationID, RealtimeEvent{})
		assert.NoError(t, err)
	})
}
