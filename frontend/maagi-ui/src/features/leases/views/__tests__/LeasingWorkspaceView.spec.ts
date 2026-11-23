/**
 * LeasingWorkspaceView — the consolidated Leasing work area shell.
 * Post Slice-6 re-alignment the shell is a thin nested-route outlet: the tab
 * strip (<LeasingTabs>) and the New Lease entry now live in each child view,
 * rendered below that view's title + KPIs. So the shell only renders the outlet.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'

const mountOptions = {
  global: {
    stubs: {
      RouterView: { template: '<div data-testid="tab-outlet" />' },
      'router-view': { template: '<div data-testid="tab-outlet" />' },
    },
  },
}

describe('LeasingWorkspaceView', () => {
  it('renders the nested tab content outlet', async () => {
    const { default: View } = await import('../LeasingWorkspaceView.vue')
    const wrapper = mount(View, mountOptions)
    expect(wrapper.find('[data-testid="tab-outlet"]').exists()).toBe(true)
  })
})
