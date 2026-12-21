import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createTestingPinia } from '@pinia/testing'
import QuickActionsDropdown from '../QuickActionsDropdown.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      navigation: {
        quickActionsMenu: {
          toggle: 'Open quick actions menu'
        },
        quickActions: {
          addClient: 'Add Client',
          analytics: 'View Analytics',
          bulkProcess: 'Bulk Process'
        }
      }
    }
  }
})

// The component checks permissions through useRolePermissions
vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasPermission: vi.fn(() => true)
  })
}))

// Mock quick actions config
vi.mock('@/config/quickActionsConfig', () => ({
  quickActionsMap: {
    'property-owners': [
      {
        id: 'add-client',
        icon: 'PlusIcon',
        labelKey: 'navigation.quickActions.addClient',
        action: 'navigate',
        href: '/owners/create',
        requiresPermission: 'property_owners:write'
      },
      {
        id: 'analytics',
        icon: 'ChartBarIcon',
        labelKey: 'navigation.quickActions.analytics',
        action: 'navigate',
        href: '/owners/analytics'
      }
    ]
  }
}))

describe('QuickActionsDropdown', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  const createWrapper = (props = {}) => {
    return mount(QuickActionsDropdown, {
      attachTo: document.body, // focus assertions need a real document
      props: {
        section: 'property-owners',
        ...props
      },
      global: {
        plugins: [createTestingPinia()],
        // The global test setup replaces VTU's default stubs, so stub Transition
        // explicitly to make v-if removal immediate
        stubs: { transition: true },
        // The global test setup installs its own i18n; route $t to this test's messages
        mocks: { $t: (...args: any[]) => (i18n.global.t as any)(...args) }
      }
    })
  }

  describe('Dropdown Toggle', () => {
    it('should render trigger button', () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')
      expect(trigger.exists()).toBe(true)
    })

    it('should show dropdown when trigger is clicked', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.exists()).toBe(true)
    })

    it('should hide dropdown when clicked outside', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      // Simulate click outside
      document.dispatchEvent(new Event('click'))
      await wrapper.vm.$nextTick()

      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.exists()).toBe(false)
    })

    it('should toggle dropdown with Enter key', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('keydown.enter')

      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.exists()).toBe(true)
    })

    it('should close dropdown with Escape key', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')
      await trigger.trigger('keydown.escape')

      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.exists()).toBe(false)
    })
  })

  describe('Action Items', () => {
    it('should render action items from config', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const addClientAction = wrapper.find('[data-testid="quick-action-add-client"]')
      const analyticsAction = wrapper.find('[data-testid="quick-action-analytics"]')

      expect(addClientAction.exists()).toBe(true)
      expect(analyticsAction.exists()).toBe(true)
    })

    it('should display translated action labels', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const addClientAction = wrapper.find('[data-testid="quick-action-add-client"]')
      expect(addClientAction.text()).toContain('Add Client')
    })

    it('should emit action executed event when action is clicked', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const addClientAction = wrapper.find('[data-testid="quick-action-add-client"]')
      await addClientAction.trigger('click')

      expect(wrapper.emitted('actionExecuted')).toBeTruthy()
      expect(wrapper.emitted('actionExecuted')?.[0][0]).toMatchObject({
        id: 'add-client',
        action: 'navigate'
      })
    })

    it('should close dropdown after action execution', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const addClientAction = wrapper.find('[data-testid="quick-action-add-client"]')
      await addClientAction.trigger('click')

      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.exists()).toBe(false)
    })
  })

  describe('Keyboard Navigation', () => {
    it('should focus first action when dropdown opens', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')
      await wrapper.vm.$nextTick()

      const firstAction = wrapper.find('[data-testid="quick-action-add-client"]')
      expect(document.activeElement).toBe(firstAction.element)
    })

    it('should navigate between actions with arrow keys', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const firstAction = wrapper.find('[data-testid="quick-action-add-client"]')
      const secondAction = wrapper.find('[data-testid="quick-action-analytics"]')

      await firstAction.trigger('keydown.arrow-down')

      expect(document.activeElement).toBe(secondAction.element)
    })

    it('should execute action with Enter key', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const firstAction = wrapper.find('[data-testid="quick-action-add-client"]')
      await firstAction.trigger('keydown.enter')

      expect(wrapper.emitted('actionExecuted')).toBeTruthy()
    })
  })

  describe('Accessibility', () => {
    it('should have proper ARIA attributes on trigger', () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      expect(trigger.attributes('aria-label')).toBe('Open quick actions menu')
      expect(trigger.attributes('aria-expanded')).toBe('false')
      expect(trigger.attributes('aria-haspopup')).toBe('true')
    })

    it('should update aria-expanded when dropdown is opened', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      expect(trigger.attributes('aria-expanded')).toBe('true')
    })

    it('should have proper menu role attributes', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.attributes('role')).toBe('menu')
    })

    it('should have menuitem role on action items', async () => {
      const wrapper = createWrapper()
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const action = wrapper.find('[data-testid="quick-action-add-client"]')
      expect(action.attributes('role')).toBe('menuitem')
    })
  })

  describe('Custom Actions', () => {
    it('should use custom actions when provided', async () => {
      const customActions = [
        {
          id: 'custom-action',
          icon: 'CustomIcon',
          labelKey: 'navigation.quickActions.custom',
          action: 'custom'
        }
      ]

      const wrapper = createWrapper({ actions: customActions })
      const trigger = wrapper.find('[data-testid="quick-actions-trigger-property-owners"]')

      await trigger.trigger('click')

      const customAction = wrapper.find('[data-testid="quick-action-custom-action"]')
      expect(customAction.exists()).toBe(true)
    })
  })

  describe('Performance', () => {
    it('should not render dropdown content when closed', () => {
      const wrapper = createWrapper()
      const menu = wrapper.find('[data-testid="quick-actions-menu-property-owners"]')
      expect(menu.exists()).toBe(false)
    })

    it('should cleanup event listeners on unmount', () => {
      const removeEventListenerSpy = vi.spyOn(document, 'removeEventListener')
      const wrapper = createWrapper()

      wrapper.unmount()

      expect(removeEventListenerSpy).toHaveBeenCalledWith('click', expect.any(Function))
    })
  })
})