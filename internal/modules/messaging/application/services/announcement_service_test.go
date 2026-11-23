package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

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

func TestAnnouncementService_CreateAnnouncement(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	t.Run("creates announcement successfully", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)
		mockEventBus := new(MockEventBus)

		service := NewAnnouncementService(mockRepo, mockEventBus)

		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Announcement")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		input := CreateAnnouncementInput{
			TenantID:  tenantID,
			CreatedBy: userID,
			Title:     "Important Notice",
			Content:   "Please read this carefully.",
			Priority:  domain.AnnouncementPriorityImportant,
		}

		ann, err := service.CreateAnnouncement(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, ann)
		assert.Equal(t, "Important Notice", ann.Title)
		assert.Equal(t, domain.AnnouncementPriorityImportant, ann.Priority)
		assert.Equal(t, domain.AnnouncementStatusDraft, ann.Status)
		mockRepo.AssertExpectations(t)
	})

	t.Run("creates scheduled announcement", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)
		mockEventBus := new(MockEventBus)

		service := NewAnnouncementService(mockRepo, mockEventBus)

		scheduledAt := time.Now().Add(24 * time.Hour)

		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Announcement")).Return(nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Announcement")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		input := CreateAnnouncementInput{
			TenantID:    tenantID,
			CreatedBy:   userID,
			Title:       "Scheduled Notice",
			Content:     "This will be published later.",
			Priority:    domain.AnnouncementPriorityNormal,
			ScheduledAt: &scheduledAt,
		}

		ann, err := service.CreateAnnouncement(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, ann)
		assert.Equal(t, domain.AnnouncementStatusScheduled, ann.Status)
	})
}

func TestAnnouncementService_PublishAnnouncement(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	annID := sharedDomain.NewID()

	t.Run("publishes draft announcement", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)
		mockEventBus := new(MockEventBus)

		service := NewAnnouncementService(mockRepo, mockEventBus)

		ann, _ := domain.NewAnnouncement(tenantID, userID, "Title", "Content", domain.AnnouncementPriorityNormal)
		ann.ID = annID
		ann.ClearEvents()

		mockRepo.On("GetByID", ctx, annID, tenantID).Return(ann, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Announcement")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		result, err := service.PublishAnnouncement(ctx, annID, tenantID, userID)

		require.NoError(t, err)
		assert.Equal(t, domain.AnnouncementStatusPublished, result.Status)
		assert.NotNil(t, result.PublishedAt)
	})

	t.Run("fails to publish already published", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)
		mockEventBus := new(MockEventBus)

		service := NewAnnouncementService(mockRepo, mockEventBus)

		ann, _ := domain.NewAnnouncement(tenantID, userID, "Title", "Content", domain.AnnouncementPriorityNormal)
		ann.ID = annID
		ann.Publish(userID) // Already published

		mockRepo.On("GetByID", ctx, annID, tenantID).Return(ann, nil)

		_, err := service.PublishAnnouncement(ctx, annID, tenantID, userID)

		assert.Error(t, err)
	})
}

func TestAnnouncementService_AcknowledgeAnnouncement(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	annID := sharedDomain.NewID()

	t.Run("acknowledges announcement successfully", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)
		mockEventBus := new(MockEventBus)

		service := NewAnnouncementService(mockRepo, mockEventBus)

		ann, _ := domain.NewAnnouncement(tenantID, userID, "Title", "Content", domain.AnnouncementPriorityNormal)
		ann.ID = annID
		ann.RequiresAcknowledgment = true

		mockRepo.On("GetByID", ctx, annID, tenantID).Return(ann, nil)
		mockRepo.On("HasUserAcknowledged", ctx, annID, userID).Return(false, nil)
		mockRepo.On("AddAcknowledgment", ctx, mock.AnythingOfType("*domain.Acknowledgment")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		err := service.AcknowledgeAnnouncement(ctx, annID, userID, tenantID, domain.DeliveryChannelInApp)

		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("fails when acknowledgment not required", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)

		service := NewAnnouncementService(mockRepo, nil)

		ann, _ := domain.NewAnnouncement(tenantID, userID, "Title", "Content", domain.AnnouncementPriorityNormal)
		ann.ID = annID
		ann.RequiresAcknowledgment = false

		mockRepo.On("GetByID", ctx, annID, tenantID).Return(ann, nil)

		err := service.AcknowledgeAnnouncement(ctx, annID, userID, tenantID, domain.DeliveryChannelInApp)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not require")
	})

	t.Run("fails when already acknowledged", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)

		service := NewAnnouncementService(mockRepo, nil)

		ann, _ := domain.NewAnnouncement(tenantID, userID, "Title", "Content", domain.AnnouncementPriorityNormal)
		ann.ID = annID
		ann.RequiresAcknowledgment = true

		mockRepo.On("GetByID", ctx, annID, tenantID).Return(ann, nil)
		mockRepo.On("HasUserAcknowledged", ctx, annID, userID).Return(true, nil)

		err := service.AcknowledgeAnnouncement(ctx, annID, userID, tenantID, domain.DeliveryChannelInApp)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already acknowledged")
	})
}

func TestAnnouncementService_ProcessScheduledAnnouncements(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	t.Run("publishes scheduled announcements", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)
		mockEventBus := new(MockEventBus)

		service := NewAnnouncementService(mockRepo, mockEventBus)

		ann1, _ := domain.NewAnnouncement(tenantID, userID, "Title 1", "Content 1", domain.AnnouncementPriorityNormal)
		ann1.Status = domain.AnnouncementStatusScheduled
		ann2, _ := domain.NewAnnouncement(tenantID, userID, "Title 2", "Content 2", domain.AnnouncementPriorityNormal)
		ann2.Status = domain.AnnouncementStatusScheduled

		mockRepo.On("GetScheduledForPublishing", ctx).Return([]domain.Announcement{*ann1, *ann2}, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Announcement")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		count, err := service.ProcessScheduledAnnouncements(ctx)

		require.NoError(t, err)
		assert.Equal(t, 2, count)
	})
}

func TestAnnouncementService_GetAnnouncementAnalytics(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	annID := sharedDomain.NewID()

	t.Run("returns analytics successfully", func(t *testing.T) {
		mockRepo := new(MockAnnouncementRepository)

		service := NewAnnouncementService(mockRepo, nil)

		ann, _ := domain.NewAnnouncement(tenantID, userID, "Title", "Content", domain.AnnouncementPriorityNormal)
		ann.ID = annID
		ann.ViewCount = 100
		ann.AcknowledgmentCount = 50

		mockRepo.On("GetByID", ctx, annID, tenantID).Return(ann, nil)

		analytics, err := service.GetAnnouncementAnalytics(ctx, annID, tenantID)

		require.NoError(t, err)
		assert.Equal(t, 100, analytics.TotalViews)
		assert.Equal(t, 50, analytics.TotalAcknowledgments)
		assert.Equal(t, 50.0, analytics.AcknowledgmentRate)
	})
}
