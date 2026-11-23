package http

import (
	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
)

// Router handles HTTP route registration for the messaging module
type Router struct {
	conversationHandler *ConversationHandler
	announcementHandler *AnnouncementHandler
	templateHandler     *TemplateHandler
	logger              sharedDomain.Logger
}

// NewRouter creates a new messaging router
func NewRouter(
	conversationHandler *ConversationHandler,
	announcementHandler *AnnouncementHandler,
	templateHandler *TemplateHandler,
	logger sharedDomain.Logger,
) *Router {
	return &Router{
		conversationHandler: conversationHandler,
		announcementHandler: announcementHandler,
		templateHandler:     templateHandler,
		logger:              logger,
	}
}

// RegisterRoutes registers all messaging routes with the given router group
// The router group should already have authentication middleware applied
func (r *Router) RegisterRoutes(router *gin.RouterGroup) {
	v1 := router.Group("/api/v1")

	// Register conversation routes
	r.registerConversationRoutes(v1)

	// Register announcement routes
	r.registerAnnouncementRoutes(v1)

	// Register template routes
	r.registerTemplateRoutes(v1)

	if r.logger != nil {
		r.logger.Info("Messaging module HTTP routes registered")
	}
}

// registerConversationRoutes registers conversation-related routes
func (r *Router) registerConversationRoutes(v1 *gin.RouterGroup) {
	conversations := v1.Group("/conversations")
	{
		// List conversations for current user
		conversations.GET("", r.conversationHandler.ListConversations)

		// Create a new conversation
		conversations.POST("", r.conversationHandler.CreateConversation)

		// Get unread counts (must be before :id to avoid conflict)
		conversations.GET("/unread-counts", r.conversationHandler.GetUnreadCounts)

		// Single conversation operations
		conversations.GET("/:id", r.conversationHandler.GetConversation)
		conversations.DELETE("/:id", r.conversationHandler.ArchiveConversation)

		// Message operations
		conversations.GET("/:id/messages", r.conversationHandler.ListMessages)
		conversations.POST("/:id/messages", r.conversationHandler.SendMessage)
		conversations.PUT("/:id/read", r.conversationHandler.MarkMessagesAsRead)

		// Participant operations
		conversations.POST("/:id/participants", r.conversationHandler.AddParticipant)
		conversations.DELETE("/:id/participants/:user_id", r.conversationHandler.RemoveParticipant)

		// Mute/unmute operations
		conversations.PUT("/:id/mute", r.conversationHandler.MuteConversation)
		conversations.PUT("/:id/unmute", r.conversationHandler.UnmuteConversation)
	}
}

// registerAnnouncementRoutes registers announcement-related routes
func (r *Router) registerAnnouncementRoutes(v1 *gin.RouterGroup) {
	announcements := v1.Group("/announcements")
	{
		// List announcements
		announcements.GET("", r.announcementHandler.ListAnnouncements)

		// Create an announcement
		announcements.POST("", r.announcementHandler.CreateAnnouncement)

		// Single announcement operations
		announcements.GET("/:id", r.announcementHandler.GetAnnouncement)
		announcements.PUT("/:id", r.announcementHandler.UpdateAnnouncement)
		announcements.DELETE("/:id", r.announcementHandler.DeleteAnnouncement)

		// Publishing operations
		announcements.POST("/:id/publish", r.announcementHandler.PublishAnnouncement)
		announcements.POST("/:id/cancel", r.announcementHandler.CancelAnnouncement)

		// Analytics
		announcements.GET("/:id/analytics", r.announcementHandler.GetAnnouncementAnalytics)

		// Acknowledgments
		announcements.POST("/:id/acknowledge", r.announcementHandler.AcknowledgeAnnouncement)
		announcements.GET("/:id/acknowledgments", r.announcementHandler.GetAnnouncementAcknowledgments)
	}
}

// registerTemplateRoutes registers message template-related routes
func (r *Router) registerTemplateRoutes(v1 *gin.RouterGroup) {
	templates := v1.Group("/message-templates")
	{
		// List templates
		templates.GET("", r.templateHandler.ListTemplates)

		// Create a template
		templates.POST("", r.templateHandler.CreateTemplate)

		// Get template by slug (must be before :id to avoid conflict)
		templates.GET("/by-slug/:slug", r.templateHandler.GetTemplateBySlug)

		// Single template operations
		templates.GET("/:id", r.templateHandler.GetTemplate)
		templates.PUT("/:id", r.templateHandler.UpdateTemplate)
		templates.DELETE("/:id", r.templateHandler.DeleteTemplate)

		// Template actions
		templates.POST("/:id/render", r.templateHandler.RenderTemplate)
		templates.POST("/:id/validate", r.templateHandler.ValidateTemplate)
		templates.POST("/:id/duplicate", r.templateHandler.DuplicateTemplate)
		templates.POST("/:id/activate", r.templateHandler.ActivateTemplate)
		templates.POST("/:id/deactivate", r.templateHandler.DeactivateTemplate)
	}
}
