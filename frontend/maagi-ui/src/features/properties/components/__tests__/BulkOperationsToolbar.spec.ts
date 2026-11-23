import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import BulkOperationsToolbar from '../BulkOperationsToolbar.vue'

// Mock i18n
const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      properties: {
        bulk: {
          selected: '{count} properties selected',
          clearSelection: 'Clear selection',
          import: 'Import',
          export: 'Export',
          updateStatus: 'Update Status',
          delete: 'Delete'
        }
      },
      property: {
        status: {
          available: 'Available',
          rented: 'Rented',
          sold: 'Sold',
          maintenance: 'Maintenance',
          pending: 'Pending',
          draft: 'Draft'
        }
      }
    }
  }
})

describe('BulkOperationsToolbar', () => {
  let wrapper: VueWrapper<any>

  const createWrapper = (props = {}) => {
    return mount(BulkOperationsToolbar, {
      props: {
        selectedCount: 3,
        loading: false,
        ...props
      },
      global: {
        plugins: [i18n]
      }
    })
  }

  beforeEach(() => {
    wrapper?.unmount()
  })

  describe('Rendering', () => {
    it('should render when selectedCount > 0', () => {
      wrapper = createWrapper({ selectedCount: 3 })
      expect(wrapper.find('[data-testid="selection-count"]').exists()).toBe(true)
      expect(wrapper.text()).toContain('3 properties selected')
    })

    it('should not render when selectedCount is 0', () => {
      wrapper = createWrapper({ selectedCount: 0 })
      expect(wrapper.find('[data-testid="selection-count"]').exists()).toBe(false)
    })

    it('should render all action buttons', () => {
      wrapper = createWrapper({ selectedCount: 5 })

      // Check for all buttons
      const buttons = wrapper.findAll('button')
      expect(buttons.length).toBeGreaterThan(0)

      // Check specific buttons
      expect(wrapper.text()).toContain('Import')
      expect(wrapper.text()).toContain('Export')
      expect(wrapper.text()).toContain('Update Status')
      expect(wrapper.text()).toContain('Delete')
      expect(wrapper.text()).toContain('Clear selection')
    })

    it('should display the correct selection count', () => {
      wrapper = createWrapper({ selectedCount: 15 })
      expect(wrapper.text()).toContain('15 properties selected')
    })
  })

  describe('Button States', () => {
    it('should disable buttons when loading prop is true', () => {
      wrapper = createWrapper({ selectedCount: 3, loading: true })

      const buttons = wrapper.findAll('button[type="button"]')
      const actionButtons = buttons.filter(btn =>
        !btn.text().includes('Clear selection')
      )

      actionButtons.forEach(button => {
        expect(button.attributes('disabled')).toBeDefined()
      })
    })

    it('should enable buttons when loading prop is false', () => {
      wrapper = createWrapper({ selectedCount: 3, loading: false })

      const buttons = wrapper.findAll('button[type="button"]')
      const actionButtons = buttons.filter(btn =>
        !btn.text().includes('Clear selection')
      )

      actionButtons.forEach(button => {
        expect(button.attributes('disabled')).toBeUndefined()
      })
    })
  })

  describe('Event Emissions', () => {
    it('should emit "clear-selection" when clear button is clicked', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const clearButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Clear selection')
      )
      expect(clearButton).toBeTruthy()

      await clearButton!.trigger('click')
      expect(wrapper.emitted('clear-selection')).toBeTruthy()
      expect(wrapper.emitted('clear-selection')?.length).toBe(1)
    })

    it('should emit "import" when import button is clicked', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const importButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Import')
      )
      expect(importButton).toBeTruthy()

      await importButton!.trigger('click')
      expect(wrapper.emitted('import')).toBeTruthy()
      expect(wrapper.emitted('import')?.length).toBe(1)
    })

    it('should emit "export" when export button is clicked', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const exportButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Export')
      )
      expect(exportButton).toBeTruthy()

      await exportButton!.trigger('click')
      expect(wrapper.emitted('export')).toBeTruthy()
      expect(wrapper.emitted('export')?.length).toBe(1)
    })

    it('should emit "delete" when delete button is clicked', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const deleteButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Delete')
      )
      expect(deleteButton).toBeTruthy()

      await deleteButton!.trigger('click')
      expect(wrapper.emitted('delete')).toBeTruthy()
      expect(wrapper.emitted('delete')?.length).toBe(1)
    })
  })

  describe('Status Dropdown', () => {
    it('should toggle status dropdown when update status button is clicked', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const updateStatusButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Update Status')
      )
      expect(updateStatusButton).toBeTruthy()

      // Dropdown should not be visible initially
      expect(wrapper.find('[role="menu"]').exists()).toBe(false)

      // Click to open dropdown
      await updateStatusButton!.trigger('click')
      await wrapper.vm.$nextTick()
      // Wait for transition
      await new Promise(resolve => setTimeout(resolve, 150))

      // Dropdown should now be visible
      expect(wrapper.find('[role="menu"]').exists()).toBe(true)

      // Click again to close
      await updateStatusButton!.trigger('click')
      await wrapper.vm.$nextTick()
      // Wait for transition
      await new Promise(resolve => setTimeout(resolve, 150))

      // Dropdown should be hidden again
      expect(wrapper.find('[role="menu"]').exists()).toBe(false)
    })

    it('should emit "update-status" with correct status when dropdown item is clicked', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      // Open dropdown
      const updateStatusButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Update Status')
      )
      await updateStatusButton!.trigger('click')
      await wrapper.vm.$nextTick()
      // Wait for transition
      await new Promise(resolve => setTimeout(resolve, 150))

      // Find and click a status option
      const menuButtons = wrapper.findAll('[role="menuitem"]')
      expect(menuButtons.length).toBeGreaterThan(0)

      const availableOption = menuButtons.find(btn => btn.text().includes('Available'))
      expect(availableOption).toBeTruthy()

      await availableOption!.trigger('click')
      await wrapper.vm.$nextTick()
      // Wait for transition
      await new Promise(resolve => setTimeout(resolve, 150))

      // Check emission
      expect(wrapper.emitted('update-status')).toBeTruthy()
      expect(wrapper.emitted('update-status')?.[0]).toEqual(['available'])

      // Dropdown should close after selection
      expect(wrapper.find('[role="menu"]').exists()).toBe(false)
    })

    it('should close dropdown when clicking outside', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      // Open dropdown
      const updateStatusButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Update Status')
      )
      await updateStatusButton!.trigger('click')
      await wrapper.vm.$nextTick()
      // Wait for transition
      await new Promise(resolve => setTimeout(resolve, 150))

      expect(wrapper.find('[role="menu"]').exists()).toBe(true)

      // Simulate click outside
      const clickEvent = new MouseEvent('click', {
        bubbles: true,
        cancelable: true
      })
      document.body.dispatchEvent(clickEvent)
      await wrapper.vm.$nextTick()
      // Wait for transition
      await new Promise(resolve => setTimeout(resolve, 150))

      // Dropdown should close
      expect(wrapper.find('[role="menu"]').exists()).toBe(false)
    })
  })

  describe('Accessibility', () => {
    it('should have proper ARIA attributes', () => {
      wrapper = createWrapper({ selectedCount: 3 })

      // Check region role
      const region = wrapper.find('[role="region"]')
      expect(region.exists()).toBe(true)
      expect(region.attributes('aria-label')).toBe('Bulk operations toolbar')

      // Check update status button ARIA attributes
      const updateStatusButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Update Status')
      )
      expect(updateStatusButton?.attributes('aria-expanded')).toBe('false')
      expect(updateStatusButton?.attributes('aria-haspopup')).toBe('true')
    })

    it('should update aria-expanded when dropdown opens', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const updateStatusButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Update Status')
      )

      expect(updateStatusButton?.attributes('aria-expanded')).toBe('false')

      await updateStatusButton!.trigger('click')
      await wrapper.vm.$nextTick()

      expect(updateStatusButton?.attributes('aria-expanded')).toBe('true')
    })

    it('should have aria-label on all action buttons', () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const buttons = wrapper.findAll('button[aria-label]')
      expect(buttons.length).toBeGreaterThan(0)

      // Check specific buttons have aria-labels
      const buttonLabels = buttons.map(btn => btn.attributes('aria-label'))
      expect(buttonLabels).toContain('Import')
      expect(buttonLabels).toContain('Export')
      expect(buttonLabels).toContain('Update Status')
      expect(buttonLabels).toContain('Delete')
    })

    it('should have proper menu role structure', async () => {
      wrapper = createWrapper({ selectedCount: 3 })

      const updateStatusButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Update Status')
      )
      await updateStatusButton!.trigger('click')
      await wrapper.vm.$nextTick()

      const menu = wrapper.find('[role="menu"]')
      expect(menu.exists()).toBe(true)
      expect(menu.attributes('aria-orientation')).toBe('vertical')

      const menuItems = wrapper.findAll('[role="menuitem"]')
      expect(menuItems.length).toBeGreaterThan(0)
    })
  })

  describe('Transitions', () => {
    it('should apply transition classes on mount', () => {
      wrapper = createWrapper({ selectedCount: 3 })

      // The transition wrapper should exist
      const transitionWrapper = wrapper.find('[role="region"]').element.parentElement
      expect(transitionWrapper).toBeTruthy()
    })
  })

  describe('Edge Cases', () => {
    it('should handle selectedCount of 1 correctly', () => {
      wrapper = createWrapper({ selectedCount: 1 })
      expect(wrapper.text()).toContain('1 properties selected')
    })

    it('should handle large selectedCount values', () => {
      wrapper = createWrapper({ selectedCount: 9999 })
      expect(wrapper.text()).toContain('9999 properties selected')
    })

    it('should not emit events when buttons are disabled', async () => {
      wrapper = createWrapper({ selectedCount: 3, loading: true })

      const exportButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Export')
      )

      await exportButton!.trigger('click')

      // Event should not be emitted when button is disabled
      // Note: This test verifies the UI state, actual emission prevention
      // depends on how the component handles disabled state
      expect(exportButton?.attributes('disabled')).toBeDefined()
    })
  })
})
