import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/leaseApprovals.json'
import { LeaseApprovalError } from '@/services/leaseApprovalApi'

const push = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { prospectId: 'p-1' } }),
  useRouter: () => ({ push }),
}))

const success = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success }) }))
vi.mock('@/composables/useRolePermissions', () => ({ useRolePermissions: () => ({ hasPermission: () => true }) }))

const snapshot = {
  currency: 'XOF', monthly_rent_minor: 120000, total_minor: 767500,
  lines: [{ code: 'prepaid_rent', description: 'Advance rent', kind: 'prepaid_rent', quantity: 2, unit_price_minor: 120000, total_minor: 240000 }],
}
const pending = {
  id: 'v4', prospect_id: 'p-1', lease_id: 'l-1', version: 4, status: 'pending_approval',
  accepted_at: '2026-11-14T10:00:00Z', valid_until: '2026-11-29T10:00:00Z', justification: 'Owner insists on 3 months deposit.',
  created_by: 'u-1', total_minor: 767500, snapshot,
  approval: { required: true, diff: [
    { section: 'first_payment', code: 'security_deposit', label: 'Deposit', default: 240000, proposed: 360000 },
    { section: 'commission', code: 'commission', label: 'Agency commission', default: 10000, proposed: 8000 },
  ] },
}
const older = { ...pending, id: 'v3', version: 3, status: 'superseded', approval: { required: true, decision: 'rejected', note: 'Too low' }, justification: 'x' }

vi.mock('@/services/leaseApprovalApi', async (orig) => {
  const actual = await orig<typeof import('@/services/leaseApprovalApi')>()
  return {
    ...actual,
    leaseApprovalApi: {
      getProforma: vi.fn(async () => ({ lease_id: 'l-1', current: pending, history: [pending, older] })),
      decide: vi.fn(async () => ({ current: null, history: null })),
      getProspect: vi.fn(async () => ({ first_name: 'Test', last_name: 'Prospect', budget_range: { min: { amount: 100000, currency: 'XOF' }, max: { amount: 150000, currency: 'XOF' } } })),
      getLease: vi.fn(async () => ({ property_name: 'Immeuble R+1', unit_number: '104', start_date: '2026-12-01T00:00:00Z' })),
      getUserName: vi.fn(async () => 'Agent Smith'),
    },
  }
})

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leaseApprovals: en } } })
const RouterLinkStub = { props: ['to'], template: '<a><slot /></a>' }

async function mountView() {
  const { default: View } = await import('../LeaseApprovalView.vue')
  const w = mount(View, { global: { plugins: [i18n], stubs: { 'router-link': RouterLinkStub } } })
  await flushPromises()
  return w
}

describe('LeaseApprovalView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('renders header, justification, diff groups and history', async () => {
    const w = await mountView()
    expect(w.get('[data-testid="approval-breadcrumb"]').text()).toContain('Proforma v4')
    expect(w.get('[data-testid="approval-breadcrumb"]').text()).toContain('Test Prospect')
    expect(w.get('[data-testid="approval-requested-by"]').text()).toBe('Agent Smith')
    expect(w.get('[data-testid="approval-justification"]').text()).toContain('3 months deposit')
    expect(w.get('[data-testid="approval-policy"]').text()).toContain('needs approval')
    expect(w.find('[data-testid="diff-group-first_payment"]').text()).toContain('At signature')
    expect(w.find('[data-testid="diff-group-first_payment"]').text()).toContain('Deposit')
    expect(w.find('[data-testid="diff-group-commission"]').text()).toContain('Commission')
    expect(w.find('[data-testid="diff-group-each_period"]').exists()).toBe(false)
    expect(w.get('[data-testid="approval-history"]').text()).toContain('Rejected')
    expect(w.get('[data-testid="approval-accepted"]').text()).toContain('Advance rent')
    expect(w.get('[data-testid="approval-context"]').text()).toContain('104')
  })

  it('requires a note to reject', async () => {
    const { leaseApprovalApi } = await import('@/services/leaseApprovalApi')
    const w = await mountView()
    await w.get('[data-testid="approval-reject"]').trigger('click')
    expect(w.find('[data-testid="approval-note-error"]').exists()).toBe(true)
    expect(leaseApprovalApi.decide).not.toHaveBeenCalled()
  })

  it('rejects with a note, toasts and returns to My Work', async () => {
    const { leaseApprovalApi } = await import('@/services/leaseApprovalApi')
    const w = await mountView()
    await w.get('[data-testid="approval-note"]').setValue('Please keep 2 months')
    await w.get('[data-testid="approval-reject"]').trigger('click')
    await flushPromises()
    expect(leaseApprovalApi.decide).toHaveBeenCalledWith('p-1', 4, { decision: 'rejected', note: 'Please keep 2 months' })
    expect(success).toHaveBeenCalled()
    expect(push).toHaveBeenCalledWith({ name: 'agency-my-work' })
  })

  it('approves without a note and navigates', async () => {
    const { leaseApprovalApi } = await import('@/services/leaseApprovalApi')
    const w = await mountView()
    await w.get('[data-testid="approval-approve"]').trigger('click')
    await flushPromises()
    expect(leaseApprovalApi.decide).toHaveBeenCalledWith('p-1', 4, { decision: 'approved', note: '' })
    expect(push).toHaveBeenCalledWith({ name: 'agency-my-work' })
  })

  it('shows a localized message for a coded error and stays on the page', async () => {
    const { leaseApprovalApi } = await import('@/services/leaseApprovalApi')
    ;(leaseApprovalApi.decide as ReturnType<typeof vi.fn>).mockRejectedValueOnce(new LeaseApprovalError('APPROVAL_NOT_PENDING', 'x', 409))
    const w = await mountView()
    await w.get('[data-testid="approval-approve"]').trigger('click')
    await flushPromises()
    expect(w.get('[data-testid="approval-action-error"]').text()).toContain('no longer waiting')
    expect(push).not.toHaveBeenCalled()
  })
})
