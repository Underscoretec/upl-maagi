/* eslint-disable @typescript-eslint/no-explicit-any -- loose mock fixtures */
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useCustomerExperienceStore } from '../customerExperience'
import { CustomerExperienceService } from '@/services/customerExperienceService'
import type {
  TenantOnboardingWorkflow,
  CommunicationCenter,
  NotificationCenter,
  Notification,
  Conversation,
  Message,
  DocumentLibrary,
  Document,
  PortalConfiguration,
  PortalSession
} from '@/types/customerExperience'

// Mock the service
vi.mock('@/services/customerExperienceService')

const service = vi.mocked(CustomerExperienceService)

describe('Customer Experience Store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  describe('initial state', () => {
    it('starts with correct initial state', () => {
      const store = useCustomerExperienceStore()

      expect(store.onboardingWorkflows).toEqual([])
      expect(store.onboardingTemplates).toEqual([])
      expect(store.currentWorkflow).toBeNull()
      expect(store.communicationCenter).toBeNull()
      expect(store.conversations).toEqual([])
      expect(store.notificationCenter).toBeNull()
      expect(store.notifications).toEqual([])
      expect(store.unreadNotifications).toBe(0)
      expect(store.portalConfigurations).toEqual([])
      expect(store.documentLibraries).toEqual([])
      expect(store.currentLibrary).toBeNull()
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })
  })

  describe('computed properties', () => {
    it('calculates active workflows correctly', () => {
      const store = useCustomerExperienceStore()

      store.onboardingWorkflows = [
        { id: '1', status: 'IN_PROGRESS' },
        { id: '2', status: 'COMPLETED' },
        { id: '3', status: 'PENDING_REVIEW' },
        { id: '4', status: 'CANCELLED' }
      ] as TenantOnboardingWorkflow[]

      expect(store.activeWorkflows.map(w => w.id)).toEqual(['1', '3'])
      expect(store.completedWorkflows.map(w => w.id)).toEqual(['2'])
    })

    it('lists unread notifications and urgent ones', () => {
      const store = useCustomerExperienceStore()

      store.notifications = [
        { id: '1', readAt: null, priority: 'URGENT', status: 'DELIVERED', category: 'FINANCIAL' },
        { id: '2', readAt: '2025-01-01T00:00:00Z', priority: 'URGENT', status: 'READ', category: 'FINANCIAL' },
        { id: '3', readAt: null, priority: 'LOW', status: 'DELIVERED', category: 'SYSTEM' }
      ] as unknown as Notification[]

      expect(store.unreadNotificationsList.map(n => n.id)).toEqual(['1', '3'])
      expect(store.urgentNotifications.map(n => n.id)).toEqual(['1'])
      expect(Object.keys(store.notificationsByCategory).sort()).toEqual(['FINANCIAL', 'SYSTEM'])
      expect(store.notificationsByCategory.FINANCIAL).toHaveLength(2)
    })

    it('returns 0 storage usage when there is no current library', () => {
      const store = useCustomerExperienceStore()

      expect(store.storageUsagePercentage).toBe(0)
      expect(store.documentsByCategory).toEqual({})
    })

    it('computes storage usage percentage for the current library', () => {
      const store = useCustomerExperienceStore()

      store.currentLibrary = {
        id: 'lib', documents: [], currentStorageUsed: 256, maxStorageSize: 1024
      } as unknown as DocumentLibrary

      expect(store.storageUsagePercentage).toBe(25)
    })
  })

  describe('onboarding workflows', () => {
    it('fetches onboarding workflows successfully', async () => {
      const mockWorkflows = [{ id: '1', tenantId: 'tenant1', status: 'IN_PROGRESS' }] as TenantOnboardingWorkflow[]
      service.fetchOnboardingWorkflows.mockResolvedValue(mockWorkflows)

      const store = useCustomerExperienceStore()
      await store.fetchOnboardingWorkflows()

      expect(service.fetchOnboardingWorkflows).toHaveBeenCalled()
      expect(store.onboardingWorkflows).toEqual(mockWorkflows)
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })

    it('records the error and rethrows when fetching workflows fails', async () => {
      service.fetchOnboardingWorkflows.mockRejectedValue(new Error('Failed to fetch workflows'))

      const store = useCustomerExperienceStore()
      await expect(store.fetchOnboardingWorkflows()).rejects.toThrow('Failed to fetch workflows')

      expect(store.error).toBe('Failed to fetch workflows')
      expect(store.loading).toBe(false)
    })

    it('creates onboarding workflow and makes it current', async () => {
      const request = { tenantId: 'tenant_123', propertyId: 'property_123', templateId: 'template_123' }
      const mockWorkflow = { id: 'workflow_new', ...request, status: 'IN_PROGRESS' } as TenantOnboardingWorkflow
      service.createOnboardingWorkflow.mockResolvedValue(mockWorkflow)

      const store = useCustomerExperienceStore()
      const result = await store.createOnboardingWorkflow(request)

      expect(service.createOnboardingWorkflow).toHaveBeenCalledWith(request)
      expect(result).toEqual(mockWorkflow)
      expect(store.onboardingWorkflows).toContainEqual(mockWorkflow)
      expect(store.currentWorkflow).toEqual(mockWorkflow)
    })

    it('replaces the workflow in state when onboarding data is updated', async () => {
      const updated = { id: 'workflow_123', status: 'IN_PROGRESS' } as TenantOnboardingWorkflow
      service.updateOnboardingData.mockResolvedValue(updated)

      const store = useCustomerExperienceStore()
      store.onboardingWorkflows = [{ id: 'workflow_123', status: 'PENDING_REVIEW' } as TenantOnboardingWorkflow]
      store.setCurrentWorkflow(store.onboardingWorkflows[0])

      const request = { workflowId: 'workflow_123', data: {} } as any
      const result = await store.updateOnboardingData(request)

      expect(service.updateOnboardingData).toHaveBeenCalledWith(request)
      expect(result).toEqual(updated)
      expect(store.onboardingWorkflows[0]).toEqual(updated)
      expect(store.currentWorkflow).toEqual(updated)
    })

    it('fetches onboarding templates', async () => {
      const templates = [{ id: 'template_standard' }] as any
      service.getOnboardingTemplates.mockResolvedValue(templates)

      const store = useCustomerExperienceStore()
      await store.fetchOnboardingTemplates()

      expect(store.onboardingTemplates).toEqual(templates)
    })
  })

  describe('communication center', () => {
    it('fetches communication center and unread count', async () => {
      const mockCommCenter = { id: 'comm_123', tenantId: 'tenant_123', channels: [], unreadCount: 3 } as unknown as CommunicationCenter
      service.getCommunicationCenter.mockResolvedValue(mockCommCenter)

      const store = useCustomerExperienceStore()
      await store.fetchCommunicationCenter('tenant_123')

      expect(service.getCommunicationCenter).toHaveBeenCalledWith('tenant_123')
      expect(store.communicationCenter).toEqual(mockCommCenter)
      expect(store.unreadMessages).toBe(3)
    })

    it('fetches a conversation, adds it to the list and makes it current', async () => {
      const mockConversation = { id: 'conv_123', subject: 'Test', messages: [] } as unknown as Conversation
      service.getConversation.mockResolvedValue(mockConversation)

      const store = useCustomerExperienceStore()
      const result = await store.fetchConversation('conv_123')

      expect(service.getConversation).toHaveBeenCalledWith('conv_123')
      expect(result).toEqual(mockConversation)
      expect(store.currentConversation).toEqual(mockConversation)
      expect(store.conversations).toHaveLength(1)

      // a second fetch updates in place rather than duplicating
      await store.fetchConversation('conv_123')
      expect(store.conversations).toHaveLength(1)
    })

    it('sends a message and appends it to the current conversation', async () => {
      const request = { conversationId: 'conv_123', content: 'Hello world', messageType: 'TEXT' as const, priority: 'NORMAL' as const }
      const mockMessage = { id: 'msg_new', ...request, createdAt: '2025-01-01T12:00:00Z' } as unknown as Message
      service.sendMessage.mockResolvedValue(mockMessage)

      const store = useCustomerExperienceStore()
      store.setCurrentConversation({ id: 'conv_123', messages: [], messageCount: 0 } as unknown as Conversation)

      const result = await store.sendMessage(request)

      expect(service.sendMessage).toHaveBeenCalledWith(request)
      expect(result).toEqual(mockMessage)
      expect(store.currentConversation?.messages).toContainEqual(mockMessage)
      expect(store.currentConversation?.messageCount).toBe(1)
      expect(store.currentConversation?.lastMessageAt).toBe('2025-01-01T12:00:00Z')
    })

    it('adds new conversations first and updates existing ones', () => {
      const store = useCustomerExperienceStore()
      store.addConversation({ id: 'a', subject: 'A' } as Conversation)
      store.addConversation({ id: 'b', subject: 'B' } as Conversation)
      store.addConversation({ id: 'a', subject: 'A2' } as Conversation)

      expect(store.conversations.map(c => c.id)).toEqual(['b', 'a'])
      expect(store.conversations[1].subject).toBe('A2')
    })
  })

  describe('notification center', () => {
    it('fetches notification center and syncs notifications and unread count', async () => {
      const mockCenter = {
        id: 'notif_123', userId: 'tenant_123', unreadCount: 2,
        notifications: [{ id: 'n1' }, { id: 'n2' }]
      } as unknown as NotificationCenter
      service.getNotificationCenter.mockResolvedValue(mockCenter)

      const store = useCustomerExperienceStore()
      await store.fetchNotificationCenter('tenant_123')

      expect(service.getNotificationCenter).toHaveBeenCalledWith('tenant_123')
      expect(store.notificationCenter).toEqual(mockCenter)
      expect(store.notifications).toHaveLength(2)
      expect(store.unreadNotifications).toBe(2)
    })

    it('creates a notification and bumps the unread count', async () => {
      const request = { recipientId: 't', type: 'SYSTEM_ALERT', priority: 'HIGH', title: 'T', content: 'C' } as any
      const mockNotification = { id: 'notif_new', ...request, readAt: null } as unknown as Notification
      service.createNotification.mockResolvedValue(mockNotification)

      const store = useCustomerExperienceStore()
      const result = await store.createNotification(request)

      expect(service.createNotification).toHaveBeenCalledWith(request)
      expect(result).toEqual(mockNotification)
      expect(store.notifications[0]).toEqual(mockNotification)
      expect(store.unreadNotifications).toBe(1)
    })

    it('marks a notification as read and decrements the unread count', async () => {
      service.markNotificationAsRead.mockResolvedValue(undefined)

      const store = useCustomerExperienceStore()
      store.notifications = [{ id: 'notif_123', status: 'DELIVERED', readAt: null }] as unknown as Notification[]
      store.unreadNotifications = 1

      await store.markNotificationAsRead('notif_123')

      expect(service.markNotificationAsRead).toHaveBeenCalledWith('notif_123')
      expect(store.notifications[0].status).toBe('READ')
      expect(store.notifications[0].readAt).toBeTruthy()
      expect(store.unreadNotifications).toBe(0)
    })

    it('does not decrement the unread count for an already-read notification', async () => {
      service.markNotificationAsRead.mockResolvedValue(undefined)

      const store = useCustomerExperienceStore()
      store.notifications = [{ id: 'n', readAt: '2025-01-01T00:00:00Z' }] as unknown as Notification[]
      store.unreadNotifications = 4

      await store.markNotificationAsRead('n')

      expect(store.unreadNotifications).toBe(4)
    })

    it('stores updated notification preferences on the center', async () => {
      const prefs = { globalEnabled: false } as any
      service.updateNotificationPreferences.mockResolvedValue(prefs)

      const store = useCustomerExperienceStore()
      store.notificationCenter = { preferences: { globalEnabled: true } } as unknown as NotificationCenter

      await store.updateNotificationPreferences('user_1', prefs)

      expect(service.updateNotificationPreferences).toHaveBeenCalledWith('user_1', prefs)
      expect(store.notificationCenter?.preferences).toEqual(prefs)
    })
  })

  describe('document library', () => {
    it('fetches a document library and makes it current', async () => {
      const mockLibrary = { id: 'lib_123', documents: [] } as unknown as DocumentLibrary
      service.getDocumentLibrary.mockResolvedValue(mockLibrary)

      const store = useCustomerExperienceStore()
      await store.fetchDocumentLibrary('tenant_123', 'TENANT')

      expect(service.getDocumentLibrary).toHaveBeenCalledWith('tenant_123', 'TENANT')
      expect(store.documentLibraries).toEqual([mockLibrary])
      expect(store.currentLibrary).toEqual(mockLibrary)
    })

    it('uploads a document into the current library and tracks it as recent', async () => {
      const mockDocument = { id: 'doc_new', libraryId: 'lib_123', fileSize: 100 } as unknown as Document
      service.uploadDocument.mockResolvedValue(mockDocument)

      const store = useCustomerExperienceStore()
      store.setCurrentLibrary({ id: 'lib_123', documents: [], currentStorageUsed: 50 } as unknown as DocumentLibrary)

      const request = { libraryId: 'lib_123', file: new File(['c'], 'test.pdf'), category: 'lease' } as any
      const result = await store.uploadDocument(request)

      expect(service.uploadDocument).toHaveBeenCalledWith(request)
      expect(result).toEqual(mockDocument)
      expect(store.currentLibrary?.documents).toContainEqual(mockDocument)
      expect(store.currentLibrary?.currentStorageUsed).toBe(150)
      expect(store.recentDocuments[0]).toEqual(mockDocument)
    })

    it('deletes a document from the current library and recents', async () => {
      service.deleteDocument.mockResolvedValue(undefined)
      const doc = { id: 'doc_1', fileSize: 40 } as unknown as Document

      const store = useCustomerExperienceStore()
      store.setCurrentLibrary({ id: 'lib', documents: [doc], currentStorageUsed: 100 } as unknown as DocumentLibrary)
      store.recentDocuments = [doc]

      await store.deleteDocument('doc_1')

      expect(store.currentLibrary?.documents).toEqual([])
      expect(store.currentLibrary?.currentStorageUsed).toBe(60)
      expect(store.recentDocuments).toEqual([])
    })
  })

  describe('portal configurations', () => {
    it('fetches portal configuration and upserts it by id', async () => {
      const config = { id: 'portal_owner_t1', type: 'OWNER' } as unknown as PortalConfiguration
      service.getPortalConfiguration.mockResolvedValue(config)

      const store = useCustomerExperienceStore()
      await store.fetchPortalConfiguration('OWNER' as any, 't1')
      await store.fetchPortalConfiguration('OWNER' as any, 't1')

      expect(service.getPortalConfiguration).toHaveBeenCalledWith('OWNER', 't1')
      expect(store.portalConfigurations).toEqual([config])
    })

    it('creates a portal session', async () => {
      const session = { id: 'session_1' } as PortalSession
      service.createPortalSession.mockResolvedValue(session)

      const store = useCustomerExperienceStore()
      await store.createPortalSession('user_1', 'TENANT', 'portal_1')

      expect(service.createPortalSession).toHaveBeenCalledWith('user_1', 'TENANT', 'portal_1')
      expect(store.currentPortalSession).toEqual(session)
    })
  })

  describe('dashboard and filters', () => {
    it('populates state from dashboard data', async () => {
      service.fetchDashboardData.mockResolvedValue({
        notifications: { notifications: [{ id: 'n1' }], unreadCount: 1 },
        communication: { unreadCount: 4 },
        documents: { id: 'lib' }
      })

      const store = useCustomerExperienceStore()
      await store.fetchDashboardData('user_1', 'TENANT')

      expect(store.notifications).toHaveLength(1)
      expect(store.unreadNotifications).toBe(1)
      expect(store.unreadMessages).toBe(4)
      expect(store.currentLibrary).toEqual({ id: 'lib' })
    })

    it('updates and clears filters', () => {
      const store = useCustomerExperienceStore()

      store.updateOnboardingFilter({ status: 'COMPLETED' })
      store.updateNotificationFilter({ isRead: false })
      store.updateDocumentFilter({ tags: ['a'] })

      expect(store.filters.onboarding.status).toBe('COMPLETED')
      expect(store.filters.notifications.isRead).toBe(false)
      expect(store.filters.documents.tags).toEqual(['a'])

      store.clearFilters()

      expect(store.filters.onboarding.status).toBeNull()
      expect(store.filters.notifications.isRead).toBeNull()
      expect(store.filters.documents.tags).toEqual([])
    })
  })

  describe('error and loading handling', () => {
    it('sets a generic message for non-Error rejections', async () => {
      service.getOnboardingTemplates.mockRejectedValue('boom')

      const store = useCustomerExperienceStore()
      await expect(store.fetchOnboardingTemplates()).rejects.toBe('boom')

      expect(store.error).toBe('Failed to fetch onboarding templates')
    })

    it('clears a previous error when starting a new operation', async () => {
      service.fetchOnboardingWorkflows.mockResolvedValue([])

      const store = useCustomerExperienceStore()
      store.setError('Previous error')

      const promise = store.fetchOnboardingWorkflows()
      expect(store.error).toBeNull()
      await promise
    })

    it('sets loading state correctly during operations', async () => {
      service.fetchOnboardingWorkflows.mockImplementation(
        () => new Promise(resolve => setTimeout(() => resolve([]), 10))
      )

      const store = useCustomerExperienceStore()
      const promise = store.fetchOnboardingWorkflows()

      expect(store.loading).toBe(true)
      await promise
      expect(store.loading).toBe(false)
    })

    it('setError, clearError and setLoading update state', () => {
      const store = useCustomerExperienceStore()

      store.setError('Test error')
      expect(store.error).toBe('Test error')
      store.clearError()
      expect(store.error).toBeNull()
      store.setLoading(true)
      expect(store.loading).toBe(true)
    })
  })
})
