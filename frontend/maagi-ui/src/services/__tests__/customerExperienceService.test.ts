/* eslint-disable @typescript-eslint/no-explicit-any -- loose mock fixtures */
import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { CustomerExperienceService } from '../customerExperienceService'
import type {
  CreateOnboardingWorkflowRequest,
  UpdateOnboardingDataRequest,
  SendMessageRequest,
  CreateNotificationRequest,
  NotificationPreferences,
  UploadDocumentRequest
} from '@/types/customerExperience'

// The service is currently a development mock (no HTTP calls); these tests pin
// the shape and invariants of the data it returns.
describe('CustomerExperienceService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  describe('onboarding workflows', () => {
    const request: CreateOnboardingWorkflowRequest = {
      tenantId: 'tenant_123',
      propertyId: 'property_123',
      templateId: 'template_123'
    }

    it('creates onboarding workflow with correct structure', async () => {
      const workflow = await CustomerExperienceService.createOnboardingWorkflow(request)

      expect(workflow).toMatchObject({
        id: expect.stringMatching(/^wf_/),
        tenantId: request.tenantId,
        propertyId: request.propertyId,
        ownerId: expect.any(String),
        status: 'IN_PROGRESS',
        totalSteps: expect.any(Number),
        completedSteps: 0
      })
      expect(workflow.workflowTemplate.id).toBe(request.templateId)
      expect(workflow.workflowTemplate.steps.length).toBeGreaterThan(0)
      expect(workflow.currentStep.status).toBe('IN_PROGRESS')
      expect(workflow.collectedData).toBeDefined()
      expect(workflow.requiredDocuments.length).toBeGreaterThan(0)
      expect(workflow.createdAt).toBeDefined()
      expect(workflow.updatedAt).toBeDefined()
    })

    it('generates distinct ids for workflows created at different times', async () => {
      vi.useFakeTimers()
      vi.setSystemTime(new Date('2025-01-01T00:00:00Z'))
      const first = await CustomerExperienceService.createOnboardingWorkflow(request)
      vi.setSystemTime(new Date('2025-01-01T00:00:01Z'))
      const second = await CustomerExperienceService.createOnboardingWorkflow(request)

      expect(first.id).not.toBe(second.id)
      expect(first.id).toMatch(/^wf_/)
      expect(second.id).toMatch(/^wf_/)
    })

    it('fetches onboarding workflows as an array (mock returns none)', async () => {
      const workflows = await CustomerExperienceService.fetchOnboardingWorkflows({ status: 'IN_PROGRESS' })

      expect(Array.isArray(workflows)).toBe(true)
    })

    it('fetches a specific onboarding workflow', async () => {
      const workflow = await CustomerExperienceService.getOnboardingWorkflow('workflow_123')

      expect(workflow).toMatchObject({
        id: 'workflow_123',
        tenantId: expect.any(String),
        propertyId: expect.any(String),
        status: 'IN_PROGRESS',
        totalSteps: expect.any(Number),
        completedSteps: expect.any(Number)
      })
    })

    it('updates onboarding data and bumps updatedAt', async () => {
      const updateRequest = {
        workflowId: 'workflow_123',
        data: { personalInfo: { firstName: 'John', lastName: 'Doe' } }
      } as unknown as UpdateOnboardingDataRequest

      const updated = await CustomerExperienceService.updateOnboardingData(updateRequest)

      expect(updated.id).toBe('workflow_123')
      expect(updated.collectedData).toMatchObject(updateRequest.data as object)
      expect(updated.updatedAt).toBeDefined()
    })

    it('returns the available onboarding templates', async () => {
      const templates = await CustomerExperienceService.getOnboardingTemplates()

      expect(templates.map(t => t.id)).toEqual(['template_standard', 'template_express'])
      expect(templates.filter(t => t.isDefault)).toHaveLength(1)
    })
  })

  describe('communication center', () => {
    it('fetches communication center with channels', async () => {
      const userId = 'user_123'
      const commCenter = await CustomerExperienceService.getCommunicationCenter(userId)

      expect(commCenter).toMatchObject({
        id: `comm_${userId}`,
        tenantId: userId,
        isOnline: expect.any(Boolean),
        unreadCount: expect.any(Number)
      })
      expect(commCenter.channels.length).toBeGreaterThan(0)
      expect(Array.isArray(commCenter.conversations)).toBe(true)
      expect(commCenter.preferences).toBeDefined()
    })

    it('fetches a specific conversation with messages and participants', async () => {
      const conversation = await CustomerExperienceService.getConversation('conv_123')

      expect(conversation).toMatchObject({
        id: 'conv_123',
        channelId: expect.any(String),
        subject: expect.any(String),
        status: 'OPEN'
      })
      expect(conversation.messages.length).toBe(conversation.messageCount)
      expect(conversation.messages.every(m => m.conversationId === 'conv_123')).toBe(true)
      expect(conversation.participants.length).toBeGreaterThan(0)
    })

    it('sends a message to a conversation', async () => {
      const request: SendMessageRequest = {
        conversationId: 'conv_123',
        content: 'This is a test message',
        messageType: 'TEXT',
        priority: 'HIGH'
      }

      const message = await CustomerExperienceService.sendMessage(request)

      expect(message).toMatchObject({
        id: expect.stringMatching(/^msg_/),
        conversationId: request.conversationId,
        content: request.content,
        messageType: 'TEXT',
        priority: 'HIGH',
        status: 'SENDING'
      })
      expect(message.senderId).toBeDefined()
      expect(message.createdAt).toBeDefined()
    })

    it('defaults message type and priority and flips status to SENT after delivery', async () => {
      vi.useFakeTimers()
      const message = await CustomerExperienceService.sendMessage({
        conversationId: 'conv_123',
        content: 'Hello'
      } as SendMessageRequest)

      expect(message.messageType).toBe('TEXT')
      expect(message.priority).toBe('NORMAL')
      expect(message.status).toBe('SENDING')

      vi.advanceTimersByTime(1000)

      expect(message.status).toBe('SENT')
      expect(message.deliveredAt).toBeDefined()
    })
  })

  describe('notification center', () => {
    it('fetches notification center with notifications and preferences', async () => {
      const userId = 'user_123'
      const center = await CustomerExperienceService.getNotificationCenter(userId)

      expect(center).toMatchObject({
        id: `notif_${userId}`,
        userId,
        unreadCount: expect.any(Number)
      })
      expect(center.notifications.length).toBeGreaterThan(0)
      expect(center.notifications.every(n => n.userId === userId)).toBe(true)
      expect(center.preferences).toBeDefined()
      expect(center.enabledChannels.length).toBeGreaterThan(0)
    })

    it('creates notification with correct structure', async () => {
      const request: CreateNotificationRequest = {
        recipientId: 'user_123',
        type: 'SYSTEM_ALERT',
        priority: 'HIGH',
        title: 'Test Notification',
        content: 'This is a test notification'
      } as CreateNotificationRequest

      const notification = await CustomerExperienceService.createNotification(request)

      expect(notification).toMatchObject({
        id: expect.stringMatching(/^notif_/),
        recipientId: request.recipientId,
        type: request.type,
        priority: request.priority,
        title: request.title,
        content: request.content,
        status: 'UNREAD',
        category: 'SYSTEM',
        channels: ['IN_APP'],
        readAt: null
      })
      expect(notification.createdAt).toBeDefined()
    })

    it('creates scheduled notification with SCHEDULED status', async () => {
      const request = {
        recipientId: 'user_123',
        type: 'REMINDER',
        priority: 'NORMAL',
        title: 'Scheduled Reminder',
        content: 'This is a scheduled notification',
        scheduledFor: new Date(Date.now() + 86400000).toISOString()
      } as CreateNotificationRequest

      const notification = await CustomerExperienceService.createNotification(request)

      expect(notification.scheduledFor).toBe(request.scheduledFor)
      expect(notification.status).toBe('SCHEDULED')
    })

    it('generates realistic timestamps', async () => {
      const notification = await CustomerExperienceService.createNotification({
        recipientId: 'user_123',
        type: 'SYSTEM_ALERT',
        priority: 'NORMAL',
        title: 'Test',
        content: 'Test content'
      } as CreateNotificationRequest)

      const age = Date.now() - new Date(notification.createdAt).getTime()
      expect(age).toBeGreaterThanOrEqual(0)
      expect(age).toBeLessThan(5000)
    })

    it('marks notification as read', async () => {
      await expect(CustomerExperienceService.markNotificationAsRead('notif_123'))
        .resolves.toBeUndefined()
    })

    it('returns the preferences it was asked to update', async () => {
      const preferences = { globalEnabled: false, language: 'fr' } as unknown as NotificationPreferences

      await expect(CustomerExperienceService.updateNotificationPreferences('user_123', preferences))
        .resolves.toBe(preferences)
    })
  })

  describe('document library', () => {
    it('fetches a document library for an entity', async () => {
      const library = await CustomerExperienceService.getDocumentLibrary('tenant_123', 'TENANT')

      expect(library).toMatchObject({
        id: 'lib_tenant_tenant_123',
        entityId: 'tenant_123',
        entityType: 'TENANT'
      })
      expect(Array.isArray(library.documents)).toBe(true)
      expect(library.folders.every(f => f.libraryId === library.id)).toBe(true)
      expect(library.categories.length).toBeGreaterThan(0)
      expect(library.currentStorageUsed).toBeLessThan(library.maxStorageSize)
    })

    it('uploads document to library', async () => {
      const file = new File(['test content'], 'test.pdf', { type: 'application/pdf' })
      const request = {
        libraryId: 'lib_123',
        file,
        category: 'lease',
        title: 'Lease',
        tags: ['signed']
      } as unknown as UploadDocumentRequest

      const document = await CustomerExperienceService.uploadDocument(request)

      expect(document).toMatchObject({
        id: expect.stringMatching(/^doc_/),
        libraryId: 'lib_123',
        originalFileName: 'test.pdf',
        fileType: 'application/pdf',
        fileSize: file.size,
        title: 'Lease',
        status: 'UPLOADING'
      })
      expect(document.category.id).toBe('lease')
      expect(document.tags.map(t => t.name)).toEqual(['signed'])
      expect(document.uploadedAt).toBeDefined()
    })

    it('marks an uploaded document ACTIVE after processing', async () => {
      vi.useFakeTimers()
      const file = new File(['x'], 'a.pdf', { type: 'application/pdf' })
      const document = await CustomerExperienceService.uploadDocument({
        libraryId: 'lib_123',
        file,
        category: 'lease'
      } as unknown as UploadDocumentRequest)

      vi.advanceTimersByTime(2000)

      expect(document.status).toBe('ACTIVE')
      expect(document.isProcessed).toBe(true)
      expect(document.title).toBe('a.pdf')
    })

    it('fails to fetch a single document (not implemented in mock)', async () => {
      await expect(CustomerExperienceService.getDocument('doc_1'))
        .rejects.toThrow('Failed to fetch document')
    })

    it('deletes a document', async () => {
      await expect(CustomerExperienceService.deleteDocument('doc_1')).resolves.toBeUndefined()
    })
  })

  describe('portal management', () => {
    it('fetches portal configuration for a portal type', async () => {
      const config = await CustomerExperienceService.getPortalConfiguration('OWNER' as any, 'tenant_123')

      expect(config).toMatchObject({
        id: 'portal_owner_tenant_123',
        tenantId: 'tenant_123',
        type: 'OWNER',
        isActive: true
      })
      expect(config.branding).toBeDefined()
      expect(config.enabledFeatures.length).toBeGreaterThan(0)
      expect(config.currency).toBeTruthy()
    })

    it('creates a portal session for a user', async () => {
      const session = await CustomerExperienceService.createPortalSession('user_1', 'TENANT', 'portal_1')

      expect(session).toMatchObject({
        userId: 'user_1',
        userType: 'TENANT',
        portalId: 'portal_1',
        isActive: true
      })
      expect(new Date(session.expiresAt).getTime()).toBeGreaterThan(Date.now())
    })
  })

  describe('dashboard', () => {
    it('aggregates notifications, communication and documents for a user', async () => {
      const data = await CustomerExperienceService.fetchDashboardData('user_123', 'TENANT')

      expect(data.notifications.userId).toBe('user_123')
      expect(data.communication.tenantId).toBe('user_123')
      expect(data.documents.entityType).toBe('TENANT')
      expect(data.recentActivity).toEqual([])
    })
  })
})
