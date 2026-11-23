/**
 * Unit Tests for useEventBus Composable
 *
 * Testing event-driven architecture composable
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { useEventBus } from '@/composables/useEventBus'
import { eventBus } from '@/utils/event-bus'

describe('useEventBus Composable', () => {
  beforeEach(() => {
    // Clear all event listeners before each test
    eventBus.clear()
  })

  describe('Event Subscription', () => {
    it('should subscribe to events', () => {
      const handler = vi.fn()
      const TestComponent = defineComponent({
        setup() {
          const { on } = useEventBus()
          on('property:created', handler)
          return {}
        },
        template: '<div>Test</div>',
      })

      mount(TestComponent)
      eventBus.emit('property:created', { propertyId: '123', property: {} })

      expect(handler).toHaveBeenCalledWith({
        propertyId: '123',
        property: {},
      })
    })

    it('should unsubscribe when component is unmounted', () => {
      const handler = vi.fn()
      const TestComponent = defineComponent({
        setup() {
          const { on } = useEventBus()
          on('property:created', handler)
          return {}
        },
        template: '<div>Test</div>',
      })

      const wrapper = mount(TestComponent)
      wrapper.unmount()

      eventBus.emit('property:created', { propertyId: '123', property: {} })

      expect(handler).not.toHaveBeenCalled()
    })

    it('should subscribe once', async () => {
      const handler = vi.fn()
      const TestComponent = defineComponent({
        setup() {
          const { once } = useEventBus()
          once('property:created', handler)
          return {}
        },
        template: '<div>Test</div>',
      })

      mount(TestComponent)

      eventBus.emit('property:created', { propertyId: '123', property: {} })
      eventBus.emit('property:created', { propertyId: '456', property: {} })

      expect(handler).toHaveBeenCalledTimes(1)
      expect(handler).toHaveBeenCalledWith({
        propertyId: '123',
        property: {},
      })
    })
  })

  describe('Event Emission', () => {
    it('should emit events', () => {
      const handler = vi.fn()
      const TestComponent = defineComponent({
        setup() {
          const { on, emit } = useEventBus()
          on('property:created', handler)

          // Emit event after mount
          setTimeout(() => {
            emit('property:created', { propertyId: '789', property: {} })
          }, 0)

          return {}
        },
        template: '<div>Test</div>',
      })

      mount(TestComponent)

      return new Promise((resolve) => {
        setTimeout(() => {
          expect(handler).toHaveBeenCalledWith({
            propertyId: '789',
            property: {},
          })
          resolve(undefined)
        }, 10)
      })
    })
  })

  describe('waitFor', () => {
    it('should wait for an event', async () => {
      const TestComponent = defineComponent({
        setup() {
          const { waitFor } = useEventBus()
          return { waitFor }
        },
        template: '<div>Test</div>',
      })

      const wrapper = mount(TestComponent)
      const waitPromise = wrapper.vm.waitFor('property:created')

      setTimeout(() => {
        eventBus.emit('property:created', { propertyId: '999', property: {} })
      }, 10)

      const result = await waitPromise
      expect(result).toEqual({ propertyId: '999', property: {} })
    })

    it('should timeout if event does not occur', async () => {
      const TestComponent = defineComponent({
        setup() {
          const { waitFor } = useEventBus()
          return { waitFor }
        },
        template: '<div>Test</div>',
      })

      const wrapper = mount(TestComponent)

      await expect(wrapper.vm.waitFor('property:created', 50)).rejects.toThrow()
    })
  })
})
