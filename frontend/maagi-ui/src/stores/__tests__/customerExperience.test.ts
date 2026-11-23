import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useCustomerExperienceStore } from '../customerExperience'
import { CustomerExperienceService } from '@/services/customerExperienceService'
import type { 
  TenantOnboardingWorkflow, 
  CommunicationCenter, 
  NotificationCenter,
  DocumentLibrary,
  OwnerPortalConfig,
  TenantPortalConfig
} from '@/types/customerExperience'

// Mock the service
vi.mock('@/services/customerExperienceService')

describe('Customer Experience Store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  describe('initial state', () => {
    it('starts with correct initial state', () => {
      const store = useCustomerExperienceStore()
      
      expect(store.state.onboardingWorkflows).toEqual([])
      expect(store.state.communicationCenter).toBeNull()
      expect(store.state.notificationCenter).toBeNull()
      expect(store.state.documentLibraries).toEqual([])
      expect(store.state.ownerPortalConfig).toBeNull()
      expect(store.state.tenantPortalConfig).toBeNull()
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })
  })

  describe('computed properties', () => {
    it('calculates active workflows correctly', () => {
      const store = useCustomerExperienceStore()
      
      const mockWorkflows: TenantOnboardingWorkflow[] = [
        {
          id: '1',
          status: 'IN_PROGRESS',
          tenantId: 'tenant1',
          propertyId: 'prop1',
          ownerId: 'owner1'
        } as TenantOnboardingWorkflow,
        {
          id: '2', 
          status: 'COMPLETED',
          tenantId: 'tenant2',
          propertyId: 'prop2',
          ownerId: 'owner2'
        } as TenantOnboardingWorkflow,
        {
          id: '3',
          status: 'PENDING_REVIEW', 
          tenantId: 'tenant3',
          propertyId: 'prop3',
          ownerId: 'owner3'
        } as TenantOnboardingWorkflow
      ]
      
      store.state.onboardingWorkflows = mockWorkflows
      
      expect(store.activeWorkflows).toHaveLength(2)
      expect(store.activeWorkflows.map(w => w.id)).toEqual(['1', '3'])
    })

    it('calculates unread notifications count correctly', () => {
      const store = useCustomerExperienceStore()
      
      store.state.notificationCenter = {
        stats: {
          unreadCount: 5
        }
      } as NotificationCenter
      
      expect(store.unreadNotifications).toBe(5)
    })

    it('returns 0 unread notifications when no notification center', () => {
      const store = useCustomerExperienceStore()
      
      expect(store.unreadNotifications).toBe(0)
    })

    it('checks if user has active communication channels', () => {
      const store = useCustomerExperienceStore()
      
      store.state.communicationCenter = {
        channels: [
          { id: '1', isActive: true },
          { id: '2', isActive: false }
        ]
      } as CommunicationCenter
      
      expect(store.hasActiveCommunication).toBe(true)
      
      store.state.communicationCenter.channels = []
      expect(store.hasActiveCommunication).toBe(false)
    })
  })

  describe('onboarding workflows', () => {
    it('fetches onboarding workflows successfully', async () => {
      const mockWorkflows: TenantOnboardingWorkflow[] = [
        { id: '1', tenantId: 'tenant1', status: 'IN_PROGRESS' } as TenantOnboardingWorkflow
      ]
      
      vi.mocked(CustomerExperienceService.fetchOnboardingWorkflows).mockResolvedValue(mockWorkflows)
      
      const store = useCustomerExperienceStore()
      await store.fetchOnboardingWorkflows()
      
      expect(CustomerExperienceService.fetchOnboardingWorkflows).toHaveBeenCalled()
      expect(store.state.onboardingWorkflows).toEqual(mockWorkflows)
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })

    it('handles error when fetching workflows', async () => {
      const error = new Error('Failed to fetch workflows')
      vi.mocked(CustomerExperienceService.fetchOnboardingWorkflows).mockRejectedValue(error)
      
      const store = useCustomerExperienceStore()
      await store.fetchOnboardingWorkflows()
      
      expect(store.error).toBe('Failed to fetch workflows')
      expect(store.loading).toBe(false)
    })

    it('creates onboarding workflow successfully', async () => {
      const request = {
        tenantId: 'tenant_123',
        propertyId: 'property_123',
        templateId: 'template_123'
      }
      
      const mockWorkflow: TenantOnboardingWorkflow = {
        id: 'workflow_new',
        ...request,
        status: 'NOT_STARTED'
      } as TenantOnboardingWorkflow
      
      vi.mocked(CustomerExperienceService.createOnboardingWorkflow).mockResolvedValue(mockWorkflow)
      
      const store = useCustomerExperienceStore()
      const result = await store.createOnboardingWorkflow(request)
      
      expect(CustomerExperienceService.createOnboardingWorkflow).toHaveBeenCalledWith(request)
      expect(result).toEqual(mockWorkflow)
      expect(store.state.onboardingWorkflows).toContain(mockWorkflow)
    })

    it('updates workflow step successfully', async () => {
      const stepUpdate = {
        workflowId: 'workflow_123',
        stepId: 'step_456',
        data: { firstName: 'John', lastName: 'Doe' },
        documents: []
      }
      
      const mockUpdatedWorkflow: TenantOnboardingWorkflow = {
        id: 'workflow_123',
        status: 'IN_PROGRESS'
      } as TenantOnboardingWorkflow
      
      vi.mocked(CustomerExperienceService.updateWorkflowStep).mockResolvedValue(mockUpdatedWorkflow)
      
      const store = useCustomerExperienceStore()
      store.state.onboardingWorkflows = [
        { id: 'workflow_123', status: 'NOT_STARTED' } as TenantOnboardingWorkflow
      ]
      
      const result = await store.updateWorkflowStep(stepUpdate)
      
      expect(CustomerExperienceService.updateWorkflowStep).toHaveBeenCalledWith(stepUpdate)
      expect(result).toEqual(mockUpdatedWorkflow)
      expect(store.state.onboardingWorkflows[0]).toEqual(mockUpdatedWorkflow)
    })

    it('completes workflow successfully', async () => {
      const workflowId = 'workflow_123'
      const mockCompletedWorkflow: TenantOnboardingWorkflow = {
        id: workflowId,
        status: 'COMPLETED'
      } as TenantOnboardingWorkflow
      
      vi.mocked(CustomerExperienceService.completeWorkflow).mockResolvedValue(mockCompletedWorkflow)
      
      const store = useCustomerExperienceStore()
      store.state.onboardingWorkflows = [
        { id: workflowId, status: 'IN_PROGRESS' } as TenantOnboardingWorkflow
      ]
      
      const result = await store.completeWorkflow(workflowId)
      
      expect(CustomerExperienceService.completeWorkflow).toHaveBeenCalledWith(workflowId)
      expect(result).toEqual(mockCompletedWorkflow)
      expect(store.state.onboardingWorkflows[0].status).toBe('COMPLETED')
    })
  })

  describe('communication center', () => {
    it('fetches communication center successfully', async () => {
      const mockCommCenter: CommunicationCenter = {
        id: 'comm_123',
        tenantId: 'tenant_123',
        channels: []
      } as CommunicationCenter
      
      vi.mocked(CustomerExperienceService.fetchCommunicationCenter).mockResolvedValue(mockCommCenter)
      
      const store = useCustomerExperienceStore()
      await store.fetchCommunicationCenter('tenant_123')
      
      expect(CustomerExperienceService.fetchCommunicationCenter).toHaveBeenCalledWith('tenant_123')
      expect(store.state.communicationCenter).toEqual(mockCommCenter)
      expect(store.state.conversations).toEqual(mockCommCenter.conversations || [])
    })

    it('fetches conversation successfully', async () => {
      const conversationId = 'conv_123'
      const mockConversation = {
        id: conversationId,
        subject: 'Test Conversation',
        messages: []
      }
      
      vi.mocked(CustomerExperienceService.fetchConversation).mockResolvedValue(mockConversation)
      
      const store = useCustomerExperienceStore()
      const result = await store.fetchConversation(conversationId)
      
      expect(CustomerExperienceService.fetchConversation).toHaveBeenCalledWith(conversationId)
      expect(result).toEqual(mockConversation)
      expect(store.state.currentConversation).toEqual(mockConversation)
    })

    it('sends message successfully', async () => {
      const messageRequest = {
        conversationId: 'conv_123',
        content: 'Hello world',
        messageType: 'TEXT' as const,
        priority: 'NORMAL' as const
      }
      
      const mockMessage = {
        id: 'msg_new',
        ...messageRequest,
        senderId: 'user_123',
        status: 'SENT',
        createdAt: new Date().toISOString()
      }
      
      vi.mocked(CustomerExperienceService.sendMessage).mockResolvedValue(mockMessage)
      
      const store = useCustomerExperienceStore()
      store.state.currentConversation = {
        id: 'conv_123',
        messages: []
      } as any
      
      const result = await store.sendMessage(messageRequest)
      
      expect(CustomerExperienceService.sendMessage).toHaveBeenCalledWith(messageRequest)
      expect(result).toEqual(mockMessage)
      expect(store.state.currentConversation?.messages).toContain(mockMessage)
    })

    it('creates conversation successfully', async () => {
      const conversationRequest = {
        channelId: 'channel_123',
        subject: 'New Conversation',
        initialMessage: 'Hello',
        participants: []
      }
      
      const mockConversation = {
        id: 'conv_new',
        ...conversationRequest,
        messages: [],
        status: 'OPEN'
      }
      
      vi.mocked(CustomerExperienceService.createConversation).mockResolvedValue(mockConversation)
      
      const store = useCustomerExperienceStore()
      const result = await store.createConversation(conversationRequest)
      
      expect(CustomerExperienceService.createConversation).toHaveBeenCalledWith(conversationRequest)
      expect(result).toEqual(mockConversation)
      expect(store.state.conversations).toContain(mockConversation)
    })
  })

  describe('notification center', () => {
    it('fetches notification center successfully', async () => {
      const mockNotificationCenter: NotificationCenter = {
        id: 'notif_123',
        tenantId: 'tenant_123',
        notifications: []
      } as NotificationCenter
      
      vi.mocked(CustomerExperienceService.fetchNotificationCenter).mockResolvedValue(mockNotificationCenter)
      
      const store = useCustomerExperienceStore()
      await store.fetchNotificationCenter('tenant_123')
      
      expect(CustomerExperienceService.fetchNotificationCenter).toHaveBeenCalledWith('tenant_123')
      expect(store.state.notificationCenter).toEqual(mockNotificationCenter)
    })

    it('creates notification successfully', async () => {
      const notificationRequest = {
        recipientId: 'tenant_123',
        type: 'SYSTEM' as const,
        priority: 'HIGH' as const,
        title: 'Test Notification',
        content: 'Test content'
      }
      
      const mockNotification = {
        id: 'notif_new',
        ...notificationRequest,
        status: 'UNREAD',
        createdAt: new Date().toISOString()
      }
      
      vi.mocked(CustomerExperienceService.createNotification).mockResolvedValue(mockNotification)
      
      const store = useCustomerExperienceStore()
      store.state.notificationCenter = {
        notifications: []
      } as NotificationCenter
      
      const result = await store.createNotification(notificationRequest)
      
      expect(CustomerExperienceService.createNotification).toHaveBeenCalledWith(notificationRequest)
      expect(result).toEqual(mockNotification)
      expect(store.state.notificationCenter?.notifications).toContain(mockNotification)
    })

    it('marks notification as read successfully', async () => {
      const notificationId = 'notif_123'
      
      vi.mocked(CustomerExperienceService.markNotificationAsRead).mockResolvedValue(undefined)
      
      const store = useCustomerExperienceStore()
      store.state.notificationCenter = {
        notifications: [
          { id: notificationId, status: 'UNREAD' }
        ]
      } as NotificationCenter
      
      await store.markNotificationAsRead(notificationId)
      
      expect(CustomerExperienceService.markNotificationAsRead).toHaveBeenCalledWith(notificationId)
      
      const notification = store.state.notificationCenter?.notifications.find(n => n.id === notificationId)
      expect(notification?.status).toBe('READ')
      expect(notification?.readAt).toBeDefined()
    })

    it('marks all notifications as read successfully', async () => {
      vi.mocked(CustomerExperienceService.markAllNotificationsAsRead).mockResolvedValue(undefined)
      
      const store = useCustomerExperienceStore()
      store.state.notificationCenter = {
        notifications: [
          { id: '1', status: 'UNREAD' },
          { id: '2', status: 'UNREAD' }
        ]
      } as NotificationCenter
      
      await store.markAllNotificationsAsRead()
      
      expect(CustomerExperienceService.markAllNotificationsAsRead).toHaveBeenCalled()
      
      const allRead = store.state.notificationCenter?.notifications.every(n => n.status === 'read')
      expect(allRead).toBe(true)
    })

    it('deletes notification successfully', async () => {
      const notificationId = 'notif_123'
      
      vi.mocked(CustomerExperienceService.deleteNotification).mockResolvedValue(undefined)
      
      const store = useCustomerExperienceStore()
      store.state.notificationCenter = {
        notifications: [
          { id: notificationId },
          { id: 'other_notif' }
        ]
      } as NotificationCenter
      
      await store.deleteNotification(notificationId)
      
      expect(CustomerExperienceService.deleteNotification).toHaveBeenCalledWith(notificationId)
      expect(store.state.notificationCenter?.notifications).toHaveLength(1)
      expect(store.state.notificationCenter?.notifications[0].id).toBe('other_notif')
    })
  })

  describe('document library', () => {
    it('fetches document libraries successfully', async () => {
      const mockLibraries: DocumentLibrary[] = [
        { id: 'lib_123', name: 'Test Library' } as DocumentLibrary
      ]
      
      vi.mocked(CustomerExperienceService.fetchDocumentLibraries).mockResolvedValue(mockLibraries)
      
      const store = useCustomerExperienceStore()
      await store.fetchDocumentLibraries('tenant_123')
      
      expect(CustomerExperienceService.fetchDocumentLibraries).toHaveBeenCalledWith('tenant_123')
      expect(store.state.documentLibraries).toEqual(mockLibraries)
    })

    it('uploads document successfully', async () => {
      const uploadRequest = {
        libraryId: 'lib_123',
        file: new File(['content'], 'test.pdf'),
        metadata: { category: 'lease' }
      }
      
      const mockDocument = {
        id: 'doc_new',
        name: 'test.pdf',
        libraryId: 'lib_123'
      }
      
      vi.mocked(CustomerExperienceService.uploadDocument).mockResolvedValue(mockDocument)
      
      const store = useCustomerExperienceStore()
      store.state.documentLibraries = [
        { id: 'lib_123', documents: [] } as DocumentLibrary
      ]
      
      const result = await store.uploadDocument(uploadRequest)
      
      expect(CustomerExperienceService.uploadDocument).toHaveBeenCalledWith(uploadRequest)
      expect(result).toEqual(mockDocument)
      expect(store.state.documentLibraries[0].documents).toContain(mockDocument)
    })
  })

  describe('portal configurations', () => {
    it('fetches owner portal config successfully', async () => {
      const mockConfig: OwnerPortalConfig = {
        id: 'config_123',
        ownerId: 'owner_123'
      } as OwnerPortalConfig
      
      vi.mocked(CustomerExperienceService.fetchOwnerPortalConfig).mockResolvedValue(mockConfig)
      
      const store = useCustomerExperienceStore()
      await store.fetchOwnerPortalConfig('owner_123')
      
      expect(CustomerExperienceService.fetchOwnerPortalConfig).toHaveBeenCalledWith('owner_123')
      expect(store.state.ownerPortalConfig).toEqual(mockConfig)
    })

    it('fetches tenant portal config successfully', async () => {
      const mockConfig: TenantPortalConfig = {
        id: 'config_123',
        tenantId: 'tenant_123'
      } as TenantPortalConfig
      
      vi.mocked(CustomerExperienceService.fetchTenantPortalConfig).mockResolvedValue(mockConfig)
      
      const store = useCustomerExperienceStore()
      await store.fetchTenantPortalConfig('tenant_123')
      
      expect(CustomerExperienceService.fetchTenantPortalConfig).toHaveBeenCalledWith('tenant_123')
      expect(store.state.tenantPortalConfig).toEqual(mockConfig)
    })

    it('updates portal preferences successfully', async () => {
      const preferences = {
        theme: 'dark',
        language: 'fr',
        notifications: true
      }
      
      vi.mocked(CustomerExperienceService.updatePortalPreferences).mockResolvedValue(undefined)
      
      const store = useCustomerExperienceStore()
      store.state.tenantPortalConfig = {
        preferences: { theme: 'light' }
      } as TenantPortalConfig
      
      await store.updatePortalPreferences('tenant_123', preferences)
      
      expect(CustomerExperienceService.updatePortalPreferences).toHaveBeenCalledWith('tenant_123', preferences)
      expect(store.state.tenantPortalConfig?.preferences).toEqual({
        theme: 'light',
        ...preferences
      })
    })
  })

  describe('error handling', () => {
    it('handles generic errors correctly', async () => {
      const error = new Error('Network error')
      vi.mocked(CustomerExperienceService.fetchOnboardingWorkflows).mockRejectedValue(error)
      
      const store = useCustomerExperienceStore()
      await store.fetchOnboardingWorkflows()
      
      expect(store.error).toBe('Network error')
      expect(store.loading).toBe(false)
    })

    it('clears error when starting new operation', () => {
      const store = useCustomerExperienceStore()
      store.error = 'Previous error'
      
      store.fetchOnboardingWorkflows()
      
      expect(store.error).toBeNull()
    })

    it('sets loading state correctly during operations', async () => {
      vi.mocked(CustomerExperienceService.fetchOnboardingWorkflows).mockImplementation(
        () => new Promise(resolve => setTimeout(() => resolve([]), 100))
      )
      
      const store = useCustomerExperienceStore()
      const promise = store.fetchOnboardingWorkflows()
      
      expect(store.loading).toBe(true)
      
      await promise
      
      expect(store.loading).toBe(false)
    })
  })

  describe('state management', () => {
    it('clears all state correctly', () => {
      const store = useCustomerExperienceStore()
      
      // Set some data
      store.state.onboardingWorkflows = [{ id: '1' } as TenantOnboardingWorkflow]
      store.state.communicationCenter = { id: 'comm_123' } as CommunicationCenter
      store.error = 'Some error'
      
      store.clearAll()
      
      expect(store.state.onboardingWorkflows).toEqual([])
      expect(store.state.communicationCenter).toBeNull()
      expect(store.state.notificationCenter).toBeNull()
      expect(store.state.documentLibraries).toEqual([])
      expect(store.error).toBeNull()
    })

    it('resets loading state correctly', () => {
      const store = useCustomerExperienceStore()
      
      store.loading = true
      store.resetLoading()
      
      expect(store.loading).toBe(false)
    })

    it('sets error state correctly', () => {
      const store = useCustomerExperienceStore()
      
      store.setError('Test error')
      
      expect(store.error).toBe('Test error')
      expect(store.loading).toBe(false)
    })
  })
})