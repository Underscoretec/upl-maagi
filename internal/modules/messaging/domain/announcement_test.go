package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestAnnouncementPriority_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		ap       AnnouncementPriority
		expected bool
	}{
		{"normal is valid", AnnouncementPriorityNormal, true},
		{"important is valid", AnnouncementPriorityImportant, true},
		{"urgent is valid", AnnouncementPriorityUrgent, true},
		{"empty is invalid", AnnouncementPriority(""), false},
		{"unknown is invalid", AnnouncementPriority("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.ap.IsValid())
		})
	}
}

func TestAnnouncementStatus_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		as       AnnouncementStatus
		expected bool
	}{
		{"draft is valid", AnnouncementStatusDraft, true},
		{"scheduled is valid", AnnouncementStatusScheduled, true},
		{"published is valid", AnnouncementStatusPublished, true},
		{"expired is valid", AnnouncementStatusExpired, true},
		{"cancelled is valid", AnnouncementStatusCancelled, true},
		{"empty is invalid", AnnouncementStatus(""), false},
		{"unknown is invalid", AnnouncementStatus("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.as.IsValid())
		})
	}
}

func TestDeliveryChannel_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		dc       DeliveryChannel
		expected bool
	}{
		{"in_app is valid", DeliveryChannelInApp, true},
		{"email is valid", DeliveryChannelEmail, true},
		{"sms is valid", DeliveryChannelSMS, true},
		{"empty is invalid", DeliveryChannel(""), false},
		{"unknown is invalid", DeliveryChannel("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.dc.IsValid())
		})
	}
}

func TestNewAnnouncement(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("creates valid announcement", func(t *testing.T) {
		ann, err := NewAnnouncement(tenantID, userID, "Important Notice", "Please read this carefully.", AnnouncementPriorityImportant)

		require.NoError(t, err)
		assert.NotEmpty(t, ann.ID)
		assert.Equal(t, tenantID, ann.TenantID)
		assert.Equal(t, userID, ann.CreatedBy)
		assert.Equal(t, "Important Notice", ann.Title)
		assert.Equal(t, "Please read this carefully.", ann.Content)
		assert.Equal(t, AnnouncementPriorityImportant, ann.Priority)
		assert.Equal(t, AnnouncementStatusDraft, ann.Status)
		assert.Equal(t, TargetAudienceAll, ann.TargetAudience.Type)
		assert.Equal(t, 1, ann.Version)
		assert.Len(t, ann.GetEvents(), 1)
	})

	t.Run("fails with empty tenant ID", func(t *testing.T) {
		_, err := NewAnnouncement(domain.ID{}, userID, "Title", "Content", AnnouncementPriorityNormal)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "tenant ID")
	})

	t.Run("fails with empty user ID", func(t *testing.T) {
		_, err := NewAnnouncement(tenantID, domain.ID{}, "Title", "Content", AnnouncementPriorityNormal)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "created by")
	})

	t.Run("fails with empty title", func(t *testing.T) {
		_, err := NewAnnouncement(tenantID, userID, "", "Content", AnnouncementPriorityNormal)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "title")
	})

	t.Run("fails with empty content", func(t *testing.T) {
		_, err := NewAnnouncement(tenantID, userID, "Title", "", AnnouncementPriorityNormal)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "content")
	})

	t.Run("fails with invalid priority", func(t *testing.T) {
		_, err := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriority("invalid"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "priority")
	})
}

func TestAnnouncement_Schedule(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("schedules draft announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		scheduledAt := time.Now().Add(24 * time.Hour)

		err := ann.Schedule(scheduledAt, userID)

		require.NoError(t, err)
		assert.Equal(t, AnnouncementStatusScheduled, ann.Status)
		assert.NotNil(t, ann.ScheduledAt)
	})

	t.Run("fails to schedule non-draft announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)
		scheduledAt := time.Now().Add(24 * time.Hour)

		err := ann.Schedule(scheduledAt, userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "draft")
	})

	t.Run("fails with past scheduled time", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		scheduledAt := time.Now().Add(-24 * time.Hour)

		err := ann.Schedule(scheduledAt, userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "future")
	})
}

func TestAnnouncement_Publish(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("publishes draft announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.ClearEvents()

		err := ann.Publish(userID)

		require.NoError(t, err)
		assert.Equal(t, AnnouncementStatusPublished, ann.Status)
		assert.NotNil(t, ann.PublishedAt)
		assert.Len(t, ann.GetEvents(), 1)
	})

	t.Run("publishes scheduled announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Schedule(time.Now().Add(24*time.Hour), userID)
		ann.ClearEvents()

		err := ann.Publish(userID)

		require.NoError(t, err)
		assert.Equal(t, AnnouncementStatusPublished, ann.Status)
	})

	t.Run("fails to publish already published", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)

		err := ann.Publish(userID)

		assert.Error(t, err)
	})
}

func TestAnnouncement_Cancel(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("cancels draft announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)

		err := ann.Cancel(userID)

		require.NoError(t, err)
		assert.Equal(t, AnnouncementStatusCancelled, ann.Status)
	})

	t.Run("cancels published announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)

		err := ann.Cancel(userID)

		require.NoError(t, err)
		assert.Equal(t, AnnouncementStatusCancelled, ann.Status)
	})

	t.Run("fails to cancel expired announcement", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)
		ann.Expire()

		err := ann.Cancel(userID)

		assert.Error(t, err)
	})
}

func TestAnnouncement_Expire(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
	ann.Publish(userID)

	ann.Expire()

	assert.Equal(t, AnnouncementStatusExpired, ann.Status)
}

func TestAnnouncement_SetExpiresAt(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)

	t.Run("sets expiration time", func(t *testing.T) {
		expiresAt := time.Now().Add(48 * time.Hour)
		err := ann.SetExpiresAt(expiresAt)

		require.NoError(t, err)
		assert.NotNil(t, ann.ExpiresAt)
		assert.Equal(t, expiresAt, *ann.ExpiresAt)
	})

	t.Run("fails when expires before published", func(t *testing.T) {
		ann.Publish(userID)
		expiresAt := ann.PublishedAt.Add(-24 * time.Hour)

		err := ann.SetExpiresAt(expiresAt)

		assert.Error(t, err)
	})
}

func TestAnnouncement_UpdateContent(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("updates draft content", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)

		err := ann.UpdateContent("New Title", "New Content", userID)

		require.NoError(t, err)
		assert.Equal(t, "New Title", ann.Title)
		assert.Equal(t, "New Content", ann.Content)
	})

	t.Run("fails to update published content", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)

		err := ann.UpdateContent("New Title", "New Content", userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "draft")
	})

	t.Run("fails with empty title", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)

		err := ann.UpdateContent("", "New Content", userID)

		assert.Error(t, err)
	})
}

func TestAnnouncement_SetDeliveryChannels(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)

	t.Run("sets valid channels", func(t *testing.T) {
		channels := []DeliveryChannel{DeliveryChannelInApp, DeliveryChannelEmail}
		err := ann.SetDeliveryChannels(channels)

		require.NoError(t, err)
		assert.Len(t, ann.DeliveryChannels, 2)
	})

	t.Run("fails with invalid channel", func(t *testing.T) {
		channels := []DeliveryChannel{DeliveryChannelInApp, DeliveryChannel("invalid")}
		err := ann.SetDeliveryChannels(channels)

		assert.Error(t, err)
	})
}

func TestAnnouncement_Metrics(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)

	assert.Equal(t, 0, ann.ViewCount)
	assert.Equal(t, 0, ann.AcknowledgmentCount)

	ann.IncrementViewCount()
	assert.Equal(t, 1, ann.ViewCount)

	ann.IncrementAcknowledgmentCount()
	assert.Equal(t, 1, ann.AcknowledgmentCount)
}

func TestAnnouncement_StatusChecks(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("draft checks", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		assert.True(t, ann.IsDraft())
		assert.False(t, ann.IsPublished())
		assert.False(t, ann.IsScheduled())
		assert.False(t, ann.IsExpired())
	})

	t.Run("published checks", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)
		assert.False(t, ann.IsDraft())
		assert.True(t, ann.IsPublished())
		assert.False(t, ann.IsScheduled())
		assert.False(t, ann.IsExpired())
	})

	t.Run("scheduled checks", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Schedule(time.Now().Add(24*time.Hour), userID)
		assert.False(t, ann.IsDraft())
		assert.False(t, ann.IsPublished())
		assert.True(t, ann.IsScheduled())
		assert.False(t, ann.IsExpired())
	})

	t.Run("IsExpired with ExpiresAt", func(t *testing.T) {
		ann, _ := NewAnnouncement(tenantID, userID, "Title", "Content", AnnouncementPriorityNormal)
		ann.Publish(userID)
		pastTime := time.Now().Add(-24 * time.Hour)
		ann.ExpiresAt = &pastTime

		assert.True(t, ann.IsExpired())
	})
}

func TestTargetAudience_Scan(t *testing.T) {
	t.Run("scans nil value", func(t *testing.T) {
		var ta TargetAudience
		err := ta.Scan(nil)
		require.NoError(t, err)
		assert.Equal(t, TargetAudienceAll, ta.Type)
	})

	t.Run("scans JSON bytes", func(t *testing.T) {
		var ta TargetAudience
		jsonData := []byte(`{"type":"all_renters","property_ids":["123"]}`)
		err := ta.Scan(jsonData)
		require.NoError(t, err)
		assert.Equal(t, TargetAudienceAllRenters, ta.Type)
		assert.Len(t, ta.PropertyIDs, 1)
	})
}

func TestDeliveryChannels_Scan(t *testing.T) {
	t.Run("scans nil value", func(t *testing.T) {
		var dc DeliveryChannels
		err := dc.Scan(nil)
		require.NoError(t, err)
		assert.Len(t, dc, 1)
		assert.Equal(t, DeliveryChannelInApp, dc[0])
	})

	t.Run("scans JSON bytes", func(t *testing.T) {
		var dc DeliveryChannels
		jsonData := []byte(`["email","sms"]`)
		err := dc.Scan(jsonData)
		require.NoError(t, err)
		assert.Len(t, dc, 2)
	})
}

func TestAnnouncementFilters(t *testing.T) {
	filters := NewAnnouncementFilters()

	assert.Equal(t, 1, filters.Page)
	assert.Equal(t, 20, filters.Limit)
	assert.Nil(t, filters.Status)
	assert.Nil(t, filters.Priority)
}
