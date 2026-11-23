package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	
	"maagi/internal/shared/domain"
)

func TestNewUserCommunication(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()
	
	comm := NewUserCommunication(
		userID, tenantID,
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Welcome", "Welcome to our platform",
	)
	
	assert.Equal(t, userID, comm.UserID)
	assert.Equal(t, tenantID, comm.TenantID)
	assert.Equal(t, CommunicationTypeWelcome, comm.Type)
	assert.Equal(t, ChannelEmail, comm.Channel)
	assert.Equal(t, DirectionOutbound, comm.Direction)
	assert.Equal(t, MessageStatusDraft, comm.Status)
	assert.Equal(t, "user@example.com", comm.ToAddress)
	assert.Equal(t, "Welcome", comm.Subject)
	assert.Equal(t, "Welcome to our platform", comm.Content)
	assert.Equal(t, PriorityNormal, comm.Priority)
	assert.Equal(t, 0, comm.RetryCount)
	assert.Equal(t, 3, comm.MaxRetries)
}

func TestUserCommunication_StatusTransitions(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	// Test valid transition: draft -> pending
	err := comm.MarkAsPending()
	require.NoError(t, err)
	assert.Equal(t, MessageStatusPending, comm.Status)
	
	// Test invalid transition: pending -> draft (should fail)
	err = comm.MarkAsPending()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_status_transition")
	
	// Test valid transition: pending -> sending
	err = comm.MarkAsSending()
	require.NoError(t, err)
	assert.Equal(t, MessageStatusSending, comm.Status)
	
	// Test valid transition: sending -> sent
	err = comm.MarkAsSent("external-123")
	require.NoError(t, err)
	assert.Equal(t, MessageStatusSent, comm.Status)
	assert.Equal(t, "external-123", comm.ExternalID)
	assert.NotNil(t, comm.SentAt)
	
	// Test valid transition: sent -> delivered
	err = comm.MarkAsDelivered()
	require.NoError(t, err)
	assert.Equal(t, MessageStatusDelivered, comm.Status)
	assert.NotNil(t, comm.DeliveredAt)
	
	// Test valid transition: delivered -> read
	err = comm.MarkAsRead()
	require.NoError(t, err)
	assert.Equal(t, MessageStatusRead, comm.Status)
	assert.NotNil(t, comm.ReadAt)
	
	// Test valid transition: read -> clicked
	err = comm.MarkAsClicked()
	require.NoError(t, err)
	assert.Equal(t, MessageStatusClicked, comm.Status)
	assert.NotNil(t, comm.ClickedAt)
}

func TestUserCommunication_MarkAsBounced(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	err := comm.MarkAsBounced("Invalid email address")
	require.NoError(t, err)
	assert.Equal(t, MessageStatusBounced, comm.Status)
	assert.Equal(t, "Invalid email address", comm.FailureReason)
	assert.NotNil(t, comm.BouncedAt)
}

func TestUserCommunication_MarkAsFailed(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	err := comm.MarkAsFailed("Connection timeout")
	require.NoError(t, err)
	assert.Equal(t, MessageStatusFailed, comm.Status)
	assert.Equal(t, "Connection timeout", comm.FailureReason)
}

func TestUserCommunication_ScheduleRetry(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	// Mark as failed first
	err := comm.MarkAsFailed("Connection error")
	require.NoError(t, err)
	
	// Schedule retry
	err = comm.ScheduleRetry(5 * time.Minute)
	require.NoError(t, err)
	assert.Equal(t, MessageStatusPending, comm.Status)
	assert.Equal(t, 1, comm.RetryCount)
	assert.NotNil(t, comm.NextRetryAt)
	assert.True(t, comm.NextRetryAt.After(time.Now().UTC()))
}

func TestUserCommunication_ScheduleRetry_MaxRetriesExceeded(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	// Set retry count to max
	comm.RetryCount = comm.MaxRetries
	err := comm.MarkAsFailed("Connection error")
	require.NoError(t, err)
	
	// Try to schedule retry - should fail
	err = comm.ScheduleRetry(5 * time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "maximum retry attempts exceeded")
}

func TestUserCommunication_AddAttachment(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	comm.AddAttachment("test.pdf", "application/pdf", "https://example.com/test.pdf", "/storage/test.pdf", 1024)
	
	assert.Len(t, comm.Attachments, 1)
	attachment := comm.Attachments[0]
	assert.Equal(t, "test.pdf", attachment.FileName)
	assert.Equal(t, "application/pdf", attachment.ContentType)
	assert.Equal(t, "https://example.com/test.pdf", attachment.URL)
	assert.Equal(t, "/storage/test.pdf", attachment.StoragePath)
	assert.Equal(t, int64(1024), attachment.Size)
	assert.NotEmpty(t, attachment.ID)
}

func TestUserCommunication_RemoveAttachment(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	comm.AddAttachment("test.pdf", "application/pdf", "https://example.com/test.pdf", "/storage/test.pdf", 1024)
	attachmentID := comm.Attachments[0].ID
	
	err := comm.RemoveAttachment(attachmentID)
	require.NoError(t, err)
	assert.Len(t, comm.Attachments, 0)
	
	// Try to remove non-existent attachment
	err = comm.RemoveAttachment("non-existent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "attachment not found")
}

func TestUserCommunication_AddTag(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	comm.AddTag("urgent")
	comm.AddTag("important")
	comm.AddTag("urgent") // Duplicate - should not be added
	
	assert.Len(t, comm.Tags, 2)
	assert.Contains(t, comm.Tags, "urgent")
	assert.Contains(t, comm.Tags, "important")
}

func TestUserCommunication_RemoveTag(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	comm.AddTag("urgent")
	comm.RemoveTag("urgent")
	
	assert.NotContains(t, comm.Tags, "urgent")
}

func TestUserCommunication_SetRelatedEntities(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	propertyID := domain.NewID()
	leaseID := domain.NewID()
	workOrderID := domain.NewID()
	invoiceID := domain.NewID()
	
	comm.SetRelatedProperty(propertyID)
	comm.SetRelatedLease(leaseID)
	comm.SetRelatedWorkOrder(workOrderID)
	comm.SetRelatedInvoice(invoiceID)
	
	assert.Equal(t, &propertyID, comm.PropertyID)
	assert.Equal(t, &leaseID, comm.LeaseID)
	assert.Equal(t, &workOrderID, comm.WorkOrderID)
	assert.Equal(t, &invoiceID, comm.InvoiceID)
}

func TestUserCommunication_SetTemplate(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	variables := map[string]interface{}{
		"name": "John Doe",
		"amount": 1000,
	}
	
	comm.SetTemplate("welcome_template", variables)
	
	assert.Equal(t, "welcome_template", comm.Template)
	assert.Equal(t, variables, comm.Variables)
}

func TestUserCommunication_StatusCheckers(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	// Initial state
	assert.False(t, comm.IsDelivered())
	assert.False(t, comm.IsRead())
	assert.False(t, comm.IsClicked())
	assert.False(t, comm.IsFailed())
	assert.False(t, comm.CanRetry())
	
	// Mark as delivered
	comm.Status = MessageStatusDelivered
	assert.True(t, comm.IsDelivered())
	assert.False(t, comm.IsRead())
	
	// Mark as read
	comm.Status = MessageStatusRead
	assert.True(t, comm.IsDelivered())
	assert.True(t, comm.IsRead())
	assert.False(t, comm.IsClicked())
	
	// Mark as clicked
	comm.Status = MessageStatusClicked
	assert.True(t, comm.IsDelivered())
	assert.True(t, comm.IsRead())
	assert.True(t, comm.IsClicked())
	
	// Mark as failed
	comm.Status = MessageStatusFailed
	assert.False(t, comm.IsDelivered())
	assert.False(t, comm.IsRead())
	assert.False(t, comm.IsClicked())
	assert.True(t, comm.IsFailed())
	assert.True(t, comm.CanRetry()) // Can retry if under max retries
	
	// Exceed max retries
	comm.RetryCount = comm.MaxRetries
	assert.False(t, comm.CanRetry())
}

func TestUserCommunication_GetDeliveryMetrics(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	// Set timestamps
	now := time.Now().UTC()
	sentAt := now
	deliveredAt := now.Add(30 * time.Second)
	readAt := now.Add(2 * time.Minute)
	clickedAt := now.Add(5 * time.Minute)
	
	comm.SentAt = &sentAt
	comm.DeliveredAt = &deliveredAt
	comm.ReadAt = &readAt
	comm.ClickedAt = &clickedAt
	comm.Status = MessageStatusClicked
	
	metrics := comm.GetDeliveryMetrics()
	
	assert.Equal(t, &sentAt, metrics["sent_at"])
	assert.Equal(t, float64(30), metrics["delivery_time_seconds"])
	assert.Equal(t, float64(90), metrics["read_time_seconds"]) // 2 min - 30 sec
	assert.Equal(t, float64(180), metrics["click_time_seconds"]) // 5 min - 2 min
	assert.Equal(t, 0, metrics["retry_count"])
	assert.Equal(t, "clicked", metrics["status"])
}

func TestUserCommunication_SetPriority(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	comm.SetPriority(PriorityHigh)
	assert.Equal(t, PriorityHigh, comm.Priority)
}

func TestUserCommunication_SetThreadAndParent(t *testing.T) {
	comm := NewUserCommunication(
		domain.NewID(), domain.NewID(),
		CommunicationTypeWelcome,
		ChannelEmail,
		DirectionOutbound,
		"user@example.com",
		"Test", "Test content",
	)
	
	threadID := "thread-123"
	parentID := domain.NewID()
	
	comm.SetThreadID(threadID)
	comm.SetParent(parentID)
	
	assert.Equal(t, threadID, comm.ThreadID)
	assert.Equal(t, &parentID, comm.ParentID)
}