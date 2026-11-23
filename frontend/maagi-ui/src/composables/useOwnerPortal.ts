/**
 * Owner Portal Composable
 *
 * Provides state management and reactive data for the Owner Portal
 * All endpoints use /me pattern for authenticated owner context
 */

import { ref, computed, readonly } from 'vue'
import { getDefaultCurrency } from '@/utils/currency'
import { ownerPortalService } from '@/services/ownerPortalService'
import { messagingApi } from '@/services/messagingApi'
import type {
  TenantPaymentStatus,
  PaymentStatusFilters,
  PaymentSummary,
  LegalDocument,
  LegalDocumentFilters,
  OwnerMessage,
  SendMessageRequest,
  MessageFilters,
  OwnerActivity,
  ActivityFilters,
  MessageThread,
  HomeDashboard,
  OwnerProperty,
  PropertyFilters,
  ManagementAgreement,
  AgreementFilters
} from '@/types/ownerPortal'

export const useOwnerPortal = () => {
  // ========== State ==========

  // Payment Status
  const payments = ref<TenantPaymentStatus[]>([])
  const overduePayments = ref<TenantPaymentStatus[]>([])
  const paymentSummary = ref<PaymentSummary | null>(null)
  const paymentsLoading = ref(false)
  const paymentsError = ref<string | null>(null)

  // Legal Documents
  const documents = ref<LegalDocument[]>([])
  const documentsLoading = ref(false)
  const documentsError = ref<string | null>(null)

  // Messages
  const messages = ref<OwnerMessage[]>([])
  const currentThread = ref<MessageThread | null>(null)
  const unreadCount = ref(0)
  const messagesLoading = ref(false)
  const messagesError = ref<string | null>(null)

  // Activities
  const activities = ref<OwnerActivity[]>([])
  const recentActivities = ref<OwnerActivity[]>([])
  const urgentActivities = ref<OwnerActivity[]>([])
  const activitiesLoading = ref(false)
  const activitiesError = ref<string | null>(null)

  // Stats
  const stats = ref({
    totalProperties: 0,
    activeLeases: 0,
    monthlyIncome: 0,
    occupancyRate: 0
  })
  const statsLoading = ref(false)

  // Home Dashboard
  const home = ref<HomeDashboard | null>(null)
  const homeLoading = ref(false)
  const homeError = ref<string | null>(null)

  // Properties
  const properties = ref<OwnerProperty[]>([])
  const propertiesLoading = ref(false)
  const propertiesError = ref<string | null>(null)

  // Agreements
  const agreements = ref<ManagementAgreement[]>([])
  const agreementsLoading = ref(false)
  const agreementsError = ref<string | null>(null)

  const hasTaxEngagement = ref(false)

  // ========== Computed Properties ==========

  const hasOverduePayments = computed(() => overduePayments.value.length > 0)

  const hasUnreadMessages = computed(() => unreadCount.value > 0)

  const hasUrgentActivities = computed(() => urgentActivities.value.length > 0)

  // Computed stats from existing data (until backend stats endpoint is ready)
  const totalProperties = computed(() => {
    // Count unique properties from payments
    const uniqueProperties = new Set(payments.value.map(p => p.property_id?.toString()))
    return uniqueProperties.size || stats.value.totalProperties
  })

  const activeLeases = computed(() => {
    // Count payments with 'paid' or 'pending' status as active leases
    const activeCount = payments.value.filter(p =>
      p.payment_status === 'paid' || p.payment_status === 'pending'
    ).length
    return activeCount || stats.value.activeLeases
  })

  const totalPaidAmount = computed(() => {
    return (payments.value ?? [])
      .filter(p => p.payment_status === 'paid')
      .reduce((total, p) => {
        // monthly_rent may be a nested MoneyAmount object or a flat monthly_rent_amount field
        const amount = p.monthly_rent?.amount ?? (p as any).monthly_rent_amount ?? 0
        return total + amount
      }, 0)
  })

  const totalOverdueAmount = computed(() => {
    return (overduePayments.value ?? [])
      .reduce((total, p) => {
        // monthly_rent may be a nested MoneyAmount object or a flat monthly_rent_amount field
        const amount = p.monthly_rent?.amount ?? (p as any).monthly_rent_amount ?? 0
        return total + amount
      }, 0)
  })

  // ========== Payment Status Methods ==========

  async function fetchPayments(filters?: PaymentStatusFilters) {
    paymentsLoading.value = true
    paymentsError.value = null

    try {
      const response = await ownerPortalService.getMyPayments(filters)
      payments.value = response.items ?? response.data ?? []
      paymentSummary.value = (response as any).summary ?? null
      return response
    } catch (error: any) {
      paymentsError.value = error.message || 'Failed to fetch payments'
      throw error
    } finally {
      paymentsLoading.value = false
    }
  }

  async function fetchOverduePayments(filters?: PaymentStatusFilters) {
    paymentsLoading.value = true
    paymentsError.value = null

    try {
      const response = await ownerPortalService.getMyOverduePayments(filters)
      overduePayments.value = response.items ?? response.data ?? []
      return response
    } catch (error: any) {
      paymentsError.value = error.message || 'Failed to fetch overdue payments'
      throw error
    } finally {
      paymentsLoading.value = false
    }
  }

  // ========== Document Methods ==========

  async function fetchDocuments(filters?: LegalDocumentFilters) {
    documentsLoading.value = true
    documentsError.value = null

    try {
      const response = await ownerPortalService.getMyDocuments(filters)
      // Handle both old nested shape ({data: [...]}) and new flat shape ({items: [...]})
      documents.value = response.items ?? response.data ?? []
      return response
    } catch (error: any) {
      documentsError.value = error.message || 'Failed to fetch documents'
      throw error
    } finally {
      documentsLoading.value = false
    }
  }

  async function searchDocuments(query: string, filters?: LegalDocumentFilters) {
    documentsLoading.value = true
    documentsError.value = null

    try {
      const response = await ownerPortalService.searchMyDocuments(query, filters)
      documents.value = response.items ?? response.data ?? []
      return response
    } catch (error: any) {
      documentsError.value = error.message || 'Failed to search documents'
      throw error
    } finally {
      documentsLoading.value = false
    }
  }

  // ========== Message Methods ==========

  async function fetchMessages(filters?: MessageFilters) {
    messagesLoading.value = true
    messagesError.value = null

    try {
      // Fetch from both owner messages API and conversations API
      const [ownerMessagesResponse, conversationsResponse] = await Promise.allSettled([
        ownerPortalService.getMyMessages(filters),
        messagingApi.listConversations({ page: 1, limit: 50 })
      ])

      // Get owner messages — handle both flat ({items}) and nested ({data}) shapes
      const ownerMessages = ownerMessagesResponse.status === 'fulfilled'
        ? (ownerMessagesResponse.value.items ?? ownerMessagesResponse.value.data ?? [])
        : []

      // Transform conversations to OwnerMessage format for unified display
      const conversationMessages: OwnerMessage[] = []
      if (conversationsResponse.status === 'fulfilled') {
        // API returns { items: [...] } structure
        const conversations = conversationsResponse.value?.items || []
        console.log('Owner portal - Processing conversations:', conversations.length)

        for (const conv of conversations) {
          // Cast to any to access both snake_case and camelCase properties
          const convAny = conv as any

          // Find the owner participant to get their user_id
          const ownerParticipant = conv.participants?.find(
            (p: any) => p.participantType === 'owner' || p.participant_type === 'owner' || p.role === 'owner'
          ) as any

          // Find the staff/agency participant (not the owner)
          const staffParticipant = conv.participants?.find(
            (p: any) => p.participantType === 'staff' || p.participant_type === 'staff' || p.role === 'admin' || p.role === 'member'
          ) as any

          // Check if the owner created this conversation (sent the message)
          const ownerUserId = ownerParticipant?.userId || ownerParticipant?.user_id
          const convCreatedBy = convAny.createdBy || convAny.created_by
          const isOwnerSender = convCreatedBy === ownerUserId ||
                               conv.type === 'support' // Support type means owner initiated

          // Get last message info - prefer actual last_message if available
          const lastMessage = convAny.lastMessage || convAny.last_message
          const lastMessageContent = lastMessage?.content
          const lastMessageSenderId = lastMessage?.senderId || lastMessage?.sender_id
          const lastMessageSenderName = lastMessage?.senderName || lastMessage?.sender_name

          // Determine if the last message was from the owner or staff
          const lastMessageIsFromOwner = lastMessageSenderId === ownerUserId

          // Set sender name based on who sent it
          let senderName: string
          let senderType: 'sent' | 'received'

          if (lastMessageSenderName) {
            // We have last message info
            senderName = lastMessageIsFromOwner ? 'owner.portal.you' : lastMessageSenderName
            senderType = lastMessageIsFromOwner ? 'sent' : 'received'
          } else if (isOwnerSender) {
            // No last message, but owner created this conversation
            senderName = 'owner.portal.you'
            senderType = 'sent'
          } else {
            // Staff/agency initiated
            const staffName = staffParticipant?.userName || staffParticipant?.user_name
            senderName = staffName || 'owner.portal.propertyManager'
            senderType = 'received'
          }

          // Determine read status
          const lastReadAt = ownerParticipant?.lastReadAt || ownerParticipant?.last_read_at
          const lastMessageAt = convAny.lastMessageAt || convAny.last_message_at || convAny.createdAt || convAny.created_at
          // Owner's sent messages are always "read" by them
          // Received messages check if owner has read them
          const isRead = senderType === 'sent' || (lastReadAt && new Date(lastReadAt) >= new Date(lastMessageAt))

          // Get message content - use last_message content if available, otherwise show subject
          const messageBody = lastMessageContent || conv.subject || ''

          // Get property ID
          const propertyId = convAny.propertyId || convAny.property_id

          // Transform conversation to message format
          conversationMessages.push({
            id: `conv-${conv.id}`,
            tenant_id: '',
            owner_id: ownerUserId || '',
            sender_id: lastMessageSenderId || convCreatedBy || '',
            sender_name: senderName,
            recipient_id: '',
            subject: conv.subject || 'No Subject',
            message_body: messageBody,
            message_type: senderType, // Use message_type to store sent/received
            priority: 'normal',
            is_read: isRead || false,
            read_at: isRead ? (lastReadAt || new Date().toISOString()) : undefined,
            created_at: lastMessageAt,
            updated_at: convAny.updatedAt || convAny.updated_at,
            thread_id: conv.id,
            parent_message_id: undefined,
            reply_count: Math.max(0, ((convAny.messageCount || convAny.message_count) || 1) - 1),
            property_id: propertyId,
            property_address: undefined
          })
        }
      }

      // Apply property filter if specified
      let filteredConversations = conversationMessages
      if (filters?.related_property_id) {
        filteredConversations = conversationMessages.filter(
          m => m.property_id === filters.related_property_id
        )
      }

      // Merge and dedupe messages (owner messages take priority)
      const ownerMessageIds = new Set(ownerMessages.map(m => m.id))
      const allMessages: OwnerMessage[] = [
        ...ownerMessages,
        ...filteredConversations.filter(m => !ownerMessageIds.has(m.id))
      ]

      // Sort by created_at descending
      allMessages.sort((a, b) =>
        new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
      )

      messages.value = allMessages

      // Update unread count - only count received messages that are unread
      unreadCount.value = allMessages.filter(m => !m.is_read && m.message_type !== 'sent').length
      console.log('Owner portal - Unread count:', unreadCount.value)

      return {
        data: allMessages,
        pagination: ownerMessagesResponse.status === 'fulfilled'
          ? ownerMessagesResponse.value.pagination
          : undefined
      }
    } catch (error: any) {
      messagesError.value = error.message || 'Failed to fetch messages'
      throw error
    } finally {
      messagesLoading.value = false
    }
  }

  async function sendMessage(data: SendMessageRequest) {
    messagesLoading.value = true
    messagesError.value = null

    try {
      const message = await ownerPortalService.sendMessage(data)
      // Add to messages list
      messages.value.unshift(message)
      return message
    } catch (error: any) {
      messagesError.value = error.message || 'Failed to send message'
      throw error
    } finally {
      messagesLoading.value = false
    }
  }

  // Helper function for views that use friendlier field names
  async function sendMessageToAgency(data: {
    subject: string
    message_body: string
    property_id?: string
    parent_message_id?: string
  }) {
    // Create conversation in messaging system so agency can see it in CommunicationCenter
    try {
      const conversationData = {
        subject: data.subject,
        type: 'support' as const,
        propertyId: data.property_id,
        participants: [], // Agency will see this as unclaimed support
        initialMessage: data.message_body
      }
      const conversation = await messagingApi.createConversation(conversationData)
      console.log('Created conversation for agency:', conversation.id)

      // Transform to OwnerMessage format and add to local list
      const ownerMessage: OwnerMessage = {
        id: `conv-${conversation.id}`,
        tenant_id: '',
        owner_id: '',
        sender_id: '',
        sender_name: 'You',
        recipient_id: '',
        subject: data.subject,
        message_body: data.message_body,
        message_type: 'sent',
        priority: 'normal',
        is_read: true,
        read_at: new Date().toISOString(),
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        thread_id: conversation.id,
        parent_message_id: undefined,
        reply_count: 0,
        property_id: data.property_id,
        property_address: undefined
      }
      messages.value.unshift(ownerMessage)

      return ownerMessage
    } catch (error: any) {
      console.error('Failed to create conversation:', error)
      // Fall back to owner portal API if messaging fails
      return sendMessage({
        topic: data.subject,
        message_text: data.message_body,
        related_property_id: data.property_id,
        parent_message_id: data.parent_message_id
      })
    }
  }

  async function markMessageAsRead(messageId: string) {
    try {
      // Check if this is a conversation message (prefixed with 'conv-')
      if (messageId.startsWith('conv-')) {
        // For conversation messages, use the messaging API
        const conversationId = messageId.replace('conv-', '')
        await messagingApi.markConversationAsRead(conversationId)
      } else {
        // For owner portal messages, use the owner portal API
        await ownerPortalService.markMessageAsRead(messageId)
      }

      // Update local state
      const message = messages.value.find(m => m.id === messageId)
      if (message && !message.is_read) {
        message.is_read = true
        message.read_at = new Date().toISOString()
        unreadCount.value = Math.max(0, unreadCount.value - 1)
      }
    } catch (error: any) {
      console.warn('Failed to mark message as read:', error)
      // Don't throw error for mark as read - it's not critical
      // messagesError.value = error.message || 'Failed to mark message as read'
      throw error
    }
  }

  async function fetchUnreadMessageCount() {
    try {
      // Fetch unread count from both owner messages API and conversations API
      const [ownerUnreadCount, conversationsResponse] = await Promise.allSettled([
        ownerPortalService.getUnreadMessageCount(),
        messagingApi.listConversations({ page: 1, limit: 50 })
      ])

      // Get owner messages unread count - ensure it's a valid number
      let ownerCount = 0
      if (ownerUnreadCount.status === 'fulfilled') {
        const value = ownerUnreadCount.value
        // Handle both number and object { count: number } responses
        ownerCount = typeof value === 'number' ? value : (typeof value === 'object' && value !== null ? (value as any).count || 0 : 0)
      }
      // Ensure it's a valid number
      if (typeof ownerCount !== 'number' || isNaN(ownerCount)) {
        ownerCount = 0
      }

      // Calculate unread conversations count
      let conversationsCount = 0
      if (conversationsResponse.status === 'fulfilled') {
        const conversations = conversationsResponse.value?.items || []
        for (const conv of conversations) {
          // Cast to any to access both snake_case and camelCase properties
          const convAny = conv as any

          // Find the owner participant
          const ownerParticipant = conv.participants?.find(
            (p: any) => p.participantType === 'owner' || p.participant_type === 'owner' || p.role === 'owner'
          ) as any

          const ownerUserId = ownerParticipant?.userId || ownerParticipant?.user_id

          // Get last message info
          const lastMessage = convAny.lastMessage || convAny.last_message
          const lastMessageSenderId = lastMessage?.senderId || lastMessage?.sender_id

          // Skip if the last message was sent by the owner (no new reply to read)
          if (lastMessageSenderId === ownerUserId) {
            continue
          }

          // Check if owner has read the conversation
          const lastReadAt = ownerParticipant?.lastReadAt || ownerParticipant?.last_read_at
          const lastMessageAt = convAny.lastMessageAt || convAny.last_message_at || convAny.createdAt || convAny.created_at
          const isRead = lastReadAt && new Date(lastReadAt) >= new Date(lastMessageAt)

          if (!isRead) {
            conversationsCount++
          }
        }
      }

      // Set total unread count - ensure valid number
      const totalUnread = ownerCount + conversationsCount
      unreadCount.value = isNaN(totalUnread) ? 0 : totalUnread
      console.log('Owner portal - Unread count updated:', unreadCount.value, '(owner:', ownerCount, ', conversations:', conversationsCount, ')')
      return unreadCount.value
    } catch (error: any) {
      // On error, set to 0 instead of leaving as NaN
      unreadCount.value = 0
      console.error('Failed to fetch unread count:', error)
      return 0
    }
  }

  async function fetchMessageThread(parentMessageId: string) {
    messagesLoading.value = true
    messagesError.value = null

    try {
      const thread = await ownerPortalService.getMessageThread(parentMessageId)
      currentThread.value = thread
      return thread
    } catch (error: any) {
      messagesError.value = error.message || 'Failed to fetch message thread'
      throw error
    } finally {
      messagesLoading.value = false
    }
  }

  // ========== Activity Methods ==========

  async function fetchActivities(filters?: ActivityFilters) {
    activitiesLoading.value = true
    activitiesError.value = null

    try {
      const response = await ownerPortalService.getMyActivities(filters)
      activities.value = response.items ?? response.data ?? []
      return response
    } catch (error: any) {
      activitiesError.value = error.message || 'Failed to fetch activities'
      throw error
    } finally {
      activitiesLoading.value = false
    }
  }

  async function fetchRecentActivities() {
    activitiesLoading.value = true
    activitiesError.value = null

    try {
      recentActivities.value = await ownerPortalService.getMyRecentActivities()
      return recentActivities.value
    } catch (error: any) {
      activitiesError.value = error.message || 'Failed to fetch recent activities'
      throw error
    } finally {
      activitiesLoading.value = false
    }
  }

  async function fetchUrgentActivities() {
    activitiesLoading.value = true
    activitiesError.value = null

    try {
      urgentActivities.value = await ownerPortalService.getMyUrgentActivities()
      return urgentActivities.value
    } catch (error: any) {
      activitiesError.value = error.message || 'Failed to fetch urgent activities'
      throw error
    } finally {
      activitiesLoading.value = false
    }
  }

  // ========== Home Dashboard Methods ==========

  async function fetchHome() {
    homeLoading.value = true
    homeError.value = null

    try {
      home.value = await ownerPortalService.getMyHome()
      return home.value
    } catch (error: any) {
      homeError.value = error.message || 'Failed to fetch home dashboard'
      throw error
    } finally {
      homeLoading.value = false
    }
  }

  // ========== Property Methods ==========

  async function fetchProperties(filters?: PropertyFilters) {
    propertiesLoading.value = true
    propertiesError.value = null

    try {
      const response = await ownerPortalService.getMyProperties(filters) as any
      // Handle all API response formats: items (new standard), properties, data (legacy)
      properties.value = response.items ?? response.properties ?? response.data ?? []
      return response
    } catch (error: any) {
      propertiesError.value = error.message || 'Failed to fetch properties'
      throw error
    } finally {
      propertiesLoading.value = false
    }
  }

  // ========== Agreement Methods ==========

  async function fetchAgreements(filters?: AgreementFilters) {
    agreementsLoading.value = true
    agreementsError.value = null

    try {
      const response = await ownerPortalService.getMyAgreements(filters)
      agreements.value = response.items ?? response.data ?? []
      return response
    } catch (error: any) {
      agreementsError.value = error.message || 'Failed to fetch agreements'
      throw error
    } finally {
      agreementsLoading.value = false
    }
  }

  async function fetchAgreementById(agreementId: string) {
    agreementsLoading.value = true
    agreementsError.value = null

    try {
      const agreement = await ownerPortalService.getMyAgreementById(agreementId)
      // Update the agreement in the list if it exists
      const index = agreements.value.findIndex(a => a.id === agreementId)
      if (index !== -1) {
        agreements.value[index] = agreement
      }
      return agreement
    } catch (error: any) {
      agreementsError.value = error.message || 'Failed to fetch agreement'
      throw error
    } finally {
      agreementsLoading.value = false
    }
  }

  async function fetchEngagements() {
    try {
      const agreements = await ownerPortalService.getMyAgreements()
      hasTaxEngagement.value = agreements.data.some(
        (a: any) => a.agreement_type === 'tax' && a.status === 'active'
      )
    } catch {
      hasTaxEngagement.value = false
    }
  }

  // ========== Utility Methods ==========

  function clearPayments() {
    payments.value = []
    overduePayments.value = []
    paymentsError.value = null
  }

  function clearDocuments() {
    documents.value = []
    documentsError.value = null
  }

  function clearMessages() {
    messages.value = []
    currentThread.value = null
    unreadCount.value = 0
    messagesError.value = null
  }

  function clearActivities() {
    activities.value = []
    recentActivities.value = []
    urgentActivities.value = []
    activitiesError.value = null
  }

  function clearHome() {
    home.value = null
    homeError.value = null
  }

  function clearProperties() {
    properties.value = []
    propertiesError.value = null
  }

  function clearAgreements() {
    agreements.value = []
    agreementsError.value = null
  }

  function clearAll() {
    clearPayments()
    clearDocuments()
    clearMessages()
    clearActivities()
    clearHome()
    clearProperties()
    clearAgreements()
  }

  // Format utilities
  function formatMoney(amount: number, currency: string = getDefaultCurrency()): string {
    return ownerPortalService.formatMoney(amount, currency)
  }

  function getPaymentStatusLabel(status: string): string {
    return ownerPortalService.getPaymentStatusLabel(status)
  }

  function getDocumentTypeLabel(type: string): string {
    return ownerPortalService.getDocumentTypeLabel(type)
  }

  function getActivitySeverityClass(activity: OwnerActivity): string {
    return ownerPortalService.getActivitySeverityClass(activity)
  }

  return {
    // Stats
    totalProperties: readonly(totalProperties),
    activeLeases: readonly(activeLeases),

    // Home Dashboard
    home: readonly(home),
    homeLoading: readonly(homeLoading),
    homeError: readonly(homeError),
    fetchHome,
    clearHome,

    // Properties
    properties: readonly(properties),
    propertiesLoading: readonly(propertiesLoading),
    propertiesError: readonly(propertiesError),
    fetchProperties,
    clearProperties,

    // Agreements
    agreements: readonly(agreements),
    agreementsLoading: readonly(agreementsLoading),
    agreementsError: readonly(agreementsError),
    fetchAgreements,
    fetchAgreementById,
    clearAgreements,
    hasTaxEngagement: readonly(hasTaxEngagement),
    fetchEngagements,

    // Payment Status
    payments: readonly(payments),
    overduePayments: readonly(overduePayments),
    paymentSummary: readonly(paymentSummary),
    paymentsLoading: readonly(paymentsLoading),
    paymentsError: readonly(paymentsError),
    hasOverduePayments: readonly(hasOverduePayments),
    totalPaidAmount: readonly(totalPaidAmount),
    totalOverdueAmount: readonly(totalOverdueAmount),
    fetchPayments,
    fetchOverduePayments,
    clearPayments,

    // Documents
    documents: readonly(documents),
    documentsLoading: readonly(documentsLoading),
    documentsError: readonly(documentsError),
    fetchDocuments,
    searchDocuments,
    clearDocuments,

    // Messages
    messages: readonly(messages),
    currentThread: readonly(currentThread),
    unreadCount: readonly(unreadCount),
    messagesLoading: readonly(messagesLoading),
    messagesError: readonly(messagesError),
    hasUnreadMessages: readonly(hasUnreadMessages),
    fetchMessages,
    sendMessage,
    sendMessageToAgency,
    markMessageAsRead,
    fetchUnreadMessageCount,
    fetchMessageThread,
    clearMessages,

    // Activities
    activities: readonly(activities),
    recentActivities: readonly(recentActivities),
    urgentActivities: readonly(urgentActivities),
    activitiesLoading: readonly(activitiesLoading),
    activitiesError: readonly(activitiesError),
    hasUrgentActivities: readonly(hasUrgentActivities),
    fetchActivities,
    fetchRecentActivities,
    fetchUrgentActivities,
    clearActivities,

    // Utility
    clearAll,
    formatMoney,
    getPaymentStatusLabel,
    getDocumentTypeLabel,
    getActivitySeverityClass
  }
}
