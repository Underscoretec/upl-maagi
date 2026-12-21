import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enCommon from '@/locales/enhanced/en/common.json'
import type { RecoveryPlan } from '@/services/recoveryPlansApi'

const mockCreate = vi.fn()
const mockAct = vi.fn()
vi.mock('@/services/recoveryPlansApi', async () => {
  const actual = await vi.importActual<typeof import('@/services/recoveryPlansApi')>('@/services/recoveryPlansApi')
  return {
    ...actual,
    recoveryPlansApi: { create: (...a: unknown[]) => mockCreate(...a), act: (...a: unknown[]) => mockAct(...a) },
  }
})
const mockConfirm = vi.fn()
const mockPrompt = vi.fn()
vi.mock('@/composables/useConfirmDialog', () => ({
  confirmDialog: (...a: unknown[]) => mockConfirm(...a),
  promptDialog: (...a: unknown[]) => mockPrompt(...a),
}))

const i18n = () => createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter, common: enCommon } } })

function plan(over: Partial<RecoveryPlan> = {}): RecoveryPlan {
  return {
    id: 'p1', ownerId: 'o1', ownerName: 'Aya Koné', currency: 'XOF', total: 600000, debt: 600000, agreementRef: 'AG-12', notes: '',
    status: 'requested', createdAt: '2026-12-09T08:00:00Z', createdByName: 'Admin', decidedAt: null, decidedByName: '', decisionReason: '',
    cancelledAt: null, dueSoFar: 0, remaining: 600000, instalmentsDue: 0, instalmentsTotal: 3, nextDueOn: '2027-01-09',
    instalments: [
      { seq: 1, dueOn: '2027-01-09', amount: 200000, due: false },
      { seq: 2, dueOn: '2027-02-09', amount: 200000, due: false },
      { seq: 3, dueOn: '2027-03-09', amount: 200000, due: false },
    ],
    ...over,
  }
}

async function mountDialog(owed = 100000) {
  const { default: RecoveryPlanDialog } = await import('../RecoveryPlanDialog.vue')
  return mount(RecoveryPlanDialog, {
    props: { modelValue: true, ownerId: 'o1', ownerName: 'Aya Koné', owed, currency: 'XOF' },
    global: { plugins: [i18n()], stubs: { Teleport: true } },
  })
}

describe('RecoveryPlanDialog', () => {
  beforeEach(() => {
    mockCreate.mockReset()
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 11, 9, 10))
  })

  it('spreads what is owed evenly over six months, the last instalment taking the rounding', async () => {
    const wrapper = await mountDialog(100000)
    const amounts = Array.from({ length: 6 }, (_, i) => Number((wrapper.find(`[data-testid="recovery-amount-${i}"]`).element as HTMLInputElement).value))
    expect(amounts).toEqual([16666, 16666, 16666, 16666, 16666, 16670])
    expect((wrapper.find('[data-testid="recovery-due-0"]').element as HTMLInputElement).value).toBe('2027-01-09')
    expect((wrapper.find('[data-testid="recovery-due-5"]').element as HTMLInputElement).value).toBe('2027-06-09')
    expect(wrapper.find('[data-testid="recovery-problem"]').exists()).toBe(false)
  })

  it('rebuilds from the count and frequency, and says what stays due now', async () => {
    const wrapper = await mountDialog(100000)
    await wrapper.find('[data-testid="recovery-count"]').setValue(2)
    await wrapper.find('[data-testid="recovery-every"]').setValue(3)
    await wrapper.find('[data-testid="recovery-total"]').setValue(60000)
    expect(wrapper.findAll('[data-testid^="recovery-amount-"]')).toHaveLength(2)
    expect((wrapper.find('[data-testid="recovery-due-1"]').element as HTMLInputElement).value).toBe('2027-04-09')
    expect(wrapper.find('[data-testid="recovery-rest-due"]').text()).toMatch(/40.000/)
  })

  it('keeps edited rows and refuses more than is owed', async () => {
    const wrapper = await mountDialog(100000)
    await wrapper.find('[data-testid="recovery-amount-0"]').setValue(50000)
    expect(wrapper.find('[data-testid="recovery-respread"]').exists()).toBe(true)
    await wrapper.find('[data-testid="recovery-count"]').setValue(3)
    expect(wrapper.findAll('[data-testid^="recovery-amount-"]')).toHaveLength(6) // edited: not rebuilt
    expect(wrapper.find('[data-testid="recovery-problem"]').text()).toContain('more than')
    expect(wrapper.find('[data-testid="recovery-submit"]').attributes('disabled')).toBeDefined()
    await wrapper.find('[data-testid="recovery-respread"]').trigger('click')
    expect(wrapper.findAll('[data-testid^="recovery-amount-"]')).toHaveLength(3)
    expect(wrapper.find('[data-testid="recovery-problem"]').exists()).toBe(false)
  })

  it('refuses dates out of order', async () => {
    const wrapper = await mountDialog(100000)
    await wrapper.find('[data-testid="recovery-due-1"]').setValue('2027-01-09')
    expect(wrapper.find('[data-testid="recovery-problem"]').text()).toContain('after the previous one')
  })

  it('sends the agreement for approval', async () => {
    mockCreate.mockResolvedValue(plan())
    const wrapper = await mountDialog(600000)
    await wrapper.find('[data-testid="recovery-count"]').setValue(3)
    await wrapper.find('[data-testid="recovery-ref"]').setValue('AG-12')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(mockCreate).toHaveBeenCalledWith({
      ownerId: 'o1', currency: 'XOF', agreementRef: 'AG-12', notes: '',
      instalments: [
        { dueOn: '2027-01-09', amount: 200000 }, { dueOn: '2027-02-09', amount: 200000 }, { dueOn: '2027-03-09', amount: 200000 },
      ],
    })
    expect(wrapper.emitted('created')?.[0]?.[0]).toMatchObject({ id: 'p1' })
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([false])
  })

  it('explains a refusal in words', async () => {
    mockCreate.mockRejectedValue({ response: { data: { code: 'recovery_plan_exists' } } })
    const wrapper = await mountDialog(100000)
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('[data-testid="recovery-error"]').text()).toBe('This owner already has a recovery plan.')
  })
})

async function mountPanel(p: RecoveryPlan) {
  const { default: RecoveryPlanPanel } = await import('../RecoveryPlanPanel.vue')
  return mount(RecoveryPlanPanel, { props: { plan: p }, global: { plugins: [i18n()] } })
}

describe('RecoveryPlanPanel', () => {
  beforeEach(() => {
    mockAct.mockReset()
    mockConfirm.mockReset()
    mockPrompt.mockReset()
  })

  it('offers approve, reject and withdraw while waiting, and approves after confirming', async () => {
    mockConfirm.mockResolvedValue(true)
    mockAct.mockResolvedValue(plan({ status: 'approved' }))
    const wrapper = await mountPanel(plan())
    expect(wrapper.find('[data-testid="recovery-plan-status"]').text()).toBe('Waiting for approval')
    expect(wrapper.findAll('[data-testid="recovery-plan-schedule"] tbody tr')).toHaveLength(3)
    await wrapper.find('[data-testid="recovery-plan-approve"]').trigger('click')
    await flushPromises()
    expect(mockAct).toHaveBeenCalledWith('p1', 'approve', '')
    expect(wrapper.emitted('changed')?.[0]?.[0]).toMatchObject({ status: 'approved' })
  })

  it('rejects with an optional reason, and does nothing when the dialog is closed', async () => {
    mockPrompt.mockResolvedValueOnce(null).mockResolvedValueOnce('No agreement signed')
    mockAct.mockResolvedValue(plan({ status: 'rejected' }))
    const wrapper = await mountPanel(plan())
    await wrapper.find('[data-testid="recovery-plan-reject"]').trigger('click')
    await flushPromises()
    expect(mockAct).not.toHaveBeenCalled()
    await wrapper.find('[data-testid="recovery-plan-reject"]').trigger('click')
    await flushPromises()
    expect(mockPrompt.mock.calls[1][0]).toMatchObject({ required: false })
    expect(mockAct).toHaveBeenCalledWith('p1', 'reject', 'No agreement signed')
  })

  it('shows progress on a running plan, which can only be cancelled', async () => {
    const running = plan({
      status: 'approved', dueSoFar: 200000, remaining: 400000, instalmentsDue: 1, nextDueOn: '2027-02-09',
      instalments: plan().instalments.map((i, n) => ({ ...i, due: n === 0 })),
    })
    const wrapper = await mountPanel(running)
    expect(wrapper.text()).toMatch(/200.000.{0,8} due so far \(1 of 3\)/)
    expect(wrapper.find('[data-testid="recovery-plan-approve"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="recovery-plan-cancel"]').exists()).toBe(true)
  })

  it('explains when only the agency owner can approve', async () => {
    mockConfirm.mockResolvedValue(true)
    mockAct.mockRejectedValue({ response: { data: { code: 'recovery_plan_approver_required' } } })
    const wrapper = await mountPanel(plan())
    await wrapper.find('[data-testid="recovery-plan-approve"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="recovery-plan-error"]').text()).toBe('Only the agency owner can do this.')
  })

  it('has nothing to do on a finished plan', async () => {
    const wrapper = await mountPanel(plan({ status: 'completed' }))
    expect(wrapper.find('[data-testid^="recovery-plan-approve"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="recovery-plan-cancel"]').exists()).toBe(false)
  })
})
