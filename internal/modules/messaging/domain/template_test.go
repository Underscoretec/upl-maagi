package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestTemplateCategory_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		tc       TemplateCategory
		expected bool
	}{
		{"welcome is valid", TemplateCategoryWelcome, true},
		{"payment_reminder is valid", TemplateCategoryPaymentReminder, true},
		{"maintenance is valid", TemplateCategoryMaintenance, true},
		{"lease is valid", TemplateCategoryLease, true},
		{"general is valid", TemplateCategoryGeneral, true},
		{"marketing is valid", TemplateCategoryMarketing, true},
		{"emergency is valid", TemplateCategoryEmergency, true},
		{"empty is invalid", TemplateCategory(""), false},
		{"unknown is invalid", TemplateCategory("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.tc.IsValid())
		})
	}
}

func TestTemplateContentType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		tct      TemplateContentType
		expected bool
	}{
		{"text is valid", TemplateContentTypeText, true},
		{"html is valid", TemplateContentTypeHTML, true},
		{"markdown is valid", TemplateContentTypeMarkdown, true},
		{"empty is invalid", TemplateContentType(""), false},
		{"unknown is invalid", TemplateContentType("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.tct.IsValid())
		})
	}
}

func TestNewTemplate(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("creates valid template", func(t *testing.T) {
		tpl, err := NewTemplate(tenantID, userID, "Welcome Message", TemplateCategoryWelcome, "Hello {{name}}, welcome to our platform!")

		require.NoError(t, err)
		assert.NotEmpty(t, tpl.ID)
		assert.Equal(t, tenantID, tpl.TenantID)
		assert.Equal(t, userID, tpl.CreatedBy)
		assert.Equal(t, "Welcome Message", tpl.Name)
		assert.Equal(t, "welcome-message", tpl.Slug)
		assert.Equal(t, TemplateCategoryWelcome, tpl.Category)
		assert.Equal(t, "Hello {{name}}, welcome to our platform!", tpl.Content)
		assert.True(t, tpl.IsActive)
		assert.False(t, tpl.IsSystem)
		assert.Equal(t, 0, tpl.UsageCount)
		assert.Equal(t, 1, tpl.Version)
		// Should have extracted one variable
		assert.Len(t, tpl.Variables, 1)
		assert.Equal(t, "name", tpl.Variables[0].Name)
	})

	t.Run("fails with empty tenant ID", func(t *testing.T) {
		_, err := NewTemplate(domain.ID{}, userID, "Name", TemplateCategoryGeneral, "Content")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "tenant ID")
	})

	t.Run("fails with empty user ID", func(t *testing.T) {
		_, err := NewTemplate(tenantID, domain.ID{}, "Name", TemplateCategoryGeneral, "Content")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "created by")
	})

	t.Run("fails with empty name", func(t *testing.T) {
		_, err := NewTemplate(tenantID, userID, "", TemplateCategoryGeneral, "Content")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "name")
	})

	t.Run("fails with invalid category", func(t *testing.T) {
		_, err := NewTemplate(tenantID, userID, "Name", TemplateCategory("invalid"), "Content")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "category")
	})

	t.Run("fails with empty content", func(t *testing.T) {
		_, err := NewTemplate(tenantID, userID, "Name", TemplateCategoryGeneral, "")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "content")
	})
}

func TestTemplate_GenerateSlug(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple name", "Welcome Message", "welcome-message"},
		{"with special chars", "Payment Reminder #1", "payment-reminder-1"},
		{"with multiple spaces", "Lease   Agreement", "lease-agreement"},
		{"already lowercase", "simple", "simple"},
		{"with numbers", "Template V2.0", "template-v20"},
		{"leading/trailing spaces", "  Trimmed  ", "trimmed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateSlug(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTemplate_ExtractVariables(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("extracts multiple variables", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{first_name}} {{last_name}}, your balance is {{amount}}")

		assert.Len(t, tpl.Variables, 3)

		varNames := make(map[string]bool)
		for _, v := range tpl.Variables {
			varNames[v.Name] = true
		}
		assert.True(t, varNames["first_name"])
		assert.True(t, varNames["last_name"])
		assert.True(t, varNames["amount"])
	})

	t.Run("handles duplicate variables", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}, your name is {{name}}")

		assert.Len(t, tpl.Variables, 1)
		assert.Equal(t, "name", tpl.Variables[0].Name)
	})

	t.Run("handles no variables", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello world")

		assert.Len(t, tpl.Variables, 0)
	})
}

func TestTemplate_UpdateContent(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("updates content and re-extracts variables", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}")
		tpl.ClearEvents()

		err := tpl.UpdateContent("Hello {{first_name}} {{last_name}}", userID)

		require.NoError(t, err)
		assert.Equal(t, "Hello {{first_name}} {{last_name}}", tpl.Content)
		assert.Len(t, tpl.Variables, 2)
		assert.Len(t, tpl.GetEvents(), 1)
	})

	t.Run("fails with empty content", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}")

		err := tpl.UpdateContent("", userID)

		assert.Error(t, err)
	})

	t.Run("fails for system template", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}")
		tpl.IsSystem = true

		err := tpl.UpdateContent("New content", userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "system")
	})
}

func TestTemplate_UpdateName(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("updates name and regenerates slug", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Old Name", TemplateCategoryGeneral, "Content")

		err := tpl.UpdateName("New Name", userID)

		require.NoError(t, err)
		assert.Equal(t, "New Name", tpl.Name)
		assert.Equal(t, "new-name", tpl.Slug)
	})

	t.Run("fails with empty name", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Old Name", TemplateCategoryGeneral, "Content")

		err := tpl.UpdateName("", userID)

		assert.Error(t, err)
	})

	t.Run("fails for system template", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Content")
		tpl.IsSystem = true

		err := tpl.UpdateName("New Name", userID)

		assert.Error(t, err)
	})
}

func TestTemplate_SetContentType(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Content")

	t.Run("sets valid content type", func(t *testing.T) {
		err := tpl.SetContentType(TemplateContentTypeHTML, userID)
		require.NoError(t, err)
		assert.Equal(t, TemplateContentTypeHTML, tpl.ContentType)
	})

	t.Run("fails with invalid content type", func(t *testing.T) {
		err := tpl.SetContentType(TemplateContentType("invalid"), userID)
		assert.Error(t, err)
	})
}

func TestTemplate_Variables(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}")

	t.Run("adds new variable", func(t *testing.T) {
		tpl.AddVariable(TemplateVariable{
			Name:        "email",
			Description: "User email address",
			Required:    true,
		})

		assert.Len(t, tpl.Variables, 2)
	})

	t.Run("updates existing variable", func(t *testing.T) {
		tpl.AddVariable(TemplateVariable{
			Name:        "name",
			Description: "Updated description",
			Required:    false,
			Default:     "Guest",
		})

		// Should still have 2 variables
		assert.Len(t, tpl.Variables, 2)

		// Find and verify the name variable
		for _, v := range tpl.Variables {
			if v.Name == "name" {
				assert.Equal(t, "Updated description", v.Description)
				assert.False(t, v.Required)
				assert.Equal(t, "Guest", v.Default)
			}
		}
	})

	t.Run("removes variable", func(t *testing.T) {
		removed := tpl.RemoveVariable("email")
		assert.True(t, removed)
		assert.Len(t, tpl.Variables, 1)
	})

	t.Run("returns false when removing non-existent variable", func(t *testing.T) {
		removed := tpl.RemoveVariable("non-existent")
		assert.False(t, removed)
	})
}

func TestTemplate_ActivateDeactivate(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Content")

	t.Run("deactivates template", func(t *testing.T) {
		tpl.Deactivate(userID)
		assert.False(t, tpl.IsActive)
	})

	t.Run("activates template", func(t *testing.T) {
		tpl.Activate(userID)
		assert.True(t, tpl.IsActive)
	})
}

func TestTemplate_IncrementUsage(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Content")

	assert.Equal(t, 0, tpl.UsageCount)

	tpl.IncrementUsage()
	assert.Equal(t, 1, tpl.UsageCount)

	tpl.IncrementUsage()
	assert.Equal(t, 2, tpl.UsageCount)
}

func TestTemplate_Tags(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Content")

	t.Run("adds tags", func(t *testing.T) {
		tpl.AddTag("Important")
		tpl.AddTag("Welcome")
		assert.Len(t, tpl.Tags, 2)
		assert.Contains(t, tpl.Tags, "important") // Should be lowercase
		assert.Contains(t, tpl.Tags, "welcome")
	})

	t.Run("ignores duplicate tags", func(t *testing.T) {
		tpl.AddTag("Important")
		assert.Len(t, tpl.Tags, 2)
	})

	t.Run("ignores empty tags", func(t *testing.T) {
		tpl.AddTag("")
		tpl.AddTag("   ")
		assert.Len(t, tpl.Tags, 2)
	})

	t.Run("removes tag", func(t *testing.T) {
		removed := tpl.RemoveTag("Important")
		assert.True(t, removed)
		assert.Len(t, tpl.Tags, 1)
	})

	t.Run("returns false when removing non-existent tag", func(t *testing.T) {
		removed := tpl.RemoveTag("non-existent")
		assert.False(t, removed)
	})
}

func TestTemplate_Render(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	t.Run("renders with variables", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{first_name}} {{last_name}}, welcome!")

		result, err := tpl.Render(map[string]string{
			"first_name": "John",
			"last_name":  "Doe",
		})

		require.NoError(t, err)
		assert.Equal(t, "Hello John Doe, welcome!", result)
	})

	t.Run("uses default value when variable missing", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}!")
		tpl.Variables = []TemplateVariable{
			{Name: "name", Required: false, Default: "Guest"},
		}

		result, err := tpl.Render(map[string]string{})

		require.NoError(t, err)
		assert.Equal(t, "Hello Guest!", result)
	})

	t.Run("fails when required variable missing", func(t *testing.T) {
		tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Hello {{name}}!")
		tpl.Variables = []TemplateVariable{
			{Name: "name", Required: true},
		}

		_, err := tpl.Render(map[string]string{})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "name")
	})
}

func TestTemplate_RenderSubject(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	tpl, _ := NewTemplate(tenantID, userID, "Test", TemplateCategoryGeneral, "Content")
	tpl.SetSubject("Payment Due: {{amount}}", userID)

	result := tpl.RenderSubject(map[string]string{"amount": "$500"})

	assert.Equal(t, "Payment Due: $500", result)
}

func TestTemplateVariables_Scan(t *testing.T) {
	t.Run("scans nil value", func(t *testing.T) {
		var tv TemplateVariables
		err := tv.Scan(nil)
		require.NoError(t, err)
		assert.Len(t, tv, 0)
	})

	t.Run("scans JSON bytes", func(t *testing.T) {
		var tv TemplateVariables
		jsonData := []byte(`[{"name":"test","description":"Test var","required":true}]`)
		err := tv.Scan(jsonData)
		require.NoError(t, err)
		assert.Len(t, tv, 1)
		assert.Equal(t, "test", tv[0].Name)
	})
}

func TestTags_Scan(t *testing.T) {
	t.Run("scans nil value", func(t *testing.T) {
		var tags Tags
		err := tags.Scan(nil)
		require.NoError(t, err)
		assert.Len(t, tags, 0)
	})

	t.Run("scans JSON bytes", func(t *testing.T) {
		var tags Tags
		jsonData := []byte(`["tag1","tag2"]`)
		err := tags.Scan(jsonData)
		require.NoError(t, err)
		assert.Len(t, tags, 2)
	})
}

func TestTemplateFilters(t *testing.T) {
	filters := NewTemplateFilters()

	assert.Equal(t, 1, filters.Page)
	assert.Equal(t, 20, filters.Limit)
	assert.Nil(t, filters.Category)
	assert.Nil(t, filters.IsActive)
}
