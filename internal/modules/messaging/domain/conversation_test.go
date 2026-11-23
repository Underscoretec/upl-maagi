package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestConversationType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		ct       ConversationType
		expected bool
	}{
		{"direct is valid", ConversationTypeDirect, true},
		{"group is valid", ConversationTypeGroup, true},
		{"support is valid", ConversationTypeSupport, true},
		{"empty is invalid", ConversationType(""), false},
		{"unknown is invalid", ConversationType("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.ct.IsValid())
		})
	}
}

func TestConversationStatus_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		cs       ConversationStatus
		expected bool
	}{
		{"active is valid", ConversationStatusActive, true},
		{"archived is valid", ConversationStatusArchived, true},
		{"closed is valid", ConversationStatusClosed, true},
		{"empty is invalid", ConversationStatus(""), false},
		{"unknown is invalid", ConversationStatus("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.cs.IsValid())
		})
	}
}

func TestNewConversation(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("creates valid conversation", func(t *testing.T) {
		conv, err := NewConversation(tenantID, userID, "Test Subject", ConversationTypeDirect)

		require.NoError(t, err)
		assert.NotEmpty(t, conv.ID)
		assert.Equal(t, tenantID, conv.TenantID)
		assert.Equal(t, userID, conv.CreatedBy)
		assert.Equal(t, "Test Subject", conv.Subject)
		assert.Equal(t, ConversationTypeDirect, conv.Type)
		assert.Equal(t, ConversationStatusActive, conv.Status)
		assert.Equal(t, 0, conv.MessageCount)
		assert.Equal(t, 1, conv.Version)
		assert.Len(t, conv.GetEvents(), 1)
	})

	t.Run("fails with empty tenant ID", func(t *testing.T) {
		_, err := NewConversation(domain.ID{}, userID, "Test", ConversationTypeDirect)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "tenant ID")
	})

	t.Run("fails with empty user ID", func(t *testing.T) {
		_, err := NewConversation(tenantID, domain.ID{}, "Test", ConversationTypeDirect)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "created by")
	})

	t.Run("fails with invalid conversation type", func(t *testing.T) {
		_, err := NewConversation(tenantID, userID, "Test", ConversationType("invalid"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "conversation type")
	})

	t.Run("allows empty subject", func(t *testing.T) {
		conv, err := NewConversation(tenantID, userID, "", ConversationTypeGroup)
		require.NoError(t, err)
		assert.Empty(t, conv.Subject)
	})
}

func TestConversation_Validate(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("valid conversation passes validation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		assert.NoError(t, conv.Validate())
	})

	t.Run("invalid type fails validation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Type = ConversationType("invalid")
		assert.Error(t, conv.Validate())
	})

	t.Run("invalid status fails validation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Status = ConversationStatus("invalid")
		assert.Error(t, conv.Validate())
	})
}

func TestConversation_Archive(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("archives active conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.ClearEvents()

		err := conv.Archive(userID)

		require.NoError(t, err)
		assert.Equal(t, ConversationStatusArchived, conv.Status)
		assert.Equal(t, 2, conv.Version)
		assert.Len(t, conv.GetEvents(), 1)
	})

	t.Run("cannot archive closed conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Status = ConversationStatusClosed

		err := conv.Archive(userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "closed")
	})

	t.Run("archiving already archived is no-op", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Archive(userID)
		conv.ClearEvents()
		version := conv.Version

		err := conv.Archive(userID)

		require.NoError(t, err)
		assert.Equal(t, version, conv.Version) // Version unchanged
		assert.Len(t, conv.GetEvents(), 0)     // No new events
	})
}

func TestConversation_Unarchive(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("unarchives archived conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Archive(userID)
		conv.ClearEvents()

		err := conv.Unarchive(userID)

		require.NoError(t, err)
		assert.Equal(t, ConversationStatusActive, conv.Status)
	})

	t.Run("cannot unarchive non-archived conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

		err := conv.Unarchive(userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not archived")
	})
}

func TestConversation_Close(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("closes active conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

		err := conv.Close(userID)

		require.NoError(t, err)
		assert.Equal(t, ConversationStatusClosed, conv.Status)
	})

	t.Run("closing already closed is no-op", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Close(userID)
		version := conv.Version

		err := conv.Close(userID)

		require.NoError(t, err)
		assert.Equal(t, version, conv.Version)
	})
}

func TestConversation_Reopen(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("reopens closed conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Close(userID)

		err := conv.Reopen(userID)

		require.NoError(t, err)
		assert.Equal(t, ConversationStatusActive, conv.Status)
	})

	t.Run("cannot reopen non-closed conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

		err := conv.Reopen(userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not closed")
	})
}

func TestConversation_SetContext(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

	contextType := "maintenance_request"
	contextID := domain.NewID()

	conv.SetContext(contextType, contextID)

	assert.NotNil(t, conv.ContextType)
	assert.Equal(t, contextType, *conv.ContextType)
	assert.NotNil(t, conv.ContextID)
	assert.Equal(t, contextID, *conv.ContextID)
}

func TestConversation_SetPropertyContext(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

	propertyID := domain.NewID()

	conv.SetPropertyContext(propertyID)

	assert.NotNil(t, conv.PropertyID)
	assert.Equal(t, propertyID, *conv.PropertyID)
}

func TestConversation_UpdateMessageStats(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

	assert.Equal(t, 0, conv.MessageCount)
	assert.Nil(t, conv.LastMessageAt)

	conv.UpdateMessageStats(conv.CreatedAt)

	assert.Equal(t, 1, conv.MessageCount)
	assert.NotNil(t, conv.LastMessageAt)
}

func TestConversation_StatusChecks(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("IsActive returns true for active conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		assert.True(t, conv.IsActive())
		assert.False(t, conv.IsArchived())
		assert.False(t, conv.IsClosed())
	})

	t.Run("IsArchived returns true for archived conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Archive(userID)
		assert.False(t, conv.IsActive())
		assert.True(t, conv.IsArchived())
		assert.False(t, conv.IsClosed())
	})

	t.Run("IsClosed returns true for closed conversation", func(t *testing.T) {
		conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)
		conv.Close(userID)
		assert.False(t, conv.IsActive())
		assert.False(t, conv.IsArchived())
		assert.True(t, conv.IsClosed())
	})
}

func TestConversation_HasParticipant(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	participantID := domain.NewID()
	conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeDirect)

	t.Run("returns false when no participants", func(t *testing.T) {
		assert.False(t, conv.HasParticipant(participantID))
	})

	t.Run("returns true when participant exists", func(t *testing.T) {
		participant, _ := NewParticipant(conv.ID, participantID, ParticipantTypeStaff, ParticipantRoleMember)
		conv.Participants = append(conv.Participants, *participant)
		assert.True(t, conv.HasParticipant(participantID))
	})

	t.Run("returns false when participant has left", func(t *testing.T) {
		conv.Participants = nil
		participant, _ := NewParticipant(conv.ID, participantID, ParticipantTypeStaff, ParticipantRoleMember)
		participant.Leave()
		conv.Participants = append(conv.Participants, *participant)
		assert.False(t, conv.HasParticipant(participantID))
	})
}

func TestConversation_GetActiveParticipants(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	conv, _ := NewConversation(tenantID, userID, "Test", ConversationTypeGroup)

	p1, _ := NewParticipant(conv.ID, domain.NewID(), ParticipantTypeStaff, ParticipantRoleMember)
	p2, _ := NewParticipant(conv.ID, domain.NewID(), ParticipantTypeRenter, ParticipantRoleMember)
	p3, _ := NewParticipant(conv.ID, domain.NewID(), ParticipantTypeOwner, ParticipantRoleMember)
	p3.Leave()

	conv.Participants = []Participant{*p1, *p2, *p3}

	active := conv.GetActiveParticipants()

	assert.Len(t, active, 2)
}

func TestConversationFilters(t *testing.T) {
	filters := NewConversationFilters()

	assert.Equal(t, 1, filters.Page)
	assert.Equal(t, 20, filters.Limit)
	assert.Nil(t, filters.Status)
	assert.Nil(t, filters.Type)
}
