import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))

vi.mock('@/services/adminWorkflowApi', () => ({
  adminWorkflowApi: { listAll: vi.fn() },
}))

import CountryWorkflowsEditor from '../CountryWorkflowsEditor.vue'
import { adminWorkflowApi } from '@/services/adminWorkflowApi'

const listAll = adminWorkflowApi.listAll as unknown as ReturnType<typeof vi.fn>

function catalog() {
  return [
    {
      id: '1', workflow_type: 'prospect_to_renter', name: 'Prospect → Renter', module: 'rental', version: 1,
      stages: [
        { id: 'prospect', required: true, label: 'Prospect' },
        { id: 'visiting', required: false, label: 'Visiting' },
        { id: 'renter', required: false, label: 'Renter' },
      ],
      universal_transitions: [], terminal_states: [], is_active: true, created_at: '', updated_at: '',
    },
    {
      id: '2', workflow_type: 'maintenance_request', name: 'Maintenance', module: 'maintenance', version: 1,
      stages: [{ id: 'submitted', required: false, label: 'Submitted' }],
      universal_transitions: [], terminal_states: [], is_active: true, created_at: '', updated_at: '',
    },
  ]
}

describe('CountryWorkflowsEditor', () => {
  beforeEach(() => vi.clearAllMocks())

  it('renders every workflow definition from the catalog (not just the ones set)', async () => {
    listAll.mockResolvedValue(catalog())
    const w = mount(CountryWorkflowsEditor, {
      props: { modelValue: { prospect_to_renter: { enabled_stages: { visiting: true } } }, 'onUpdate:modelValue': () => {} },
    })
    await flushPromises()
    expect(w.find('[data-testid="wf-prospect_to_renter"]').exists()).toBe(true)
    expect(w.find('[data-testid="wf-maintenance_request"]').exists()).toBe(true) // present in catalog, absent in modelValue
  })

  it('seeds toggles from config (absent = on, explicit false = off) and forces required on', async () => {
    listAll.mockResolvedValue(catalog())
    const w = mount(CountryWorkflowsEditor, {
      props: { modelValue: { prospect_to_renter: { enabled_stages: { renter: false } } }, 'onUpdate:modelValue': () => {} },
    })
    await flushPromises()
    const required = w.find('[data-testid="wf-prospect_to_renter-prospect"]').element as HTMLInputElement
    const visiting = w.find('[data-testid="wf-prospect_to_renter-visiting"]').element as HTMLInputElement
    const renter = w.find('[data-testid="wf-prospect_to_renter-renter"]').element as HTMLInputElement
    expect(required.checked).toBe(true)
    expect(required.disabled).toBe(true) // required stage locked on
    expect(visiting.checked).toBe(true) // absent → on
    expect(renter.checked).toBe(false) // explicit false → off
  })

  it('emits a SPARSE object — only disabled stages; all-on workflows omitted', async () => {
    listAll.mockResolvedValue(catalog())
    const w = mount(CountryWorkflowsEditor, {
      props: { modelValue: {}, 'onUpdate:modelValue': () => {} },
    })
    await flushPromises()
    await w.find('[data-testid="wf-prospect_to_renter-visiting"]').setValue(false)

    const emitted = w.emitted('update:modelValue')?.at(-1)?.[0] as Record<string, any>
    // Only the disabled stage is persisted; required/other stages omitted.
    expect(emitted.prospect_to_renter.enabled_stages).toEqual({ visiting: false })
    // maintenance_request is all-on → omitted entirely (delta only).
    expect('maintenance_request' in emitted).toBe(false)
  })

  it('preserves workflow types that have no matching definition', async () => {
    listAll.mockResolvedValue(catalog())
    const w = mount(CountryWorkflowsEditor, {
      props: { modelValue: { legacy_flow: { enabled_stages: { x: false } } }, 'onUpdate:modelValue': () => {} },
    })
    await flushPromises()
    await w.find('[data-testid="wf-maintenance_request-submitted"]').setValue(false)
    const emitted = w.emitted('update:modelValue')?.at(-1)?.[0] as Record<string, any>
    expect(emitted.legacy_flow).toEqual({ enabled_stages: { x: false } }) // untouched
    expect(emitted.maintenance_request.enabled_stages).toEqual({ submitted: false }) // sparse delta
    expect('prospect_to_renter' in emitted).toBe(false) // all-on → omitted
  })

  it('surfaces a catalog load error', async () => {
    listAll.mockRejectedValue(new Error('nope'))
    const w = mount(CountryWorkflowsEditor, { props: { modelValue: {}, 'onUpdate:modelValue': () => {} } })
    await flushPromises()
    expect(w.find('[data-testid="workflows-load-error"]').exists()).toBe(true)
  })
})
