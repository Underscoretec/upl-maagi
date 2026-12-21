import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/moveEvents.json'
import fr from '@/locales/enhanced/fr/moveEvents.json'

const svc = vi.hoisted(() => ({
  getSettlement: vi.fn(),
  chargeSchedule: vi.fn(),
  finalizeSettlement: vi.fn(),
  saveSettlement: vi.fn(),
}))
vi.mock('@/services/moveEventService', () => ({ moveEventService: svc }))
vi.mock('@/services/documentTemplatesApi', () => ({ documentTemplatesApi: {} }))
const dialog = vi.hoisted(() => ({ confirmDialog: vi.fn(), promptDialog: vi.fn() }))
vi.mock('@/composables/useConfirmDialog', () => dialog)

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: { moveEvents: en, common: { loading: 'Loading', save: 'Save' } } } })
const stubs = { PermissionGuard: { template: '<div><slot /></div>' } }

function settlement(custody: string) {
  const m = (n: number) => ({ amount: n, currency: 'XOF' })
  return {
    id: 's1', lease_id: 'l1', renter_id: 'r1', property_id: 'p1', security_deposit: m(400000), deposit_custody: custody,
    lines: [], resources_total: m(400000), expenses_total: m(0), solde: m(400000), direction: 'refund_to_renter',
    status: 'draft', persisted: true,
  }
}

async function mountPanel() {
  const { default: Panel } = await import('../MoveSettlementPanel.vue')
  const w = mount(Panel, { props: { moveEventId: 'm1' }, global: { plugins: [i18n], stubs } })
  await flushPromises()
  return w
}

describe('MoveSettlementPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    svc.chargeSchedule.mockResolvedValue([])
    svc.finalizeSettlement.mockResolvedValue(settlement('held_by_owner'))
  })

  it('says when the owner holds the deposit, and asks before charging the owner', async () => {
    svc.getSettlement.mockResolvedValue(settlement('held_by_owner'))
    const confirm = dialog.confirmDialog.mockResolvedValue(true)
    const w = await mountPanel()
    expect(w.find('[data-testid="settlement-owner-held"]').exists()).toBe(true)
    await w.findAll('button').find((b) => b.text() === en.settlement.finalize)!.trigger('click')
    await flushPromises()
    expect(confirm).toHaveBeenCalledWith({ message: en.settlement.finalizeConfirmOwnerHeld })
    expect(svc.finalizeSettlement).toHaveBeenCalledWith('m1')
  })

  it('shows no owner notice for a deposit the agency holds', async () => {
    svc.getSettlement.mockResolvedValue(settlement('held_by_agency'))
    const w = await mountPanel()
    expect(w.text()).toContain(en.settlement.deposit)
    expect(w.find('[data-testid="settlement-owner-held"]').exists()).toBe(false)
  })

  it('has the wording in French too', () => {
    expect(fr.settlement.ownerHeld).toBeTruthy()
    expect(fr.settlement.finalizeConfirmOwnerHeld).toBeTruthy()
  })
})
