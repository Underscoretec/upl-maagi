import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import NavigationBadge from '../NavigationBadge.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      navigation: {
        badges: {
          enhanced: 'ENHANCED',
          new: 'NEW',
          urgent: 'URGENT',
          pending: '{count} pending',
          active: '{count} active',
          overdue: '{count} overdue'
        }
      }
    }
  }
})

describe('NavigationBadge', () => {
  const createWrapper = (props = {}) => {
    const defaultProps = {
      type: 'count',
      section: 'test-section',
      count: 5
    }
    return mount(NavigationBadge, {
      props: {
        ...defaultProps,
        ...props
      },
      global: {
        plugins: [i18n]
      }
    })
  }

  describe('Badge Display', () => {
    it('should display count correctly', () => {
      const wrapper = createWrapper({ count: 12 })
      expect(wrapper.text()).toBe('12')
    })

    it('should display 99+ when count exceeds maxDisplay', () => {
      const wrapper = createWrapper({ count: 150, maxDisplay: 99 })
      expect(wrapper.text()).toBe('99+')
    })

    it('should display enhanced badge text', () => {
      const wrapper = createWrapper({ type: 'enhanced' })
      expect(wrapper.text()).toBe('ENHANCED')
    })

    it('should display new badge text', () => {
      const wrapper = createWrapper({ type: 'new' })
      expect(wrapper.text()).toBe('NEW')
    })

    it('should display urgent badge text', () => {
      const wrapper = createWrapper({ type: 'urgent' })
      expect(wrapper.text()).toBe('URGENT')
    })
  })

  describe('Badge Visibility', () => {
    it('should show badge when count is above threshold', () => {
      const wrapper = createWrapper({ count: 5, threshold: 3 })
      expect(wrapper.isVisible()).toBe(true)
    })

    it('should hide badge when count is at or below threshold', () => {
      const wrapper = createWrapper({ count: 2, threshold: 3 })
      expect(wrapper.isVisible()).toBe(false)
    })

    it('should always show non-count badges', () => {
      const wrapper = createWrapper({ type: 'enhanced' })
      expect(wrapper.isVisible()).toBe(true)
    })
  })

  describe('Badge Styling', () => {
    it('should apply count badge styles', () => {
      const wrapper = createWrapper({ type: 'count' })
      const badge = wrapper.find('span')
      expect(badge.classes()).toContain('bg-blue-100')
      expect(badge.classes()).toContain('text-blue-800')
    })

    it('should apply enhanced badge styles', () => {
      const wrapper = createWrapper({ type: 'enhanced' })
      const badge = wrapper.find('span')
      expect(badge.classes()).toContain('bg-green-100')
      expect(badge.classes()).toContain('text-green-800')
    })

    it('should apply urgent badge styles', () => {
      const wrapper = createWrapper({ type: 'urgent' })
      const badge = wrapper.find('span')
      expect(badge.classes()).toContain('bg-red-100')
      expect(badge.classes()).toContain('text-red-800')
    })

    it('should apply animation class when animate is true', () => {
      const wrapper = createWrapper({ animate: true })
      const badge = wrapper.find('span')
      expect(badge.classes()).toContain('animate-pulse-subtle')
    })

    it('should not apply animation class when animate is false', () => {
      const wrapper = createWrapper({ animate: false })
      const badge = wrapper.find('span')
      expect(badge.classes()).not.toContain('animate-pulse-subtle')
    })
  })

  describe('Accessibility', () => {
    it('should have proper aria-label for count badges', () => {
      const wrapper = createWrapper({ count: 5 })
      const badge = wrapper.find('span')
      expect(badge.attributes('aria-label')).toBe('5 pending')
    })

    it('should have proper test id', () => {
      const wrapper = createWrapper({ section: 'property-owners' })
      const badge = wrapper.find('span')
      expect(badge.attributes('data-testid')).toBe('badge-count-property-owners')
    })
  })

  describe('Props Validation', () => {
    it('should handle zero count', () => {
      const wrapper = createWrapper({ count: 0, threshold: 0 })
      expect(wrapper.text()).toBe('0')
    })

    it('should handle negative count gracefully', () => {
      const wrapper = createWrapper({ count: -5, threshold: -10 })
      expect(wrapper.text()).toBe('-5')
    })

    it('should use default props when not provided', () => {
      const wrapper = mount(NavigationBadge, {
        props: {
          type: 'count',
          section: 'test'
        },
        global: {
          plugins: [i18n]
        }
      })
      expect(wrapper.props('count')).toBe(0)
      expect(wrapper.props('threshold')).toBe(0)
      expect(wrapper.props('maxDisplay')).toBe(99)
      expect(wrapper.props('animate')).toBe(true)
    })
  })
})