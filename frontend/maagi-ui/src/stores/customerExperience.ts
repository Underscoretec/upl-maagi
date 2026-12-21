/**
 * MAAGI Customer Experience Store
 * Phase 2: Customer Experience Platform
 * 
 * This store manages all customer experience state including onboarding workflows,
 * communication center, notifications, portal sessions, and document management.
 */

import { defineStore } from 'pinia'
import { ref, computed, toRefs } from 'vue'
import { CustomerExperienceService } from '@/services/customerExperienceService'
import type {
  TenantOnboardingWorkflow,
  OnboardingTemplate,
  CreateOnboardingWorkflowRequest,
  UpdateOnboardingDataRequest,
  CommunicationCenter,
  CommunicationChannel,
  Conversation,
  Message,
  SendMessageRequest,
  NotificationCenter,
  Notification,
  CreateNotificationRequest,
  NotificationPreferences,
  PortalConfiguration,
  PortalSession,
  DocumentLibrary,
  Document,
  UploadDocumentRequest,
  OnboardingStatus,
  PortalType
} from '@/types/customerExperience'

interface CustomerExperienceState {
  // Onboarding
  onboardingWorkflows: TenantOnboardingWorkflow[]
  onboardingTemplates: OnboardingTemplate[]
  currentWorkflow: TenantOnboardingWorkflow | null
  
  // Communication
  communicationCenter: CommunicationCenter | null
  conversations: Conversation[]
  currentConversation: Conversation | null
  unreadMessages: number
  
  // Notifications
  notificationCenter: NotificationCenter | null
  notifications: Notification[]
  unreadNotifications: number
  
  // Portals
  portalConfigurations: PortalConfiguration[]
  currentPortalSession: PortalSession | null
  
  // Documents
  documentLibraries: DocumentLibrary[]
  currentLibrary: DocumentLibrary | null
  recentDocuments: Document[]
  
  // UI State
  loading: boolean
  error: string | null
  
  // Filters
  filters: {
    onboarding: {
      status: OnboardingStatus | null
      dateRange: { start: string; end: string } | null
    }
    notifications: {
      category: string | null
      isRead: boolean | null
    }
    documents: {
      category: string | null
      tags: string[]
    }
  }
}

export const useCustomerExperienceStore = defineStore('customerExperience', () => {
  // ===== STATE =====
  
  const state = ref<CustomerExperienceState>({
    // Onboarding
    onboardingWorkflows: [],
    onboardingTemplates: [],
    currentWorkflow: null,
    
    // Communication
    communicationCenter: null,
    conversations: [],
    currentConversation: null,
    unreadMessages: 0,
    
    // Notifications
    notificationCenter: null,
    notifications: [],
    unreadNotifications: 0,
    
    // Portals
    portalConfigurations: [],
    currentPortalSession: null,
    
    // Documents
    documentLibraries: [],
    currentLibrary: null,
    recentDocuments: [],
    
    // UI State
    loading: false,
    error: null,
    
    // Filters
    filters: {
      onboarding: {
        status: null,
        dateRange: null
      },
      notifications: {
        category: null,
        isRead: null
      },
      documents: {
        category: null,
        tags: []
      }
    }
  })

  // ===== GETTERS =====

  // Onboarding getters
  const activeWorkflows = computed(() => 
    state.value.onboardingWorkflows.filter(w => 
      ['IN_PROGRESS', 'PENDING_REVIEW', 'PENDING_APPROVAL'].includes(w.status)
    )
  )

  const completedWorkflows = computed(() =>
    state.value.onboardingWorkflows.filter(w => w.status === 'COMPLETED')
  )

  const overDueWorkflows = computed(() =>
    state.value.onboardingWorkflows.filter(w => {
      if (w.status === 'COMPLETED' || !w.estimatedCompletionDate) return false
      return new Date(w.estimatedCompletionDate) < new Date()
    })
  )

  // Communication getters
  const unreadConversations = computed(() =>
    state.value.conversations.filter(c => 
      c.messages.some(m => !m.readAt && m.senderType !== 'TENANT')
    )
  )

  const urgentMessages = computed(() =>
    state.value.conversations.flatMap(c => c.messages)
      .filter(m => m.priority === 'URGENT' && !m.readAt)
  )

  // Notification getters
  const unreadNotificationsList = computed(() =>
    state.value.notifications.filter(n => !n.readAt)
  )

  const urgentNotifications = computed(() =>
    state.value.notifications.filter(n => 
      n.priority === 'URGENT' && n.status !== 'READ'
    )
  )

  const notificationsByCategory = computed(() => {
    const grouped: Record<string, Notification[]> = {}
    state.value.notifications.forEach(notification => {
      if (!grouped[notification.category]) {
        grouped[notification.category] = []
      }
      grouped[notification.category].push(notification)
    })
    return grouped
  })

  // Document getters
  const documentsByCategory = computed(() => {
    if (!state.value.currentLibrary) return {}
    
    const grouped: Record<string, Document[]> = {}
    state.value.currentLibrary.documents.forEach(doc => {
      const category = doc.category.name
      if (!grouped[category]) {
        grouped[category] = []
      }
      grouped[category].push(doc)
    })
    return grouped
  })

  const storageUsagePercentage = computed(() => {
    if (!state.value.currentLibrary) return 0
    return (state.value.currentLibrary.currentStorageUsed / state.value.currentLibrary.maxStorageSize) * 100
  })

  // ===== UTILITY FUNCTIONS =====

  const setLoading = (loading: boolean) => {
    state.value.loading = loading
  }

  const setError = (error: string | null) => {
    state.value.error = error
  }

  const clearError = () => {
    state.value.error = null
  }

  // ===== ONBOARDING ACTIONS =====

  const createOnboardingWorkflow = async (request: CreateOnboardingWorkflowRequest): Promise<TenantOnboardingWorkflow> => {
    try {
      setLoading(true)
      clearError()

      const workflow = await CustomerExperienceService.createOnboardingWorkflow(request)
      state.value.onboardingWorkflows.push(workflow)
      state.value.currentWorkflow = workflow

      return workflow
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to create onboarding workflow'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const fetchOnboardingWorkflows = async (filters?: {
    status?: OnboardingStatus
    tenantId?: string
    propertyId?: string
  }) => {
    try {
      setLoading(true)
      clearError()

      const workflows = await CustomerExperienceService.fetchOnboardingWorkflows(filters)
      state.value.onboardingWorkflows = workflows
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch onboarding workflows'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const updateOnboardingData = async (request: UpdateOnboardingDataRequest): Promise<TenantOnboardingWorkflow> => {
    try {
      setLoading(true)
      clearError()

      const workflow = await CustomerExperienceService.updateOnboardingData(request)
      
      // Update workflow in state
      const index = state.value.onboardingWorkflows.findIndex(w => w.id === workflow.id)
      if (index !== -1) {
        state.value.onboardingWorkflows[index] = workflow
      }
      
      if (state.value.currentWorkflow?.id === workflow.id) {
        state.value.currentWorkflow = workflow
      }

      return workflow
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to update onboarding data'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const fetchOnboardingTemplates = async () => {
    try {
      setLoading(true)
      clearError()

      const templates = await CustomerExperienceService.getOnboardingTemplates()
      state.value.onboardingTemplates = templates
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch onboarding templates'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const setCurrentWorkflow = (workflow: TenantOnboardingWorkflow | null) => {
    state.value.currentWorkflow = workflow
  }

  // ===== COMMUNICATION ACTIONS =====

  const fetchCommunicationCenter = async (userId: string) => {
    try {
      setLoading(true)
      clearError()

      const center = await CustomerExperienceService.getCommunicationCenter(userId)
      state.value.communicationCenter = center
      state.value.unreadMessages = center.unreadCount
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch communication center'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const fetchConversation = async (conversationId: string): Promise<Conversation> => {
    try {
      setLoading(true)
      clearError()

      const conversation = await CustomerExperienceService.getConversation(conversationId)
      
      // Update or add conversation to state
      const index = state.value.conversations.findIndex(c => c.id === conversationId)
      if (index !== -1) {
        state.value.conversations[index] = conversation
      } else {
        state.value.conversations.push(conversation)
      }

      state.value.currentConversation = conversation
      return conversation
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch conversation'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const sendMessage = async (request: SendMessageRequest): Promise<Message> => {
    try {
      clearError()

      const message = await CustomerExperienceService.sendMessage(request)
      
      // Add message to current conversation
      if (state.value.currentConversation?.id === request.conversationId) {
        state.value.currentConversation.messages.push(message)
        state.value.currentConversation.messageCount += 1
        state.value.currentConversation.lastMessageAt = message.createdAt
      }

      return message
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to send message'
      setError(message)
      throw error
    }
  }

  const setCurrentConversation = (conversation: Conversation | null) => {
    state.value.currentConversation = conversation
  }

  const addConversation = (conversation: Conversation) => {
    // Check if conversation already exists
    const existingIndex = state.value.conversations.findIndex(c => c.id === conversation.id)
    if (existingIndex === -1) {
      // Add to the beginning of the list
      state.value.conversations.unshift(conversation)
    } else {
      // Update existing
      state.value.conversations[existingIndex] = conversation
    }
  }

  // ===== NOTIFICATION ACTIONS =====

  const fetchNotificationCenter = async (userId: string) => {
    try {
      setLoading(true)
      clearError()

      const center = await CustomerExperienceService.getNotificationCenter(userId)
      state.value.notificationCenter = center
      state.value.notifications = center.notifications
      state.value.unreadNotifications = center.unreadCount
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch notification center'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const createNotification = async (request: CreateNotificationRequest): Promise<Notification> => {
    try {
      clearError()

      const notification = await CustomerExperienceService.createNotification(request)
      state.value.notifications.unshift(notification)
      
      if (!notification.readAt) {
        state.value.unreadNotifications += 1
      }

      return notification
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to create notification'
      setError(message)
      throw error
    }
  }

  const markNotificationAsRead = async (notificationId: string) => {
    try {
      await CustomerExperienceService.markNotificationAsRead(notificationId)
      
      // Update notification in state
      const notification = state.value.notifications.find(n => n.id === notificationId)
      if (notification && !notification.readAt) {
        notification.readAt = new Date().toISOString()
        notification.status = 'READ'
        state.value.unreadNotifications = Math.max(0, state.value.unreadNotifications - 1)
      }
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to mark notification as read'
      setError(message)
      throw error
    }
  }

  const updateNotificationPreferences = async (userId: string, preferences: NotificationPreferences) => {
    try {
      setLoading(true)
      clearError()

      const updated = await CustomerExperienceService.updateNotificationPreferences(userId, preferences)
      
      if (state.value.notificationCenter) {
        state.value.notificationCenter.preferences = updated
      }
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to update notification preferences'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  // ===== PORTAL ACTIONS =====

  const fetchPortalConfiguration = async (portalType: PortalType, tenantId: string) => {
    try {
      setLoading(true)
      clearError()

      const config = await CustomerExperienceService.getPortalConfiguration(portalType, tenantId)
      
      // Update or add configuration to state
      const index = state.value.portalConfigurations.findIndex(c => c.id === config.id)
      if (index !== -1) {
        state.value.portalConfigurations[index] = config
      } else {
        state.value.portalConfigurations.push(config)
      }
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch portal configuration'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const createPortalSession = async (userId: string, userType: 'OWNER' | 'TENANT', portalId: string) => {
    try {
      setLoading(true)
      clearError()

      const session = await CustomerExperienceService.createPortalSession(userId, userType, portalId)
      state.value.currentPortalSession = session
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to create portal session'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  // ===== DOCUMENT ACTIONS =====

  const fetchDocumentLibrary = async (entityId: string, entityType: 'TENANT' | 'OWNER' | 'PROPERTY') => {
    try {
      setLoading(true)
      clearError()

      const library = await CustomerExperienceService.getDocumentLibrary(entityId, entityType)
      
      // Update or add library to state
      const index = state.value.documentLibraries.findIndex(l => l.id === library.id)
      if (index !== -1) {
        state.value.documentLibraries[index] = library
      } else {
        state.value.documentLibraries.push(library)
      }
      
      state.value.currentLibrary = library
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch document library'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const uploadDocument = async (request: UploadDocumentRequest): Promise<Document> => {
    try {
      clearError()

      const document = await CustomerExperienceService.uploadDocument(request)
      
      // Add document to current library
      if (state.value.currentLibrary?.id === request.libraryId) {
        state.value.currentLibrary.documents.push(document)
        state.value.currentLibrary.currentStorageUsed += document.fileSize
      }
      
      // Add to recent documents
      state.value.recentDocuments.unshift(document)
      if (state.value.recentDocuments.length > 10) {
        state.value.recentDocuments.pop()
      }

      return document
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to upload document'
      setError(message)
      throw error
    }
  }

  const deleteDocument = async (documentId: string) => {
    try {
      await CustomerExperienceService.deleteDocument(documentId)
      
      // Remove from current library
      if (state.value.currentLibrary) {
        const index = state.value.currentLibrary.documents.findIndex(d => d.id === documentId)
        if (index !== -1) {
          const document = state.value.currentLibrary.documents[index]
          state.value.currentLibrary.documents.splice(index, 1)
          state.value.currentLibrary.currentStorageUsed -= document.fileSize
        }
      }
      
      // Remove from recent documents
      const recentIndex = state.value.recentDocuments.findIndex(d => d.id === documentId)
      if (recentIndex !== -1) {
        state.value.recentDocuments.splice(recentIndex, 1)
      }
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to delete document'
      setError(message)
      throw error
    }
  }

  const setCurrentLibrary = (library: DocumentLibrary | null) => {
    state.value.currentLibrary = library
  }

  // ===== DASHBOARD ACTIONS =====

  const fetchDashboardData = async (userId: string, userType: 'TENANT' | 'OWNER') => {
    try {
      setLoading(true)
      clearError()

      const data = await CustomerExperienceService.fetchDashboardData(userId, userType)
      
      // Update relevant state
      if (data.notifications) {
        state.value.notificationCenter = data.notifications
        state.value.notifications = data.notifications.notifications
        state.value.unreadNotifications = data.notifications.unreadCount
      }
      
      if (data.communication) {
        state.value.communicationCenter = data.communication
        state.value.unreadMessages = data.communication.unreadCount
      }
      
      if (data.documents) {
        state.value.currentLibrary = data.documents
      }
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to fetch dashboard data'
      setError(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  // ===== FILTER ACTIONS =====

  const updateOnboardingFilter = (filter: Partial<CustomerExperienceState['filters']['onboarding']>) => {
    state.value.filters.onboarding = { ...state.value.filters.onboarding, ...filter }
  }

  const updateNotificationFilter = (filter: Partial<CustomerExperienceState['filters']['notifications']>) => {
    state.value.filters.notifications = { ...state.value.filters.notifications, ...filter }
  }

  const updateDocumentFilter = (filter: Partial<CustomerExperienceState['filters']['documents']>) => {
    state.value.filters.documents = { ...state.value.filters.documents, ...filter }
  }

  const clearFilters = () => {
    state.value.filters = {
      onboarding: { status: null, dateRange: null },
      notifications: { category: null, isRead: null },
      documents: { category: null, tags: [] }
    }
  }

  // ===== RETURN STORE =====

  return {
    // State (as refs so reassignments inside actions stay reactive for consumers)
    ...toRefs(state.value),
    
    // Getters
    activeWorkflows,
    completedWorkflows,
    overDueWorkflows,
    unreadConversations,
    urgentMessages,
    unreadNotificationsList,
    urgentNotifications,
    notificationsByCategory,
    documentsByCategory,
    storageUsagePercentage,
    
    // Actions
    // Onboarding
    createOnboardingWorkflow,
    fetchOnboardingWorkflows,
    updateOnboardingData,
    fetchOnboardingTemplates,
    setCurrentWorkflow,
    
    // Communication
    fetchCommunicationCenter,
    fetchConversation,
    sendMessage,
    setCurrentConversation,
    addConversation,
    
    // Notifications
    fetchNotificationCenter,
    createNotification,
    markNotificationAsRead,
    updateNotificationPreferences,
    
    // Portals
    fetchPortalConfiguration,
    createPortalSession,
    
    // Documents
    fetchDocumentLibrary,
    uploadDocument,
    deleteDocument,
    setCurrentLibrary,
    
    // Dashboard
    fetchDashboardData,
    
    // Filters
    updateOnboardingFilter,
    updateNotificationFilter,
    updateDocumentFilter,
    clearFilters,
    
    // Utilities
    setLoading,
    setError,
    clearError
  }
})