/**
 * MAAGI Messaging Composables
 * Communication Center - Phase 6 Frontend Integration
 *
 * Provides reactive state management for conversations, announcements, and templates.
 */

import { ref, computed, readonly, watch, onUnmounted } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import {
  messagingApi,
  type Conversation,
  type Message,
  type Announcement,
  type MessageTemplate,
  type ConversationFilters,
  type AnnouncementFilters,
  type TemplateFilters,
  type CreateConversationRequest,
  type SendMessageRequest,
  type CreateAnnouncementRequest,
  type UpdateAnnouncementRequest,
  type CreateTemplateRequest,
  type UpdateTemplateRequest,
  type PaginatedList,
  type UnreadCounts,
  type DeliveryChannel,
  type TemplateCategory
} from '@/services/messagingApi'

// ===== CONVERSATIONS COMPOSABLE =====

export function useConversations() {
  // State
  const conversations = ref<Conversation[]>([])
  const currentConversation = ref<Conversation | null>(null)
  const messages = ref<Message[]>([])
  const unreadCounts = ref<UnreadCounts>({ total: 0, byConversation: {} })
  const pagination = ref({ page: 1, pageSize: 20, total: 0, totalPages: 1 })
  const filters = ref<ConversationFilters>({})
  const loading = ref(false)
  const messagesLoading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const activeConversations = computed(() =>
    conversations.value.filter(c => c.status === 'active')
  )

  const archivedConversations = computed(() =>
    conversations.value.filter(c => c.status === 'archived')
  )

  const totalUnread = computed(() => unreadCounts.value.total)

  const currentConversationUnread = computed(() => {
    if (!currentConversation.value) return 0
    return unreadCounts.value.byConversation[currentConversation.value.id] || 0
  })

  // Methods
  async function fetchConversations(newFilters?: ConversationFilters) {
    try {
      loading.value = true
      error.value = null

      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const result = await messagingApi.listConversations(filters.value)
      conversations.value = result.items
      pagination.value = {
        page: result.page,
        pageSize: result.pageSize,
        total: result.total,
        totalPages: result.totalPages
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch conversations'
      console.error('fetchConversations error:', err)
    } finally {
      loading.value = false
    }
  }

  async function selectConversation(conversationId: string) {
    try {
      loading.value = true
      error.value = null

      currentConversation.value = await messagingApi.getConversation(conversationId)
      await fetchMessages(conversationId)
      await markAsRead(conversationId)
    } catch (err: any) {
      error.value = err.message || 'Failed to load conversation'
      console.error('selectConversation error:', err)
    } finally {
      loading.value = false
    }
  }

  async function fetchMessages(conversationId: string, page = 1) {
    try {
      messagesLoading.value = true
      const result = await messagingApi.getMessages(conversationId, page)
      messages.value = result.items
    } catch (err: any) {
      console.error('fetchMessages error:', err)
    } finally {
      messagesLoading.value = false
    }
  }

  async function createConversation(request: CreateConversationRequest): Promise<Conversation | null> {
    try {
      loading.value = true
      error.value = null

      const conversation = await messagingApi.createConversation(request)
      conversations.value.unshift(conversation)
      return conversation
    } catch (err: any) {
      error.value = err.message || 'Failed to create conversation'
      console.error('createConversation error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function sendMessage(content: string, contentType: 'text' | 'html' | 'markdown' = 'text'): Promise<Message | null> {
    if (!currentConversation.value) return null

    try {
      const message = await messagingApi.sendMessage(currentConversation.value.id, {
        content,
        contentType
      })
      messages.value.push(message)

      // Update conversation's last message time
      if (currentConversation.value) {
        currentConversation.value.lastMessageAt = message.createdAt
        currentConversation.value.messageCount++
      }

      return message
    } catch (err: any) {
      error.value = err.message || 'Failed to send message'
      console.error('sendMessage error:', err)
      return null
    }
  }

  async function markAsRead(conversationId: string) {
    try {
      await messagingApi.markMessagesAsRead(conversationId)
      // Update local unread count
      if (unreadCounts.value.byConversation[conversationId]) {
        unreadCounts.value.total -= unreadCounts.value.byConversation[conversationId]
        unreadCounts.value.byConversation[conversationId] = 0
      }
    } catch (err: any) {
      console.error('markAsRead error:', err)
    }
  }

  async function archiveConversation(conversationId: string) {
    try {
      await messagingApi.archiveConversation(conversationId)
      const conv = conversations.value.find(c => c.id === conversationId)
      if (conv) {
        conv.status = 'archived'
      }
      if (currentConversation.value?.id === conversationId) {
        currentConversation.value = null
        messages.value = []
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to archive conversation'
      console.error('archiveConversation error:', err)
    }
  }

  async function fetchUnreadCounts() {
    try {
      unreadCounts.value = await messagingApi.getUnreadCounts()
    } catch (err: any) {
      console.error('fetchUnreadCounts error:', err)
    }
  }

  async function muteConversation(conversationId: string) {
    try {
      await messagingApi.muteConversation(conversationId)
    } catch (err: any) {
      console.error('muteConversation error:', err)
    }
  }

  async function unmuteConversation(conversationId: string) {
    try {
      await messagingApi.unmuteConversation(conversationId)
    } catch (err: any) {
      console.error('unmuteConversation error:', err)
    }
  }

  // Search with debounce
  const searchConversations = useDebounceFn((query: string) => {
    fetchConversations({ search: query })
  }, 300)

  function clearCurrentConversation() {
    currentConversation.value = null
    messages.value = []
  }

  return {
    // State
    conversations: readonly(conversations),
    currentConversation: readonly(currentConversation),
    messages: readonly(messages),
    unreadCounts: readonly(unreadCounts),
    pagination: readonly(pagination),
    filters,
    loading: readonly(loading),
    messagesLoading: readonly(messagesLoading),
    error: readonly(error),

    // Computed
    activeConversations,
    archivedConversations,
    totalUnread,
    currentConversationUnread,

    // Methods
    fetchConversations,
    selectConversation,
    fetchMessages,
    createConversation,
    sendMessage,
    markAsRead,
    archiveConversation,
    fetchUnreadCounts,
    muteConversation,
    unmuteConversation,
    searchConversations,
    clearCurrentConversation
  }
}

// ===== ANNOUNCEMENTS COMPOSABLE =====

export function useAnnouncements() {
  // State
  const announcements = ref<Announcement[]>([])
  const currentAnnouncement = ref<Announcement | null>(null)
  const pagination = ref({ page: 1, pageSize: 20, total: 0, totalPages: 1 })
  const filters = ref<AnnouncementFilters>({})
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const draftAnnouncements = computed(() =>
    announcements.value.filter(a => a.status === 'draft')
  )

  const scheduledAnnouncements = computed(() =>
    announcements.value.filter(a => a.status === 'scheduled')
  )

  const publishedAnnouncements = computed(() =>
    announcements.value.filter(a => a.status === 'published')
  )

  const urgentAnnouncements = computed(() =>
    announcements.value.filter(a => a.priority === 'urgent' && a.status === 'published')
  )

  // Methods
  async function fetchAnnouncements(newFilters?: AnnouncementFilters) {
    try {
      loading.value = true
      error.value = null

      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const result = await messagingApi.listAnnouncements(filters.value)
      announcements.value = result.items
      pagination.value = {
        page: result.page,
        pageSize: result.pageSize,
        total: result.total,
        totalPages: result.totalPages
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch announcements'
      console.error('fetchAnnouncements error:', err)
    } finally {
      loading.value = false
    }
  }

  async function selectAnnouncement(announcementId: string) {
    try {
      loading.value = true
      error.value = null
      currentAnnouncement.value = await messagingApi.getAnnouncement(announcementId)
    } catch (err: any) {
      error.value = err.message || 'Failed to load announcement'
      console.error('selectAnnouncement error:', err)
    } finally {
      loading.value = false
    }
  }

  async function createAnnouncement(request: CreateAnnouncementRequest): Promise<Announcement | null> {
    try {
      loading.value = true
      error.value = null

      const announcement = await messagingApi.createAnnouncement(request)
      announcements.value.unshift(announcement)
      return announcement
    } catch (err: any) {
      error.value = err.message || 'Failed to create announcement'
      console.error('createAnnouncement error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function updateAnnouncement(id: string, request: UpdateAnnouncementRequest): Promise<Announcement | null> {
    try {
      loading.value = true
      error.value = null

      const announcement = await messagingApi.updateAnnouncement(id, request)
      const index = announcements.value.findIndex(a => a.id === id)
      if (index !== -1) {
        announcements.value[index] = announcement
      }
      if (currentAnnouncement.value?.id === id) {
        currentAnnouncement.value = announcement
      }
      return announcement
    } catch (err: any) {
      error.value = err.message || 'Failed to update announcement'
      console.error('updateAnnouncement error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function deleteAnnouncement(id: string): Promise<boolean> {
    try {
      loading.value = true
      error.value = null

      await messagingApi.deleteAnnouncement(id)
      announcements.value = announcements.value.filter(a => a.id !== id)
      if (currentAnnouncement.value?.id === id) {
        currentAnnouncement.value = null
      }
      return true
    } catch (err: any) {
      error.value = err.message || 'Failed to delete announcement'
      console.error('deleteAnnouncement error:', err)
      return false
    } finally {
      loading.value = false
    }
  }

  async function publishAnnouncement(id: string): Promise<Announcement | null> {
    try {
      loading.value = true
      error.value = null

      const announcement = await messagingApi.publishAnnouncement(id)
      const index = announcements.value.findIndex(a => a.id === id)
      if (index !== -1) {
        announcements.value[index] = announcement
      }
      if (currentAnnouncement.value?.id === id) {
        currentAnnouncement.value = announcement
      }
      return announcement
    } catch (err: any) {
      error.value = err.message || 'Failed to publish announcement'
      console.error('publishAnnouncement error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function scheduleAnnouncement(id: string, scheduledFor: string): Promise<Announcement | null> {
    try {
      loading.value = true
      error.value = null

      const announcement = await messagingApi.scheduleAnnouncement(id, scheduledFor)
      const index = announcements.value.findIndex(a => a.id === id)
      if (index !== -1) {
        announcements.value[index] = announcement
      }
      if (currentAnnouncement.value?.id === id) {
        currentAnnouncement.value = announcement
      }
      return announcement
    } catch (err: any) {
      error.value = err.message || 'Failed to schedule announcement'
      console.error('scheduleAnnouncement error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function cancelAnnouncement(id: string): Promise<boolean> {
    try {
      loading.value = true
      error.value = null

      await messagingApi.cancelAnnouncement(id)
      const index = announcements.value.findIndex(a => a.id === id)
      if (index !== -1) {
        announcements.value[index].status = 'cancelled'
      }
      if (currentAnnouncement.value?.id === id) {
        currentAnnouncement.value.status = 'cancelled'
      }
      return true
    } catch (err: any) {
      error.value = err.message || 'Failed to cancel announcement'
      console.error('cancelAnnouncement error:', err)
      return false
    } finally {
      loading.value = false
    }
  }

  async function acknowledgeAnnouncement(id: string, channel: DeliveryChannel = 'in_app') {
    try {
      await messagingApi.acknowledgeAnnouncement(id, channel)
    } catch (err: any) {
      console.error('acknowledgeAnnouncement error:', err)
    }
  }

  async function getAnalytics(id: string) {
    try {
      return await messagingApi.getAnnouncementAnalytics(id)
    } catch (err: any) {
      console.error('getAnalytics error:', err)
      return null
    }
  }

  // Search with debounce
  const searchAnnouncements = useDebounceFn((query: string) => {
    fetchAnnouncements({ search: query })
  }, 300)

  function clearCurrentAnnouncement() {
    currentAnnouncement.value = null
  }

  return {
    // State
    announcements: readonly(announcements),
    currentAnnouncement: readonly(currentAnnouncement),
    pagination: readonly(pagination),
    filters,
    loading: readonly(loading),
    error: readonly(error),

    // Computed
    draftAnnouncements,
    scheduledAnnouncements,
    publishedAnnouncements,
    urgentAnnouncements,

    // Methods
    fetchAnnouncements,
    selectAnnouncement,
    createAnnouncement,
    updateAnnouncement,
    deleteAnnouncement,
    publishAnnouncement,
    scheduleAnnouncement,
    cancelAnnouncement,
    acknowledgeAnnouncement,
    getAnalytics,
    searchAnnouncements,
    clearCurrentAnnouncement
  }
}

// ===== MESSAGE TEMPLATES COMPOSABLE =====

export function useMessageTemplates() {
  // State
  const templates = ref<MessageTemplate[]>([])
  const currentTemplate = ref<MessageTemplate | null>(null)
  const pagination = ref({ page: 1, pageSize: 20, total: 0, totalPages: 1 })
  const filters = ref<TemplateFilters>({})
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const activeTemplates = computed(() =>
    templates.value.filter(t => t.isActive)
  )

  const systemTemplates = computed(() =>
    templates.value.filter(t => t.isSystem)
  )

  const customTemplates = computed(() =>
    templates.value.filter(t => !t.isSystem)
  )

  const templatesByCategory = computed(() => {
    const grouped: Record<string, MessageTemplate[]> = {}
    templates.value.forEach(t => {
      if (!grouped[t.category]) {
        grouped[t.category] = []
      }
      grouped[t.category].push(t)
    })
    return grouped
  })

  // Methods
  async function fetchTemplates(newFilters?: TemplateFilters) {
    try {
      loading.value = true
      error.value = null

      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const result = await messagingApi.listTemplates(filters.value)
      templates.value = result.items
      pagination.value = {
        page: result.page,
        pageSize: result.pageSize,
        total: result.total,
        totalPages: result.totalPages
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch templates'
      console.error('fetchTemplates error:', err)
    } finally {
      loading.value = false
    }
  }

  async function selectTemplate(templateId: string) {
    try {
      loading.value = true
      error.value = null
      currentTemplate.value = await messagingApi.getTemplate(templateId)
    } catch (err: any) {
      error.value = err.message || 'Failed to load template'
      console.error('selectTemplate error:', err)
    } finally {
      loading.value = false
    }
  }

  async function getTemplateBySlug(slug: string): Promise<MessageTemplate | null> {
    try {
      return await messagingApi.getTemplateBySlug(slug)
    } catch (err: any) {
      console.error('getTemplateBySlug error:', err)
      return null
    }
  }

  async function createTemplate(request: CreateTemplateRequest): Promise<MessageTemplate | null> {
    try {
      loading.value = true
      error.value = null

      const template = await messagingApi.createTemplate(request)
      templates.value.unshift(template)
      return template
    } catch (err: any) {
      error.value = err.message || 'Failed to create template'
      console.error('createTemplate error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function updateTemplate(id: string, request: UpdateTemplateRequest): Promise<MessageTemplate | null> {
    try {
      loading.value = true
      error.value = null

      const template = await messagingApi.updateTemplate(id, request)
      const index = templates.value.findIndex(t => t.id === id)
      if (index !== -1) {
        templates.value[index] = template
      }
      if (currentTemplate.value?.id === id) {
        currentTemplate.value = template
      }
      return template
    } catch (err: any) {
      error.value = err.message || 'Failed to update template'
      console.error('updateTemplate error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function deleteTemplate(id: string): Promise<boolean> {
    try {
      loading.value = true
      error.value = null

      await messagingApi.deleteTemplate(id)
      templates.value = templates.value.filter(t => t.id !== id)
      if (currentTemplate.value?.id === id) {
        currentTemplate.value = null
      }
      return true
    } catch (err: any) {
      error.value = err.message || 'Failed to delete template'
      console.error('deleteTemplate error:', err)
      return false
    } finally {
      loading.value = false
    }
  }

  async function renderTemplate(id: string, variables: Record<string, string>) {
    try {
      return await messagingApi.renderTemplate(id, variables)
    } catch (err: any) {
      error.value = err.message || 'Failed to render template'
      console.error('renderTemplate error:', err)
      return null
    }
  }

  async function duplicateTemplate(id: string, newName: string): Promise<MessageTemplate | null> {
    try {
      loading.value = true
      error.value = null

      const template = await messagingApi.duplicateTemplate(id, newName)
      templates.value.unshift(template)
      return template
    } catch (err: any) {
      error.value = err.message || 'Failed to duplicate template'
      console.error('duplicateTemplate error:', err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function activateTemplate(id: string): Promise<boolean> {
    try {
      await messagingApi.activateTemplate(id)
      const template = templates.value.find(t => t.id === id)
      if (template) {
        template.isActive = true
      }
      if (currentTemplate.value?.id === id) {
        currentTemplate.value.isActive = true
      }
      return true
    } catch (err: any) {
      error.value = err.message || 'Failed to activate template'
      console.error('activateTemplate error:', err)
      return false
    }
  }

  async function deactivateTemplate(id: string): Promise<boolean> {
    try {
      await messagingApi.deactivateTemplate(id)
      const template = templates.value.find(t => t.id === id)
      if (template) {
        template.isActive = false
      }
      if (currentTemplate.value?.id === id) {
        currentTemplate.value.isActive = false
      }
      return true
    } catch (err: any) {
      error.value = err.message || 'Failed to deactivate template'
      console.error('deactivateTemplate error:', err)
      return false
    }
  }

  async function validateVariables(id: string, variables: Record<string, string>) {
    try {
      return await messagingApi.validateTemplateVariables(id, variables)
    } catch (err: any) {
      console.error('validateVariables error:', err)
      return { valid: false, missingVariables: [], errors: [err.message] }
    }
  }

  async function fetchByCategory(category: TemplateCategory) {
    try {
      return await messagingApi.getTemplatesByCategory(category)
    } catch (err: any) {
      console.error('fetchByCategory error:', err)
      return []
    }
  }

  // Search with debounce
  const searchTemplates = useDebounceFn((query: string) => {
    fetchTemplates({ search: query })
  }, 300)

  function clearCurrentTemplate() {
    currentTemplate.value = null
  }

  return {
    // State
    templates: readonly(templates),
    currentTemplate: readonly(currentTemplate),
    pagination: readonly(pagination),
    filters,
    loading: readonly(loading),
    error: readonly(error),

    // Computed
    activeTemplates,
    systemTemplates,
    customTemplates,
    templatesByCategory,

    // Methods
    fetchTemplates,
    selectTemplate,
    getTemplateBySlug,
    createTemplate,
    updateTemplate,
    deleteTemplate,
    renderTemplate,
    duplicateTemplate,
    activateTemplate,
    deactivateTemplate,
    validateVariables,
    fetchByCategory,
    searchTemplates,
    clearCurrentTemplate
  }
}
