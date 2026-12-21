import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref } from 'vue'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enOwner from '@/locales/enhanced/en/owner.json'
import type { PaymentException, PaymentExceptionList } from '@/services/paymentExceptionsApi'

const api = vi.hoisted(() => ({ list: vi.fn(), assign: vi.fn(), note: vi.fn(), resolve: vi.fn(), reopen: vi.fn() }))
vi.mock('@/services/paymentExceptionsApi', () => ({ paymentExceptionsApi: api }))

const advances = vi.hoisted(() => ({ approve: vi.fn(), reject: vi.fn() }))
vi.mock('@/services/ownerAdvanceApi', () => ({
  ownerAdvanceApi: advances,
  advanceErrorCode: (err: unknown) => (err as { code?: string })?.code ?? '',
}))

const dialog = vi.hoisted(() => ({ confirmDialog: vi.fn(), promptDialog: vi.fn() }))
vi.mock('@/composables/useConfirmDialog', () => dialog)

const plans = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/services/recoveryPlansApi', () => ({ recoveryPlansApi: plans, recoveryPlanErrorCode: () => '' }))

const push = vi.fn()
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 'me' } }) }))
vi.mock('@/composables/useTeamMembers', () => ({
  useTeamMembers: () => ({ members: ref([{ id: 'me', name: 'Me Myself' }, { id: 'awa', name: 'Awa Traoré' }]), load: vi.fn() }),
}))

function item(over: Partial<PaymentException>): PaymentException {
  return {
    key: '', kind: 'signature', group: 'approval', entityId: '', payeeType: 'owner', payeeId: 'o1', payeeName: 'Jean-Marc Aney',
    amount: 324000, currency: 'XOF', since: '2026-12-06T09:00:00Z', reference: '', batchId: null, detail: '', description: '', category: '',
    assigneeId: null, assigneeName: '', note: '', noteBy: '', noteAt: null, resolution: '', resolvedBy: '', resolvedAt: null, ...over,
  }
}

const advance = item({ key: 'advance_approval:a1', kind: 'advance_approval', entityId: 'a1', payeeId: 'akpes', payeeName: 'Akpes', amount: 50000, reference: 'B20261207-03', batchId: 'b3' })
const signature = item({ key: 'signature:d1', kind: 'signature', entityId: 'd1', assigneeId: 'me', assigneeName: 'Me Myself', note: 'Signataire absent jusqu’à lundi', noteBy: 'Awa' })
const noBank = item({ key: 'missing_bank:d2', kind: 'missing_bank', group: 'exception', entityId: 'd2', payeeId: 'kouame', payeeName: 'Kouame', amount: 504000 })
const owes = item({ key: 'owes_agency:o2', kind: 'owes_agency', group: 'monitoring', entityId: 'o2', payeeId: 'o2', payeeName: 'Asquet', amount: 40000, since: null })
const queue: PaymentExceptionList = {
  items: [advance, signature, noBank, owes], counts: {}, groupCounts: { approval: 2, exception: 1, monitoring: 1 },
  total: 4, actionTotal: 3, owedTotal: 40000, currency: 'XOF', closedTotal: 1,
}
const resolvedItem = item({ key: 'failed_payment:d9', kind: 'failed_payment', group: 'exception', entityId: 'd9', payeeName: 'Mory', resolution: 'resolved', resolvedBy: 'Awa' })

async function mountTab() {
  const { default: Tab } = await import('../PaymentCenterApprovalsTab.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter, owner: enOwner, common: { cancel: 'Cancel' } } } })
  const wrapper = mount(Tab, {
    attachTo: document.body,
    global: {
      plugins: [i18n],
      stubs: {
        OwnerFundsDrawer: { template: '<div data-testid="owner-sheet" :data-owner="ownerId" />', props: ['modelValue', 'ownerId'] },
        SortOutLineDialog: { props: ['item'], template: '<button data-testid="sort-out-stub" :data-entity="item.entityId" @click="$emit(\'done\')" />' },
      },
    },
  })
  await flushPromises()
  return wrapper
}

const ids = (w: Awaited<ReturnType<typeof mountTab>>) =>
  w.findAll('tr[data-testid^="approval-"]').map(r => r.attributes('data-testid'))

describe('PaymentCenterApprovalsTab', () => {
  beforeEach(() => {
    for (const fn of Object.values(api)) fn.mockReset().mockResolvedValue(undefined)
    api.list.mockImplementation(async (f: { closed?: boolean } = {}) => (f.closed ? { ...queue, items: [resolvedItem] } : queue))
    advances.approve.mockReset().mockResolvedValue({})
    advances.reject.mockReset().mockResolvedValue({})
    dialog.confirmDialog.mockReset().mockResolvedValue(true)
    dialog.promptDialog.mockReset()
    push.mockReset()
  })

  it('keeps owners who owe the agency out of the work queue and its count', async () => {
    const wrapper = await mountTab()
    expect(wrapper.emitted('loaded')?.[0]).toEqual([3])
    expect(ids(wrapper)).toEqual(['approval-advance_approval:a1', 'approval-signature:d1', 'approval-missing_bank:d2'])
    expect(wrapper.find('[data-testid="approvals-card-approval"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="approvals-card-exception"]').text()).toContain('1')
    expect(wrapper.find('[data-testid="approvals-card-mine"]').text()).toContain('1')
    expect(wrapper.find('[data-testid="approvals-card-monitoring"]').text()).toMatch(/40.000/)

    await wrapper.find('[data-testid="approvals-section-monitoring"]').trigger('click')
    expect(ids(wrapper)).toEqual(['approval-owes_agency:o2'])
    expect(wrapper.find('[data-testid="approvals-monitoring-hint"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="approval-status-owes_agency:o2"]').text()).toBe('Recovery pending')
    wrapper.unmount()
  })

  it('shows one status, the handler and the note on each row', async () => {
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="approval-status-signature:d1"]').text()).toBe('Awaiting signature')
    expect(wrapper.find('[data-testid="approval-assignee-signature:d1"]').text()).toBe('Me')
    expect(wrapper.find('[data-testid="approval-assignee-missing_bank:d2"]').text()).toBe('Agency queue')
    expect(wrapper.find('[data-testid="approval-note-signature:d1"]').text()).toContain('Signataire absent')
    wrapper.unmount()
  })

  it('cards and dropdowns filter the queue', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="approvals-card-exception"]').trigger('click')
    expect(ids(wrapper)).toEqual(['approval-missing_bank:d2'])
    await wrapper.find('[data-testid="approvals-card-exception"]').trigger('click')
    await wrapper.find('[data-testid="approvals-handler"]').setValue('me')
    expect(ids(wrapper)).toEqual(['approval-signature:d1'])
    await wrapper.find('[data-testid="approvals-handler"]').setValue('')
    await wrapper.find('[data-testid="approvals-kind"]').setValue('advance_approval')
    expect(ids(wrapper)).toEqual(['approval-advance_approval:a1'])
    wrapper.unmount()
  })

  it('runs the main action of each kind', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="approval-primary-advance_approval:a1"]').trigger('click')
    await flushPromises()
    expect(advances.approve).toHaveBeenCalledWith('akpes', 'a1')
    expect(wrapper.emitted('changed')).toHaveLength(1)

    await wrapper.find('[data-testid="approval-primary-signature:d1"]').trigger('click')
    expect(wrapper.emitted('openDisbursement')?.[0]).toEqual(['d1'])
    expect(wrapper.find('[data-testid="approval-primary-signature:d1"]').text()).toBe('Review & sign')

    await wrapper.find('[data-testid="approval-primary-missing_bank:d2"]').trigger('click')
    expect(push).toHaveBeenCalledWith({ name: 'owners-detail', params: { id: 'kouame' }, query: { tab: 'payment-destinations' } })

    advances.approve.mockRejectedValueOnce(Object.assign(new Error('Bad Request'), { code: 'agency_funds_insufficient' }))
    await wrapper.find('[data-testid="approval-primary-advance_approval:a1"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="approval-error-advance_approval:a1"]').text()).toContain('does not have enough funds')
    wrapper.unmount()
  })

  it('the row menu assigns, notes, resolves and dismisses', async () => {
    const wrapper = await mountTab()
    const menu = async (key: string) => wrapper.find(`[data-testid="approval-menu-${key}"]`).trigger('click')

    await menu('missing_bank:d2')
    await wrapper.find('[data-testid="approval-assign-me-missing_bank:d2"]').trigger('click')
    await flushPromises()
    expect(api.assign).toHaveBeenCalledWith('missing_bank:d2', 'me')

    await menu('missing_bank:d2')
    await wrapper.find('[data-testid="approval-note-action-missing_bank:d2"]').trigger('click')
    await wrapper.find('[data-testid="approvals-note-text"]').setValue('  IBAN demandé par e-mail ')
    await wrapper.find('[data-testid="approvals-note-dialog"] form').trigger('submit')
    await flushPromises()
    expect(api.note).toHaveBeenCalledWith('missing_bank:d2', 'IBAN demandé par e-mail')

    await menu('missing_bank:d2')
    await wrapper.find('[data-testid="approval-resolve-missing_bank:d2"]').trigger('click')
    await flushPromises()
    expect(api.resolve).toHaveBeenCalledWith('missing_bank:d2', 'resolve')

    await menu('signature:d1')
    await wrapper.find('[data-testid="approval-dismiss-signature:d1"]').trigger('click')
    await flushPromises()
    expect(dialog.confirmDialog).toHaveBeenCalled()
    expect(api.resolve).toHaveBeenCalledWith('signature:d1', 'dismiss')
    wrapper.unmount()
  })

  it('rejects an advance through the menu, with a reason', async () => {
    dialog.promptDialog.mockResolvedValueOnce('Fonds insuffisants ce mois')
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="approval-menu-advance_approval:a1"]').trigger('click')
    await wrapper.find('[data-testid="approval-reject-advance_approval:a1"]').trigger('click')
    await flushPromises()
    expect(advances.reject).toHaveBeenCalledWith('akpes', 'a1', 'Fonds insuffisants ce mois')
    wrapper.unmount()
  })

  it('selects several items to assign or resolve them together', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="approval-select-signature:d1"]').setValue(true)
    await wrapper.find('[data-testid="approval-select-missing_bank:d2"]').setValue(true)
    expect(wrapper.find('[data-testid="approvals-bulk"]').text()).toContain('2 items selected')
    await wrapper.find('[data-testid="approvals-bulk-assign-me"]').trigger('click')
    await flushPromises()
    expect(api.assign.mock.calls.map(c => c[0]).sort()).toEqual(['missing_bank:d2', 'signature:d1'])
    expect(wrapper.find('[data-testid="approvals-bulk"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('lists resolved items, which can be reopened', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="approvals-section-closed"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith({ closed: true })
    expect(wrapper.find('[data-testid="approval-status-failed_payment:d9"]').text()).toBe('Resolved')
    expect(wrapper.find('[data-testid="approval-primary-failed_payment:d9"]').exists()).toBe(false)
    await wrapper.find('[data-testid="approval-menu-failed_payment:d9"]').trigger('click')
    await wrapper.find('[data-testid="approval-reopen-failed_payment:d9"]').trigger('click')
    await flushPromises()
    expect(api.reopen).toHaveBeenCalledWith('failed_payment:d9')
    wrapper.unmount()
  })

  it('reviews a recovery plan from the queue, and sets one up for an owner who owes', async () => {
    const planItem = item({ key: 'recovery_plan:p1', kind: 'recovery_plan', entityId: 'p1', payeeId: 'o2', payeeName: 'Asquet', amount: 40000, reference: 'AG-7', detail: '4' })
    api.list.mockResolvedValue({ ...queue, items: [planItem, owes] })
    plans.get.mockResolvedValue({
      id: 'p1', ownerId: 'o2', ownerName: 'Asquet', currency: 'XOF', total: 40000, debt: 40000, agreementRef: 'AG-7', notes: '', status: 'requested',
      createdAt: '2026-12-09T08:00:00Z', createdByName: 'Awa', decidedAt: null, decidedByName: '', decisionReason: '', cancelledAt: null,
      dueSoFar: 0, remaining: 40000, instalmentsDue: 0, instalmentsTotal: 1, nextDueOn: '2027-01-09',
      instalments: [{ seq: 1, dueOn: '2027-01-09', amount: 40000, due: false }],
    })
    const wrapper = await mountTab()
    const row = wrapper.find('[data-testid="approval-recovery_plan:p1"]')
    expect(row.text()).toContain('Recovery plan to approve')
    expect(row.text()).toContain('Owner debt over 4 instalments')
    expect(row.text()).toContain('AG-7')
    await wrapper.find('[data-testid="approval-primary-recovery_plan:p1"]').trigger('click')
    await flushPromises()
    expect(plans.get).toHaveBeenCalledWith('p1')
    expect(document.querySelector('[data-testid="recovery-plan-review"] [data-testid="recovery-plan-approve"]')).not.toBeNull()

    await wrapper.find('[data-testid="approvals-section-monitoring"]').trigger('click')
    await wrapper.find('[data-testid="approval-menu-owes_agency:o2"]').trigger('click')
    await wrapper.find('[data-testid="approval-recovery-owes_agency:o2"]').trigger('click')
    await flushPromises()
    const dialogEl = document.querySelector('[data-testid="recovery-plan-dialog"]')
    expect(dialogEl?.textContent).toMatch(/Asquet owes the agency 40.000/)
    wrapper.unmount()
  })

  it('sorts out an imported statement line, which cannot be resolved or dismissed', async () => {
    const line = item({
      key: 'statement_line:r1', kind: 'statement_line', group: 'exception', entityId: 'r1', payeeName: 'Christelle Flora Adjo',
      amount: 2200000, detail: 'purpose_conflict', description: 'Loyer Fév 26 M. OUEDRAOGO ( Travaux plomberie)', category: 'repair',
    })
    api.list.mockResolvedValue({ ...queue, items: [line], groupCounts: { exception: 1 }, total: 1, actionTotal: 1 })
    const wrapper = await mountTab()
    const row = wrapper.find('[data-testid="approval-statement_line:r1"]')
    expect(row.text()).toContain('Statement line to sort out')
    expect(row.text()).toContain('Loyer Fév 26 M. OUEDRAOGO')
    expect(row.text()).toContain('The import found more than one meaning for this line.')
    expect(row.text()).not.toContain('purpose_conflict')

    await wrapper.find('[data-testid="approval-menu-statement_line:r1"]').trigger('click')
    expect(wrapper.find('[data-testid="approval-resolve-statement_line:r1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="approval-dismiss-statement_line:r1"]').exists()).toBe(false)

    await wrapper.find('[data-testid="approval-primary-statement_line:r1"]').trigger('click')
    const stub = wrapper.find('[data-testid="sort-out-stub"]')
    expect(stub.attributes('data-entity')).toBe('r1')
    api.list.mockClear()
    await stub.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="sort-out-stub"]').exists()).toBe(false)
    expect(api.list).toHaveBeenCalled()
    expect(wrapper.emitted('changed')).toBeTruthy()
    wrapper.unmount()
  })

  it('says when nothing needs attention', async () => {
    api.list.mockResolvedValueOnce({ ...queue, items: [], groupCounts: {}, actionTotal: 0 })
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="approvals-empty"]').text()).toBe('Nothing needs attention')
    wrapper.unmount()
  })
})
