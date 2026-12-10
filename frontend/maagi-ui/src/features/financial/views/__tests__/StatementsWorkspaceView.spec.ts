import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enStatements from '@/locales/enhanced/en/statements.json'

const route = vi.hoisted(() => ({ query: {} as Record<string, string> }))
const replace = vi.hoisted(() => vi.fn())
vi.mock('vue-router', async (orig) => ({
  ...(await orig<typeof import('vue-router')>()),
  useRoute: () => route,
  useRouter: () => ({ replace }),
}))

const { default: StatementsWorkspaceView } = await import('../StatementsWorkspaceView.vue')

function mountView() {
  return mount(StatementsWorkspaceView, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { statements: enStatements } } })],
      stubs: {
        PermissionGuard: { template: '<div><slot /></div>' },
        OwnerStatementsMonth: { template: '<div data-testid="owners-pane" />' },
        RenterStatementsList: { template: '<div data-testid="renters-pane" />' },
      },
    },
  })
}

describe('StatementsWorkspaceView', () => {
  beforeEach(() => {
    route.query = {}
    replace.mockReset()
  })

  it('has Owners and Renters tabs only, and opens on Owners', () => {
    const w = mountView()
    expect(w.findAll('[role="tab"]').map((b) => b.text())).toEqual(['Owners', 'Renters'])
    expect(w.find('[data-testid="owners-pane"]').exists()).toBe(true)
  })

  it('opens Renters from ?tab=renter, and the retired ?tab=all lands on Owners', () => {
    route.query = { tab: 'renter' }
    expect(mountView().find('[data-testid="renters-pane"]').exists()).toBe(true)
    route.query = { tab: 'all' }
    expect(mountView().find('[data-testid="owners-pane"]').exists()).toBe(true)
  })

  it('switching tab updates the URL', async () => {
    const w = mountView()
    await w.find('[data-testid="statements-tab-renter"]').trigger('click')
    expect(w.find('[data-testid="renters-pane"]').exists()).toBe(true)
    expect(replace).toHaveBeenCalledWith({ query: { tab: 'renter' } })
  })
})
