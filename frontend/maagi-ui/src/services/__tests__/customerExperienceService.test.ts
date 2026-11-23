import { describe, it, expect, beforeEach, vi } from 'vitest'
import { CustomerExperienceService } from '../customerExperienceService'
import type { 
  CreateOnboardingWorkflowRequest,
  UpdateWorkflowStepRequest,
  CreateConversationRequest,
  SendMessageRequest,
  CreateNotificationRequest,
  UploadDocumentRequest
} from '@/types/customerExperience'

describe('CustomerExperienceService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('onboarding workflows', () => {
    it('creates onboarding workflow with correct structure', async () => {
      const request: CreateOnboardingWorkflowRequest = {
        tenantId: 'tenant_123',
        propertyId: 'property_123',
        templateId: 'template_123'
      }

      const workflow = await CustomerExperienceService.createOnboardingWorkflow(request)

      expect(workflow).toMatchObject({
        id: expect.stringMatching(/^workflow_/),
        tenantId: request.tenantId,
        propertyId: request.propertyId,
        ownerId: expect.any(String),
        status: 'NOT_STARTED',
        totalSteps: expect.any(Number),
        completedSteps: 0
      })
      expect(workflow.workflowTemplate).toBeDefined()
      expect(workflow.currentStep).toBeDefined()
      expect(workflow.collectedData).toBeDefined()
      expect(workflow.createdAt).toBeDefined()
      expect(workflow.updatedAt).toBeDefined()
    })

    it('throws error when creating workflow fails', async () => {
      const request: CreateOnboardingWorkflowRequest = {
        tenantId: '',
        propertyId: 'property_123',
        templateId: 'template_123'
      }

      await expect(CustomerExperienceService.createOnboardingWorkflow(request))
        .rejects.toThrow('Failed to create onboarding workflow')
    })

    it('fetches onboarding workflows successfully', async () => {
      const workflows = await CustomerExperienceService.fetchOnboardingWorkflows()

      expect(Array.isArray(workflows)).toBe(true)
      expect(workflows.length).toBeGreaterThan(0)
      
      workflows.forEach(workflow => {
        expect(workflow).toMatchObject({
          id: expect.any(String),
          tenantId: expect.any(String),
          propertyId: expect.any(String),
          status: expect.stringMatching(/^(NOT_STARTED|IN_PROGRESS|PENDING_REVIEW|PENDING_APPROVAL|COMPLETED|CANCELLED|EXPIRED)$/),
          totalSteps: expect.any(Number),
          completedSteps: expect.any(Number)
        })
      })
    })

    it('fetches specific onboarding workflow', async () => {
      const workflowId = 'workflow_123'
      const workflow = await CustomerExperienceService.fetchOnboardingWorkflow(workflowId)

      expect(workflow).toMatchObject({
        id: workflowId,
        tenantId: expect.any(String),
        propertyId: expect.any(String),
        status: expect.any(String)
      })
    })

    it('updates workflow step with data and documents', async () => {
      const request: UpdateWorkflowStepRequest = {
        workflowId: 'workflow_123',
        stepId: 'step_456',
        data: {
          firstName: 'John',
          lastName: 'Doe',
          email: 'john.doe@example.com'
        },
        documents: []
      }

      const updatedWorkflow = await CustomerExperienceService.updateWorkflowStep(request)

      expect(updatedWorkflow).toMatchObject({
        id: request.workflowId,
        status: 'IN_PROGRESS'
      })
      expect(updatedWorkflow.currentStep?.submittedData).toEqual(request.data)
    })

    it('completes workflow successfully', async () => {
      const workflowId = 'workflow_123'
      const completedWorkflow = await CustomerExperienceService.completeWorkflow(workflowId)

      expect(completedWorkflow).toMatchObject({
        id: workflowId,
        status: 'COMPLETED',
        completedAt: expect.any(String)
      })
    })

    it('cancels workflow successfully', async () => {
      const workflowId = 'workflow_123'
      const reason = 'User requested cancellation'
      
      const cancelledWorkflow = await CustomerExperienceService.cancelWorkflow(workflowId, reason)

      expect(cancelledWorkflow).toMatchObject({
        id: workflowId,
        status: 'CANCELLED'
      })
    })
  })

  describe('communication center', () => {
    it('fetches communication center with channels and conversations', async () => {
      const userId = 'user_123'
      const commCenter = await CustomerExperienceService.fetchCommunicationCenter(userId)

      expect(commCenter).toMatchObject({
        id: expect.stringMatching(/^comm_/),
        tenantId: userId,
        isOnline: expect.any(Boolean)
      })
      expect(Array.isArray(commCenter.channels)).toBe(true)
      expect(Array.isArray(commCenter.conversations)).toBe(true)
      expect(commCenter.preferences).toBeDefined()
    })

    it('creates conversation with initial message', async () => {
      const request: CreateConversationRequest = {
        channelId: 'channel_support',
        subject: 'Heating Issue',
        initialMessage: 'I have a problem with my heating system',
        participants: []
      }

      const conversation = await CustomerExperienceService.createConversation(request)

      expect(conversation).toMatchObject({
        id: expect.stringMatching(/^conv_/),
        channelId: request.channelId,
        subject: request.subject,
        status: 'OPEN'
      })
      expect(conversation.messages).toHaveLength(1)
      expect(conversation.messages[0].content).toBe(request.initialMessage)
    })

    it('fetches specific conversation with messages', async () => {
      const conversationId = 'conv_123'
      const conversation = await CustomerExperienceService.fetchConversation(conversationId)

      expect(conversation).toMatchObject({
        id: conversationId,
        channelId: expect.any(String),
        subject: expect.any(String),
        status: expect.any(String)
      })
      expect(Array.isArray(conversation.messages)).toBe(true)
      expect(Array.isArray(conversation.participants)).toBe(true)
    })

    it('sends message to conversation', async () => {
      const request: SendMessageRequest = {
        conversationId: 'conv_123',
        content: 'This is a test message',
        messageType: 'TEXT',
        priority: 'NORMAL'
      }

      const message = await CustomerExperienceService.sendMessage(request)

      expect(message).toMatchObject({
        id: expect.stringMatching(/^msg_/),
        conversationId: request.conversationId,
        content: request.content,
        messageType: request.messageType,
        priority: request.priority,
        status: 'SENT'
      })
      expect(message.senderId).toBeDefined()
      expect(message.createdAt).toBeDefined()
    })

    it('sends message with attachments', async () => {
      const request: SendMessageRequest = {
        conversationId: 'conv_123',
        content: 'Message with attachment',
        messageType: 'TEXT',
        priority: 'NORMAL',
        attachments: [
          {
            filename: 'document.pdf',
            mimeType: 'application/pdf',
            size: 1024,
            url: 'https://example.com/document.pdf'
          }
        ]
      }

      const message = await CustomerExperienceService.sendMessage(request)

      expect(message.attachments).toHaveLength(1)
      expect(message.attachments?.[0]).toMatchObject({
        filename: 'document.pdf',
        mimeType: 'application/pdf',
        size: 1024
      })
    })

    it('marks conversation as resolved', async () => {
      const conversationId = 'conv_123'
      const conversation = await CustomerExperienceService.markConversationResolved(conversationId)

      expect(conversation).toMatchObject({
        id: conversationId,
        status: 'RESOLVED'
      })
    })
  })

  describe('notification center', () => {
    it('fetches notification center with notifications and preferences', async () => {
      const userId = 'user_123'
      const notificationCenter = await CustomerExperienceService.fetchNotificationCenter(userId)

      expect(notificationCenter).toMatchObject({
        id: expect.stringMatching(/^notif_center_/),
        tenantId: userId,
        isOnline: expect.any(Boolean)
      })
      expect(Array.isArray(notificationCenter.notifications)).toBe(true)
      expect(Array.isArray(notificationCenter.categories)).toBe(true)
      expect(Array.isArray(notificationCenter.channels)).toBe(true)
      expect(notificationCenter.preferences).toBeDefined()
      expect(notificationCenter.stats).toBeDefined()
    })

    it('creates notification with correct structure', async () => {
      const request: CreateNotificationRequest = {
        recipientId: 'user_123',
        type: 'SYSTEM',
        priority: 'HIGH',
        title: 'Test Notification',
        content: 'This is a test notification'
      }

      const notification = await CustomerExperienceService.createNotification(request)

      expect(notification).toMatchObject({
        id: expect.stringMatching(/^notif_/),
        recipientId: request.recipientId,
        type: request.type,
        priority: request.priority,
        title: request.title,
        content: request.content,
        status: 'UNREAD'
      })
      expect(notification.createdAt).toBeDefined()
    })

    it('creates notification with scheduling', async () => {
      const request: CreateNotificationRequest = {
        recipientId: 'user_123',
        type: 'REMINDER',
        priority: 'NORMAL',
        title: 'Scheduled Reminder',
        content: 'This is a scheduled notification',
        scheduledFor: new Date(Date.now() + 86400000).toISOString() // Tomorrow
      }

      const notification = await CustomerExperienceService.createNotification(request)

      expect(notification.scheduledFor).toBe(request.scheduledFor)
      expect(notification.status).toBe('SCHEDULED')
    })

    it('marks notification as read', async () => {
      const notificationId = 'notif_123'
      
      await expect(CustomerExperienceService.markNotificationAsRead(notificationId))
        .resolves.toBeUndefined()
    })

    it('marks all notifications as read', async () => {
      await expect(CustomerExperienceService.markAllNotificationsAsRead())
        .resolves.toBeUndefined()
    })

    it('deletes notification', async () => {
      const notificationId = 'notif_123'
      
      await expect(CustomerExperienceService.deleteNotification(notificationId))
        .resolves.toBeUndefined()
    })

    it('updates notification preferences', async () => {
      const preferences = {
        defaultChannels: ['EMAIL', 'IN_APP'],
        quietHours: {
          enabled: true,
          start: '22:00',
          end: '08:00',
          timezone: 'Europe/Paris'
        }
      }

      await expect(CustomerExperienceService.updateNotificationPreferences('user_123', preferences))
        .resolves.toBeUndefined()
    })
  })

  describe('document library', () => {
    it('fetches document libraries for user', async () => {
      const userId = 'user_123'
      const libraries = await CustomerExperienceService.fetchDocumentLibraries(userId)

      expect(Array.isArray(libraries)).toBe(true)
      expect(libraries.length).toBeGreaterThan(0)
      
      libraries.forEach(library => {
        expect(library).toMatchObject({
          id: expect.any(String),
          name: expect.any(String),
          ownerId: userId,
          isActive: expect.any(Boolean)
        })
        expect(Array.isArray(library.documents)).toBe(true)
        expect(Array.isArray(library.categories)).toBe(true)
        expect(library.permissions).toBeDefined()
      })
    })

    it('fetches specific document library', async () => {
      const libraryId = 'lib_123'
      const library = await CustomerExperienceService.fetchDocumentLibrary(libraryId)

      expect(library).toMatchObject({
        id: libraryId,
        name: expect.any(String),
        isActive: expect.any(Boolean)
      })
    })

    it('uploads document to library', async () => {
      const file = new File(['test content'], 'test.pdf', { type: 'application/pdf' })
      const request: UploadDocumentRequest = {
        libraryId: 'lib_123',
        file,
        metadata: {
          category: 'lease',
          description: 'Test document'
        }
      }

      const document = await CustomerExperienceService.uploadDocument(request)

      expect(document).toMatchObject({
        id: expect.stringMatching(/^doc_/),
        libraryId: request.libraryId,
        name: 'test.pdf',
        mimeType: 'application/pdf',
        size: expect.any(Number),
        status: 'ACTIVE'
      })
      expect(document.metadata).toEqual(request.metadata)
      expect(document.uploadedAt).toBeDefined()
    })

    it('creates document category', async () => {
      const categoryRequest = {
        libraryId: 'lib_123',
        name: 'contracts',
        label: 'Contracts',
        description: 'Legal contracts and agreements',
        color: '#3b82f6'
      }

      const category = await CustomerExperienceService.createDocumentCategory(categoryRequest)

      expect(category).toMatchObject({
        id: expect.stringMatching(/^cat_/),
        libraryId: categoryRequest.libraryId,
        name: categoryRequest.name,
        label: categoryRequest.label,
        description: categoryRequest.description,
        color: categoryRequest.color
      })
    })

    it('shares document with users', async () => {
      const shareRequest = {
        documentId: 'doc_123',
        userIds: ['user_456', 'user_789'],
        permissions: ['READ', 'DOWNLOAD']
      }

      await expect(CustomerExperienceService.shareDocument(shareRequest))
        .resolves.toBeUndefined()
    })
  })

  describe('portal configurations', () => {
    it('fetches owner portal configuration', async () => {
      const ownerId = 'owner_123'
      const config = await CustomerExperienceService.fetchOwnerPortalConfig(ownerId)

      expect(config).toMatchObject({
        id: expect.stringMatching(/^owner_portal_/),
        ownerId,
        isActive: expect.any(Boolean)
      })
      expect(config.features).toBeDefined()
      expect(config.branding).toBeDefined()
      expect(config.preferences).toBeDefined()
    })

    it('fetches tenant portal configuration', async () => {
      const tenantId = 'tenant_123'
      const config = await CustomerExperienceService.fetchTenantPortalConfig(tenantId)

      expect(config).toMatchObject({
        id: expect.stringMatching(/^tenant_portal_/),
        tenantId,
        isActive: expect.any(Boolean)
      })
      expect(config.features).toBeDefined()
      expect(config.branding).toBeDefined()
      expect(config.preferences).toBeDefined()
    })

    it('updates portal preferences', async () => {
      const preferences = {
        theme: 'dark',
        language: 'fr',
        timezone: 'Europe/Paris',
        notifications: {
          email: true,
          inApp: true,
          push: false
        }
      }

      await expect(CustomerExperienceService.updatePortalPreferences('user_123', preferences))
        .resolves.toBeUndefined()
    })

    it('updates portal branding', async () => {
      const branding = {
        primaryColor: '#3b82f6',
        secondaryColor: '#1e40af',
        logo: 'https://example.com/logo.png',
        companyName: 'MAAGI Properties'
      }

      await expect(CustomerExperienceService.updatePortalBranding('owner_123', branding))
        .resolves.toBeUndefined()
    })
  })

  describe('error handling', () => {
    it('throws error for invalid workflow creation', async () => {
      const invalidRequest = {
        tenantId: '',
        propertyId: '',
        templateId: ''
      } as CreateOnboardingWorkflowRequest

      await expect(CustomerExperienceService.createOnboardingWorkflow(invalidRequest))
        .rejects.toThrow()
    })

    it('throws error for invalid conversation creation', async () => {
      const invalidRequest = {
        channelId: '',
        subject: '',
        initialMessage: '',
        participants: []
      } as CreateConversationRequest

      await expect(CustomerExperienceService.createConversation(invalidRequest))
        .rejects.toThrow()
    })

    it('throws error for invalid message sending', async () => {
      const invalidRequest = {
        conversationId: '',
        content: '',
        messageType: 'TEXT',
        priority: 'NORMAL'
      } as SendMessageRequest

      await expect(CustomerExperienceService.sendMessage(invalidRequest))
        .rejects.toThrow()
    })

    it('handles network simulation errors gracefully', async () => {
      // Test service resilience by expecting proper error messages
      const errorTests = [
        () => CustomerExperienceService.fetchOnboardingWorkflow(''),
        () => CustomerExperienceService.fetchConversation(''),
        () => CustomerExperienceService.fetchNotificationCenter(''),
        () => CustomerExperienceService.fetchDocumentLibrary('')
      ]

      for (const test of errorTests) {
        await expect(test()).rejects.toThrow()
      }
    })
  })

  describe('mock data consistency', () => {
    it('generates consistent IDs across calls', async () => {
      const workflow1 = await CustomerExperienceService.createOnboardingWorkflow({
        tenantId: 'tenant_123',
        propertyId: 'property_123',
        templateId: 'template_123'
      })

      const workflow2 = await CustomerExperienceService.createOnboardingWorkflow({
        tenantId: 'tenant_456',
        propertyId: 'property_456',
        templateId: 'template_456'
      })

      expect(workflow1.id).not.toBe(workflow2.id)
      expect(workflow1.id).toMatch(/^workflow_/)
      expect(workflow2.id).toMatch(/^workflow_/)
    })

    it('maintains referential integrity in mock data', async () => {
      const commCenter = await CustomerExperienceService.fetchCommunicationCenter('user_123')
      
      if (commCenter.conversations && commCenter.conversations.length > 0) {
        const conversation = commCenter.conversations[0]
        expect(commCenter.channels.some(ch => ch.id === conversation.channelId)).toBe(true)
      }
    })

    it('generates realistic timestamps', async () => {
      const notification = await CustomerExperienceService.createNotification({
        recipientId: 'user_123',
        type: 'SYSTEM',
        priority: 'NORMAL',
        title: 'Test',
        content: 'Test content'
      })

      const createdTime = new Date(notification.createdAt).getTime()
      const now = Date.now()
      
      expect(createdTime).toBeLessThanOrEqual(now)
      expect(now - createdTime).toBeLessThan(5000) // Created within last 5 seconds
    })
  })
})