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

// MockTemplateRepository is a mock implementation of TemplateRepository
type MockTemplateRepository struct {
	mock.Mock
}

func (m *MockTemplateRepository) Create(ctx context.Context, tpl *domain.Template) error {
	args := m.Called(ctx, tpl)
	return args.Error(0)
}

func (m *MockTemplateRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Template, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Template), args.Error(1)
}

func (m *MockTemplateRepository) GetBySlug(ctx context.Context, slug string, tenantID sharedDomain.ID) (*domain.Template, error) {
	args := m.Called(ctx, slug, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Template), args.Error(1)
}

func (m *MockTemplateRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters domain.TemplateFilters) ([]domain.Template, int64, error) {
	args := m.Called(ctx, tenantID, filters)
	return args.Get(0).([]domain.Template), args.Get(1).(int64), args.Error(2)
}

func (m *MockTemplateRepository) Update(ctx context.Context, tpl *domain.Template) error {
	args := m.Called(ctx, tpl)
	return args.Error(0)
}

func (m *MockTemplateRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, id, tenantID)
	return args.Error(0)
}

func (m *MockTemplateRepository) GetByCategory(ctx context.Context, tenantID sharedDomain.ID, category domain.TemplateCategory) ([]domain.Template, error) {
	args := m.Called(ctx, tenantID, category)
	return args.Get(0).([]domain.Template), args.Error(1)
}

func (m *MockTemplateRepository) GetActive(ctx context.Context, tenantID sharedDomain.ID) ([]domain.Template, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]domain.Template), args.Error(1)
}

func (m *MockTemplateRepository) SlugExists(ctx context.Context, slug string, tenantID sharedDomain.ID, excludeID *sharedDomain.ID) (bool, error) {
	args := m.Called(ctx, slug, tenantID, excludeID)
	return args.Bool(0), args.Error(1)
}

func (m *MockTemplateRepository) IncrementUsage(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestTemplateService_CreateTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	t.Run("creates template successfully", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)
		mockEventBus := new(MockEventBus)

		service := NewTemplateService(mockRepo, mockEventBus)

		mockRepo.On("SlugExists", ctx, mock.AnythingOfType("string"), tenantID, mock.Anything).Return(false, nil)
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Template")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		input := CreateTemplateInput{
			TenantID:  tenantID,
			CreatedBy: userID,
			Name:      "Welcome Email",
			Category:  domain.TemplateCategoryGeneral,
			Content:   "Hello {{name}}, welcome to our platform!",
		}

		tpl, err := service.CreateTemplate(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, tpl)
		assert.Equal(t, "Welcome Email", tpl.Name)
		assert.Equal(t, domain.TemplateCategoryGeneral, tpl.Category)
		mockRepo.AssertExpectations(t)
	})

	t.Run("fails when slug exists", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		mockRepo.On("SlugExists", ctx, mock.AnythingOfType("string"), tenantID, mock.Anything).Return(true, nil)

		input := CreateTemplateInput{
			TenantID:  tenantID,
			CreatedBy: userID,
			Name:      "Existing Template",
			Category:  domain.TemplateCategoryGeneral,
			Content:   "Content",
		}

		_, err := service.CreateTemplate(ctx, input)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("creates template with tags and variables", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)
		mockEventBus := new(MockEventBus)

		service := NewTemplateService(mockRepo, mockEventBus)

		mockRepo.On("SlugExists", ctx, mock.AnythingOfType("string"), tenantID, mock.Anything).Return(false, nil)
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Template")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		input := CreateTemplateInput{
			TenantID:    tenantID,
			CreatedBy:   userID,
			Name:        "Payment Reminder",
			Category:    domain.TemplateCategoryPaymentReminder,
			Content:     "Dear {{tenant_name}}, your payment of {{amount}} is due.",
			Subject:     "Payment Reminder",
			Description: "Sent to remind tenants of upcoming payments",
			Tags:        []string{"payment", "reminder", "tenant"},
			Variables: []domain.TemplateVariable{
				{Name: "tenant_name", Required: true, Description: "Tenant's full name"},
				{Name: "amount", Required: true, Description: "Payment amount"},
			},
		}

		tpl, err := service.CreateTemplate(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, tpl)
		assert.Equal(t, "Payment Reminder", tpl.Subject)
		assert.Len(t, tpl.Tags, 3)
	})
}

func TestTemplateService_UpdateTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("updates template successfully", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)
		mockEventBus := new(MockEventBus)

		service := NewTemplateService(mockRepo, mockEventBus)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Original Name", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID

		newContent := "Updated content"

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Template")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		input := UpdateTemplateInput{
			ID:        tplID,
			TenantID:  tenantID,
			UpdatedBy: userID,
			Content:   &newContent,
		}

		result, err := service.UpdateTemplate(ctx, input)

		require.NoError(t, err)
		assert.Equal(t, "Updated content", result.Content)
	})

	t.Run("fails to update system template", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "System Template", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID
		tpl.IsSystem = true

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)

		newContent := "Updated content"
		input := UpdateTemplateInput{
			ID:        tplID,
			TenantID:  tenantID,
			UpdatedBy: userID,
			Content:   &newContent,
		}

		_, err := service.UpdateTemplate(ctx, input)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be modified")
	})
}

func TestTemplateService_DeleteTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("deletes template successfully", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Template", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)
		mockRepo.On("Delete", ctx, tplID, tenantID).Return(nil)

		err := service.DeleteTemplate(ctx, tplID, tenantID)

		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("fails to delete system template", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "System Template", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID
		tpl.IsSystem = true

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)

		err := service.DeleteTemplate(ctx, tplID, tenantID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be deleted")
	})
}

func TestTemplateService_RenderTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("renders template successfully", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Welcome", domain.TemplateCategoryGeneral, "Hello {{name}}!")
		tpl.ID = tplID
		tpl.Subject = "Welcome {{name}}"
		tpl.IsActive = true

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)
		mockRepo.On("IncrementUsage", ctx, tplID).Return(nil)

		input := RenderTemplateInput{
			TemplateID: tplID,
			TenantID:   tenantID,
			Variables:  map[string]string{"name": "John"},
		}

		output, err := service.RenderTemplate(ctx, input)

		require.NoError(t, err)
		assert.Equal(t, "Hello John!", output.Content)
		assert.Equal(t, "Welcome John", output.Subject)
	})

	t.Run("fails when template is inactive", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Welcome", domain.TemplateCategoryGeneral, "Hello {{name}}!")
		tpl.ID = tplID
		tpl.IsActive = false

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)

		input := RenderTemplateInput{
			TemplateID: tplID,
			TenantID:   tenantID,
			Variables:  map[string]string{"name": "John"},
		}

		_, err := service.RenderTemplate(ctx, input)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not active")
	})
}

func TestTemplateService_RenderTemplateBySlug(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("renders template by slug", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Welcome Email", domain.TemplateCategoryGeneral, "Hello {{name}}!")
		tpl.ID = tplID
		tpl.IsActive = true

		mockRepo.On("GetBySlug", ctx, "welcome-email", tenantID).Return(tpl, nil)
		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)
		mockRepo.On("IncrementUsage", ctx, tplID).Return(nil)

		output, err := service.RenderTemplateBySlug(ctx, "welcome-email", tenantID, map[string]string{"name": "Jane"})

		require.NoError(t, err)
		assert.Equal(t, "Hello Jane!", output.Content)
	})
}

func TestTemplateService_DuplicateTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("duplicates template successfully", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)
		mockEventBus := new(MockEventBus)

		service := NewTemplateService(mockRepo, mockEventBus)

		original, _ := domain.NewTemplate(tenantID, userID, "Original", domain.TemplateCategoryGeneral, "Content here")
		original.ID = tplID
		original.Subject = "Subject"
		original.Tags = []string{"tag1", "tag2"}

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(original, nil)
		mockRepo.On("SlugExists", ctx, mock.AnythingOfType("string"), tenantID, mock.Anything).Return(false, nil)
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Template")).Return(nil)
		mockEventBus.On("Publish", ctx, mock.Anything).Return(nil)

		duplicate, err := service.DuplicateTemplate(ctx, tplID, tenantID, userID, "Copy of Original")

		require.NoError(t, err)
		assert.Equal(t, "Copy of Original", duplicate.Name)
		assert.Equal(t, "Content here", duplicate.Content)
		assert.Equal(t, "Subject", duplicate.Subject)
	})
}

func TestTemplateService_ActivateDeactivate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("activates template", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Template", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID
		tpl.IsActive = false

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Template")).Return(nil)

		err := service.ActivateTemplate(ctx, tplID, tenantID, userID)

		require.NoError(t, err)
	})

	t.Run("deactivates template", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Template", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID
		tpl.IsActive = true

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Template")).Return(nil)

		err := service.DeactivateTemplate(ctx, tplID, tenantID, userID)

		require.NoError(t, err)
	})

	t.Run("fails to deactivate system template", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "System Template", domain.TemplateCategoryGeneral, "Content")
		tpl.ID = tplID
		tpl.IsSystem = true

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)

		err := service.DeactivateTemplate(ctx, tplID, tenantID, userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be deactivated")
	})
}

func TestTemplateService_ValidateTemplateVariables(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	tplID := sharedDomain.NewID()

	t.Run("validates all required variables present", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Template", domain.TemplateCategoryGeneral, "Hello {{name}}, your amount is {{amount}}")
		tpl.ID = tplID
		tpl.Variables = []domain.TemplateVariable{
			{Name: "name", Required: true},
			{Name: "amount", Required: true},
		}

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)

		missing, err := service.ValidateTemplateVariables(ctx, tplID, tenantID, map[string]string{
			"name":   "John",
			"amount": "$100",
		})

		require.NoError(t, err)
		assert.Empty(t, missing)
	})

	t.Run("returns missing required variables", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Template", domain.TemplateCategoryGeneral, "Hello {{name}}, your amount is {{amount}}")
		tpl.ID = tplID
		tpl.Variables = []domain.TemplateVariable{
			{Name: "name", Required: true},
			{Name: "amount", Required: true},
			{Name: "optional", Required: false},
		}

		mockRepo.On("GetByID", ctx, tplID, tenantID).Return(tpl, nil)

		missing, err := service.ValidateTemplateVariables(ctx, tplID, tenantID, map[string]string{
			"name": "John",
		})

		require.NoError(t, err)
		assert.Len(t, missing, 1)
		assert.Contains(t, missing, "amount")
	})
}

func TestTemplateService_GetTemplatesByCategory(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	t.Run("retrieves templates by category", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl1, _ := domain.NewTemplate(tenantID, userID, "Template 1", domain.TemplateCategoryMaintenance, "Content 1")
		tpl2, _ := domain.NewTemplate(tenantID, userID, "Template 2", domain.TemplateCategoryMaintenance, "Content 2")

		mockRepo.On("GetByCategory", ctx, tenantID, domain.TemplateCategoryMaintenance).Return([]domain.Template{*tpl1, *tpl2}, nil)

		templates, err := service.GetTemplatesByCategory(ctx, tenantID, domain.TemplateCategoryMaintenance)

		require.NoError(t, err)
		assert.Len(t, templates, 2)
	})
}

func TestTemplateService_GetActiveTemplates(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	t.Run("retrieves active templates", func(t *testing.T) {
		mockRepo := new(MockTemplateRepository)

		service := NewTemplateService(mockRepo, nil)

		tpl, _ := domain.NewTemplate(tenantID, userID, "Active Template", domain.TemplateCategoryGeneral, "Content")
		tpl.IsActive = true

		mockRepo.On("GetActive", ctx, tenantID).Return([]domain.Template{*tpl}, nil)

		templates, err := service.GetActiveTemplates(ctx, tenantID)

		require.NoError(t, err)
		assert.Len(t, templates, 1)
		assert.True(t, templates[0].IsActive)
	})
}
