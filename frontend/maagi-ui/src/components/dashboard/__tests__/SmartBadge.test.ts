/**
 * SmartBadge Component Tests
 * 
 * Comprehensive test suite for the SmartBadge component covering
 * real-time updates, role-based visibility, and adaptive behavior.
 */

import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createTestingPinia } from '@pinia/testing'
import SmartBadge from '../SmartBadge.vue'
import type { BadgeConfig } from '@/types/smartRoleWrapper'
import type { UIProfile } from '@/types/roles'

// Mock composables
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: vi.fn((key: string, params?: any) => {
      if (params) {
        return `${key}(${JSON.stringify(params)})`
      }
      return key
    })
  })
}))

vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({
    uiProfile: vi.fn().mockReturnValue('AGENCY_DASHBOARD' as UIProfile)
  })
}))

// Mock SmartRoleWrapper
vi.mock('@/components/SmartRoleWrapper.vue', () => ({
  default: {
    name: 'SmartRoleWrapper',
    template: '<div class="mock-smart-role-wrapper"><slot /></div>',
    props: ['component', 'adaptive-classes', 'adaptive-props', 'performance-mode', 'requires-permissions', 'requires-roles'],
    emits: ['role-adapted']
  }
}))

vi.mock('@/components/Icon.vue', () => ({
  default: {
    name: 'Icon',
    template: '<i class="mock-icon" :data-name="name" :data-class="$attrs.class"></i>',
    props: ['name', 'class', 'aria-hidden']
  }
}))

describe('SmartBadge', () => {
  let wrapper: VueWrapper<any>

  const createWrapper = (config: Partial<BadgeConfig> = {}, props = {}) => {
    const defaultConfig: BadgeConfig = {
      id: 'test-badge',
      count: 5,
      variant: 'primary',
      ...config
    }

    return mount(SmartBadge, {
      props: {
        config: defaultConfig,
        size: 'md',
        maxCount: 99,
        showZero: false,
        animate: true,
        realTimeUpdates: true,
        ...props
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn
          })
        ]
      }
    })
  }

  afterEach(() => {
    if (wrapper) {
      wrapper.unmount()
    }
    vi.clearAllMocks()
  })

  describe('Basic Rendering', () => {
    it('renders with SmartRoleWrapper integration', () => {
      wrapper = createWrapper()
      
      expect(wrapper.find('.mock-smart-role-wrapper').exists()).toBe(true)
      expect(wrapper.find('.smart-badge').exists()).toBe(true)
    })

    it('renders badge container with count', () => {
      wrapper = createWrapper({ count: 5 })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(true)
      expect(badgeContainer.find('.badge-content').text()).toBe('5')
    })

    it('renders text content when provided', () => {
      wrapper = createWrapper({ text: 'New', count: undefined })
      
      const badgeContent = wrapper.find('.badge-content')
      expect(badgeContent.text()).toBe('New')
    })

    it('renders with icon when provided', () => {
      wrapper = createWrapper({ icon: 'star', count: 3 })
      
      const icon = wrapper.find('.mock-icon')
      expect(icon.exists()).toBe(true)
      expect(icon.attributes('data-name')).toBe('star')
    })
  })

  describe('Visibility Behavior', () => {
    it('shows badge when count is greater than 0', () => {
      wrapper = createWrapper({ count: 5 })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(true)
    })

    it('hides badge when count is 0 and showZero is false', () => {
      wrapper = createWrapper({ count: 0 }, { showZero: false })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(false)
    })

    it('shows badge when count is 0 and showZero is true', () => {
      wrapper = createWrapper({ count: 0 }, { showZero: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(true)
      expect(badgeContainer.find('.badge-content').text()).toBe('0')
    })

    it('hides badge when hidden property is true', () => {
      wrapper = createWrapper({ count: 5, hidden: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(false)
    })

    it('hides badge when hideWhenEmpty is true and no content', () => {
      wrapper = createWrapper({ 
        count: undefined, 
        text: undefined, 
        hideWhenEmpty: true 
      })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(false)
    })
  })

  describe('Size Variants', () => {
    it('applies correct size classes for xs', () => {
      wrapper = createWrapper({ count: 1 }, { size: 'xs' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-xs')
    })

    it('applies correct size classes for sm', () => {
      wrapper = createWrapper({ count: 1 }, { size: 'sm' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-sm')
    })

    it('applies correct size classes for md', () => {
      wrapper = createWrapper({ count: 1 }, { size: 'md' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-md')
    })

    it('applies correct size classes for lg', () => {
      wrapper = createWrapper({ count: 1 }, { size: 'lg' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-lg')
    })

    it('hides icon in xs size when text is present', () => {
      wrapper = createWrapper({ 
        icon: 'star', 
        count: 5 
      }, { size: 'xs' })
      
      const icon = wrapper.find('.mock-icon')
      expect(icon.exists()).toBe(false)
    })
  })

  describe('Color Variants', () => {
    it('applies default variant classes', () => {
      wrapper = createWrapper({ variant: 'default' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-default')
    })

    it('applies primary variant classes', () => {
      wrapper = createWrapper({ variant: 'primary' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-primary')
    })

    it('applies success variant classes', () => {
      wrapper = createWrapper({ variant: 'success' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-success')
    })

    it('applies warning variant classes', () => {
      wrapper = createWrapper({ variant: 'warning' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-warning')
    })

    it('applies danger variant classes', () => {
      wrapper = createWrapper({ variant: 'danger' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-danger')
    })

    it('applies solid variant classes', () => {
      wrapper = createWrapper({ variant: 'primary-solid' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-primary-solid')
    })
  })

  describe('Count Formatting', () => {
    it('displays count normally when under maxCount', () => {
      wrapper = createWrapper({ count: 50 }, { maxCount: 99 })
      
      const badgeContent = wrapper.find('.badge-content')
      expect(badgeContent.text()).toBe('50')
    })

    it('displays maxCount+ when count exceeds maxCount', () => {
      wrapper = createWrapper({ count: 150 }, { maxCount: 99 })
      
      const badgeContent = wrapper.find('.badge-content')
      expect(badgeContent.text()).toBe('99+')
    })

    it('handles zero count correctly', () => {
      wrapper = createWrapper({ count: 0 }, { showZero: true })
      
      const badgeContent = wrapper.find('.badge-content')
      expect(badgeContent.text()).toBe('0')
    })
  })

  describe('Clickable Behavior', () => {
    it('applies clickable class when clickable is true', () => {
      wrapper = createWrapper({ clickable: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-clickable')
      expect(badgeContainer.attributes('role')).toBe('button')
      expect(badgeContainer.attributes('tabindex')).toBe('0')
    })

    it('does not apply clickable class when clickable is false', () => {
      wrapper = createWrapper({ clickable: false })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).not.toContain('badge-clickable')
      expect(badgeContainer.attributes('role')).toBe('status')
      expect(badgeContainer.attributes('tabindex')).toBe('-1')
    })

    it('emits badge-clicked event when clicked and clickable', async () => {
      wrapper = createWrapper({ id: 'test-badge', clickable: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      await badgeContainer.trigger('click')
      
      expect(wrapper.emitted('badge-clicked')).toBeTruthy()
      expect(wrapper.emitted('badge-clicked')[0]).toEqual(['test-badge', expect.any(Object)])
    })

    it('does not emit badge-clicked when not clickable', async () => {
      wrapper = createWrapper({ clickable: false })
      
      const badgeContainer = wrapper.find('.badge-container')
      await badgeContainer.trigger('click')
      
      expect(wrapper.emitted('badge-clicked')).toBeFalsy()
    })

    it('handles keyboard events when clickable', async () => {
      wrapper = createWrapper({ id: 'test-badge', clickable: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      
      // Test Enter key
      await badgeContainer.trigger('keydown', { key: 'Enter' })
      expect(wrapper.emitted('badge-clicked')).toBeTruthy()
      
      // Test Space key
      await badgeContainer.trigger('keydown', { key: ' ' })
      expect(wrapper.emitted('badge-clicked')).toHaveLength(2)
    })

    it('does not respond to keyboard events when not clickable', async () => {
      wrapper = createWrapper({ clickable: false })
      
      const badgeContainer = wrapper.find('.badge-container')
      await badgeContainer.trigger('keydown', { key: 'Enter' })
      
      expect(wrapper.emitted('badge-clicked')).toBeFalsy()
    })
  })

  describe('Loading State', () => {
    it('shows loading spinner when loading is true', () => {
      wrapper = createWrapper({ loading: true })
      
      const loadingSpinner = wrapper.find('.badge-loading')
      expect(loadingSpinner.exists()).toBe(true)
      expect(loadingSpinner.find('.loading-spinner').exists()).toBe(true)
    })

    it('applies loading state class when loading', () => {
      wrapper = createWrapper({ loading: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-loading-state')
    })

    it('prevents clicks when loading', async () => {
      wrapper = createWrapper({ clickable: true, loading: true })
      
      const badgeContainer = wrapper.find('.badge-container')
      await badgeContainer.trigger('click')
      
      expect(wrapper.emitted('badge-clicked')).toBeFalsy()
    })
  })

  describe('Priority Styling', () => {
    it('applies critical priority classes', () => {
      wrapper = createWrapper({ priority: 'critical' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-priority-critical')
    })

    it('applies high priority classes', () => {
      wrapper = createWrapper({ priority: 'high' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-priority-high')
    })
  })

  describe('Animation and Real-time Updates', () => {
    it('triggers pulse animation when count changes', async () => {
      wrapper = createWrapper({ count: 5 }, { animate: true, realTimeUpdates: true })
      
      // Change the count
      await wrapper.setProps({
        config: { ...wrapper.props('config'), count: 10 }
      })
      
      await nextTick()
      
      // Should have pulse animation
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-animated')
      
      const pulseRing = wrapper.find('.badge-pulse')
      expect(pulseRing.exists()).toBe(true)
    })

    it('emits count-updated when count changes', async () => {
      wrapper = createWrapper({ count: 5 }, { realTimeUpdates: true })
      
      // Change the count
      await wrapper.setProps({
        config: { ...wrapper.props('config'), count: 8 }
      })
      
      expect(wrapper.emitted('count-updated')).toBeTruthy()
      expect(wrapper.emitted('count-updated')[0]).toEqual([8])
    })

    it('does not trigger animation when animate is false', async () => {
      wrapper = createWrapper({ count: 5 }, { animate: false, realTimeUpdates: true })
      
      // Change the count
      await wrapper.setProps({
        config: { ...wrapper.props('config'), count: 10 }
      })
      
      await nextTick()
      
      const pulseRing = wrapper.find('.badge-pulse')
      expect(pulseRing.exists()).toBe(false)
    })
  })

  describe('Accessibility', () => {
    it('has proper ARIA label for count badges', () => {
      wrapper = createWrapper({ count: 5, labelKey: 'test.label' })
      
      const badgeContainer = wrapper.find('.badge-container')
      const ariaLabel = badgeContainer.attributes('aria-label')
      
      expect(ariaLabel).toContain('test.label')
      expect(ariaLabel).toContain('common.count')
    })

    it('has proper ARIA label for text badges', () => {
      wrapper = createWrapper({ text: 'New', labelKey: 'test.label' })
      
      const badgeContainer = wrapper.find('.badge-container')
      const ariaLabel = badgeContainer.attributes('aria-label')
      
      expect(ariaLabel).toContain('test.label')
    })

    it('uses custom aria label when provided', () => {
      wrapper = createWrapper({ ariaLabel: 'custom.aria.label' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.attributes('aria-label')).toBe('custom.aria.label')
    })

    it('has proper title attribute', () => {
      wrapper = createWrapper({ tooltip: 'custom.tooltip' })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.attributes('title')).toBe('custom.tooltip')
    })

    it('handles screen reader announcements for count exceeding max', () => {
      wrapper = createWrapper({ count: 150 }, { maxCount: 99 })
      
      const badgeContainer = wrapper.find('.badge-container')
      const ariaLabel = badgeContainer.attributes('aria-label')
      
      expect(ariaLabel).toContain('common.countExceeded')
    })
  })

  describe('UI Profile Integration', () => {
    it('applies UI profile-specific classes', () => {
      wrapper = createWrapper()
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.classes()).toContain('badge-profile-agency_dashboard')
    })
  })

  describe('Permission Integration', () => {
    it('passes permissions to SmartRoleWrapper', () => {
      wrapper = createWrapper({ 
        permissions: ['test:permission'],
        requiredRoles: ['test_role']
      })
      
      const smartRoleWrapper = wrapper.findComponent({ name: 'SmartRoleWrapper' })
      expect(smartRoleWrapper.props('requires-permissions')).toEqual(['test:permission'])
      expect(smartRoleWrapper.props('requires-roles')).toEqual(['test_role'])
    })
  })

  describe('Edge Cases', () => {
    it('handles undefined count gracefully', () => {
      wrapper = createWrapper({ count: undefined })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(false) // Should not show when no count and showZero is false
    })

    it('handles null count gracefully', () => {
      wrapper = createWrapper({ count: null as any })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(false)
    })

    it('handles empty string text gracefully', () => {
      wrapper = createWrapper({ text: '', count: undefined })
      
      const badgeContainer = wrapper.find('.badge-container')
      expect(badgeContainer.exists()).toBe(false)
    })

    it('handles very large counts', () => {
      wrapper = createWrapper({ count: 999999 }, { maxCount: 99 })
      
      const badgeContent = wrapper.find('.badge-content')
      expect(badgeContent.text()).toBe('99+')
    })

    it('handles negative counts', () => {
      wrapper = createWrapper({ count: -5 })
      
      const badgeContent = wrapper.find('.badge-content')
      expect(badgeContent.text()).toBe('-5')
    })
  })

  describe('Lifecycle Management', () => {
    it('cleans up timers on unmount', () => {
      const clearTimeoutSpy = vi.spyOn(global, 'clearTimeout')
      
      wrapper = createWrapper({ count: 5 }, { animate: true })
      
      // Trigger an animation
      wrapper.setProps({
        config: { ...wrapper.props('config'), count: 10 }
      })
      
      wrapper.unmount()
      
      // Should clean up any pending timeouts
      expect(clearTimeoutSpy).toHaveBeenCalled()
      
      clearTimeoutSpy.mockRestore()
    })
  })

  describe('Performance Considerations', () => {
    it('uses aggressive performance mode in SmartRoleWrapper', () => {
      wrapper = createWrapper()
      
      const smartRoleWrapper = wrapper.findComponent({ name: 'SmartRoleWrapper' })
      expect(smartRoleWrapper.props('performance-mode')).toBe('aggressive')
    })

    it('emits visibility changes for performance tracking', async () => {
      wrapper = createWrapper({ count: 5 })
      
      expect(wrapper.emitted('visibility-changed')).toBeTruthy()
      expect(wrapper.emitted('visibility-changed')[0]).toEqual([true])
      
      // Hide the badge
      await wrapper.setProps({
        config: { ...wrapper.props('config'), hidden: true }
      })
      
      expect(wrapper.emitted('visibility-changed')).toHaveLength(2)
      expect(wrapper.emitted('visibility-changed')[1]).toEqual([false])
    })
  })
})