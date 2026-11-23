/**
 * MAAGI Messaging API Service
 * Communication Center - Phase 6 Frontend Integration
 *
 * Provides API methods for conversations, announcements, and message templates.
 */

import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

// ===== TYPE DEFINITIONS =====

// Conversation Types
export interface Conversation {
  id: string
  tenantId: string
  subject: string
  type: ConversationType
  status: ConversationStatus
  contextType?: string
  contextId?: string
  participantCount: number
  messageCount: number
  lastMessageAt?: string
  createdAt: string
  updatedAt: string
  participants: Participant[]
}

export type ConversationType = 'direct' | 'group' | 'support' | 'system'
export type ConversationStatus = 'active' | 'archived' | 'closed'

export interface Participant {
  id: string
  userId: string
  userName: string
  role: ParticipantRole
  isMuted: boolean
  lastReadAt?: string
  joinedAt: string
}

export type ParticipantRole = 'owner' | 'admin' | 'member' | 'readonly'

export interface Message {
  id: string
  conversationId: string
  senderId: string
  senderName: string
  content: string
  contentType: MessageContentType
  isEdited: boolean
  isDeleted: boolean
  isSystemMessage: boolean
  readBy: string[]
  attachments: Attachment[]
  createdAt: string
  updatedAt?: string
}

export type MessageContentType = 'text' | 'html' | 'markdown'

export interface Attachment {
  id: string
  filename: string
  contentType: string
  size: number
  url: string
}

// Announcement Types
export interface Announcement {
  id: string
  tenantId: string
  title: string
  content: string
  priority: AnnouncementPriority
  status: AnnouncementStatus
  requiresAcknowledgment: boolean
  acknowledged: boolean
  viewCount: number
  acknowledgmentCount: number
  targetAudience: TargetAudience
  deliveryChannels: DeliveryChannel[]
  scheduledFor?: string
  publishedAt?: string
  expiresAt?: string
  createdBy: string
  createdAt: string
  updatedAt: string
}

export type AnnouncementPriority = 'normal' | 'important' | 'urgent'
export type AnnouncementStatus = 'draft' | 'scheduled' | 'published' | 'expired' | 'cancelled'
export type DeliveryChannel = 'in_app' | 'email' | 'sms' | 'push'

export interface TargetAudience {
  type: TargetAudienceType
  propertyIds?: string[]
  userIds?: string[]
  filters?: Record<string, unknown>
}

export type TargetAudienceType = 'all' | 'specific_users' | 'specific_properties' | 'by_role'

export interface AnnouncementAnalytics {
  totalRecipients: number
  viewCount: number
  acknowledgmentCount: number
  deliveryStats: Record<DeliveryChannel, { sent: number; delivered: number; failed: number }>
}

// Template Types
export interface MessageTemplate {
  id: string
  tenantId: string
  name: string
  slug: string
  category: TemplateCategory
  content: string
  subject?: string
  description?: string
  contentType: TemplateContentType
  variables: TemplateVariable[]
  tags: string[]
  isActive: boolean
  isSystem: boolean
  usageCount: number
  createdBy: string
  createdAt: string
  updatedAt: string
}

export type TemplateCategory = 'welcome' | 'payment_reminder' | 'maintenance' | 'lease' | 'general' | 'marketing' | 'emergency'
export type TemplateContentType = 'text' | 'html' | 'markdown'

export interface TemplateVariable {
  name: string
  description?: string
  default?: string
  required: boolean
}

// Request Types
export interface CreateParticipantRequest {
  user_id: string
  participant_type: 'renter' | 'owner' | 'staff' | 'system' // Backend expects 'renter' not 'tenant'
  role?: string
}

export interface CreateConversationRequest {
  subject: string
  type: ConversationType | string
  property_id?: string
  context_type?: string
  context_id?: string
  creator_type?: string // Optional: renter, owner, staff (defaults to staff)
  participants: CreateParticipantRequest[]
  initial_message?: string // Optional first message content
}

export interface SendMessageRequest {
  content: string
  contentType?: MessageContentType
  attachments?: File[]
}

export interface CreateAnnouncementRequest {
  title: string
  content: string
  priority: AnnouncementPriority
  requires_acknowledgment?: boolean
  target_audience: TargetAudience
  delivery_channels: DeliveryChannel[]
  expires_at?: string
}

export interface UpdateAnnouncementRequest {
  title?: string
  content?: string
  priority?: AnnouncementPriority
  target_audience?: TargetAudience
  delivery_channels?: DeliveryChannel[]
  expires_at?: string
}

export interface ScheduleAnnouncementRequest {
  scheduled_at: string
}

export interface CreateTemplateRequest {
  name: string
  category: TemplateCategory
  content: string
  subject?: string
  description?: string
  contentType?: TemplateContentType
  variables?: TemplateVariable[]
  tags?: string[]
}

export interface UpdateTemplateRequest {
  name?: string
  category?: TemplateCategory
  content?: string
  subject?: string
  description?: string
  contentType?: TemplateContentType
  variables?: TemplateVariable[]
  tags?: string[]
}

export interface RenderTemplateRequest {
  variables: Record<string, string>
}

// Filter Types
export interface ConversationFilters {
  status?: ConversationStatus
  type?: ConversationType
  participantId?: string
  contextType?: string
  contextId?: string
  search?: string
  page?: number
  limit?: number
  includeUnclaimedSupport?: boolean // For staff: include support conversations without staff participants
}

export interface AnnouncementFilters {
  status?: AnnouncementStatus
  priority?: AnnouncementPriority
  search?: string
  page?: number
  limit?: number
}

export interface TemplateFilters {
  category?: TemplateCategory
  isActive?: boolean
  search?: string
  page?: number
  limit?: number
}

// Response Types
export interface PaginatedList<T> {
  items: T[]
  total: number
  page: number
  pageSize: number
  totalPages: number
}

export interface UnreadCounts {
  total: number
  byConversation: Record<string, number>
}

export interface RenderedTemplate {
  content: string
  subject?: string
}

export interface ValidationResult {
  valid: boolean
  missingVariables: string[]
  errors: string[]
}

// ===== TRANSFORMATION FUNCTIONS =====

/**
 * Transform API response from snake_case to camelCase for Announcement
 */
function transformAnnouncementResponse(data: any): Announcement {
  return {
    id: data.id,
    tenantId: data.tenant_id,
    title: data.title,
    content: data.content,
    priority: data.priority,
    status: data.status,
    requiresAcknowledgment: data.requires_acknowledgment ?? false,
    acknowledged: data.acknowledged ?? false,
    viewCount: data.view_count ?? 0,
    acknowledgmentCount: data.acknowledgment_count ?? 0,
    targetAudience: data.target_audience ? {
      type: data.target_audience.type,
      propertyIds: data.target_audience.property_ids,
      userIds: data.target_audience.user_ids,
      filters: data.target_audience.filters
    } : { type: 'all' },
    deliveryChannels: data.delivery_channels ?? ['in_app'],
    scheduledFor: data.scheduled_at,
    publishedAt: data.published_at,
    expiresAt: data.expires_at,
    createdBy: data.created_by,
    createdAt: data.created_at,
    updatedAt: data.updated_at
  }
}

/**
 * Transform API response from snake_case to camelCase for MessageTemplate
 */
function transformTemplateResponse(data: any): MessageTemplate {
  return {
    id: data.id,
    tenantId: data.tenant_id,
    name: data.name,
    slug: data.slug,
    category: data.category,
    content: data.content,
    subject: data.subject,
    description: data.description,
    contentType: data.content_type ?? 'text',
    variables: (data.variables ?? []).map((v: any) => ({
      name: v.name,
      description: v.description,
      default: v.default,
      required: v.required
    })),
    tags: data.tags ?? [],
    isActive: data.is_active ?? true,
    isSystem: data.is_system ?? false,
    usageCount: data.usage_count ?? 0,
    createdBy: data.created_by,
    createdAt: data.created_at,
    updatedAt: data.updated_at
  }
}

// ===== API SERVICE CLASS =====

class MessagingApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  // ===== CONVERSATION ENDPOINTS =====

  /**
   * List conversations with optional filters
   */
  async listConversations(filters?: ConversationFilters): Promise<PaginatedList<Conversation>> {
    try {
      // Map camelCase filters to snake_case for backend API
      const apiFilters: Record<string, any> = {}
      if (filters) {
        if (filters.status) apiFilters.status = filters.status
        if (filters.type) apiFilters.type = filters.type
        if (filters.participantId) apiFilters.participant_id = filters.participantId
        if (filters.contextType) apiFilters.context_type = filters.contextType
        if (filters.contextId) apiFilters.context_id = filters.contextId
        if (filters.search) apiFilters.search = filters.search
        if (filters.page) apiFilters.page = filters.page
        if (filters.limit) apiFilters.page_size = filters.limit
        if (filters.includeUnclaimedSupport) apiFilters.include_unclaimed_support = 'true'
      }
      const queryParams = buildQueryParams(apiFilters)
      const response = await this.client.get<ApiResponse<any>>(
        `/conversations?${queryParams}`
      )
      const data = handleApiResponse(response)
      console.log('listConversations raw data:', data)

      // Backend returns { items: [...] } (new) or { conversations: [...], pagination: {...} } (legacy)
      const conversations = data.items || data.conversations || data.data || []
      const pagination = data.pagination || {}

      return {
        items: conversations,
        total: data.total || pagination.total || conversations.length,
        page: data.page || pagination.page || 1,
        pageSize: data.page_size || pagination.page_size || pagination.pageSize || 20,
        totalPages: data.total_pages || pagination.total_pages || pagination.totalPages || 1
      }
    } catch (error: any) {
      console.warn('List conversations API failed, returning empty list:', error.message)
      return { items: [], total: 0, page: 1, pageSize: 20, totalPages: 0 }
    }
  }

  /**
   * Get a single conversation by ID
   */
  async getConversation(id: string): Promise<Conversation> {
    try {
      const response = await this.client.get<ApiResponse<Conversation>>(
        `/conversations/${id}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get conversation API failed, returning mock data:', error.message)
      return this.getMockConversation(id)
    }
  }

  /**
   * Create a new conversation
   */
  async createConversation(request: CreateConversationRequest): Promise<Conversation> {
    try {
      const response = await this.client.post<ApiResponse<Conversation>>(
        '/conversations',
        request
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create conversation API failed, returning mock data:', error.message)
      // Return mock conversation for demo purposes
      return this.createMockConversation(request)
    }
  }

  /**
   * Create a mock conversation (for demo when API is unavailable)
   */
  private createMockConversation(request: CreateConversationRequest): Conversation {
    const now = new Date().toISOString()
    const id = `conv-${Date.now()}`

    return {
      id,
      tenantId: 'tenant-1',
      subject: request.subject,
      type: request.type,
      status: 'active',
      contextType: request.contextType,
      contextId: request.contextId,
      participantCount: request.participantIds.length + 1,
      messageCount: request.initialMessage ? 1 : 0,
      lastMessageAt: now,
      createdAt: now,
      updatedAt: now,
      participants: request.participantIds.map((userId, index) => ({
        id: `part-${index}`,
        userId,
        userName: `User ${index + 1}`,
        role: index === 0 ? 'owner' as ParticipantRole : 'member' as ParticipantRole,
        isMuted: false,
        joinedAt: now
      }))
    }
  }

  /**
   * Archive a conversation
   */
  async archiveConversation(id: string): Promise<void> {
    try {
      await this.client.delete<ApiResponse<void>>(`/conversations/${id}`)
    } catch (error: any) {
      console.warn('Archive conversation API failed:', error.message)
      throw error
    }
  }

  /**
   * Mark a conversation as read
   */
  async markConversationAsRead(conversationId: string): Promise<void> {
    try {
      await this.client.put<ApiResponse<void>>(`/conversations/${conversationId}/read`)
    } catch (error: any) {
      console.warn('Mark conversation as read API failed:', error.message)
      // Don't throw - this is not critical functionality
    }
  }

  /**
   * Get messages in a conversation
   */
  async getMessages(conversationId: string, page = 1, limit = 50): Promise<PaginatedList<Message>> {
    try {
      const queryParams = buildQueryParams({ page, limit })
      const response = await this.client.get<ApiResponse<any>>(
        `/conversations/${conversationId}/messages?${queryParams}`
      )
      const data = handleApiResponse(response)
      console.log('getMessages raw data:', data)

      // Backend returns { items: [...] } (new) or { messages: [...], pagination: {...} } (legacy)
      const messages = data.items || data.messages || data.data || []
      const pagination = data.pagination || {}

      return {
        items: messages,
        total: data.total || pagination.total || messages.length,
        page: data.page || pagination.page || 1,
        pageSize: data.page_size || pagination.page_size || pagination.pageSize || 50,
        totalPages: data.total_pages || pagination.total_pages || pagination.totalPages || 1
      }
    } catch (error: any) {
      console.warn('Get messages API failed, returning empty list:', error.message)
      return { items: [], total: 0, page: 1, pageSize: 50, totalPages: 0 }
    }
  }

  /**
   * Send a message to a conversation
   */
  async sendMessage(conversationId: string, request: SendMessageRequest): Promise<Message> {
    try {
      // Transform to snake_case for backend API
      const apiRequest = {
        content: request.content,
        content_type: request.contentType || 'text'
      }
      const response = await this.client.post<ApiResponse<Message>>(
        `/conversations/${conversationId}/messages`,
        apiRequest
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Send message API failed:', error.message)
      throw error
    }
  }

  /**
   * Mark messages as read
   */
  async markMessagesAsRead(conversationId: string, messageIds?: string[]): Promise<void> {
    try {
      await this.client.put<ApiResponse<void>>(
        `/conversations/${conversationId}/read`,
        { messageIds }
      )
    } catch (error: any) {
      console.warn('Mark messages read API failed:', error.message)
    }
  }

  /**
   * Get unread message counts
   */
  async getUnreadCounts(): Promise<UnreadCounts> {
    try {
      const response = await this.client.get<ApiResponse<UnreadCounts>>(
        '/conversations/unread-counts'
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get unread counts API failed:', error.message)
      return { total: 0, byConversation: {} }
    }
  }

  /**
   * Add participant to conversation
   */
  async addParticipant(conversationId: string, userId: string, role: ParticipantRole = 'member'): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(
        `/conversations/${conversationId}/participants`,
        { userId, role }
      )
    } catch (error: any) {
      console.warn('Add participant API failed:', error.message)
      throw error
    }
  }

  /**
   * Remove participant from conversation
   */
  async removeParticipant(conversationId: string, userId: string): Promise<void> {
    try {
      await this.client.delete<ApiResponse<void>>(
        `/conversations/${conversationId}/participants/${userId}`
      )
    } catch (error: any) {
      console.warn('Remove participant API failed:', error.message)
      throw error
    }
  }

  /**
   * Mute a conversation
   */
  async muteConversation(conversationId: string): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(`/conversations/${conversationId}/mute`)
    } catch (error: any) {
      console.warn('Mute conversation API failed:', error.message)
    }
  }

  /**
   * Unmute a conversation
   */
  async unmuteConversation(conversationId: string): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(`/conversations/${conversationId}/unmute`)
    } catch (error: any) {
      console.warn('Unmute conversation API failed:', error.message)
    }
  }

  // ===== ANNOUNCEMENT ENDPOINTS =====

  /**
   * List announcements with optional filters
   */
  async listAnnouncements(filters?: AnnouncementFilters): Promise<PaginatedList<Announcement>> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<{ announcements: any[], pagination: { page: number, page_size: number, total: number } }>>(
        `/announcements?${queryParams}`
      )
      const data = handleApiResponse(response)

      console.log('listAnnouncements raw data:', data)

      // Transform snake_case to camelCase
      // New format uses data.items, legacy uses data.announcements with data.pagination
      const rawAnnouncements = data.items || data.announcements || []
      const annPagination = data.pagination || {}
      const announcements = rawAnnouncements.map(transformAnnouncementResponse)
      const annTotal = data.total ?? annPagination.total ?? 0
      const annPageSize = data.page_size ?? annPagination.page_size ?? 20

      return {
        items: announcements,
        total: annTotal,
        page: data.page ?? annPagination.page ?? 1,
        pageSize: annPageSize,
        totalPages: data.total_pages ?? Math.ceil(annTotal / annPageSize)
      }
    } catch (error: any) {
      console.warn('List announcements API failed, returning mock data:', error.message)
      return this.getMockAnnouncements(filters)
    }
  }

  /**
   * Get a single announcement by ID
   */
  async getAnnouncement(id: string): Promise<Announcement> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/announcements/${id}`
      )
      const data = handleApiResponse(response)
      return transformAnnouncementResponse(data)
    } catch (error: any) {
      console.warn('Get announcement API failed, returning mock data:', error.message)
      return this.getMockAnnouncement(id)
    }
  }

  /**
   * Create a new announcement (draft)
   */
  async createAnnouncement(request: CreateAnnouncementRequest): Promise<Announcement> {
    try {
      const response = await this.client.post<ApiResponse<any>>(
        '/announcements',
        request
      )
      const data = handleApiResponse(response)
      return transformAnnouncementResponse(data)
    } catch (error: any) {
      console.warn('Create announcement API failed:', error.message)
      throw error
    }
  }

  /**
   * Update an announcement
   */
  async updateAnnouncement(id: string, request: UpdateAnnouncementRequest): Promise<Announcement> {
    try {
      const response = await this.client.put<ApiResponse<any>>(
        `/announcements/${id}`,
        request
      )
      const data = handleApiResponse(response)
      return transformAnnouncementResponse(data)
    } catch (error: any) {
      console.warn('Update announcement API failed:', error.message)
      throw error
    }
  }

  /**
   * Delete an announcement
   */
  async deleteAnnouncement(id: string): Promise<void> {
    try {
      await this.client.delete<ApiResponse<void>>(`/announcements/${id}`)
    } catch (error: any) {
      console.warn('Delete announcement API failed:', error.message)
      throw error
    }
  }

  /**
   * Publish an announcement immediately
   */
  async publishAnnouncement(id: string): Promise<Announcement> {
    try {
      const response = await this.client.post<ApiResponse<any>>(
        `/announcements/${id}/publish`
      )
      const data = handleApiResponse(response)
      return transformAnnouncementResponse(data)
    } catch (error: any) {
      console.warn('Publish announcement API failed:', error.message)
      throw error
    }
  }

  /**
   * Schedule an announcement for later
   * Note: Uses the /publish endpoint with scheduled_at parameter
   */
  async scheduleAnnouncement(id: string, scheduledAt: string): Promise<Announcement> {
    try {
      // The backend /publish endpoint handles both immediate publishing and scheduling
      // When scheduled_at is provided, it schedules instead of publishing immediately
      const response = await this.client.post<ApiResponse<any>>(
        `/announcements/${id}/publish`,
        { scheduled_at: scheduledAt }
      )
      const data = handleApiResponse(response)
      return transformAnnouncementResponse(data)
    } catch (error: any) {
      console.warn('Schedule announcement API failed:', error.message)
      throw error
    }
  }

  /**
   * Cancel an announcement
   */
  async cancelAnnouncement(id: string): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(`/announcements/${id}/cancel`)
    } catch (error: any) {
      console.warn('Cancel announcement API failed:', error.message)
      throw error
    }
  }

  /**
   * Acknowledge an announcement
   */
  async acknowledgeAnnouncement(id: string, channel: DeliveryChannel = 'in_app'): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(
        `/announcements/${id}/acknowledge`,
        { channel }
      )
    } catch (error: any) {
      console.warn('Acknowledge announcement API failed:', error.message)
    }
  }

  /**
   * Get announcement analytics
   */
  async getAnnouncementAnalytics(id: string): Promise<AnnouncementAnalytics> {
    try {
      const response = await this.client.get<ApiResponse<AnnouncementAnalytics>>(
        `/announcements/${id}/analytics`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get announcement analytics API failed:', error.message)
      return {
        totalRecipients: 0,
        viewCount: 0,
        acknowledgmentCount: 0,
        deliveryStats: {} as Record<DeliveryChannel, { sent: number; delivered: number; failed: number }>
      }
    }
  }

  // ===== TEMPLATE ENDPOINTS =====

  /**
   * List templates with optional filters
   */
  async listTemplates(filters?: TemplateFilters): Promise<PaginatedList<MessageTemplate>> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<{ templates: any[], pagination: { page: number, page_size: number, total: number } }>>(
        `/message-templates?${queryParams}`
      )
      const data = handleApiResponse(response)

      console.log('listTemplates raw data:', data)

      // Transform snake_case to camelCase
      // New format uses data.items, legacy uses data.templates with data.pagination
      const rawTemplates = data.items || data.templates || []
      const tplPagination = data.pagination || {}
      const templates = rawTemplates.map(transformTemplateResponse)
      const tplTotal = data.total ?? tplPagination.total ?? 0
      const tplPageSize = data.page_size ?? tplPagination.page_size ?? 20

      return {
        items: templates,
        total: tplTotal,
        page: data.page ?? tplPagination.page ?? 1,
        pageSize: tplPageSize,
        totalPages: data.total_pages ?? Math.ceil(tplTotal / tplPageSize)
      }
    } catch (error: any) {
      console.warn('List templates API failed, returning mock data:', error.message)
      return this.getMockTemplates(filters)
    }
  }

  /**
   * Get a single template by ID
   */
  async getTemplate(id: string): Promise<MessageTemplate> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/message-templates/${id}`
      )
      const data = handleApiResponse(response)
      return transformTemplateResponse(data)
    } catch (error: any) {
      console.warn('Get template API failed, returning mock data:', error.message)
      return this.getMockTemplate(id)
    }
  }

  /**
   * Get a template by slug
   */
  async getTemplateBySlug(slug: string): Promise<MessageTemplate> {
    try {
      const response = await this.client.get<ApiResponse<MessageTemplate>>(
        `/message-templates/slug/${slug}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get template by slug API failed:', error.message)
      throw error
    }
  }

  /**
   * Create a new template
   */
  async createTemplate(request: CreateTemplateRequest): Promise<MessageTemplate> {
    try {
      const response = await this.client.post<ApiResponse<MessageTemplate>>(
        '/message-templates',
        request
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create template API failed:', error.message)
      throw error
    }
  }

  /**
   * Update a template
   */
  async updateTemplate(id: string, request: UpdateTemplateRequest): Promise<MessageTemplate> {
    try {
      const response = await this.client.put<ApiResponse<MessageTemplate>>(
        `/message-templates/${id}`,
        request
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update template API failed:', error.message)
      throw error
    }
  }

  /**
   * Delete a template
   */
  async deleteTemplate(id: string): Promise<void> {
    try {
      await this.client.delete<ApiResponse<void>>(`/message-templates/${id}`)
    } catch (error: any) {
      console.warn('Delete template API failed:', error.message)
      throw error
    }
  }

  /**
   * Render a template with variables
   */
  async renderTemplate(id: string, variables: Record<string, string>): Promise<RenderedTemplate> {
    try {
      const response = await this.client.post<ApiResponse<RenderedTemplate>>(
        `/message-templates/${id}/render`,
        { variables }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Render template API failed:', error.message)
      throw error
    }
  }

  /**
   * Duplicate a template
   */
  async duplicateTemplate(id: string, newName: string): Promise<MessageTemplate> {
    try {
      const response = await this.client.post<ApiResponse<MessageTemplate>>(
        `/message-templates/${id}/duplicate`,
        { name: newName }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Duplicate template API failed:', error.message)
      throw error
    }
  }

  /**
   * Activate a template
   */
  async activateTemplate(id: string): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(`/message-templates/${id}/activate`)
    } catch (error: any) {
      console.warn('Activate template API failed:', error.message)
      throw error
    }
  }

  /**
   * Deactivate a template
   */
  async deactivateTemplate(id: string): Promise<void> {
    try {
      await this.client.post<ApiResponse<void>>(`/message-templates/${id}/deactivate`)
    } catch (error: any) {
      console.warn('Deactivate template API failed:', error.message)
      throw error
    }
  }

  /**
   * Validate template variables
   */
  async validateTemplateVariables(id: string, variables: Record<string, string>): Promise<ValidationResult> {
    try {
      const response = await this.client.post<ApiResponse<ValidationResult>>(
        `/message-templates/${id}/validate`,
        { variables }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Validate template API failed:', error.message)
      return { valid: false, missingVariables: [], errors: [error.message] }
    }
  }

  /**
   * Get templates by category
   */
  async getTemplatesByCategory(category: TemplateCategory): Promise<MessageTemplate[]> {
    try {
      const response = await this.client.get<ApiResponse<MessageTemplate[]>>(
        `/message-templates/category/${category}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get templates by category API failed:', error.message)
      return []
    }
  }

  // ===== MOCK DATA METHODS =====

  private getMockConversations(_filters?: ConversationFilters): PaginatedList<Conversation> {
    const mockConversations: Conversation[] = [
      {
        id: 'conv-1',
        tenantId: 'tenant-1',
        subject: 'Maintenance Request - Unit 12A',
        type: 'support',
        status: 'active',
        contextType: 'maintenance_request',
        contextId: 'maint-123',
        participantCount: 3,
        messageCount: 5,
        lastMessageAt: new Date().toISOString(),
        createdAt: new Date(Date.now() - 86400000).toISOString(),
        updatedAt: new Date().toISOString(),
        participants: [
          { id: 'p-1', userId: 'user-1', userName: 'John Tenant', role: 'member', isMuted: false, joinedAt: new Date().toISOString() },
          { id: 'p-2', userId: 'user-2', userName: 'Jane Manager', role: 'admin', isMuted: false, joinedAt: new Date().toISOString() }
        ]
      },
      {
        id: 'conv-2',
        tenantId: 'tenant-1',
        subject: 'Rent Payment Question',
        type: 'direct',
        status: 'active',
        participantCount: 2,
        messageCount: 3,
        lastMessageAt: new Date(Date.now() - 3600000).toISOString(),
        createdAt: new Date(Date.now() - 172800000).toISOString(),
        updatedAt: new Date(Date.now() - 3600000).toISOString(),
        participants: [
          { id: 'p-3', userId: 'user-1', userName: 'John Tenant', role: 'member', isMuted: false, joinedAt: new Date().toISOString() },
          { id: 'p-4', userId: 'user-3', userName: 'Finance Team', role: 'admin', isMuted: false, joinedAt: new Date().toISOString() }
        ]
      }
    ]

    return {
      items: mockConversations,
      total: mockConversations.length,
      page: 1,
      pageSize: 20,
      totalPages: 1
    }
  }

  private getMockConversation(id: string): Conversation {
    return {
      id,
      tenantId: 'tenant-1',
      subject: 'Maintenance Request - Unit 12A',
      type: 'support',
      status: 'active',
      contextType: 'maintenance_request',
      contextId: 'maint-123',
      participantCount: 3,
      messageCount: 5,
      lastMessageAt: new Date().toISOString(),
      createdAt: new Date(Date.now() - 86400000).toISOString(),
      updatedAt: new Date().toISOString(),
      participants: [
        { id: 'p-1', userId: 'user-1', userName: 'John Tenant', role: 'member', isMuted: false, joinedAt: new Date().toISOString() },
        { id: 'p-2', userId: 'user-2', userName: 'Jane Manager', role: 'admin', isMuted: false, joinedAt: new Date().toISOString() }
      ]
    }
  }

  private getMockMessages(_conversationId: string): PaginatedList<Message> {
    const mockMessages: Message[] = [
      {
        id: 'msg-1',
        conversationId: 'conv-1',
        senderId: 'user-1',
        senderName: 'John Tenant',
        content: 'Hi, I have a heating issue in my unit.',
        contentType: 'text',
        isEdited: false,
        isDeleted: false,
        isSystemMessage: false,
        readBy: ['user-2'],
        attachments: [],
        createdAt: new Date(Date.now() - 86400000).toISOString()
      },
      {
        id: 'msg-2',
        conversationId: 'conv-1',
        senderId: 'user-2',
        senderName: 'Jane Manager',
        content: 'Thank you for reporting this. I\'ll send a technician today.',
        contentType: 'text',
        isEdited: false,
        isDeleted: false,
        isSystemMessage: false,
        readBy: ['user-1'],
        attachments: [],
        createdAt: new Date(Date.now() - 82800000).toISOString()
      }
    ]

    return {
      items: mockMessages,
      total: mockMessages.length,
      page: 1,
      pageSize: 50,
      totalPages: 1
    }
  }

  private getMockAnnouncements(_filters?: AnnouncementFilters): PaginatedList<Announcement> {
    const mockAnnouncements: Announcement[] = [
      {
        id: 'ann-1',
        tenantId: 'tenant-1',
        title: 'Holiday Office Hours',
        content: 'Our office will be closed from December 24-26. For emergencies, please call our 24/7 hotline.',
        priority: 'important',
        status: 'published',
        requiresAcknowledgment: false,
        viewCount: 45,
        acknowledgmentCount: 0,
        targetAudience: { type: 'all' },
        deliveryChannels: ['in_app', 'email'],
        publishedAt: new Date(Date.now() - 86400000).toISOString(),
        createdBy: 'admin-1',
        createdAt: new Date(Date.now() - 172800000).toISOString(),
        updatedAt: new Date(Date.now() - 86400000).toISOString()
      },
      {
        id: 'ann-2',
        tenantId: 'tenant-1',
        title: 'Scheduled Maintenance Notice',
        content: 'Water will be shut off on January 5th from 9 AM to 12 PM for pipe maintenance.',
        priority: 'urgent',
        status: 'scheduled',
        requiresAcknowledgment: true,
        viewCount: 0,
        acknowledgmentCount: 0,
        targetAudience: { type: 'specific_properties', propertyIds: ['prop-1', 'prop-2'] },
        deliveryChannels: ['in_app', 'email', 'sms'],
        scheduledFor: new Date(Date.now() + 259200000).toISOString(),
        createdBy: 'admin-1',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }
    ]

    return {
      items: mockAnnouncements,
      total: mockAnnouncements.length,
      page: 1,
      pageSize: 20,
      totalPages: 1
    }
  }

  private getMockAnnouncement(id: string): Announcement {
    return {
      id,
      tenantId: 'tenant-1',
      title: 'Holiday Office Hours',
      content: 'Our office will be closed from December 24-26. For emergencies, please call our 24/7 hotline.',
      priority: 'important',
      status: 'published',
      requiresAcknowledgment: false,
      viewCount: 45,
      acknowledgmentCount: 0,
      targetAudience: { type: 'all' },
      deliveryChannels: ['in_app', 'email'],
      publishedAt: new Date(Date.now() - 86400000).toISOString(),
      createdBy: 'admin-1',
      createdAt: new Date(Date.now() - 172800000).toISOString(),
      updatedAt: new Date(Date.now() - 86400000).toISOString()
    }
  }

  private getMockTemplates(_filters?: TemplateFilters): PaginatedList<MessageTemplate> {
    const mockTemplates: MessageTemplate[] = [
      {
        id: 'tpl-1',
        tenantId: 'tenant-1',
        name: 'Welcome New Tenant',
        slug: 'welcome-new-tenant',
        category: 'welcome',
        content: 'Dear {{tenant_name}},\n\nWelcome to {{property_name}}! We\'re excited to have you as our new resident.\n\nYour move-in date is {{move_in_date}}.\n\nBest regards,\n{{manager_name}}',
        subject: 'Welcome to {{property_name}}!',
        description: 'Welcome email for new tenants',
        contentType: 'text',
        variables: [
          { name: 'tenant_name', description: 'Tenant\'s full name', required: true },
          { name: 'property_name', description: 'Property name', required: true },
          { name: 'move_in_date', description: 'Move-in date', required: true },
          { name: 'manager_name', description: 'Property manager name', required: false, default: 'Property Management' }
        ],
        tags: ['welcome', 'onboarding'],
        isActive: true,
        isSystem: true,
        usageCount: 156,
        createdBy: 'system',
        createdAt: new Date(Date.now() - 31536000000).toISOString(),
        updatedAt: new Date(Date.now() - 2592000000).toISOString()
      },
      {
        id: 'tpl-2',
        tenantId: 'tenant-1',
        name: 'Rent Payment Reminder',
        slug: 'rent-payment-reminder',
        category: 'payment_reminder',
        content: 'Dear {{tenant_name}},\n\nThis is a friendly reminder that your rent payment of {{amount}} is due on {{due_date}}.\n\nPlease ensure payment is made on time to avoid any late fees.\n\nThank you,\n{{manager_name}}',
        subject: 'Rent Payment Reminder - Due {{due_date}}',
        description: 'Reminder email for upcoming rent payments',
        contentType: 'text',
        variables: [
          { name: 'tenant_name', description: 'Tenant\'s full name', required: true },
          { name: 'amount', description: 'Payment amount', required: true },
          { name: 'due_date', description: 'Payment due date', required: true },
          { name: 'manager_name', description: 'Property manager name', required: false, default: 'Property Management' }
        ],
        tags: ['payment', 'reminder', 'rent'],
        isActive: true,
        isSystem: true,
        usageCount: 892,
        createdBy: 'system',
        createdAt: new Date(Date.now() - 31536000000).toISOString(),
        updatedAt: new Date(Date.now() - 604800000).toISOString()
      }
    ]

    return {
      items: mockTemplates,
      total: mockTemplates.length,
      page: 1,
      pageSize: 20,
      totalPages: 1
    }
  }

  private getMockTemplate(id: string): MessageTemplate {
    return {
      id,
      tenantId: 'tenant-1',
      name: 'Welcome New Tenant',
      slug: 'welcome-new-tenant',
      category: 'welcome',
      content: 'Dear {{tenant_name}},\n\nWelcome to {{property_name}}! We\'re excited to have you as our new resident.\n\nYour move-in date is {{move_in_date}}.\n\nBest regards,\n{{manager_name}}',
      subject: 'Welcome to {{property_name}}!',
      description: 'Welcome email for new tenants',
      contentType: 'text',
      variables: [
        { name: 'tenant_name', description: 'Tenant\'s full name', required: true },
        { name: 'property_name', description: 'Property name', required: true },
        { name: 'move_in_date', description: 'Move-in date', required: true },
        { name: 'manager_name', description: 'Property manager name', required: false, default: 'Property Management' }
      ],
      tags: ['welcome', 'onboarding'],
      isActive: true,
      isSystem: true,
      usageCount: 156,
      createdBy: 'system',
      createdAt: new Date(Date.now() - 31536000000).toISOString(),
      updatedAt: new Date(Date.now() - 2592000000).toISOString()
    }
  }
}

// Export singleton instance
export const messagingApi = new MessagingApiService()
