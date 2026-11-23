import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { mockList, mockEffective, mockSave, mockTemplates } = vi.hoisted(() => ({
  mockList: vi.fn(),
  mockEffective: vi.fn(),
  mockSave: vi.fn(),
  mockTemplates: vi.fn(),
}))

vi.mock('@/services/workflowConfigApi', () => ({
  workflowConfigApi: {
    listWorkflows: mockList,
    getEffectiveWorkflow: mockEffective,
    saveOverrides: mockSave,
  },
}))

// Every configuration write asks for a justification first; auto-confirm it here.
vi.mock('@/composables/useChangeReason', () => ({
  requestChangeReason: vi.fn().mockResolvedValue('Test justification'),
}))

vi.mock('@/services/documentTemplatesApi', () => ({
  documentTemplatesApi: { listTemplates: mockTemplates },
}))

// Only the keys the assertions depend on need real text; everything else falls
// back to the key verbatim (as vue-i18n does for a miss).
const TRANSLATIONS: Record<string, string> = {
  'configuration.workflows.notes.owner_account_payout': 'Overpayment is a financial control — set it under Payouts.',
  'configuration.workflows.documentCountOne': '1 document',
  'documents.workflowOutputs.documentTypes.proposal_invoice': 'Proforma Invoice',
  'leases.status.cancelled': 'Cancelled',
  'prospects.status.rejected': 'Rejected',
}

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => TRANSLATIONS[key] ?? key }),
}))

import ConfigWorkflowsPanel from '../ConfigWorkflowsPanel.vue'
import type { WorkflowDefinitionSummary, EffectiveWorkflowResponse } from '@/services/workflowConfigApi'

function stage(id: string, required: boolean, ns: string) {
  return { id, required, label: `${ns}.status.${id}` }
}

const LEASE: WorkflowDefinitionSummary = {
  workflow_type: 'lease_lifecycle', name: 'Lease Lifecycle', module: 'rental', version: 1, is_active: true,
  stages: [
    stage('draft', true, 'leases'), stage('pending', false, 'leases'), stage('active', true, 'leases'),
    stage('expired', false, 'leases'), stage('terminated', false, 'leases'), stage('renewed', false, 'leases'),
  ],
}
const PROSPECT: WorkflowDefinitionSummary = {
  workflow_type: 'prospect_to_renter', name: 'Prospect to Renter', module: 'rental', version: 1, is_active: true,
  stages: [
    stage('prospect', true, 'prospects'), stage('visiting', false, 'prospects'), stage('applicant', true, 'prospects'),
    stage('in_vetting', false, 'prospects'), stage('approved', true, 'prospects'), stage('lease_created', false, 'prospects'),
    stage('payment_received', false, 'prospects'), stage('pre_delivery', false, 'prospects'), stage('delivering', false, 'prospects'),
    stage('keys_handed_over', false, 'prospects'), stage('renter', true, 'prospects'),
  ],
}
const OWNER: WorkflowDefinitionSummary = {
  workflow_type: 'owner_account_payout', name: 'Owner Account Payout', module: 'financial', version: 1, is_active: true,
  stages: [
    stage('active', true, 'accounts'), stage('pending_payout', true, 'accounts'), stage('payout_processing', true, 'accounts'),
    stage('overpaid', false, 'accounts'), stage('closed', true, 'accounts'),
  ],
}

function effective(def: WorkflowDefinitionSummary, extra: Partial<EffectiveWorkflowResponse>): EffectiveWorkflowResponse {
  return {
    workflow_type: def.workflow_type, name: def.name, module: def.module,
    all_stages: def.stages, active_stages: def.stages, // all optional active by default
    universal_transitions: [], terminal_states: [], reopenable_states: [], suspendable_states: [],
    ...extra,
  }
}

// Prospect stages with a document output on `approved` (approved → proforma invoice).
const PROSPECT_STAGES_DOCS = PROSPECT.stages.map((s) =>
  s.id === 'approved'
    ? { ...s, document_outputs: [{ document_type: 'proposal_invoice', template_id: 'tpl-1', enabled: true, auto_send: false }] }
    : s,
)

const EFFECTIVE: Record<string, EffectiveWorkflowResponse> = {
  lease_lifecycle: effective(LEASE, { universal_transitions: ['cancelled'], terminal_states: ['cancelled', 'terminated'], reopenable_states: ['cancelled'] }),
  prospect_to_renter: effective(PROSPECT, { all_stages: PROSPECT_STAGES_DOCS, active_stages: PROSPECT_STAGES_DOCS, universal_transitions: ['rejected', 'closed'], terminal_states: ['renter', 'rejected'], reopenable_states: ['closed', 'rejected'] }),
  owner_account_payout: effective(OWNER, { universal_transitions: ['suspended'], terminal_states: ['closed'], reopenable_states: ['suspended'] }),
}

async function mountPanel() {
  const wrapper = mount(ConfigWorkflowsPanel, {
    global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.clearAllMocks()
  mockList.mockResolvedValue([LEASE, PROSPECT, OWNER])
  mockEffective.mockImplementation((type: string) => Promise.resolve(EFFECTIVE[type]))
  mockSave.mockResolvedValue(undefined)
  mockTemplates.mockResolvedValue({
    templates: [
      { id: 'tpl-1', name: 'KCRA Proforma 2026', document_type: 'proposal_invoice', is_active: true },
      { id: 'tpl-2', name: 'Standard Proforma', document_type: 'proposal_invoice', is_active: true },
    ],
  })
})

describe('ConfigWorkflowsPanel', () => {
  it('renders a card per workflow', async () => {
    const wrapper = await mountPanel()
    expect(wrapper.find('[data-testid="cfg-wf-lease_lifecycle"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cfg-wf-prospect_to_renter"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cfg-wf-owner_account_payout"]').exists()).toBe(true)
  })

  it('shows mandatory milestones read-only (no toggle)', async () => {
    const wrapper = await mountPanel()
    // Required stage → milestone, never a toggle.
    expect(wrapper.find('[data-testid="cfg-wf-milestone-lease_lifecycle-active"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="toggle-lease_lifecycle-active"]').exists()).toBe(false)
    // Conversion gate: lease signed + initial payment present as milestones, not toggles.
    expect(wrapper.find('[data-testid="cfg-wf-milestone-prospect_to_renter-lease_created"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cfg-wf-milestone-prospect_to_renter-payment_received"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="toggle-prospect_to_renter-lease_created"]').exists()).toBe(false)
  })

  it('toggles only genuine optional steps, never domain states', async () => {
    const wrapper = await mountPanel()
    // Optional operational steps → toggles.
    expect(wrapper.find('[data-testid="toggle-prospect_to_renter-visiting"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="toggle-lease_lifecycle-pending"]').exists()).toBe(true)
    // Domain/lifecycle states → NOT toggleable, even though backend-optional.
    expect(wrapper.find('[data-testid="toggle-lease_lifecycle-expired"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="toggle-lease_lifecycle-terminated"]').exists()).toBe(false)
    // Financial state (owner overpaid) → not a workflow toggle.
    expect(wrapper.find('[data-testid="toggle-owner_account_payout-overpaid"]').exists()).toBe(false)
  })

  it('renders exception / end states not already in the linear flow', async () => {
    const wrapper = await mountPanel()
    expect(wrapper.find('[data-testid="cfg-wf-exception-lease_lifecycle-cancelled"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cfg-wf-exception-prospect_to_renter-rejected"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cfg-wf-exception-prospect_to_renter-closed"]').exists()).toBe(true)
    // terminated is already a stage → shown in the flow, not duplicated as an exception.
    expect(wrapper.find('[data-testid="cfg-wf-exception-lease_lifecycle-terminated"]').exists()).toBe(false)
  })

  it('shows the financial cross-reference note where relevant', async () => {
    const wrapper = await mountPanel()
    expect(wrapper.find('[data-testid="cfg-wf-owner_account_payout"]').text()).toContain('financial control')
  })

  it('save sends the full enabled map, preserving un-toggled domain states, and flips a toggled step', async () => {
    const wrapper = await mountPanel()

    // Turn OFF an optional step.
    await wrapper.find('[data-testid="toggle-prospect_to_renter-visiting"]').trigger('click')
    await wrapper.find('[data-testid="cfg-wf-save"]').trigger('click')
    await flushPromises()

    // Only the dirty workflow is saved.
    const prospectCall = mockSave.mock.calls.find((c) => c[0] === 'prospect_to_renter')
    expect(prospectCall).toBeDefined()
    const enabled = prospectCall![1] as Record<string, boolean>
    expect(enabled.visiting).toBe(false)
    // Un-toggled domain/milestone optional stages are preserved as enabled.
    expect(enabled.lease_created).toBe(true)
    expect(enabled.payment_received).toBe(true)
    expect(enabled.in_vetting).toBe(true)
    // Untouched workflows are not saved.
    expect(mockSave.mock.calls.some((c) => c[0] === 'lease_lifecycle')).toBe(false)
    // The justification is forwarded to the write.
    expect(prospectCall![3]).toBe('Test justification')
  })

  it('reset clears overrides for every workflow and reloads', async () => {
    const wrapper = await mountPanel()
    await wrapper.find('[data-testid="cfg-wf-reset"]').trigger('click')
    await flushPromises()
    // Empty override map sent per workflow (re-inherit defaults).
    for (const type of ['lease_lifecycle', 'prospect_to_renter', 'owner_account_payout']) {
      const call = mockSave.mock.calls.find((c) => c[0] === type)
      expect(call).toBeDefined()
      expect(call![1]).toEqual({})
    }
  })

  // ── Document outputs (template / auto-send mapping) ────────────────────────
  it('surfaces a stage that generates documents, with a count badge', async () => {
    const wrapper = await mountPanel()
    const section = wrapper.find('[data-testid="cfg-wf-docs-prospect_to_renter-approved"]')
    expect(section.exists()).toBe(true)
    expect(section.text()).toContain('1 document')
    // A stage with no document outputs is not listed.
    expect(wrapper.find('[data-testid="cfg-wf-docs-prospect_to_renter-visiting"]').exists()).toBe(false)
  })

  it('expands a stage to reveal its document rows and template choices', async () => {
    const wrapper = await mountPanel()
    // Collapsed by default.
    expect(wrapper.find('[data-testid="cfg-wf-docs-panel-prospect_to_renter-approved"]').exists()).toBe(false)
    await wrapper.find('[data-testid="cfg-wf-docs-toggle-prospect_to_renter-approved"]').trigger('click')
    const panel = wrapper.find('[data-testid="cfg-wf-docs-panel-prospect_to_renter-approved"]')
    expect(panel.exists()).toBe(true)
    const select = wrapper.find('[data-testid="doc-template-prospect_to_renter-approved-proposal_invoice"]')
    expect(select.exists()).toBe(true)
    // Current template is pre-selected and related templates are offered.
    expect((select.element as HTMLSelectElement).value).toBe('tpl-1')
    expect(select.findAll('option').map((o) => o.text())).toContain('Standard Proforma')
  })

  it('saves a changed template on the SAME overrides call, alongside stage toggles', async () => {
    const wrapper = await mountPanel()
    await wrapper.find('[data-testid="cfg-wf-docs-toggle-prospect_to_renter-approved"]').trigger('click')
    await wrapper.find('[data-testid="doc-template-prospect_to_renter-approved-proposal_invoice"]').setValue('tpl-2')
    await wrapper.find('[data-testid="cfg-wf-save"]').trigger('click')
    await flushPromises()

    const call = mockSave.mock.calls.find((c) => c[0] === 'prospect_to_renter')
    expect(call).toBeDefined()
    // enabled map (arg 1) still sent; document overrides (arg 2) carry the new template.
    const docOverrides = call![2] as Record<string, { document_type: string; template_id?: string }[]>
    expect(docOverrides).toBeDefined()
    expect(docOverrides.approved[0]).toMatchObject({ document_type: 'proposal_invoice', template_id: 'tpl-2' })
  })

  it('keeps a pinned-but-missing template visible instead of blanking the picker', async () => {
    // approved pins tpl-1; drop it from the catalog so it is no longer returned.
    mockTemplates.mockResolvedValue({
      templates: [{ id: 'tpl-2', name: 'Standard Proforma', document_type: 'proposal_invoice', is_active: true }],
    })
    const wrapper = await mountPanel()
    await wrapper.find('[data-testid="cfg-wf-docs-toggle-prospect_to_renter-approved"]').trigger('click')
    const select = wrapper.find('[data-testid="doc-template-prospect_to_renter-approved-proposal_invoice"]')
    // The pinned id stays selected (not blank) and is offered as an explicit option.
    expect((select.element as HTMLSelectElement).value).toBe('tpl-1')
    expect(select.findAll('option').map((o) => (o.element as HTMLOptionElement).value)).toContain('tpl-1')
  })

  it('does not save a workflow when only its documents are untouched', async () => {
    const wrapper = await mountPanel()
    // No edits at all → nothing dirty → save sends nothing.
    await wrapper.find('[data-testid="cfg-wf-save"]').trigger('click')
    await flushPromises()
    expect(mockSave.mock.calls.length).toBe(0)
  })
})
