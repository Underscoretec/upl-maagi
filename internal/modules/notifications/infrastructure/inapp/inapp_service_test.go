package inapp

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	notificationDomain "maagi/internal/modules/notifications/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockNotificationRepository implements notificationDomain.NotificationRepository for testing
type MockNotificationRepository struct {
	notifications map[sharedDomain.ID]*notificationDomain.Notification
	nextID        int
}

func NewMockNotificationRepository() *MockNotificationRepository {
	return &MockNotificationRepository{
		notifications: make(map[sharedDomain.ID]*notificationDomain.Notification),
		nextID:        1,
	}
}

func (m *MockNotificationRepository) Create(ctx context.Context, notification *notificationDomain.Notification) error {
	if notification.ID.IsEmpty() {
		id, _ := sharedDomain.ParseID(fmt.Sprintf("00000000-0000-0000-0000-%012d", m.nextID))
		notification.ID = id
		m.nextID++
	}
	m.notifications[notification.ID] = notification
	return nil
}

func (m *MockNotificationRepository) Update(ctx context.Context, notification *notificationDomain.Notification) error {
	if _, exists := m.notifications[notification.ID]; !exists {
		return fmt.Errorf("notification not found")
	}
	m.notifications[notification.ID] = notification
	return nil
}

func (m *MockNotificationRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*notificationDomain.Notification, error) {
	notification, exists := m.notifications[id]
	if !exists {
		return nil, fmt.Errorf("notification not found")
	}
	return notification, nil
}

func (m *MockNotificationRepository) GetByRecipient(ctx context.Context, recipientID, tenantID sharedDomain.ID, limit, offset int) ([]*notificationDomain.Notification, int64, error) {
	var result []*notificationDomain.Notification
	for _, notification := range m.notifications {
		if notification.RecipientID == recipientID && notification.TenantID == tenantID {
			result = append(result, notification)
		}
	}
	
	// Apply pagination
	start := offset
	if start > len(result) {
		start = len(result)
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], int64(len(result)), nil
}

func (m *MockNotificationRepository) GetUnreadByRecipient(ctx context.Context, recipientID, tenantID sharedDomain.ID, limit, offset int) ([]*notificationDomain.Notification, int64, error) {
	var result []*notificationDomain.Notification
	for _, notification := range m.notifications {
		if notification.RecipientID == recipientID && notification.TenantID == tenantID && !notification.IsRead() {
			result = append(result, notification)
		}
	}
	
	// Apply pagination
	start := offset
	if start > len(result) {
		start = len(result)
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}
	
	return result[start:end], int64(len(result)), nil
}

func (m *MockNotificationRepository) GetUnreadCount(ctx context.Context, recipientID, tenantID sharedDomain.ID) (int64, error) {
	count := int64(0)
	for _, notification := range m.notifications {
		if notification.RecipientID == recipientID && notification.TenantID == tenantID && !notification.IsRead() {
			count++
		}
	}
	return count, nil
}

func (m *MockNotificationRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	if _, exists := m.notifications[id]; !exists {
		return fmt.Errorf("notification not found")
	}
	delete(m.notifications, id)
	return nil
}

func (m *MockNotificationRepository) GetPendingNotifications(ctx context.Context, channel notificationDomain.NotificationChannel, limit int) ([]*notificationDomain.Notification, error) {
	var result []*notificationDomain.Notification
	for _, notification := range m.notifications {
		if notification.Channel == channel && notification.Status == notificationDomain.NotificationStatusPending {
			result = append(result, notification)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func (m *MockNotificationRepository) GetNotificationStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*notificationDomain.NotificationStats, error) {
	return &notificationDomain.NotificationStats{}, nil
}

func (m *MockNotificationRepository) DeleteOldNotifications(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	return 0, nil
}

func (m *MockNotificationRepository) BulkCreate(ctx context.Context, notifications []*notificationDomain.Notification) error {
	for _, notification := range notifications {
		if err := m.Create(ctx, notification); err != nil {
			return err
		}
	}
	return nil
}

func (m *MockNotificationRepository) BulkMarkAsRead(ctx context.Context, recipientID, tenantID sharedDomain.ID, ids []sharedDomain.ID) error {
	for _, id := range ids {
		if notification, exists := m.notifications[id]; exists {
			if notification.RecipientID == recipientID && notification.TenantID == tenantID {
				notification.MarkAsRead()
			}
		}
	}
	return nil
}

func (m *MockNotificationRepository) BulkUpdateStatus(ctx context.Context, ids []sharedDomain.ID, status notificationDomain.NotificationStatus) error {
	for _, id := range ids {
		if notification, exists := m.notifications[id]; exists {
			notification.Status = status
		}
	}
	return nil
}

func (m *MockNotificationRepository) DeleteByRecipient(ctx context.Context, recipientID, tenantID sharedDomain.ID) error {
	for id, notification := range m.notifications {
		if notification.RecipientID == recipientID && notification.TenantID == tenantID {
			delete(m.notifications, id)
		}
	}
	return nil
}

// Additional required methods
func (m *MockNotificationRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*notificationDomain.Notification, int64, error) {
	return nil, 0, nil
}

func (m *MockNotificationRepository) GetByStatus(ctx context.Context, status notificationDomain.NotificationStatus, tenantID sharedDomain.ID, limit, offset int) ([]*notificationDomain.Notification, int64, error) {
	return nil, 0, nil
}

func (m *MockNotificationRepository) GetByChannel(ctx context.Context, channel notificationDomain.NotificationChannel, tenantID sharedDomain.ID, limit, offset int) ([]*notificationDomain.Notification, int64, error) {
	return nil, 0, nil
}

func (m *MockNotificationRepository) GetByType(ctx context.Context, notificationType notificationDomain.NotificationType, tenantID sharedDomain.ID, limit, offset int) ([]*notificationDomain.Notification, int64, error) {
	return nil, 0, nil
}

func (m *MockNotificationRepository) GetByContext(ctx context.Context, contextType string, contextID, tenantID sharedDomain.ID) ([]*notificationDomain.Notification, error) {
	return nil, nil
}

func (m *MockNotificationRepository) GetByBatch(ctx context.Context, batchID string, tenantID sharedDomain.ID) ([]*notificationDomain.Notification, error) {
	return nil, nil
}

func (m *MockNotificationRepository) GetRetryableNotifications(ctx context.Context, channel notificationDomain.NotificationChannel, limit int) ([]*notificationDomain.Notification, error) {
	return nil, nil
}

func (m *MockNotificationRepository) GetExpiredNotifications(ctx context.Context) ([]*notificationDomain.Notification, error) {
	return nil, nil
}

func (m *MockNotificationRepository) GetDeliveryStats(ctx context.Context, channel notificationDomain.NotificationChannel, tenantID sharedDomain.ID, from, to time.Time) (*notificationDomain.ChannelStats, error) {
	return nil, nil
}

// MockLogger implements domain.Logger for testing
type MockLogger struct {
	logs []string
}

func (m *MockLogger) Info(msg string, fields ...sharedDomain.Field) {
	m.logs = append(m.logs, "INFO: "+msg)
}

func (m *MockLogger) Warn(msg string, fields ...sharedDomain.Field) {
	m.logs = append(m.logs, "WARN: "+msg)
}

func (m *MockLogger) Error(msg string, fields ...sharedDomain.Field) {
	m.logs = append(m.logs, "ERROR: "+msg)
}

func (m *MockLogger) Debug(msg string, fields ...sharedDomain.Field) {
	m.logs = append(m.logs, "DEBUG: "+msg)
}

func (m *MockLogger) Fatal(msg string, fields ...sharedDomain.Field) {
	m.logs = append(m.logs, "FATAL: "+msg)
}

func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

func TestNewInAppNotificationService(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}

	service := NewInAppNotificationService(repo, logger)

	if service == nil {
		t.Fatal("NewInAppNotificationService() returned nil")
	}

	if service.notificationRepo == nil {
		t.Error("Repository was not set correctly")
	}

	if service.logger == nil {
		t.Error("Logger was not set correctly")
	}
}

func TestInAppNotificationService_CreateInAppNotification(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()

	tests := []struct {
		name    string
		req     InAppNotificationRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid in-app notification",
			req: InAppNotificationRequest{
				Title:       "Test Notification",
				Message:     "This is a test notification",
				Type:        notificationDomain.NotificationTypePropertyAlert,
				Priority:    notificationDomain.NotificationPriorityMedium,
				RecipientID: userID,
				TenantID:    tenantID,
				SenderID:    senderID,
				Category:    "property",
				ActionURL:   "https://example.com/property/123",
				ActionText:  "View Property",
			},
			wantErr: false,
		},
		{
			name: "Valid notification with expiration",
			req: InAppNotificationRequest{
				Title:       "Expiring Notification",
				Message:     "This notification will expire",
				Type:        notificationDomain.NotificationTypeViewingReminder,
				RecipientID: userID,
				TenantID:    tenantID,
				SenderID:    senderID,
				ExpiresAt:   &[]time.Time{time.Now().Add(24 * time.Hour)}[0],
			},
			wantErr: false,
		},
		{
			name: "Missing title",
			req: InAppNotificationRequest{
				Message:     "This notification has no title",
				Type:        notificationDomain.NotificationTypePropertyAlert,
				RecipientID: userID,
				TenantID:    tenantID,
				SenderID:    senderID,
			},
			wantErr: true,
			errMsg:  "title is required",
		},
		{
			name: "Missing message",
			req: InAppNotificationRequest{
				Title:       "Test Notification",
				Type:        notificationDomain.NotificationTypePropertyAlert,
				RecipientID: userID,
				TenantID:    tenantID,
				SenderID:    senderID,
			},
			wantErr: true,
			errMsg:  "message is required",
		},
		{
			name: "Missing type",
			req: InAppNotificationRequest{
				Title:       "Test Notification",
				Message:     "This notification has no type",
				RecipientID: userID,
				TenantID:    tenantID,
				SenderID:    senderID,
			},
			wantErr: true,
			errMsg:  "notification type is required",
		},
		{
			name: "Missing recipient ID",
			req: InAppNotificationRequest{
				Title:    "Test Notification",
				Message:  "This notification has no recipient",
				Type:     notificationDomain.NotificationTypePropertyAlert,
				TenantID: tenantID,
				SenderID: senderID,
			},
			wantErr: true,
			errMsg:  "recipient ID is required",
		},
		{
			name: "Missing tenant ID",
			req: InAppNotificationRequest{
				Title:       "Test Notification",
				Message:     "This notification has no tenant",
				Type:        notificationDomain.NotificationTypePropertyAlert,
				RecipientID: userID,
				SenderID:    senderID,
			},
			wantErr: true,
			errMsg:  "tenant ID is required",
		},
		{
			name: "Missing sender ID",
			req: InAppNotificationRequest{
				Title:       "Test Notification",
				Message:     "This notification has no sender",
				Type:        notificationDomain.NotificationTypePropertyAlert,
				RecipientID: userID,
				TenantID:    tenantID,
			},
			wantErr: true,
			errMsg:  "sender ID is required",
		},
		{
			name: "Expiration in the past",
			req: InAppNotificationRequest{
				Title:       "Past Expiration",
				Message:     "This notification expires in the past",
				Type:        notificationDomain.NotificationTypePropertyAlert,
				RecipientID: userID,
				TenantID:    tenantID,
				SenderID:    senderID,
				ExpiresAt:   &[]time.Time{time.Now().Add(-1 * time.Hour)}[0],
			},
			wantErr: true,
			errMsg:  "expiration time cannot be in the past",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			response, err := service.CreateInAppNotification(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateInAppNotification() expected error but got none")
					return
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("CreateInAppNotification() error = %v, want error containing %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("CreateInAppNotification() unexpected error = %v", err)
					return
				}
				if response == nil {
					t.Fatal("CreateInAppNotification() returned nil response")
				}
				if response.NotificationID.IsEmpty() {
					t.Error("CreateInAppNotification() response missing NotificationID")
				}
				if response.Status == "" {
					t.Error("CreateInAppNotification() response missing Status")
				}
				if response.CreatedAt.IsZero() {
					t.Error("CreateInAppNotification() response missing CreatedAt")
				}
			}
		})
	}
}

func TestInAppNotificationService_GetInAppNotifications(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()

	// Create test notifications
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		req := InAppNotificationRequest{
			Title:       fmt.Sprintf("Test Notification %d", i+1),
			Message:     fmt.Sprintf("Message %d", i+1),
			Type:        notificationDomain.NotificationTypePropertyAlert,
			RecipientID: userID,
			TenantID:    tenantID,
			SenderID:    senderID,
			Category:    "property",
		}
		_, err := service.CreateInAppNotification(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create test notification: %v", err)
		}
	}

	tests := []struct {
		name      string
		req       GetInAppNotificationsRequest
		wantErr   bool
		errMsg    string
		expectMin int
	}{
		{
			name: "Valid request - all notifications",
			req: GetInAppNotificationsRequest{
				UserID:   userID,
				TenantID: tenantID,
				Limit:    10,
			},
			wantErr:   false,
			expectMin: 5,
		},
		{
			name: "Valid request - limited results",
			req: GetInAppNotificationsRequest{
				UserID:   userID,
				TenantID: tenantID,
				Limit:    3,
			},
			wantErr:   false,
			expectMin: 3,
		},
		{
			name: "Valid request - with offset",
			req: GetInAppNotificationsRequest{
				UserID:   userID,
				TenantID: tenantID,
				Limit:    10,
				Offset:   2,
			},
			wantErr:   false,
			expectMin: 3,
		},
		{
			name: "Valid request - category filter",
			req: GetInAppNotificationsRequest{
				UserID:   userID,
				TenantID: tenantID,
				Category: "property",
				Limit:    10,
			},
			wantErr:   false,
			expectMin: 5,
		},
		{
			name: "Missing user ID",
			req: GetInAppNotificationsRequest{
				TenantID: tenantID,
				Limit:    10,
			},
			wantErr: true,
			errMsg:  "user ID is required",
		},
		{
			name: "Missing tenant ID",
			req: GetInAppNotificationsRequest{
				UserID: userID,
				Limit:  10,
			},
			wantErr: true,
			errMsg:  "tenant ID is required",
		},
		{
			name: "Invalid limit - too high",
			req: GetInAppNotificationsRequest{
				UserID:   userID,
				TenantID: tenantID,
				Limit:    200,
			},
			wantErr: true,
			errMsg:  "limit must be between 0 and 100",
		},
		{
			name: "Invalid offset - negative",
			req: GetInAppNotificationsRequest{
				UserID:   userID,
				TenantID: tenantID,
				Limit:    10,
				Offset:   -1,
			},
			wantErr: true,
			errMsg:  "offset cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := service.GetInAppNotifications(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetInAppNotifications() expected error but got none")
					return
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("GetInAppNotifications() error = %v, want error containing %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("GetInAppNotifications() unexpected error = %v", err)
					return
				}
				if response == nil {
					t.Fatal("GetInAppNotifications() returned nil response")
				}
				if len(response.Notifications) < tt.expectMin {
					t.Errorf("GetInAppNotifications() returned %d notifications, expected at least %d", len(response.Notifications), tt.expectMin)
				}
				if response.Total < 0 {
					t.Error("GetInAppNotifications() response has negative Total")
				}
			}
		})
	}
}

func TestInAppNotificationService_MarkAsRead(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()

	// Create a test notification
	ctx := context.Background()
	req := InAppNotificationRequest{
		Title:       "Test Notification",
		Message:     "This will be marked as read",
		Type:        notificationDomain.NotificationTypePropertyAlert,
		RecipientID: userID,
		TenantID:    tenantID,
		SenderID:    senderID,
	}
	response, err := service.CreateInAppNotification(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create test notification: %v", err)
	}

	tests := []struct {
		name           string
		notificationID sharedDomain.ID
		userID         sharedDomain.ID
		tenantID       sharedDomain.ID
		wantErr        bool
		errMsg         string
	}{
		{
			name:           "Valid mark as read",
			notificationID: response.NotificationID,
			userID:         userID,
			tenantID:       tenantID,
			wantErr:        false,
		},
		{
			name:           "Non-existent notification",
			notificationID: sharedDomain.NewID(),
			userID:         userID,
			tenantID:       tenantID,
			wantErr:        true,
			errMsg:         "notification not found",
		},
		{
			name:           "Wrong tenant ID",
			notificationID: response.NotificationID,
			userID:         userID,
			tenantID:       sharedDomain.NewID(),
			wantErr:        true,
			errMsg:         "notification not found",
		},
		{
			name:           "Wrong user ID",
			notificationID: response.NotificationID,
			userID:         sharedDomain.NewID(),
			tenantID:       tenantID,
			wantErr:        true,
			errMsg:         "notification not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.MarkAsRead(ctx, tt.notificationID, tt.userID, tt.tenantID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("MarkAsRead() expected error but got none")
					return
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("MarkAsRead() error = %v, want error containing %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("MarkAsRead() unexpected error = %v", err)
					return
				}

				// Verify the notification is marked as read
				notification, err := repo.GetByID(ctx, tt.notificationID)
				if err != nil {
					t.Errorf("Failed to get notification after marking as read: %v", err)
					return
				}
				if !notification.IsRead() {
					t.Error("Notification was not marked as read")
				}
			}
		})
	}
}

func TestInAppNotificationService_MarkAllAsRead(t *testing.T) {
	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()
	ctx := context.Background()

	tests := []struct {
		name     string
		userID   sharedDomain.ID
		tenantID sharedDomain.ID
		category string
		wantErr  bool
		errMsg   string
		expectMin int
	}{
		{
			name:      "Mark all as read - no category filter",
			userID:    userID,
			tenantID:  tenantID,
			wantErr:   false,
			expectMin: 3,
		},
		{
			name:      "Mark all as read - with category filter",
			userID:    userID,
			tenantID:  tenantID,
			category:  "property",
			wantErr:   false,
			expectMin: 3,
		},
		{
			name:     "Mark all as read - non-matching category",
			userID:   userID,
			tenantID: tenantID,
			category: "non-existent",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fresh repo and service for each test case
			repo := NewMockNotificationRepository()
			logger := &MockLogger{}
			service := NewInAppNotificationService(repo, logger)

			// Create test notifications for this specific test case
			for i := 0; i < 3; i++ {
				req := InAppNotificationRequest{
					Title:       fmt.Sprintf("Test Notification %d", i+1),
					Message:     fmt.Sprintf("Message %d", i+1),
					Type:        notificationDomain.NotificationTypePropertyAlert,
					RecipientID: userID,
					TenantID:    tenantID,
					SenderID:    senderID,
					Category:    "property",
				}
				_, err := service.CreateInAppNotification(ctx, req)
				if err != nil {
					t.Fatalf("Failed to create test notification: %v", err)
				}
			}

			result, err := service.MarkAllAsRead(ctx, tt.userID, tt.tenantID, tt.category)

			if tt.wantErr {
				if err == nil {
					t.Errorf("MarkAllAsRead() expected error but got none")
					return
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("MarkAllAsRead() error = %v, want error containing %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("MarkAllAsRead() unexpected error = %v", err)
					return
				}
				if result == nil {
					t.Fatal("MarkAllAsRead() returned nil result")
				}
				if result.Total < tt.expectMin {
					t.Errorf("MarkAllAsRead() processed %d notifications, expected at least %d", result.Total, tt.expectMin)
				}
				if result.Successful < tt.expectMin {
					t.Errorf("MarkAllAsRead() successful %d notifications, expected at least %d", result.Successful, tt.expectMin)
				}
			}
		})
	}
}

func TestInAppNotificationService_DeleteNotification(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()

	// Create a test notification
	ctx := context.Background()
	req := InAppNotificationRequest{
		Title:       "Test Notification",
		Message:     "This will be deleted",
		Type:        notificationDomain.NotificationTypePropertyAlert,
		RecipientID: userID,
		TenantID:    tenantID,
		SenderID:    senderID,
	}
	response, err := service.CreateInAppNotification(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create test notification: %v", err)
	}

	tests := []struct {
		name           string
		notificationID sharedDomain.ID
		userID         sharedDomain.ID
		tenantID       sharedDomain.ID
		wantErr        bool
		errMsg         string
	}{
		{
			name:           "Valid delete",
			notificationID: response.NotificationID,
			userID:         userID,
			tenantID:       tenantID,
			wantErr:        false,
		},
		{
			name:           "Non-existent notification",
			notificationID: sharedDomain.NewID(),
			userID:         userID,
			tenantID:       tenantID,
			wantErr:        true,
			errMsg:         "notification not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.DeleteNotification(ctx, tt.notificationID, tt.userID, tt.tenantID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteNotification() expected error but got none")
					return
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("DeleteNotification() error = %v, want error containing %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("DeleteNotification() unexpected error = %v", err)
					return
				}

				// Verify the notification is deleted
				_, err := repo.GetByID(ctx, tt.notificationID)
				if err == nil {
					t.Error("Notification was not deleted")
				}
			}
		})
	}
}

func TestInAppNotificationService_GetNotificationStats(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()

	// Create test notifications
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		req := InAppNotificationRequest{
			Title:       fmt.Sprintf("Test Notification %d", i+1),
			Message:     fmt.Sprintf("Message %d", i+1),
			Type:        notificationDomain.NotificationTypePropertyAlert,
			RecipientID: userID,
			TenantID:    tenantID,
			SenderID:    senderID,
			Category:    "property",
		}
		_, err := service.CreateInAppNotification(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create test notification: %v", err)
		}
	}

	stats, err := service.GetNotificationStats(ctx, userID, tenantID)

	if err != nil {
		t.Errorf("GetNotificationStats() unexpected error = %v", err)
		return
	}

	if stats == nil {
		t.Fatal("GetNotificationStats() returned nil stats")
	}

	if stats.UnreadCount < 3 {
		t.Errorf("GetNotificationStats() UnreadCount = %d, expected at least 3", stats.UnreadCount)
	}

	if stats.TotalCount < 3 {
		t.Errorf("GetNotificationStats() TotalCount = %d, expected at least 3", stats.TotalCount)
	}

	if stats.Categories == nil {
		t.Error("GetNotificationStats() Categories is nil")
	}

	if stats.Types == nil {
		t.Error("GetNotificationStats() Types is nil")
	}
}

func TestInAppNotificationService_CalculateAge(t *testing.T) {
	service := NewInAppNotificationService(nil, nil)

	tests := []struct {
		name     string
		time     time.Time
		expected string
	}{
		{
			name:     "Just now",
			time:     time.Now().Add(-30 * time.Second),
			expected: "Just now",
		},
		{
			name:     "1 minute ago",
			time:     time.Now().Add(-1 * time.Minute),
			expected: "1 minute ago",
		},
		{
			name:     "5 minutes ago",
			time:     time.Now().Add(-5 * time.Minute),
			expected: "5 minutes ago",
		},
		{
			name:     "1 hour ago",
			time:     time.Now().Add(-1 * time.Hour),
			expected: "1 hour ago",
		},
		{
			name:     "3 hours ago",
			time:     time.Now().Add(-3 * time.Hour),
			expected: "3 hours ago",
		},
		{
			name:     "1 day ago",
			time:     time.Now().Add(-24 * time.Hour),
			expected: "1 day ago",
		},
		{
			name:     "3 days ago",
			time:     time.Now().Add(-3 * 24 * time.Hour),
			expected: "3 days ago",
		},
		{
			name:     "1 week ago",
			time:     time.Now().Add(-7 * 24 * time.Hour),
			expected: "1 week ago",
		},
		{
			name:     "2 weeks ago",
			time:     time.Now().Add(-14 * 24 * time.Hour),
			expected: "2 weeks ago",
		},
		{
			name:     "1 month ago",
			time:     time.Now().Add(-35 * 24 * time.Hour),
			expected: "1 month ago",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.calculateAge(tt.time)
			if result != tt.expected {
				t.Errorf("calculateAge() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInAppNotificationService_ConvertToInAppItem(t *testing.T) {
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()

	// Create a notification directly using domain
	notification, err := notificationDomain.NewNotification(
		notificationDomain.NotificationTypePropertyAlert,
		notificationDomain.NotificationChannelInApp,
		"Test Notification",
		"Test Message",
		userID,
		tenantID,
		senderID,
	)
	if err != nil {
		t.Fatalf("Failed to create test notification: %v", err)
	}

	// Set some additional data
	data := notificationDomain.NotificationData{
		CustomData: map[string]interface{}{
			"action_url":  "https://example.com/property/123",
			"action_text": "View Property",
			"image_url":   "https://example.com/image.jpg",
			"category":    "property",
		},
	}
	notification.SetData(data)

	item := service.convertToInAppItem(notification)

	if item == nil {
		t.Fatal("convertToInAppItem() returned nil")
	}

	if item.ID != notification.ID {
		t.Errorf("convertToInAppItem() ID = %v, want %v", item.ID, notification.ID)
	}

	if item.Title != notification.Title {
		t.Errorf("convertToInAppItem() Title = %v, want %v", item.Title, notification.Title)
	}

	if item.Message != notification.Message {
		t.Errorf("convertToInAppItem() Message = %v, want %v", item.Message, notification.Message)
	}

	if item.Type != notification.Type {
		t.Errorf("convertToInAppItem() Type = %v, want %v", item.Type, notification.Type)
	}

	if item.ActionURL != "https://example.com/property/123" {
		t.Errorf("convertToInAppItem() ActionURL = %v, want %v", item.ActionURL, "https://example.com/property/123")
	}

	if item.ActionText != "View Property" {
		t.Errorf("convertToInAppItem() ActionText = %v, want %v", item.ActionText, "View Property")
	}

	if item.ImageURL != "https://example.com/image.jpg" {
		t.Errorf("convertToInAppItem() ImageURL = %v, want %v", item.ImageURL, "https://example.com/image.jpg")
	}

	if item.Category != "property" {
		t.Errorf("convertToInAppItem() Category = %v, want %v", item.Category, "property")
	}

	if item.Age == "" {
		t.Error("convertToInAppItem() Age is empty")
	}
}

func TestInAppNotificationService_Integration(t *testing.T) {
	// This test simulates a complete in-app notification workflow
	repo := NewMockNotificationRepository()
	logger := &MockLogger{}
	service := NewInAppNotificationService(repo, logger)

	userID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	senderID := sharedDomain.NewID()
	ctx := context.Background()

	// Step 1: Create multiple notifications
	notificationIDs := make([]sharedDomain.ID, 0, 5)
	for i := 0; i < 5; i++ {
		req := InAppNotificationRequest{
			Title:       fmt.Sprintf("Integration Test Notification %d", i+1),
			Message:     fmt.Sprintf("Integration test message %d", i+1),
			Type:        notificationDomain.NotificationTypePropertyAlert,
			Priority:    notificationDomain.NotificationPriorityMedium,
			RecipientID: userID,
			TenantID:    tenantID,
			SenderID:    senderID,
			Category:    "integration_test",
			ActionURL:   fmt.Sprintf("https://example.com/item/%d", i+1),
			ActionText:  "View Item",
		}

		response, err := service.CreateInAppNotification(ctx, req)
		if err != nil {
			t.Fatalf("Step 1: Failed to create notification %d: %v", i+1, err)
		}
		notificationIDs = append(notificationIDs, response.NotificationID)
	}

	// Step 2: Retrieve all notifications
	getReq := GetInAppNotificationsRequest{
		UserID:   userID,
		TenantID: tenantID,
		Limit:    10,
	}
	getResponse, err := service.GetInAppNotifications(ctx, getReq)
	if err != nil {
		t.Fatalf("Step 2: Failed to get notifications: %v", err)
	}
	if len(getResponse.Notifications) != 5 {
		t.Errorf("Step 2: Expected 5 notifications, got %d", len(getResponse.Notifications))
	}

	// Step 3: Mark one notification as read
	err = service.MarkAsRead(ctx, notificationIDs[0], userID, tenantID)
	if err != nil {
		t.Fatalf("Step 3: Failed to mark notification as read: %v", err)
	}

	// Step 4: Get unread notifications only
	getReq.UnreadOnly = true
	unreadResponse, err := service.GetInAppNotifications(ctx, getReq)
	if err != nil {
		t.Fatalf("Step 4: Failed to get unread notifications: %v", err)
	}
	if len(unreadResponse.Notifications) != 4 {
		t.Errorf("Step 4: Expected 4 unread notifications, got %d", len(unreadResponse.Notifications))
	}

	// Step 5: Mark all remaining as read
	bulkResult, err := service.MarkAllAsRead(ctx, userID, tenantID, "")
	if err != nil {
		t.Fatalf("Step 5: Failed to mark all as read: %v", err)
	}
	if bulkResult.Successful != 4 {
		t.Errorf("Step 5: Expected 4 successful bulk operations, got %d", bulkResult.Successful)
	}

	// Step 6: Verify all are read
	finalResponse, err := service.GetInAppNotifications(ctx, getReq)
	if err != nil {
		t.Fatalf("Step 6: Failed to get final notifications: %v", err)
	}
	if len(finalResponse.Notifications) != 0 {
		t.Errorf("Step 6: Expected 0 unread notifications, got %d", len(finalResponse.Notifications))
	}

	// Step 7: Get notification stats
	stats, err := service.GetNotificationStats(ctx, userID, tenantID)
	if err != nil {
		t.Fatalf("Step 7: Failed to get notification stats: %v", err)
	}
	if stats.UnreadCount != 0 {
		t.Errorf("Step 7: Expected 0 unread notifications in stats, got %d", stats.UnreadCount)
	}
	if stats.TotalCount != 5 {
		t.Errorf("Step 7: Expected 5 total notifications in stats, got %d", stats.TotalCount)
	}

	// Step 8: Delete one notification
	err = service.DeleteNotification(ctx, notificationIDs[4], userID, tenantID)
	if err != nil {
		t.Fatalf("Step 8: Failed to delete notification: %v", err)
	}

	// Step 9: Verify deletion
	getReq.UnreadOnly = false
	finalGetResponse, err := service.GetInAppNotifications(ctx, getReq)
	if err != nil {
		t.Fatalf("Step 9: Failed to get notifications after deletion: %v", err)
	}
	if len(finalGetResponse.Notifications) != 4 {
		t.Errorf("Step 9: Expected 4 notifications after deletion, got %d", len(finalGetResponse.Notifications))
	}

	// Verify logging occurred throughout the test
	if len(logger.logs) == 0 {
		t.Error("Expected logging to occur during integration test")
	}
}