package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestSenderType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		st       SenderType
		expected bool
	}{
		{"user is valid", SenderTypeUser, true},
		{"system is valid", SenderTypeSystem, true},
		{"empty is invalid", SenderType(""), false},
		{"unknown is invalid", SenderType("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.st.IsValid())
		})
	}
}

func TestContentType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		ct       ContentType
		expected bool
	}{
		{"text is valid", ContentTypeText, true},
		{"html is valid", ContentTypeHTML, true},
		{"template is valid", ContentTypeTemplate, true},
		{"empty is invalid", ContentType(""), false},
		{"unknown is invalid", ContentType("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.ct.IsValid())
		})
	}
}

func TestNewMessage(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()

	t.Run("creates valid message", func(t *testing.T) {
		msg, err := NewMessage(conversationID, senderID, "Hello, World!", ContentTypeText)

		require.NoError(t, err)
		assert.NotEmpty(t, msg.ID)
		assert.Equal(t, conversationID, msg.ConversationID)
		assert.NotNil(t, msg.SenderID)
		assert.Equal(t, senderID, *msg.SenderID)
		assert.Equal(t, SenderTypeUser, msg.SenderType)
		assert.Equal(t, "Hello, World!", msg.Content)
		assert.Equal(t, ContentTypeText, msg.ContentType)
		assert.False(t, msg.IsDeleted)
		assert.Len(t, msg.Attachments, 0)
	})

	t.Run("fails with empty conversation ID", func(t *testing.T) {
		_, err := NewMessage(domain.ID{}, senderID, "Hello", ContentTypeText)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "conversation ID")
	})

	t.Run("fails with empty sender ID", func(t *testing.T) {
		_, err := NewMessage(conversationID, domain.ID{}, "Hello", ContentTypeText)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "sender ID")
	})

	t.Run("fails with empty content", func(t *testing.T) {
		_, err := NewMessage(conversationID, senderID, "", ContentTypeText)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "content")
	})

	t.Run("fails with invalid content type", func(t *testing.T) {
		_, err := NewMessage(conversationID, senderID, "Hello", ContentType("invalid"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "content type")
	})
}

func TestNewSystemMessage(t *testing.T) {
	conversationID := domain.NewID()

	t.Run("creates valid system message", func(t *testing.T) {
		msg, err := NewSystemMessage(conversationID, "System notification")

		require.NoError(t, err)
		assert.NotEmpty(t, msg.ID)
		assert.Equal(t, conversationID, msg.ConversationID)
		assert.Nil(t, msg.SenderID)
		assert.Equal(t, SenderTypeSystem, msg.SenderType)
		assert.Equal(t, "System notification", msg.Content)
		assert.Equal(t, ContentTypeText, msg.ContentType)
	})

	t.Run("fails with empty conversation ID", func(t *testing.T) {
		_, err := NewSystemMessage(domain.ID{}, "Hello")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "conversation ID")
	})

	t.Run("fails with empty content", func(t *testing.T) {
		_, err := NewSystemMessage(conversationID, "")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "content")
	})
}

func TestMessage_Validate(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()

	t.Run("valid user message passes validation", func(t *testing.T) {
		msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)
		assert.NoError(t, msg.Validate())
	})

	t.Run("valid system message passes validation", func(t *testing.T) {
		msg, _ := NewSystemMessage(conversationID, "System message")
		assert.NoError(t, msg.Validate())
	})

	t.Run("user message without sender fails validation", func(t *testing.T) {
		msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)
		msg.SenderID = nil
		assert.Error(t, msg.Validate())
	})

	t.Run("empty content fails validation", func(t *testing.T) {
		msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)
		msg.Content = ""
		assert.Error(t, msg.Validate())
	})
}

func TestMessage_AddAttachment(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()
	msg, _ := NewMessage(conversationID, senderID, "Check this file", ContentTypeText)

	t.Run("adds valid attachment", func(t *testing.T) {
		attachment := Attachment{
			ID:          "file-123",
			Filename:    "document.pdf",
			URL:         "https://storage.example.com/document.pdf",
			Size:        1024,
			ContentType: "application/pdf",
		}

		err := msg.AddAttachment(attachment)

		require.NoError(t, err)
		assert.Len(t, msg.Attachments, 1)
		assert.True(t, msg.HasAttachments())
	})

	t.Run("fails with empty ID", func(t *testing.T) {
		attachment := Attachment{
			Filename: "document.pdf",
			URL:      "https://storage.example.com/document.pdf",
		}

		err := msg.AddAttachment(attachment)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ID")
	})

	t.Run("fails with empty filename", func(t *testing.T) {
		attachment := Attachment{
			ID:  "file-456",
			URL: "https://storage.example.com/document.pdf",
		}

		err := msg.AddAttachment(attachment)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "filename")
	})

	t.Run("fails with empty URL", func(t *testing.T) {
		attachment := Attachment{
			ID:       "file-789",
			Filename: "document.pdf",
		}

		err := msg.AddAttachment(attachment)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "URL")
	})
}

func TestMessage_RemoveAttachment(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()
	msg, _ := NewMessage(conversationID, senderID, "Check this file", ContentTypeText)

	attachment := Attachment{
		ID:          "file-123",
		Filename:    "document.pdf",
		URL:         "https://storage.example.com/document.pdf",
		Size:        1024,
		ContentType: "application/pdf",
	}
	msg.AddAttachment(attachment)

	t.Run("removes existing attachment", func(t *testing.T) {
		removed := msg.RemoveAttachment("file-123")
		assert.True(t, removed)
		assert.Len(t, msg.Attachments, 0)
		assert.False(t, msg.HasAttachments())
	})

	t.Run("returns false for non-existent attachment", func(t *testing.T) {
		removed := msg.RemoveAttachment("non-existent")
		assert.False(t, removed)
	})
}

func TestMessage_Delete(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()
	msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)

	t.Run("deletes message", func(t *testing.T) {
		msg.Delete()

		assert.True(t, msg.IsDeleted)
		assert.NotNil(t, msg.DeletedAt)
		assert.Len(t, msg.GetEvents(), 1)
	})

	t.Run("deleting already deleted is no-op", func(t *testing.T) {
		msg.ClearEvents()
		msg.Delete()

		assert.Len(t, msg.GetEvents(), 0)
	})
}

func TestMessage_Restore(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()
	msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)
	msg.Delete()

	t.Run("restores deleted message", func(t *testing.T) {
		msg.Restore()

		assert.False(t, msg.IsDeleted)
		assert.Nil(t, msg.DeletedAt)
	})
}

func TestMessage_MessageTypeChecks(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()

	t.Run("user message returns correct type checks", func(t *testing.T) {
		msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)
		assert.True(t, msg.IsUserMessage())
		assert.False(t, msg.IsSystemMessage())
	})

	t.Run("system message returns correct type checks", func(t *testing.T) {
		msg, _ := NewSystemMessage(conversationID, "System message")
		assert.False(t, msg.IsUserMessage())
		assert.True(t, msg.IsSystemMessage())
	})
}

func TestMessage_Metadata(t *testing.T) {
	conversationID := domain.NewID()
	senderID := domain.NewID()
	msg, _ := NewMessage(conversationID, senderID, "Hello", ContentTypeText)

	t.Run("sets metadata", func(t *testing.T) {
		msg.SetMetadata("key1", "value1")
		msg.SetMetadata("key2", 42)

		val1, ok1 := msg.GetMetadata("key1")
		assert.True(t, ok1)
		assert.Equal(t, "value1", val1)

		val2, ok2 := msg.GetMetadata("key2")
		assert.True(t, ok2)
		assert.Equal(t, 42, val2)
	})

	t.Run("returns false for non-existent key", func(t *testing.T) {
		_, ok := msg.GetMetadata("non-existent")
		assert.False(t, ok)
	})
}

func TestPagination(t *testing.T) {
	t.Run("default values", func(t *testing.T) {
		p := NewPagination()
		assert.Equal(t, 1, p.Page)
		assert.Equal(t, 50, p.Limit)
	})

	t.Run("calculates offset correctly", func(t *testing.T) {
		p := Pagination{Page: 1, Limit: 20}
		assert.Equal(t, 0, p.Offset())

		p = Pagination{Page: 2, Limit: 20}
		assert.Equal(t, 20, p.Offset())

		p = Pagination{Page: 3, Limit: 50}
		assert.Equal(t, 100, p.Offset())
	})

	t.Run("handles zero page", func(t *testing.T) {
		p := Pagination{Page: 0, Limit: 20}
		assert.Equal(t, 0, p.Offset())
	})

	t.Run("handles negative page", func(t *testing.T) {
		p := Pagination{Page: -1, Limit: 20}
		assert.Equal(t, 0, p.Offset())
	})
}

func TestAttachments_Scan(t *testing.T) {
	t.Run("scans nil value", func(t *testing.T) {
		var a Attachments
		err := a.Scan(nil)
		require.NoError(t, err)
		assert.Len(t, a, 0)
	})

	t.Run("scans JSON bytes", func(t *testing.T) {
		var a Attachments
		jsonData := []byte(`[{"id":"1","filename":"test.pdf","url":"http://example.com","size":100,"content_type":"application/pdf"}]`)
		err := a.Scan(jsonData)
		require.NoError(t, err)
		assert.Len(t, a, 1)
		assert.Equal(t, "1", a[0].ID)
	})

	t.Run("scans JSON string", func(t *testing.T) {
		var a Attachments
		jsonStr := `[{"id":"1","filename":"test.pdf","url":"http://example.com","size":100,"content_type":"application/pdf"}]`
		err := a.Scan(jsonStr)
		require.NoError(t, err)
		assert.Len(t, a, 1)
	})
}

func TestAttachments_Value(t *testing.T) {
	t.Run("returns empty array for nil", func(t *testing.T) {
		var a Attachments
		val, err := a.Value()
		require.NoError(t, err)
		assert.Equal(t, "[]", val)
	})

	t.Run("returns JSON for attachments", func(t *testing.T) {
		a := Attachments{
			{ID: "1", Filename: "test.pdf", URL: "http://example.com", Size: 100, ContentType: "application/pdf"},
		}
		val, err := a.Value()
		require.NoError(t, err)
		assert.NotEmpty(t, val)
	})
}
