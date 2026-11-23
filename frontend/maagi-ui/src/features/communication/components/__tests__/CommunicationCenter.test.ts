import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CommunicationCenter from '../CommunicationCenter.vue'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import type { CommunicationCenter as CommunicationCenterType, Conversation } from '@/types/customerExperience'

describe('CommunicationCenter', () => {
  let wrapper: VueWrapper
  let store: ReturnType<typeof useCustomerExperienceStore>
  
  const mockCommunicationCenter: CommunicationCenterType = {
    id: 'comm_123',
    tenantId: 'tenant_123',
    channels: [
      {
        id: 'channel_support',
        type: 'SUPPORT_TICKET',
        name: 'Support',
        description: 'Technical support',
        participants: [],
        isActive: true,
        isPrivate: false,
        allowFileSharing: true,
        allowNotifications: true,
        messageCount: 5,
        lastMessageAt: '2025-01-01T12:00:00Z',
        createdAt: '2025-01-01T00:00:00Z',
        updatedAt: '2025-01-01T00:00:00Z',
        createdBy: 'system'
      },
      {
        id: 'channel_maintenance',
        type: 'DIRECT_MESSAGE',
        name: 'Maintenance',
        description: 'Maintenance requests',
        participants: [],
        isActive: true,
        isPrivate: true,
        allowFileSharing: true,
        allowNotifications: true,
        messageCount: 2,
        createdAt: '2025-01-01T00:00:00Z',
        updatedAt: '2025-01-01T00:00:00Z',
        createdBy: 'system'
      }
    ],
    activeChannel: null,
    conversations: [],
    unreadCount: 3,
    preferences: {
      preferredChannel: 'EMAIL',
      language: 'fr',
      timezone: 'Europe/Paris',
      businessHours: {
        enabled: true,
        start: '09:00',
        end: '17:00',
        days: [1, 2, 3, 4, 5]
      },
      autoReply: {
        enabled: false,
        message: 'Thank you for your message'
      }
    },
    isOnline: true,
    lastSeenAt: '2025-01-01T12:00:00Z',
    createdAt: '2025-01-01T00:00:00Z',
    updatedAt: '2025-01-01T00:00:00Z'
  }

  const mockConversation: Conversation = {
    id: 'conv_123',
    channelId: 'channel_support',
    subject: 'Heating Issue',
    messages: [
      {
        id: 'msg_1',
        conversationId: 'conv_123',
        senderId: 'tenant_123',
        senderType: 'TENANT',
        content: 'I have a heating problem in my apartment',
        messageType: 'TEXT',
        priority: 'NORMAL',
        attachments: [],
        status: 'DELIVERED',
        deliveredAt: '2025-01-01T10:00:00Z',
        createdAt: '2025-01-01T10:00:00Z',
        updatedAt: '2025-01-01T10:00:00Z'
      },
      {
        id: 'msg_2',
        conversationId: 'conv_123',
        senderId: 'manager_123',
        senderType: 'MANAGER',
        content: 'We will send a technician tomorrow morning',
        messageType: 'TEXT',
        priority: 'NORMAL',
        attachments: [],
        status: 'READ',
        deliveredAt: '2025-01-01T10:30:00Z',
        readAt: '2025-01-01T10:31:00Z',
        createdAt: '2025-01-01T10:30:00Z',
        updatedAt: '2025-01-01T10:30:00Z'
      }
    ],
    messageCount: 2,
    participants: [
      {
        id: 'p1',
        userId: 'tenant_123',
        userType: 'TENANT',
        firstName: 'Jean',
        lastName: 'Dupont',
        email: 'jean.dupont@example.com',
        role: 'MEMBER',
        joinedAt: '2025-01-01T09:00:00Z',
        lastSeenAt: '2025-01-01T11:00:00Z',
        canSendMessages: true,
        canUploadFiles: true,
        canInviteOthers: false,
        isOnline: true
      }
    ],
    status: 'OPEN',
    priority: 'NORMAL',
    isThread: false,
    lastMessageAt: '2025-01-01T10:30:00Z',
    createdAt: '2025-01-01T09:00:00Z',
    updatedAt: '2025-01-01T10:30:00Z'
  }

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)
    
    wrapper = mount(CommunicationCenter, {
      global: {
        plugins: [pinia],
        stubs: {
          NewMessageModal: true
        }
      }
    })
    
    store = useCustomerExperienceStore()
    
    // Mock store methods
    vi.spyOn(store, 'fetchCommunicationCenter').mockResolvedValue(undefined)
    vi.spyOn(store, 'fetchConversation').mockResolvedValue(mockConversation)
    vi.spyOn(store, 'sendMessage').mockResolvedValue({
      id: 'msg_new',
      conversationId: 'conv_123',
      senderId: 'tenant_123',
      senderType: 'TENANT',
      content: 'New message',
      messageType: 'TEXT',
      priority: 'NORMAL',
      attachments: [],
      status: 'SENT',
      createdAt: '2025-01-01T12:00:00Z',
      updatedAt: '2025-01-01T12:00:00Z'
    })
    
    // Set mock data
    store.communicationCenter = mockCommunicationCenter
    store.conversations = [mockConversation]
  })

  it('renders the communication center correctly', () => {
    expect(wrapper.find('h2').text()).toBe('Messages')
  })

  it('displays channel filter buttons', async () => {
    await wrapper.vm.$nextTick()
    
    // Should show channel filter buttons
    expect(wrapper.text()).toContain('Support')
    expect(wrapper.text()).toContain('Maintenance')
  })

  it('shows search input', () => {
    const searchInput = wrapper.find('input[placeholder="Search conversations..."]')
    expect(searchInput.exists()).toBe(true)
  })

  it('displays new message button', () => {
    const newMessageButton = wrapper.find('button:contains("New")')
    expect(newMessageButton.exists()).toBe(true)
  })

  it('shows conversation list when conversations exist', async () => {
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Heating Issue')
    expect(wrapper.text()).toContain('I have a heating problem')
  })

  it('displays empty state when no conversations', async () => {
    store.conversations = []
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('No conversations')
    expect(wrapper.text()).toContain('Start a new conversation to get started')
  })

  it('shows conversation details when conversation is selected', async () => {
    // Simulate selecting a conversation
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Heating Issue')
    expect(wrapper.text()).toContain('2 messages')
  })

  it('displays messages correctly in conversation view', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    // Should show both messages
    expect(wrapper.text()).toContain('I have a heating problem in my apartment')
    expect(wrapper.text()).toContain('We will send a technician tomorrow morning')
  })

  it('shows message compose area when conversation is selected', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    const textarea = wrapper.find('textarea[placeholder="Type your message..."]')
    expect(textarea.exists()).toBe(true)
    
    const sendButton = wrapper.find('button[type="submit"]')
    expect(sendButton.exists()).toBe(true)
  })

  it('calls fetchCommunicationCenter on mount', () => {
    expect(store.fetchCommunicationCenter).toHaveBeenCalledWith('current-user-id')
  })

  it('selects conversation when clicked', async () => {
    await wrapper.vm.$nextTick()
    
    const conversationCard = wrapper.find('.cursor-pointer')
    await conversationCard.trigger('click')
    
    expect(store.fetchConversation).toHaveBeenCalledWith(mockConversation.id)
  })

  it('filters conversations by search query', async () => {
    const searchInput = wrapper.find('input[placeholder="Search conversations..."]')
    await searchInput.setValue('heating')
    
    await wrapper.vm.$nextTick()
    
    // Should filter conversations containing "heating"
    const filteredConversations = wrapper.vm.filteredConversations
    expect(filteredConversations.length).toBeGreaterThan(0)
    expect(filteredConversations[0].subject.toLowerCase()).toContain('heating')
  })

  it('filters conversations by selected channel', async () => {
    // Click on Support channel filter
    const supportButton = wrapper.find('button:contains("Support")')
    await supportButton.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.vm.selectedChannelId).toBe('channel_support')
  })

  it('sends message when form is submitted', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    // Fill message input
    const textarea = wrapper.find('textarea')
    await textarea.setValue('Test message')
    
    // Submit form
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    expect(store.sendMessage).toHaveBeenCalledWith({
      conversationId: mockConversation.id,
      content: 'Test message',
      messageType: 'TEXT',
      priority: 'NORMAL'
    })
  })

  it('prevents sending empty messages', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    const sendButton = wrapper.find('button[type="submit"]')
    expect(sendButton.attributes('disabled')).toBeDefined()
  })

  it('enables send button when message is typed', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    const textarea = wrapper.find('textarea')
    await textarea.setValue('Test message')
    
    await wrapper.vm.$nextTick()
    
    const sendButton = wrapper.find('button[type="submit"]')
    expect(sendButton.attributes('disabled')).toBeUndefined()
  })

  it('marks conversation as resolved', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    const resolveButton = wrapper.find('button:contains("Mark Resolved")')
    await resolveButton.trigger('click')
    
    expect(mockConversation.status).toBe('RESOLVED')
  })

  it('shows unread message indicators', async () => {
    // Add unread message to conversation
    const conversationWithUnread = {
      ...mockConversation,
      messages: [
        ...mockConversation.messages,
        {
          id: 'msg_unread',
          conversationId: 'conv_123',
          senderId: 'manager_123',
          senderType: 'MANAGER',
          content: 'Unread message',
          messageType: 'TEXT',
          priority: 'NORMAL',
          attachments: [],
          status: 'DELIVERED',
          deliveredAt: '2025-01-01T11:00:00Z',
          createdAt: '2025-01-01T11:00:00Z',
          updatedAt: '2025-01-01T11:00:00Z'
        }
      ]
    }
    
    store.conversations = [conversationWithUnread]
    
    await wrapper.vm.$nextTick()
    
    // Should show unread count
    const unreadCount = wrapper.vm.getConversationUnreadCount(conversationWithUnread)
    expect(unreadCount).toBeGreaterThan(0)
  })

  it('opens new message modal when new button is clicked', async () => {
    const newButton = wrapper.find('button:contains("New")')
    await newButton.trigger('click')
    
    expect(wrapper.vm.showNewMessageModal).toBe(true)
  })

  it('formats relative time correctly', () => {
    const now = new Date()
    const oneHourAgo = new Date(now.getTime() - 60 * 60 * 1000).toISOString()
    const oneDayAgo = new Date(now.getTime() - 24 * 60 * 60 * 1000).toISOString()
    
    expect(wrapper.vm.formatRelativeTime(oneHourAgo)).toContain('h ago')
    expect(wrapper.vm.formatRelativeTime(oneDayAgo)).toContain('d ago')
  })

  it('formats message time correctly', () => {
    const timeString = '2025-01-01T10:30:00Z'
    const formatted = wrapper.vm.formatTime(timeString)
    expect(formatted).toMatch(/\d{1,2}:\d{2}/)
  })

  it('gets correct sender name based on sender type', () => {
    expect(wrapper.vm.getSenderName('123', 'MANAGER')).toBe('Property Manager')
    expect(wrapper.vm.getSenderName('123', 'OWNER')).toBe('Owner')
    expect(wrapper.vm.getSenderName('123', 'SYSTEM')).toBe('System')
  })

  it('shows loading state correctly', async () => {
    store.loading = true
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.find('.animate-spin').exists()).toBe(true)
  })

  it('handles message sending errors gracefully', async () => {
    const errorMessage = 'Failed to send message'
    vi.spyOn(store, 'sendMessage').mockRejectedValue(new Error(errorMessage))
    
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    const textarea = wrapper.find('textarea')
    await textarea.setValue('Test message')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    // Should handle error without crashing
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sendingMessage).toBe(false)
  })

  it('clears message input after successful send', async () => {
    store.currentConversation = mockConversation
    
    await wrapper.vm.$nextTick()
    
    const textarea = wrapper.find('textarea')
    await textarea.setValue('Test message')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.vm.newMessage).toBe('')
  })
})