/* eslint-disable @typescript-eslint/no-explicit-any -- loose mock fixtures */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CommunicationCenter from '../CommunicationCenter.vue'
import NewMessageModal from '../NewMessageModal.vue'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import type { CommunicationCenter as CommunicationCenterType } from '@/types/customerExperience'

const mocks = await vi.hoisted(async () => {
  const { ref } = await import('vue')
  return {
  listConversations: vi.fn(),
  getConversation: vi.fn(),
  getMessages: vi.fn(),
  sendMessage: vi.fn(),
  connect: vi.fn(),
  disconnect: vi.fn(),
  role: { value: { slug: 'property_owner', name: 'Owner', category: 'owner' } as any },
  realtime: {
    isConnected: ref(false),
    onNewMessage: ref<((m: any) => void) | null>(null),
    onConversationUpdate: ref<((u: any) => void) | null>(null)
  }
  }
})

// Use the real English communication strings so assertions read like the UI.
vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  const { default: enCommunication } = await import('@/locales/enhanced/en/communication.json')
  const i18n = actual.createI18n({
    legacy: false,
    locale: 'en',
    messages: { en: { communication: enCommunication, navigation: { communicationCenter: 'Communication Center' } } }
  })
  return { ...actual, useI18n: () => ({ t: i18n.global.t }) }
})

vi.mock('@/services/messagingApi', () => ({
  messagingApi: {
    listConversations: mocks.listConversations,
    getConversation: mocks.getConversation,
    getMessages: mocks.getMessages,
    sendMessage: mocks.sendMessage
  }
}))

vi.mock('@/composables/useUserContext', async () => {
  const { computed } = await import('vue')
  return { useUserContext: () => ({ primaryRole: computed(() => mocks.role.value) }) }
})

const realtime = mocks.realtime

vi.mock('../../composables/useMessagingRealtime', () => ({
  useMessagingRealtime: () => ({
    isConnected: realtime.isConnected,
    connect: mocks.connect,
    disconnect: mocks.disconnect,
    sendTypingIndicator: vi.fn(),
    markAsRead: vi.fn(),
    getTypingUsers: vi.fn(),
    onNewMessage: realtime.onNewMessage,
    onConversationUpdate: realtime.onConversationUpdate
  })
}))

const hoursAgo = (h: number) => new Date(Date.now() - h * 3600 * 1000).toISOString()

const apiConversations = () => [
  {
    id: 'conv_1',
    subject: 'Heating Issue',
    status: 'open',
    message_count: 2,
    participant_count: 3,
    last_message_at: hoursAgo(1),
    created_at: hoursAgo(5)
  },
  {
    id: 'conv_2',
    subject: 'Lease renewal',
    status: 'pending',
    message_count: 1,
    last_message_at: hoursAgo(30),
    created_at: hoursAgo(40)
  }
]

const apiMessages = () => [
  { id: 'msg_1', conversation_id: 'conv_1', sender_id: 'tenant_1', sender_name: 'Jean', content: 'My heating is broken', created_at: hoursAgo(2), readBy: [] },
  { id: 'msg_2', conversation_id: 'conv_1', sender_id: 'mgr_1', sender_name: 'Site Manager', content: 'A technician comes tomorrow', created_at: hoursAgo(1), readBy: [] }
]

const communicationCenter = {
  id: 'comm_1',
  channels: [
    { id: 'channel_support', name: 'Support' },
    { id: 'channel_maintenance', name: 'Maintenance' }
  ]
} as unknown as CommunicationCenterType

describe('CommunicationCenter', () => {
  let wrapper: VueWrapper
  let store: ReturnType<typeof useCustomerExperienceStore>

  const mountComponent = async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    store = useCustomerExperienceStore()
    store.communicationCenter = communicationCenter

    wrapper = mount(CommunicationCenter, {
      global: {
        plugins: [pinia],
        stubs: { NewMessageModal: true, MessageTemplates: true, AnnouncementsManager: true }
      }
    })
    await flushPromises()
  }

  const openFirstConversation = async () => {
    await wrapper.findAll('.cursor-pointer')[0].trigger('click')
    await flushPromises()
  }

  const buttonByText = (text: string) =>
    wrapper.findAll('button').find(b => b.text().includes(text))

  beforeEach(() => {
    vi.clearAllMocks()
    sessionStorage.clear()
    vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
    mocks.role.value = { slug: 'property_owner', name: 'Owner', category: 'owner' }
    realtime.isConnected.value = false
    realtime.onNewMessage.value = null
    realtime.onConversationUpdate.value = null
    mocks.connect.mockResolvedValue(undefined)
    mocks.listConversations.mockResolvedValue({ items: apiConversations() })
    mocks.getConversation.mockImplementation(async (id: string) => ({
      id, participants: [{ id: 'p1', user_id: 'tenant_1', user_name: 'Jean', role: 'member' }, { id: 'p2', user_id: 'mgr_1' }]
    }))
    mocks.getMessages.mockResolvedValue({ items: apiMessages() })
    mocks.sendMessage.mockResolvedValue({
      id: 'msg_new', content: 'Test message', sender_id: 'me', created_at: new Date().toISOString()
    })
  })

  afterEach(() => {
    wrapper?.unmount()
    vi.restoreAllMocks()
  })

  it('renders the title and the three tabs', async () => {
    await mountComponent()

    expect(wrapper.find('h1').text()).toBe('Communication Center')
    const tabs = wrapper.findAll('nav button').map(b => b.text())
    expect(tabs[0]).toContain('Messages')
    expect(tabs).toHaveLength(3)
    expect(wrapper.find('h2').text()).toBe('Messages')
  })

  it('loads conversations from the messaging API on mount', async () => {
    await mountComponent()

    expect(mocks.listConversations).toHaveBeenCalledWith({ limit: 50, includeUnclaimedSupport: false })
    expect(wrapper.text()).toContain('Heating Issue')
    expect(wrapper.text()).toContain('Lease renewal')
  })

  it('asks for unclaimed support conversations when the user is staff', async () => {
    mocks.role.value = { slug: 'property_manager', name: 'Property Manager', category: 'agency' }
    await mountComponent()

    expect(mocks.listConversations).toHaveBeenCalledWith({ limit: 50, includeUnclaimedSupport: true })
  })

  it('lists conversations newest first with status and message counts', async () => {
    await mountComponent()

    const subjects = wrapper.findAll('.cursor-pointer p.font-medium').map(p => p.text())
    expect(subjects).toEqual(['Heating Issue', 'Lease renewal'])
    expect(wrapper.text()).toContain('2 messages')
    expect(wrapper.text()).toContain('1 message')
    expect(wrapper.text()).toContain('Open')
    expect(wrapper.text()).toContain('Pending')
    expect(wrapper.text()).toContain('1h ago')
    expect(wrapper.text()).toContain('1d ago')
  })

  it('shows the empty state when there are no conversations', async () => {
    mocks.listConversations.mockResolvedValue({ items: [] })
    await mountComponent()

    expect(wrapper.text()).toContain('No conversations')
    expect(wrapper.text()).toContain('Start a new conversation to get started')
  })

  it('keeps the list empty when loading conversations fails', async () => {
    mocks.listConversations.mockRejectedValue(new Error('boom'))
    await mountComponent()

    expect(wrapper.text()).toContain('No conversations')
  })

  it('shows the search input and filters conversations by subject', async () => {
    await mountComponent()

    const search = wrapper.find('input[placeholder="Search conversations..."]')
    expect(search.exists()).toBe(true)

    await search.setValue('lease')

    expect(wrapper.text()).toContain('Lease renewal')
    expect(wrapper.text()).not.toContain('Heating Issue')
  })

  it('shows channel filters from the communication center and toggles them', async () => {
    await mountComponent()

    expect(wrapper.text()).toContain('Support')
    expect(wrapper.text()).toContain('Maintenance')

    // all converted conversations belong to the support channel
    await buttonByText('Maintenance')!.trigger('click')
    expect(wrapper.text()).toContain('No conversations')

    await buttonByText('Maintenance')!.trigger('click')
    expect(wrapper.text()).toContain('Heating Issue')

    await buttonByText('Support')!.trigger('click')
    expect(wrapper.text()).toContain('Heating Issue')
  })

  it('prompts to select a conversation until one is opened', async () => {
    await mountComponent()

    expect(wrapper.text()).toContain('Select a conversation to view messages')
    expect(wrapper.find('textarea').exists()).toBe(false)
  })

  it('opens a conversation, loading details and messages', async () => {
    await mountComponent()
    await openFirstConversation()

    expect(mocks.getConversation).toHaveBeenCalledWith('conv_1')
    expect(mocks.getMessages).toHaveBeenCalledWith('conv_1')
    expect(wrapper.findAll('h1')[1].text()).toBe('Heating Issue')
    expect(wrapper.text()).toContain('My heating is broken')
    expect(wrapper.text()).toContain('A technician comes tomorrow')
    expect(wrapper.text()).toContain('2 participants')
    // messages from "Manager"-named senders get the staff label
    expect(wrapper.text()).toContain('Property Manager')
  })

  it('shows the unread badge for non-tenant messages in the list', async () => {
    await mountComponent()
    await openFirstConversation()

    const badge = wrapper.find('.bg-blue-600.text-white.rounded-full')
    expect(badge.exists()).toBe(true)
    expect(badge.text()).toBe('1')
  })

  it('shows the compose area with a disabled send button when empty', async () => {
    await mountComponent()
    await openFirstConversation()

    expect(wrapper.find('textarea[placeholder="Type your message..."]').exists()).toBe(true)
    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeDefined()
  })

  it('enables the send button once a message is typed', async () => {
    await mountComponent()
    await openFirstConversation()

    await wrapper.find('textarea').setValue('Test message')

    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it('sends a message via the messaging API and clears the input', async () => {
    await mountComponent()
    await openFirstConversation()

    await wrapper.find('textarea').setValue('Test message')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(mocks.sendMessage).toHaveBeenCalledWith('conv_1', { content: 'Test message', contentType: 'text' })
    expect((wrapper.find('textarea').element as HTMLTextAreaElement).value).toBe('')
    expect(wrapper.text()).toContain('Test message')
  })

  it('does not send blank messages', async () => {
    await mountComponent()
    await openFirstConversation()

    await wrapper.find('textarea').setValue('   ')
    await wrapper.find('form').trigger('submit.prevent')

    expect(mocks.sendMessage).not.toHaveBeenCalled()
  })

  it('keeps the draft and recovers when sending fails', async () => {
    mocks.sendMessage.mockRejectedValue(new Error('Failed to send message'))
    await mountComponent()
    await openFirstConversation()

    await wrapper.find('textarea').setValue('Test message')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect((wrapper.find('textarea').element as HTMLTextAreaElement).value).toBe('Test message')
    expect(wrapper.find('textarea').attributes('disabled')).toBeUndefined()
  })

  it('marks an open conversation as resolved locally', async () => {
    await mountComponent()
    await openFirstConversation()

    await buttonByText('Mark as Resolved')!.trigger('click')

    expect(wrapper.findAll('h1')[1].text()).toBe('Heating Issue')
    expect(wrapper.text()).toContain('Resolved')
    expect(buttonByText('Mark as Resolved')).toBeUndefined()
  })

  it('opens the new message modal and handles a created conversation', async () => {
    await mountComponent()
    const modal = () => wrapper.findComponent(NewMessageModal)
    expect(modal().props('show')).toBe(false)

    await buttonByText('New Conversation')!.trigger('click')
    expect(modal().props('show')).toBe(true)

    mocks.getConversation.mockResolvedValueOnce({ id: 'conv_new', subject: 'Brand new', status: 'open', participants: [] })
    modal().vm.$emit('created', 'conv_new')
    await flushPromises()

    expect(modal().props('show')).toBe(false)
    expect(wrapper.text()).toContain('Brand new')
  })

  it('connects to realtime on mount, disconnects on unmount and shows the status', async () => {
    await mountComponent()

    expect(mocks.connect).toHaveBeenCalled()
    expect(wrapper.text()).toContain('Offline')

    realtime.isConnected.value = true
    await flushPromises()
    expect(wrapper.text()).toContain('Live')

    wrapper.unmount()
    expect(mocks.disconnect).toHaveBeenCalled()
  })

  it('appends realtime messages to their conversation and counts unread ones', async () => {
    await mountComponent()
    expect(realtime.onNewMessage.value).toBeTypeOf('function')

    realtime.onNewMessage.value!({
      id: 'rt_1', conversation_id: 'conv_2', sender_id: 'x', sender_name: 'X',
      content: 'Realtime hello', created_at: new Date().toISOString()
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Realtime hello')
    expect(wrapper.find('nav button .bg-red-100').text()).toBe('1')
  })

  it('reloads conversations on significant realtime conversation updates', async () => {
    await mountComponent()
    mocks.listConversations.mockClear()

    realtime.onConversationUpdate.value!({ conversation_id: 'conv_1', type: 'status_changed', data: {} })
    await flushPromises()

    expect(mocks.listConversations).toHaveBeenCalledTimes(1)
  })

  it('remembers the active tab in sessionStorage and renders the tab content', async () => {
    await mountComponent()

    await wrapper.findAll('nav button')[1].trigger('click')

    expect(sessionStorage.getItem('communication-active-tab')).toBe('templates')
    expect(wrapper.findComponent({ name: 'MessageTemplates' }).exists()).toBe(true)
    expect(wrapper.find('input[placeholder="Search conversations..."]').exists()).toBe(false)
  })
})
