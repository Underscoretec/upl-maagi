package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ============================================================================
// Test Setup
// ============================================================================

func init() {
	gin.SetMode(gin.TestMode)
}

func setupTestRouter() *gin.Engine {
	router := gin.New()
	return router
}

func setupAuthContext(c *gin.Context, tenantID, userID sharedDomain.ID) {
	c.Set("tenant_id", tenantID.String())
	c.Set("user_id", userID.String())
}

func authMiddleware(tenantID, userID sharedDomain.ID) gin.HandlerFunc {
	return func(c *gin.Context) {
		setupAuthContext(c, tenantID, userID)
		c.Next()
	}
}

// ============================================================================
// Helper Functions Tests
// ============================================================================

func TestGetPagination(t *testing.T) {
	tests := []struct {
		name             string
		queryParams      map[string]string
		expectedPage     int
		expectedPageSize int
	}{
		{
			name:             "default values",
			queryParams:      map[string]string{},
			expectedPage:     1,
			expectedPageSize: 20,
		},
		{
			name:             "custom values",
			queryParams:      map[string]string{"page": "2", "page_size": "50"},
			expectedPage:     2,
			expectedPageSize: 50,
		},
		{
			name:             "negative page uses default",
			queryParams:      map[string]string{"page": "-1"},
			expectedPage:     1,
			expectedPageSize: 20,
		},
		{
			name:             "page_size capped at 100",
			queryParams:      map[string]string{"page_size": "200"},
			expectedPage:     1,
			expectedPageSize: 100,
		},
		{
			name:             "invalid values use defaults",
			queryParams:      map[string]string{"page": "abc", "page_size": "xyz"},
			expectedPage:     1,
			expectedPageSize: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupTestRouter()
			router.GET("/test", func(c *gin.Context) {
				page, pageSize := getPagination(c)
				c.JSON(200, gin.H{"page": page, "page_size": pageSize})
			})

			req, _ := http.NewRequest("GET", "/test", nil)
			q := req.URL.Query()
			for k, v := range tt.queryParams {
				q.Add(k, v)
			}
			req.URL.RawQuery = q.Encode()

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			var result map[string]int
			err := json.Unmarshal(w.Body.Bytes(), &result)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedPage, result["page"])
			assert.Equal(t, tt.expectedPageSize, result["page_size"])
		})
	}
}

func TestCalculateTotalPages(t *testing.T) {
	tests := []struct {
		name     string
		total    int64
		pageSize int
		expected int
	}{
		{"zero items", 0, 20, 0},
		{"exact division", 40, 20, 2},
		{"with remainder", 45, 20, 3},
		{"less than page size", 5, 20, 1},
		{"zero page size", 100, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateTotalPages(tt.total, tt.pageSize)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBuildPaginationResponse(t *testing.T) {
	resp := buildPaginationResponse(2, 20, 45)
	assert.Equal(t, 2, resp.Page)
	assert.Equal(t, 20, resp.PageSize)
	assert.Equal(t, int64(45), resp.Total)
	assert.Equal(t, 3, resp.TotalPages)
}

// ============================================================================
// DTO Conversion Tests
// ============================================================================

func TestToConversationResponse(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	contextType := "maintenance_request"

	conv := &domain.Conversation{
		ID:          sharedDomain.NewID(),
		TenantID:    tenantID,
		Subject:     "Test Conversation",
		Type:        domain.ConversationTypeDirect,
		Status:      domain.ConversationStatusActive,
		PropertyID:  &propertyID,
		ContextType: &contextType,
		CreatedBy:   createdBy,
	}

	resp := ToConversationResponse(conv, nil)

	assert.Equal(t, conv.ID.String(), resp.ID)
	assert.Equal(t, tenantID.String(), resp.TenantID)
	assert.Equal(t, "Test Conversation", resp.Subject)
	assert.Equal(t, "direct", resp.Type)
	assert.Equal(t, "active", resp.Status)
	assert.NotNil(t, resp.PropertyID)
	assert.Equal(t, propertyID.String(), *resp.PropertyID)
	assert.Equal(t, "maintenance_request", resp.ContextType)
	assert.Nil(t, resp.Participants)
}

func TestToConversationResponseWithParticipants(t *testing.T) {
	conv := &domain.Conversation{
		ID:        sharedDomain.NewID(),
		TenantID:  sharedDomain.NewID(),
		Subject:   "Test",
		Type:      domain.ConversationTypeDirect,
		Status:    domain.ConversationStatusActive,
		CreatedBy: sharedDomain.NewID(),
	}

	userID := sharedDomain.NewID()
	participants := []domain.Participant{
		{
			ID:              sharedDomain.NewID(),
			ConversationID:  conv.ID,
			UserID:          userID,
			ParticipantType: domain.ParticipantTypeStaff,
			Role:            domain.ParticipantRoleAdmin,
			IsMuted:         false,
			UnreadCount:     5,
		},
	}

	resp := ToConversationResponse(conv, participants)

	require.NotNil(t, resp.Participants)
	require.Len(t, resp.Participants, 1)
	assert.Equal(t, userID.String(), resp.Participants[0].UserID)
	assert.Equal(t, "staff", resp.Participants[0].ParticipantType)
	assert.Equal(t, "admin", resp.Participants[0].Role)
	assert.Equal(t, 5, resp.Participants[0].UnreadCount)
}

func TestToMessageResponse(t *testing.T) {
	senderID := sharedDomain.NewID()
	convID := sharedDomain.NewID()

	msg := &domain.Message{
		ID:             sharedDomain.NewID(),
		ConversationID: convID,
		SenderID:       &senderID,
		SenderType:     domain.SenderTypeUser,
		Content:        "Hello, World!",
		ContentType:    domain.ContentTypeText,
		IsDeleted:      false,
		Attachments: []domain.Attachment{
			{
				ID:          "file-123",
				Filename:    "document.pdf",
				ContentType: "application/pdf",
				Size:        1024,
				URL:         "https://example.com/file.pdf",
			},
		},
	}

	resp := ToMessageResponse(msg)

	assert.Equal(t, msg.ID.String(), resp.ID)
	assert.Equal(t, convID.String(), resp.ConversationID)
	assert.NotNil(t, resp.SenderID)
	assert.Equal(t, senderID.String(), *resp.SenderID)
	assert.Equal(t, "Hello, World!", resp.Content)
	assert.Equal(t, "text", resp.ContentType)
	assert.False(t, resp.IsDeleted)
	assert.False(t, resp.IsSystemMessage)
	require.Len(t, resp.Attachments, 1)
	assert.Equal(t, "file-123", resp.Attachments[0].ID)
	assert.Equal(t, "document.pdf", resp.Attachments[0].Filename)
}

func TestToAnnouncementResponse(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	ann := &domain.Announcement{
		ID:                     sharedDomain.NewID(),
		TenantID:               tenantID,
		Title:                  "Important Update",
		Content:                "Please read this carefully.",
		Priority:               domain.AnnouncementPriorityUrgent,
		Status:                 domain.AnnouncementStatusPublished,
		RequiresAcknowledgment: true,
		ViewCount:              100,
		AcknowledgmentCount:    75,
		TargetAudience: domain.TargetAudience{
			Type:    domain.TargetAudienceAll,
			UserIDs: []string{},
		},
		DeliveryChannels: []domain.DeliveryChannel{
			domain.DeliveryChannelEmail,
			domain.DeliveryChannelInApp,
		},
		CreatedBy: createdBy,
	}

	resp := ToAnnouncementResponse(ann)

	assert.Equal(t, ann.ID.String(), resp.ID)
	assert.Equal(t, tenantID.String(), resp.TenantID)
	assert.Equal(t, "Important Update", resp.Title)
	assert.Equal(t, "urgent", resp.Priority)
	assert.Equal(t, "published", resp.Status)
	assert.True(t, resp.RequiresAcknowledgment)
	assert.Equal(t, 100, resp.ViewCount)
	assert.Equal(t, 75, resp.AcknowledgmentCount)
	assert.Equal(t, "all", resp.TargetAudience.Type)
	require.Len(t, resp.DeliveryChannels, 2)
	assert.Equal(t, "email", resp.DeliveryChannels[0])
	assert.Equal(t, "in_app", resp.DeliveryChannels[1])
}

func TestToTemplateResponse(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	tpl := &domain.Template{
		ID:          sharedDomain.NewID(),
		TenantID:    tenantID,
		Name:        "Welcome Email",
		Slug:        "welcome-email",
		Category:    domain.TemplateCategoryWelcome,
		Content:     "Hello {{name}}!",
		Subject:     "Welcome {{name}}",
		Description: "Welcome email template",
		ContentType: domain.TemplateContentTypeHTML,
		Variables: []domain.TemplateVariable{
			{
				Name:        "name",
				Description: "User's name",
				Required:    true,
				Default:     "Guest",
			},
		},
		Tags:       []string{"welcome", "onboarding"},
		IsActive:   true,
		IsSystem:   false,
		UsageCount: 42,
		CreatedBy:  createdBy,
	}

	resp := ToTemplateResponse(tpl)

	assert.Equal(t, tpl.ID.String(), resp.ID)
	assert.Equal(t, tenantID.String(), resp.TenantID)
	assert.Equal(t, "Welcome Email", resp.Name)
	assert.Equal(t, "welcome-email", resp.Slug)
	assert.Equal(t, "welcome", resp.Category)
	assert.Equal(t, "Hello {{name}}!", resp.Content)
	assert.Equal(t, "Welcome {{name}}", resp.Subject)
	assert.Equal(t, "html", resp.ContentType)
	assert.True(t, resp.IsActive)
	assert.False(t, resp.IsSystem)
	assert.Equal(t, 42, resp.UsageCount)
	require.Len(t, resp.Variables, 1)
	assert.Equal(t, "name", resp.Variables[0].Name)
	assert.Equal(t, "Guest", resp.Variables[0].Default)
	assert.True(t, resp.Variables[0].Required)
	require.Len(t, resp.Tags, 2)
	assert.Contains(t, resp.Tags, "welcome")
}

// ============================================================================
// Context Extraction Tests
// ============================================================================

func TestExtractTenantID(t *testing.T) {
	t.Run("valid tenant ID", func(t *testing.T) {
		router := setupTestRouter()
		tenantID := sharedDomain.NewID()

		router.GET("/test", func(c *gin.Context) {
			c.Set("tenant_id", tenantID.String())
			id, err := extractTenantID(c)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"tenant_id": id.String()})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("missing tenant ID", func(t *testing.T) {
		router := setupTestRouter()

		router.GET("/test", func(c *gin.Context) {
			_, err := extractTenantID(c)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestExtractUserID(t *testing.T) {
	t.Run("valid user ID", func(t *testing.T) {
		router := setupTestRouter()
		userID := sharedDomain.NewID()

		router.GET("/test", func(c *gin.Context) {
			c.Set("user_id", userID.String())
			id, err := extractUserID(c)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"user_id": id.String()})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("missing user ID", func(t *testing.T) {
		router := setupTestRouter()

		router.GET("/test", func(c *gin.Context) {
			_, err := extractUserID(c)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestParseIDParam(t *testing.T) {
	t.Run("valid ID", func(t *testing.T) {
		router := setupTestRouter()
		testID := sharedDomain.NewID()

		router.GET("/test/:id", func(c *gin.Context) {
			id, err := parseIDParam(c, "id")
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"id": id.String()})
		})

		req, _ := http.NewRequest("GET", "/test/"+testID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("invalid ID", func(t *testing.T) {
		router := setupTestRouter()

		router.GET("/test/:id", func(c *gin.Context) {
			_, err := parseIDParam(c, "id")
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{})
		})

		req, _ := http.NewRequest("GET", "/test/invalid-uuid", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ============================================================================
// Request Validation Tests
// ============================================================================

func TestCreateConversationRequest_Validation(t *testing.T) {
	tests := []struct {
		name        string
		request     CreateConversationRequest
		expectValid bool
	}{
		{
			name: "valid request",
			request: CreateConversationRequest{
				Subject: "Test Subject",
				Type:    "direct",
				Participants: []CreateParticipantRequest{
					{UserID: sharedDomain.NewID().String(), ParticipantType: "staff"},
				},
			},
			expectValid: true,
		},
		{
			name: "missing subject",
			request: CreateConversationRequest{
				Type: "direct",
				Participants: []CreateParticipantRequest{
					{UserID: sharedDomain.NewID().String(), ParticipantType: "staff"},
				},
			},
			expectValid: false,
		},
		{
			name: "missing type",
			request: CreateConversationRequest{
				Subject: "Test Subject",
				Participants: []CreateParticipantRequest{
					{UserID: sharedDomain.NewID().String(), ParticipantType: "staff"},
				},
			},
			expectValid: false,
		},
		{
			name: "empty participants",
			request: CreateConversationRequest{
				Subject:      "Test Subject",
				Type:         "direct",
				Participants: []CreateParticipantRequest{},
			},
			expectValid: true, // Participants is optional per the struct definition
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupTestRouter()
			router.POST("/test", func(c *gin.Context) {
				var req CreateConversationRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, gin.H{})
			})

			body, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if tt.expectValid {
				assert.Equal(t, http.StatusOK, w.Code)
			} else {
				assert.Equal(t, http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestSendMessageRequest_Validation(t *testing.T) {
	tests := []struct {
		name        string
		request     SendMessageRequest
		expectValid bool
	}{
		{
			name: "valid request",
			request: SendMessageRequest{
				Content: "Hello, World!",
			},
			expectValid: true,
		},
		{
			name: "with content type",
			request: SendMessageRequest{
				Content:     "# Markdown",
				ContentType: "markdown",
			},
			expectValid: true,
		},
		{
			name:        "empty content",
			request:     SendMessageRequest{},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupTestRouter()
			router.POST("/test", func(c *gin.Context) {
				var req SendMessageRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, gin.H{})
			})

			body, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if tt.expectValid {
				assert.Equal(t, http.StatusOK, w.Code)
			} else {
				assert.Equal(t, http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestCreateAnnouncementRequest_Validation(t *testing.T) {
	tests := []struct {
		name        string
		request     CreateAnnouncementRequest
		expectValid bool
	}{
		{
			name: "valid request",
			request: CreateAnnouncementRequest{
				Title:    "Important Notice",
				Content:  "Please read this.",
				Priority: "normal",
			},
			expectValid: true,
		},
		{
			name: "missing title",
			request: CreateAnnouncementRequest{
				Content:  "Please read this.",
				Priority: "normal",
			},
			expectValid: false,
		},
		{
			name: "missing content",
			request: CreateAnnouncementRequest{
				Title:    "Important Notice",
				Priority: "normal",
			},
			expectValid: false,
		},
		{
			name: "missing priority",
			request: CreateAnnouncementRequest{
				Title:   "Important Notice",
				Content: "Please read this.",
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupTestRouter()
			router.POST("/test", func(c *gin.Context) {
				var req CreateAnnouncementRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, gin.H{})
			})

			body, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if tt.expectValid {
				assert.Equal(t, http.StatusOK, w.Code)
			} else {
				assert.Equal(t, http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestCreateTemplateRequest_Validation(t *testing.T) {
	tests := []struct {
		name        string
		request     CreateTemplateRequest
		expectValid bool
	}{
		{
			name: "valid request",
			request: CreateTemplateRequest{
				Name:     "Welcome Email",
				Category: "email",
				Content:  "Hello {{name}}!",
			},
			expectValid: true,
		},
		{
			name: "missing name",
			request: CreateTemplateRequest{
				Category: "email",
				Content:  "Hello {{name}}!",
			},
			expectValid: false,
		},
		{
			name: "missing category",
			request: CreateTemplateRequest{
				Name:    "Welcome Email",
				Content: "Hello {{name}}!",
			},
			expectValid: false,
		},
		{
			name: "missing content",
			request: CreateTemplateRequest{
				Name:     "Welcome Email",
				Category: "email",
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupTestRouter()
			router.POST("/test", func(c *gin.Context) {
				var req CreateTemplateRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, gin.H{})
			})

			body, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if tt.expectValid {
				assert.Equal(t, http.StatusOK, w.Code)
			} else {
				assert.Equal(t, http.StatusBadRequest, w.Code)
			}
		})
	}
}

// ============================================================================
// Router Tests
// ============================================================================

func TestRouter_RegisterRoutes(t *testing.T) {
	// This test verifies that routes are registered without panicking
	router := NewRouter(nil, nil, nil, nil)
	engine := gin.New()
	group := engine.Group("")

	// Should not panic
	assert.NotPanics(t, func() {
		router.RegisterRoutes(group)
	})
}
