import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import NotificationCenter from '../NotificationCenter.vue'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import type { NotificationCenter as NotificationCenterType, Notification } from '@/types/customerExperience'

describe('NotificationCenter', () => {
  let wrapper: VueWrapper
  let store: ReturnType<typeof useCustomerExperienceStore>
  
  const mockNotificationCenter: NotificationCenterType = {
    id: 'notif_center_123',
    tenantId: 'tenant_123',
    notifications: [
      {
        id: 'notif_1',
        recipientId: 'tenant_123',
        recipientType: 'TENANT',
        type: 'SYSTEM',
        priority: 'HIGH',
        title: 'Maintenance Scheduled',
        content: 'Water heater maintenance scheduled for tomorrow',
        status: 'UNREAD',
        category: 'MAINTENANCE',
        channels: ['EMAIL', 'IN_APP'],
        data: {
          propertyId: 'property_123',
          maintenanceId: 'maint_456'
        },
        scheduledFor: '2025-01-02T09:00:00Z',
        expiresAt: '2025-01-10T23:59:59Z',
        readAt: null,
        actionTaken: null,
        createdAt: '2025-01-01T12:00:00Z',
        updatedAt: '2025-01-01T12:00:00Z',
        createdBy: 'system'
      },
      {
        id: 'notif_2',
        recipientId: 'tenant_123',
        recipientType: 'TENANT',
        type: 'COMMUNICATION',
        priority: 'NORMAL',
        title: 'New Message from Property Manager',
        content: 'You have a new message regarding your lease renewal',
        status: 'READ',
        category: 'COMMUNICATION',
        channels: ['IN_APP', 'PUSH'],
        data: {
          messageId: 'msg_789',
          conversationId: 'conv_456'
        },
        scheduledFor: '2025-01-01T14:00:00Z',
        expiresAt: null,
        readAt: '2025-01-01T15:00:00Z',
        actionTaken: 'VIEWED_MESSAGE',
        createdAt: '2025-01-01T14:00:00Z',
        updatedAt: '2025-01-01T15:00:00Z',
        createdBy: 'manager_123'
      }
    ],
    categories: [
      {
        id: 'cat_maint',
        name: 'MAINTENANCE',
        label: 'Maintenance',
        description: 'Property maintenance notifications',
        color: '#f59e0b',
        icon: 'wrench',
        isEnabled: true,
        defaultChannels: ['EMAIL', 'IN_APP'],
        urgencyLevels: ['LOW', 'NORMAL', 'HIGH'],
        retentionDays: 30
      },
      {
        id: 'cat_comm',
        name: 'COMMUNICATION',
        label: 'Communication',
        description: 'Messages and communication',
        color: '#3b82f6',
        icon: 'chat-bubble-left',
        isEnabled: true,
        defaultChannels: ['IN_APP', 'PUSH'],
        urgencyLevels: ['NORMAL', 'HIGH'],
        retentionDays: 90
      }
    ],
    channels: [
      {
        id: 'ch_email',
        type: 'EMAIL',
        name: 'Email',
        description: 'Email notifications',
        isEnabled: true,
        configuration: {
          fromAddress: 'noreply@maagi.com',
          templates: {},
          rateLimits: {
            maxPerHour: 10,
            maxPerDay: 50
          }
        }
      },
      {
        id: 'ch_inapp',
        type: 'IN_APP',
        name: 'In-App',
        description: 'In-app notifications',
        isEnabled: true,
        configuration: {
          showToast: true,
          persistInCenter: true,
          autoMarkRead: false
        }
      }
    ],
    preferences: {
      defaultChannels: ['EMAIL', 'IN_APP'],
      quietHours: {
        enabled: true,
        start: '22:00',
        end: '08:00',
        timezone: 'Europe/Paris'
      },
      categoryPreferences: {},
      emailDigest: {
        enabled: true,
        frequency: 'DAILY',
        time: '09:00'
      },
      language: 'fr',
      timezone: 'Europe/Paris'
    },
    stats: {
      totalNotifications: 2,
      unreadCount: 1,
      todayCount: 2,
      thisWeekCount: 2,
      categoryStats: {},
      channelStats: {}
    },
    isOnline: true,
    lastCheckedAt: '2025-01-01T16:00:00Z',
    createdAt: '2025-01-01T00:00:00Z',
    updatedAt: '2025-01-01T16:00:00Z'
  }

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)
    
    wrapper = mount(NotificationCenter, {
      global: {
        plugins: [pinia],
        stubs: {
          NotificationPreferencesModal: true,
          NotificationDetailsModal: true
        }
      }
    })
    
    store = useCustomerExperienceStore()
    
    // Mock store methods
    vi.spyOn(store, 'fetchNotificationCenter').mockResolvedValue(undefined)
    vi.spyOn(store, 'markNotificationAsRead').mockResolvedValue(undefined)
    vi.spyOn(store, 'markAllNotificationsAsRead').mockResolvedValue(undefined)
    vi.spyOn(store, 'deleteNotification').mockResolvedValue(undefined)
    
    // Set mock data
    store.notificationCenter = mockNotificationCenter
  })

  it('renders the notification center correctly', () => {
    expect(wrapper.find('h2').text()).toBe('Notifications')
  })

  it('displays notification stats correctly', async () => {
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Total')
    expect(wrapper.text()).toContain('2') // Total notifications
    expect(wrapper.text()).toContain('Unread')
    expect(wrapper.text()).toContain('1') // Unread count
  })

  it('shows filter tabs for categories', async () => {
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('All')
    expect(wrapper.text()).toContain('Maintenance')
    expect(wrapper.text()).toContain('Communication')
  })

  it('displays mark all as read button', () => {
    const markAllButton = wrapper.find('button:contains("Mark All Read")')
    expect(markAllButton.exists()).toBe(true)
  })

  it('displays notification preferences button', () => {
    const prefsButton = wrapper.find('button:contains("Preferences")')
    expect(prefsButton.exists()).toBe(true)
  })

  it('shows notification list correctly', async () => {
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Maintenance Scheduled')
    expect(wrapper.text()).toContain('New Message from Property Manager')
  })

  it('displays unread indicator for unread notifications', async () => {
    await wrapper.vm.$nextTick()
    
    // Should show blue dot for unread notifications
    const unreadIndicator = wrapper.find('.bg-blue-500')
    expect(unreadIndicator.exists()).toBe(true)
  })

  it('shows correct priority badges', async () => {
    await wrapper.vm.$nextTick()
    
    // High priority notification should have red badge
    expect(wrapper.text()).toContain('High')
    // Normal priority notification should have blue badge  
    expect(wrapper.text()).toContain('Normal')
  })

  it('displays notification timestamps correctly', async () => {
    await wrapper.vm.$nextTick()
    
    // Should show relative timestamps
    expect(wrapper.text()).toMatch(/\d+ hours? ago|\d+ days? ago|just now/)
  })

  it('calls fetchNotificationCenter on mount', () => {
    expect(store.fetchNotificationCenter).toHaveBeenCalledWith('current-user-id')
  })

  it('marks notification as read when clicked', async () => {
    await wrapper.vm.$nextTick()

    const notificationCards = wrapper.findAll('.cursor-pointer')
    const notificationCard = notificationCards[0]
    await notificationCard.trigger('click')

    expect(store.markNotificationAsRead).toHaveBeenCalledWith('notif_1')
  })

  it('marks all notifications as read when button clicked', async () => {
    const markAllButton = wrapper.find('button:contains("Mark All Read")')
    await markAllButton.trigger('click')
    
    expect(store.markAllNotificationsAsRead).toHaveBeenCalled()
  })

  it('filters notifications by category', async () => {
    await wrapper.vm.$nextTick()
    
    // Click on Maintenance category
    const maintenanceTab = wrapper.find('button:contains("Maintenance")')
    await maintenanceTab.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.vm.selectedCategory).toBe('MAINTENANCE')
    
    // Should only show maintenance notifications
    const filteredNotifications = wrapper.vm.filteredNotifications
    expect(filteredNotifications.every(n => n.category === 'MAINTENANCE')).toBe(true)
  })

  it('filters notifications by priority', async () => {
    const priorityFilter = wrapper.find('#priority-filter')
    await priorityFilter.setValue('HIGH')
    await priorityFilter.trigger('change')
    
    await wrapper.vm.$nextTick()
    
    const filteredNotifications = wrapper.vm.filteredNotifications
    expect(filteredNotifications.every(n => n.priority === 'HIGH')).toBe(true)
  })

  it('filters notifications by status', async () => {
    const statusFilter = wrapper.find('#status-filter')
    await statusFilter.setValue('UNREAD')
    await statusFilter.trigger('change')
    
    await wrapper.vm.$nextTick()
    
    const filteredNotifications = wrapper.vm.filteredNotifications
    expect(filteredNotifications.every(n => n.status === 'UNREAD')).toBe(true)
  })

  it('shows empty state when no notifications', async () => {
    store.notificationCenter = {
      ...mockNotificationCenter,
      notifications: []
    }
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('No notifications')
    expect(wrapper.text()).toContain('All caught up')
  })

  it('handles notification deletion', async () => {
    await wrapper.vm.$nextTick()
    
    // Simulate clicking delete button (would be in dropdown menu)
    await wrapper.vm.deleteNotification('notif_1')
    
    expect(store.deleteNotification).toHaveBeenCalledWith('notif_1')
  })

  it('opens preferences modal when preferences button is clicked', async () => {
    const prefsButton = wrapper.find('button:contains("Preferences")')
    await prefsButton.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.vm.showPreferencesModal).toBe(true)
  })

  it('opens notification details modal when notification is clicked', async () => {
    await wrapper.vm.$nextTick()

    const notificationCards = wrapper.findAll('.cursor-pointer')
    const notificationCard = notificationCards[0]
    await notificationCard.trigger('click')

    await wrapper.vm.$nextTick()
    
    expect(wrapper.vm.showDetailsModal).toBe(true)
    expect(wrapper.vm.selectedNotification).toBeTruthy()
  })

  it('shows loading state correctly', async () => {
    store.loading = true
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.find('.animate-spin').exists()).toBe(true)
  })

  it('displays error state correctly', async () => {
    store.error = 'Failed to load notifications'
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Error')
    expect(wrapper.text()).toContain('Failed to load notifications')
  })

  it('formats notification time correctly', () => {
    const now = new Date()
    const oneHourAgo = new Date(now.getTime() - 60 * 60 * 1000).toISOString()
    const oneDayAgo = new Date(now.getTime() - 24 * 60 * 60 * 1000).toISOString()
    
    expect(wrapper.vm.formatNotificationTime(oneHourAgo)).toContain('hour')
    expect(wrapper.vm.formatNotificationTime(oneDayAgo)).toContain('day')
  })

  it('gets correct priority badge class', () => {
    expect(wrapper.vm.getPriorityBadgeClass('HIGH')).toContain('bg-red-100 text-red-800')
    expect(wrapper.vm.getPriorityBadgeClass('NORMAL')).toContain('bg-blue-100 text-blue-800')
    expect(wrapper.vm.getPriorityBadgeClass('LOW')).toContain('bg-gray-100 text-gray-800')
  })

  it('gets correct category icon', () => {
    expect(wrapper.vm.getCategoryIcon('MAINTENANCE')).toBe('wrench')
    expect(wrapper.vm.getCategoryIcon('COMMUNICATION')).toBe('chat-bubble-left')
  })

  it('calculates unread count correctly', async () => {
    await wrapper.vm.$nextTick()
    
    const unreadCount = wrapper.vm.unreadCount
    expect(unreadCount).toBe(1)
  })

  it('groups notifications by date correctly', async () => {
    await wrapper.vm.$nextTick()
    
    const groupedNotifications = wrapper.vm.groupedNotifications
    expect(Object.keys(groupedNotifications).length).toBeGreaterThan(0)
  })

  it('handles bulk selection of notifications', async () => {
    await wrapper.vm.$nextTick()
    
    // Select multiple notifications
    await wrapper.vm.toggleNotificationSelection('notif_1')
    await wrapper.vm.toggleNotificationSelection('notif_2')
    
    expect(wrapper.vm.selectedNotifications.size).toBe(2)
  })

  it('supports bulk actions on selected notifications', async () => {
    await wrapper.vm.$nextTick()
    
    // Select notifications
    await wrapper.vm.toggleNotificationSelection('notif_1')
    await wrapper.vm.toggleNotificationSelection('notif_2')
    
    // Perform bulk mark as read
    await wrapper.vm.bulkMarkAsRead()
    
    // Should call markNotificationAsRead for each selected notification
    expect(store.markNotificationAsRead).toHaveBeenCalledWith('notif_1')
    expect(store.markNotificationAsRead).toHaveBeenCalledWith('notif_2')
  })

  it('clears selection after bulk action', async () => {
    await wrapper.vm.$nextTick()
    
    await wrapper.vm.toggleNotificationSelection('notif_1')
    await wrapper.vm.bulkMarkAsRead()
    
    expect(wrapper.vm.selectedNotifications.size).toBe(0)
  })

  it('updates notification center stats after actions', async () => {
    const initialUnreadCount = store.notificationCenter?.stats.unreadCount
    
    await wrapper.vm.$nextTick()
    
    // Mark notification as read
    await wrapper.vm.markAsRead('notif_1')
    
    // Should trigger refresh of notification center
    expect(store.fetchNotificationCenter).toHaveBeenCalledTimes(2) // Once on mount, once after action
  })

  it('refreshes notifications when refresh button is clicked', async () => {
    const refreshButton = wrapper.find('button[title="Refresh"]')
    
    await refreshButton.trigger('click')
    
    expect(store.fetchNotificationCenter).toHaveBeenCalledTimes(2)
  })

  it('handles keyboard navigation', async () => {
    await wrapper.vm.$nextTick()

    // Focus first notification
    const notificationItems = wrapper.findAll('.notification-item')
    const firstNotification = notificationItems[0]
    await firstNotification.trigger('keydown.enter')

    // Should open notification details
    expect(wrapper.vm.showDetailsModal).toBe(true)
  })

  it('supports notification search', async () => {
    const searchInput = wrapper.find('input[placeholder="Search notifications..."]')
    await searchInput.setValue('maintenance')
    
    await wrapper.vm.$nextTick()
    
    const filteredNotifications = wrapper.vm.filteredNotifications
    expect(filteredNotifications.every(n => 
      n.title.toLowerCase().includes('maintenance') || 
      n.content.toLowerCase().includes('maintenance')
    )).toBe(true)
  })
})