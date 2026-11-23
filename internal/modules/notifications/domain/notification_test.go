package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestNewNotification(t *testing.T) {
	recipientID := domain.NewID()
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	tests := []struct {
		name         string
		notifType    NotificationType
		channel      NotificationChannel
		title        string
		message      string
		recipientID  domain.ID
		tenantID     domain.ID
		createdBy    domain.ID
		wantErr      bool
		errField     string
	}{
		{
			name:        "Valid notification",
			notifType:   NotificationTypeInfo,
			channel:     NotificationChannelEmail,
			title:       "Test Notification",
			message:     "This is a test message",
			recipientID: recipientID,
			tenantID:    tenantID,
			createdBy:   createdBy,
			wantErr:     false,
		},
		{
			name:        "Empty type",
			notifType:   "",
			channel:     NotificationChannelEmail,
			title:       "Test Notification",
			message:     "This is a test message",
			recipientID: recipientID,
			tenantID:    tenantID,
			createdBy:   createdBy,
			wantErr:     true,
			errField:    "type",
		},
		{
			name:        "Empty channel",
			notifType:   NotificationTypeInfo,
			channel:     "",
			title:       "Test Notification",
			message:     "This is a test message",
			recipientID: recipientID,
			tenantID:    tenantID,
			createdBy:   createdBy,
			wantErr:     true,
			errField:    "channel",
		},
		{
			name:        "Empty title",
			notifType:   NotificationTypeInfo,
			channel:     NotificationChannelEmail,
			title:       "",
			message:     "This is a test message",
			recipientID: recipientID,
			tenantID:    tenantID,
			createdBy:   createdBy,
			wantErr:     true,
			errField:    "title",
		},
		{
			name:        "Empty message",
			notifType:   NotificationTypeInfo,
			channel:     NotificationChannelEmail,
			title:       "Test Notification",
			message:     "",
			recipientID: recipientID,
			tenantID:    tenantID,
			createdBy:   createdBy,
			wantErr:     true,
			errField:    "message",
		},
		{
			name:        "Empty recipient ID",
			notifType:   NotificationTypeInfo,
			channel:     NotificationChannelEmail,
			title:       "Test Notification",
			message:     "This is a test message",
			recipientID: domain.ID{},
			tenantID:    tenantID,
			createdBy:   createdBy,
			wantErr:     true,
			errField:    "recipient_id",
		},
		{
			name:        "Empty tenant ID",
			notifType:   NotificationTypeInfo,
			channel:     NotificationChannelEmail,
			title:       "Test Notification",
			message:     "This is a test message",
			recipientID: recipientID,
			tenantID:    domain.ID{},
			createdBy:   createdBy,
			wantErr:     true,
			errField:    "tenant_id",
		},
		{
			name:        "Empty created by",
			notifType:   NotificationTypeInfo,
			channel:     NotificationChannelEmail,
			title:       "Test Notification",
			message:     "This is a test message",
			recipientID: recipientID,
			tenantID:    tenantID,
			createdBy:   domain.ID{},
			wantErr:     true,
			errField:    "created_by",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notification, err := NewNotification(
				tt.notifType,
				tt.channel,
				tt.title,
				tt.message,
				tt.recipientID,
				tt.tenantID,
				tt.createdBy,
			)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewNotification() expected error but got none")
					return
				}
				
				if validationErr, ok := err.(*domain.ValidationError); ok {
					if validationErr.Field != tt.errField {
						t.Errorf("NewNotification() error field = %v, want %v", validationErr.Field, tt.errField)
					}
				} else {
					t.Errorf("NewNotification() expected ValidationError, got %T", err)
				}
				return
			}

			if err != nil {
				t.Errorf("NewNotification() unexpected error = %v", err)
				return
			}

			// Verify default values
			if notification.Type != tt.notifType {
				t.Errorf("Notification.Type = %v, want %v", notification.Type, tt.notifType)
			}
			if notification.Channel != tt.channel {
				t.Errorf("Notification.Channel = %v, want %v", notification.Channel, tt.channel)
			}
			if notification.Title != tt.title {
				t.Errorf("Notification.Title = %v, want %v", notification.Title, tt.title)
			}
			if notification.Message != tt.message {
				t.Errorf("Notification.Message = %v, want %v", notification.Message, tt.message)
			}
			if notification.RecipientID != tt.recipientID {
				t.Errorf("Notification.RecipientID = %v, want %v", notification.RecipientID, tt.recipientID)
			}
			if notification.TenantID != tt.tenantID {
				t.Errorf("Notification.TenantID = %v, want %v", notification.TenantID, tt.tenantID)
			}
			if notification.CreatedBy != tt.createdBy {
				t.Errorf("Notification.CreatedBy = %v, want %v", notification.CreatedBy, tt.createdBy)
			}

			// Check default values
			if notification.Priority != NotificationPriorityMedium {
				t.Errorf("Notification.Priority = %v, want %v", notification.Priority, NotificationPriorityMedium)
			}
			if notification.Status != NotificationStatusPending {
				t.Errorf("Notification.Status = %v, want %v", notification.Status, NotificationStatusPending)
			}
			if notification.Attempts != 0 {
				t.Errorf("Notification.Attempts = %v, want %v", notification.Attempts, 0)
			}
			if notification.MaxAttempts != 3 {
				t.Errorf("Notification.MaxAttempts = %v, want %v", notification.MaxAttempts, 3)
			}
		})
	}
}

func TestNotification_SetPriority(t *testing.T) {
	notification := createTestNotification(t)

	err := notification.SetPriority(NotificationPriorityHigh)
	if err != nil {
		t.Errorf("SetPriority() unexpected error = %v", err)
		return
	}

	if notification.Priority != NotificationPriorityHigh {
		t.Errorf("Notification.Priority = %v, want %v", notification.Priority, NotificationPriorityHigh)
	}
}

func TestNotification_SetRecipientContact(t *testing.T) {
	notification := createTestNotification(t)

	email := "test@example.com"
	phone := "+221771234567"

	err := notification.SetRecipientContact(email, phone)
	if err != nil {
		t.Errorf("SetRecipientContact() unexpected error = %v", err)
		return
	}

	if notification.RecipientEmail == nil || *notification.RecipientEmail != email {
		t.Errorf("Notification.RecipientEmail = %v, want %v", notification.RecipientEmail, email)
	}
	if notification.RecipientPhone == nil || *notification.RecipientPhone != phone {
		t.Errorf("Notification.RecipientPhone = %v, want %v", notification.RecipientPhone, phone)
	}
}

func TestNotification_SetContext(t *testing.T) {
	notification := createTestNotification(t)
	contextID := domain.NewID()

	err := notification.SetContext("property", contextID)
	if err != nil {
		t.Errorf("SetContext() unexpected error = %v", err)
		return
	}

	if notification.ContextType == nil || *notification.ContextType != "property" {
		t.Errorf("Notification.ContextType = %v, want %v", notification.ContextType, "property")
	}
	if notification.ContextID == nil || *notification.ContextID != contextID {
		t.Errorf("Notification.ContextID = %v, want %v", notification.ContextID, contextID)
	}
}

func TestNotification_SetExpiration(t *testing.T) {
	notification := createTestNotification(t)
	expiresAt := time.Now().Add(24 * time.Hour)

	err := notification.SetExpiration(expiresAt)
	if err != nil {
		t.Errorf("SetExpiration() unexpected error = %v", err)
		return
	}

	if notification.ExpiresAt == nil || !notification.ExpiresAt.Equal(expiresAt) {
		t.Errorf("Notification.ExpiresAt = %v, want %v", notification.ExpiresAt, expiresAt)
	}
}

func TestNotification_MarkAsDelivered(t *testing.T) {
	notification := createTestNotification(t)
	externalID := "ext-123"
	providerResponse := "success"

	before := time.Now()
	err := notification.MarkAsDelivered(externalID, providerResponse)
	after := time.Now()

	if err != nil {
		t.Errorf("MarkAsDelivered() unexpected error = %v", err)
		return
	}

	if notification.Status != NotificationStatusDelivered {
		t.Errorf("Notification.Status = %v, want %v", notification.Status, NotificationStatusDelivered)
	}

	if notification.DeliveredAt == nil {
		t.Errorf("Notification.DeliveredAt should not be nil")
	} else if notification.DeliveredAt.Before(before) || notification.DeliveredAt.After(after) {
		t.Errorf("Notification.DeliveredAt = %v, want between %v and %v", 
			notification.DeliveredAt, before, after)
	}

	if notification.ExternalID == nil || *notification.ExternalID != externalID {
		t.Errorf("Notification.ExternalID = %v, want %v", notification.ExternalID, externalID)
	}

	if notification.ProviderResponse == nil || *notification.ProviderResponse != providerResponse {
		t.Errorf("Notification.ProviderResponse = %v, want %v", notification.ProviderResponse, providerResponse)
	}
}

func TestNotification_MarkAsRead(t *testing.T) {
	notification := createTestNotification(t)

	// Can't mark as read without being delivered first
	err := notification.MarkAsRead()
	if err == nil {
		t.Errorf("MarkAsRead() expected error for undelivered notification")
		return
	}

	// First mark as delivered
	err = notification.MarkAsDelivered("", "")
	if err != nil {
		t.Errorf("MarkAsDelivered() unexpected error = %v", err)
		return
	}

	// Now mark as read
	before := time.Now()
	err = notification.MarkAsRead()
	after := time.Now()

	if err != nil {
		t.Errorf("MarkAsRead() unexpected error = %v", err)
		return
	}

	if notification.Status != NotificationStatusRead {
		t.Errorf("Notification.Status = %v, want %v", notification.Status, NotificationStatusRead)
	}

	if notification.ReadAt == nil {
		t.Errorf("Notification.ReadAt should not be nil")
	} else if notification.ReadAt.Before(before) || notification.ReadAt.After(after) {
		t.Errorf("Notification.ReadAt = %v, want between %v and %v", 
			notification.ReadAt, before, after)
	}
}

func TestNotification_MarkAsFailed(t *testing.T) {
	notification := createTestNotification(t)
	errorMsg := "Delivery failed"

	err := notification.MarkAsFailed(errorMsg)
	if err != nil {
		t.Errorf("MarkAsFailed() unexpected error = %v", err)
		return
	}

	if notification.Attempts != 1 {
		t.Errorf("Notification.Attempts = %v, want %v", notification.Attempts, 1)
	}

	if notification.LastError == nil || *notification.LastError != errorMsg {
		t.Errorf("Notification.LastError = %v, want %v", notification.LastError, errorMsg)
	}

	// Should still be pending for retry since attempts < max attempts
	if notification.Status != NotificationStatusPending {
		t.Errorf("Notification.Status = %v, want %v", notification.Status, NotificationStatusPending)
	}

	if notification.NextRetryAt == nil {
		t.Errorf("Notification.NextRetryAt should not be nil for pending retry")
	}

	// Test exceeding max attempts
	notification.Attempts = 3 // Set to max
	err = notification.MarkAsFailed("Final failure")
	if err != nil {
		t.Errorf("MarkAsFailed() unexpected error = %v", err)
		return
	}

	if notification.Status != NotificationStatusFailed {
		t.Errorf("Notification.Status = %v, want %v after max attempts", notification.Status, NotificationStatusFailed)
	}
}

func TestNotification_Cancel(t *testing.T) {
	notification := createTestNotification(t)
	reason := "User requested cancellation"

	err := notification.Cancel(reason)
	if err != nil {
		t.Errorf("Cancel() unexpected error = %v", err)
		return
	}

	if notification.Status != NotificationStatusCancelled {
		t.Errorf("Notification.Status = %v, want %v", notification.Status, NotificationStatusCancelled)
	}

	if notification.LastError == nil || *notification.LastError != reason {
		t.Errorf("Notification.LastError = %v, want %v", notification.LastError, reason)
	}

	// Test cancelling delivered notification (should fail)
	deliveredNotification := createTestNotification(t)
	_ = deliveredNotification.MarkAsDelivered("", "")

	err = deliveredNotification.Cancel("Too late")
	if err == nil {
		t.Errorf("Cancel() expected error for delivered notification")
	}
}

func TestNotification_IsExpired(t *testing.T) {
	notification := createTestNotification(t)

	// No expiration set
	if notification.IsExpired() {
		t.Errorf("IsExpired() = true for notification without expiration")
	}

	// Set future expiration
	futureTime := time.Now().Add(1 * time.Hour)
	notification.ExpiresAt = &futureTime
	if notification.IsExpired() {
		t.Errorf("IsExpired() = true for future expiration")
	}

	// Set past expiration
	pastTime := time.Now().Add(-1 * time.Hour)
	notification.ExpiresAt = &pastTime
	if !notification.IsExpired() {
		t.Errorf("IsExpired() = false for past expiration")
	}
}

func TestNotification_ShouldRetry(t *testing.T) {
	notification := createTestNotification(t)

	// Pending with no attempts should retry
	if !notification.ShouldRetry() {
		t.Errorf("ShouldRetry() = false for pending notification with no attempts")
	}

	// Delivered notification should not retry
	_ = notification.MarkAsDelivered("", "")
	if notification.ShouldRetry() {
		t.Errorf("ShouldRetry() = true for delivered notification")
	}

	// Failed notification at max attempts should not retry
	failedNotification := createTestNotification(t)
	failedNotification.Attempts = 3
	failedNotification.Status = NotificationStatusFailed
	if failedNotification.ShouldRetry() {
		t.Errorf("ShouldRetry() = true for failed notification at max attempts")
	}

	// Pending notification with future retry time should not retry yet
	pendingNotification := createTestNotification(t)
	futureTime := time.Now().Add(5 * time.Minute)
	pendingNotification.NextRetryAt = &futureTime
	if pendingNotification.ShouldRetry() {
		t.Errorf("ShouldRetry() = true for notification with future retry time")
	}

	// Pending notification with past retry time should retry
	pastTime := time.Now().Add(-5 * time.Minute)
	pendingNotification.NextRetryAt = &pastTime
	if !pendingNotification.ShouldRetry() {
		t.Errorf("ShouldRetry() = false for notification with past retry time")
	}
}

func TestNotification_IsDelivered(t *testing.T) {
	notification := createTestNotification(t)

	if notification.IsDelivered() {
		t.Errorf("IsDelivered() = true for pending notification")
	}

	_ = notification.MarkAsDelivered("", "")
	if !notification.IsDelivered() {
		t.Errorf("IsDelivered() = false for delivered notification")
	}

	_ = notification.MarkAsRead()
	if !notification.IsDelivered() {
		t.Errorf("IsDelivered() = false for read notification")
	}
}

func TestNotification_IsRead(t *testing.T) {
	notification := createTestNotification(t)

	if notification.IsRead() {
		t.Errorf("IsRead() = true for undelivered notification")
	}

	_ = notification.MarkAsDelivered("", "")
	if notification.IsRead() {
		t.Errorf("IsRead() = true for delivered but unread notification")
	}

	_ = notification.MarkAsRead()
	if !notification.IsRead() {
		t.Errorf("IsRead() = false for read notification")
	}
}

func TestNotification_GetAge(t *testing.T) {
	notification := createTestNotification(t)

	age := notification.GetAge()
	if age < 0 || age > 1*time.Second {
		t.Errorf("GetAge() = %v, expected small positive duration", age)
	}
}

// Helper function to create a test notification
func createTestNotification(t *testing.T) *Notification {
	notification, err := NewNotification(
		NotificationTypeInfo,
		NotificationChannelEmail,
		"Test Notification",
		"This is a test message",
		domain.NewID(),
		domain.NewID(),
		domain.NewID(),
	)
	if err != nil {
		t.Fatalf("Failed to create test notification: %v", err)
	}
	return notification
}