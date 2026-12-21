/* eslint-disable @typescript-eslint/no-explicit-any -- loose mock fixtures */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import NotificationCenter from '../NotificationCenter.vue'
import NotificationPreferencesModal from '../NotificationPreferencesModal.vue'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import { CustomerExperienceService } from '@/services/customerExperienceService'
import type { NotificationCenter as NotificationCenterType } from '@/types/customerExperience'

vi.mock('@/services/customerExperienceService')
const dialog = vi.hoisted(() => ({ confirmDialog: vi.fn(), promptDialog: vi.fn() }))
vi.mock('@/composables/useConfirmDialog', () => dialog)

const service = vi.mocked(CustomerExperienceService)

const minutesAgo = (m: number) => new Date(Date.now() - m * 60 * 1000).toISOString()

const buildCenter = (): NotificationCenterType => ({
  id: 'notif_user',
  userId: 'current-user-id',
  userType: 'TENANT',
  notifications: [
    {
      id: 'notif_1',
      userId: 'current-user-id',
      title: 'Rent due',
      message: 'Your rent is due soon',
      type: 'PAYMENT_DUE',
      category: 'FINANCIAL',
      priority: 'HIGH',
      status: 'DELIVERED',
      sentAt: minutesAgo(120),
      channels: [],
      createdAt: minutesAgo(120),
      updatedAt: minutesAgo(120)
    },
    {
      id: 'notif_2',
      userId: 'current-user-id',
      title: 'Repair scheduled',
      message: 'A plumber will visit tomorrow',
      type: 'MAINTENANCE_UPDATE',
      category: 'MAINTENANCE',
      priority: 'NORMAL',
      status: 'READ',
      readAt: minutesAgo(10),
      sentAt: minutesAgo(30),
      channels: [],
      createdAt: minutesAgo(30),
      updatedAt: minutesAgo(10)
    },
    {
      id: 'notif_3',
      userId: 'current-user-id',
      title: 'Water cut',
      message: 'Water will be cut tonight',
      type: 'SYSTEM_ALERT',
      category: 'SYSTEM',
      priority: 'URGENT',
      status: 'DELIVERED',
      sentAt: minutesAgo(5),
      channels: [],
      createdAt: minutesAgo(5),
      updatedAt: minutesAgo(5)
    }
  ],
  unreadCount: 2,
  preferences: {} as any,
  enabledChannels: ['IN_APP'],
  createdAt: minutesAgo(500),
  updatedAt: minutesAgo(5)
} as unknown as NotificationCenterType)

describe('NotificationCenter', () => {
  let wrapper: VueWrapper
  let store: ReturnType<typeof useCustomerExperienceStore>

  const mountComponent = async (center: NotificationCenterType | null = buildCenter()) => {
    const pinia = createPinia()
    setActivePinia(pinia)
    if (center) {
      service.getNotificationCenter.mockResolvedValue(center)
    } else {
      service.getNotificationCenter.mockResolvedValue({ ...buildCenter(), notifications: [], unreadCount: 0 })
    }
    service.markNotificationAsRead.mockResolvedValue(undefined)

    wrapper = mount(NotificationCenter, {
      global: { plugins: [pinia], stubs: { NotificationPreferencesModal: true } }
    })
    store = useCustomerExperienceStore()
    await flushPromises()
  }

  const buttonByText = (text: string) =>
    wrapper.findAll('button').find(b => b.text().includes(text))

  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    wrapper?.unmount()
    vi.restoreAllMocks()
  })

  it('renders the header with the unread count', async () => {
    await mountComponent()

    expect(wrapper.find('h3').text()).toBe('Notifications')
    expect(wrapper.text()).toContain('2 unread notifications')
  })

  it('fetches the notification center on mount', async () => {
    await mountComponent()

    expect(service.getNotificationCenter).toHaveBeenCalledWith('current-user-id')
    expect(store.notifications).toHaveLength(3)
  })

  it('shows All / Unread / Read tabs with counts', async () => {
    await mountComponent()

    const tabs = wrapper.findAll('nav button').map(b => b.text().replace(/\s+/g, ' '))
    expect(tabs).toEqual(['All 3', 'Unread 2', 'Read 1'])
  })

  it('lists notifications sorted by priority then date', async () => {
    await mountComponent()

    const titles = wrapper.findAll('p.text-sm.font-medium').map(p => p.text())
    expect(titles).toEqual(['Water cut', 'Rent due', 'Repair scheduled'])
  })

  it('shows priority badges for urgent and high notifications only', async () => {
    await mountComponent()

    expect(wrapper.text()).toContain('Urgent')
    expect(wrapper.text()).toContain('High Priority')
    expect(wrapper.text().match(/High Priority/g)).toHaveLength(1)
  })

  it('shows category labels', async () => {
    await mountComponent()

    const text = wrapper.text()
    expect(text).toContain('Financial')
    expect(text).toContain('Maintenance')
    expect(text).toContain('System')
  })

  it('shows an unread indicator only on unread notifications', async () => {
    await mountComponent()

    expect(wrapper.findAll('.bg-blue-600.rounded-full.w-2')).toHaveLength(2)
  })

  it('shows relative timestamps', async () => {
    await mountComponent()

    const text = wrapper.text()
    expect(text).toContain('2h ago')
    expect(text).toContain('30m ago')
    expect(text).toContain('5m ago')
  })

  it('filters by unread and read tabs', async () => {
    await mountComponent()

    await wrapper.findAll('nav button').find(b => b.text().startsWith('Unread'))!.trigger('click')
    expect(wrapper.text()).toContain('Rent due')
    expect(wrapper.text()).not.toContain('Repair scheduled')

    await wrapper.findAll('nav button').find(b => b.text().startsWith('Read'))!.trigger('click')
    expect(wrapper.text()).toContain('Repair scheduled')
    expect(wrapper.text()).not.toContain('Rent due')
  })

  it('filters by category and toggles the filter off again', async () => {
    await mountComponent()
    const maintenance = wrapper.findAll('.flex-wrap button').find(b => b.text() === 'Maintenance')!

    await maintenance.trigger('click')
    expect(wrapper.text()).toContain('Repair scheduled')
    expect(wrapper.text()).not.toContain('Rent due')

    await maintenance.trigger('click')
    expect(wrapper.text()).toContain('Rent due')
  })

  it('marks a notification as read when clicked', async () => {
    await mountComponent()

    const card = wrapper.findAll('.cursor-pointer').find(c => c.text().includes('Rent due'))!
    await card.trigger('click')
    await flushPromises()

    expect(service.markNotificationAsRead).toHaveBeenCalledWith('notif_1')
    expect(store.unreadNotifications).toBe(1)
  })

  it('does not re-mark an already read notification on click', async () => {
    await mountComponent()

    const card = wrapper.findAll('.cursor-pointer').find(c => c.text().includes('Repair scheduled'))!
    await card.trigger('click')
    await flushPromises()

    expect(service.markNotificationAsRead).not.toHaveBeenCalled()
  })

  it('marks a single notification read via the check button without opening it', async () => {
    await mountComponent()

    await wrapper.find('button[title="Mark as read"]').trigger('click')
    await flushPromises()

    expect(service.markNotificationAsRead).toHaveBeenCalledTimes(1)
  })

  it('marks every unread notification as read with "Mark All Read"', async () => {
    await mountComponent()

    await buttonByText('Mark All Read')!.trigger('click')
    await flushPromises()

    expect(service.markNotificationAsRead).toHaveBeenCalledTimes(2)
    expect(service.markNotificationAsRead).toHaveBeenCalledWith('notif_1')
    expect(service.markNotificationAsRead).toHaveBeenCalledWith('notif_3')
    expect(store.unreadNotifications).toBe(0)
    expect(buttonByText('Mark All Read')).toBeUndefined()
  })

  it('deletes a notification after confirmation', async () => {
    await mountComponent()
    dialog.confirmDialog.mockResolvedValue(true)

    await wrapper.find('button[title="Delete"]').trigger('click')
    await flushPromises()

    expect(store.notifications).toHaveLength(2)
    expect(wrapper.text()).not.toContain('Water cut')
  })

  it('keeps the notification when deletion is not confirmed', async () => {
    await mountComponent()
    dialog.confirmDialog.mockResolvedValue(false)

    await wrapper.find('button[title="Delete"]').trigger('click')
    await flushPromises()

    expect(store.notifications).toHaveLength(3)
  })

  it('opens the preferences modal from the Settings button', async () => {
    await mountComponent()

    const modal = () => wrapper.findComponent(NotificationPreferencesModal)
    expect(modal().props('show')).toBe(false)

    await buttonByText('Settings')!.trigger('click')

    expect(modal().props('show')).toBe(true)
  })

  it('refreshes the notification center after preferences are updated', async () => {
    await mountComponent()

    wrapper.findComponent(NotificationPreferencesModal).vm.$emit('save')

    expect(service.getNotificationCenter).toHaveBeenCalledTimes(2)
  })

  it('shows the empty state when there are no notifications', async () => {
    await mountComponent(null)

    expect(wrapper.text()).toContain('No notifications')
    expect(wrapper.text()).toContain("You're all caught up")
    expect(buttonByText('Mark All Read')).toBeUndefined()
  })

  it('shows the loading state while the first fetch is pending', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    service.getNotificationCenter.mockImplementation(() => new Promise(() => {}))

    wrapper = mount(NotificationCenter, {
      global: { plugins: [pinia], stubs: { NotificationPreferencesModal: true } }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Loading notifications...')
    expect(wrapper.find('.animate-spin').exists()).toBe(true)
  })

  it('displays the error when fetching fails', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    service.getNotificationCenter.mockRejectedValue(new Error('Failed to load notifications'))

    wrapper = mount(NotificationCenter, {
      global: { plugins: [pinia], stubs: { NotificationPreferencesModal: true } }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Error')
    expect(wrapper.text()).toContain('Failed to load notifications')
  })
})
