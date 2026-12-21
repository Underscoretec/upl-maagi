/**
 * MyWorkView — Home UI workstream.
 * The board is now the unified work queue (GET /reporting/my-work/items):
 * open tasks + non-terminal maintenance cases in one list.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref } from 'vue'
import enHome from '@/locales/enhanced/en/home.json'
import type { MyWorkResponse, WorkItemsResponse } from '@/services/reportingApi'
import type { Task } from '@/services/tasksApi'

const mockMyWork: MyWorkResponse = {
  my_agenda: [
    { title: 'Property viewing — Apt B12', location: 'Cocody', all_day: false, event_type: 'viewing', start_time: '2026-09-29T14:00:00Z' },
  ],
  portfolio_activity: [
    { type: 'maintenance', summary: 'New work order — leak in B4', at: '2026-09-29T08:00:00Z' },
  ],
  my_files: {
    maintenance: { by_status: { submitted: 3, in_progress: 1 }, total: 4 },
    work_orders: 2,
    owner_decisions: 1,
    collection: 5,
    move_in_out: 0,
    disputes: 0,
    notes: [],
  },
  kpi_counts: { overdue: 3, awaiting_third_party: 2, to_do_today: 7, this_week: 12 },
  last_updated: '2026-09-29T12:00:00Z',
}

// A unified queue with one editable TASK row and one read-only MAINTENANCE row.
const mockItems: WorkItemsResponse = {
  items: [
    {
      id: 'task-1',
      source: 'task',
      work_type: 'collection',
      title: 'Chase overdue rent — Apt A101',
      status: 'open',
      priority: 'critical',
      due_at: '2026-09-28T00:00:00Z',
      assignee_user_id: 'user-1',
      is_unassigned: false,
      editable: true,
    },
    {
      id: 'mr-1',
      source: 'maintenance',
      work_type: 'maintenance',
      title: 'A/C not cooling — Apt A101',
      subtitle: 'hvac',
      status: 'assigned',
      priority: 'high',
      is_unassigned: false,
      editable: false,
      link_entity_type: 'maintenance_request',
      link_entity_id: 'mr-1',
    },
    {
      id: 'pf-1',
      source: 'approval',
      work_type: 'lease_terms_approval',
      title: 'Approve proforma v1',
      subtitle: 'Test Prospect · 717500 XOF',
      status: 'open',
      priority: 'medium',
      is_unassigned: true,
      editable: false,
      link_entity_type: 'prospect',
      link_entity_id: 'prospect-9',
    },
  ],
  total: 3,
  counts: { mine: 1, agency: 2, unassigned: 0 },
  scope: 'mine',
}

vi.mock('@/services/reportingApi', () => ({
  reportingApi: { getMyWork: vi.fn(), getMyWorkItems: vi.fn() },
}))

vi.mock('@/services/tasksApi', () => ({
  tasksApi: {
    listTasks: vi.fn(),
    createTask: vi.fn(),
    startTask: vi.fn(),
    completeTask: vi.fn(),
    snoozeTask: vi.fn(),
    cancelTask: vi.fn(),
  },
}))

vi.mock('@/composables/useDashboardRealtimeKPIs.v2', () => ({
  useDashboardRealtimeKPIs: vi.fn(() => ({
    isConnected: ref(false),
    maintenanceCounts: ref({ submitted: 0, in_progress: 0, completed: 0 }),
    monthlyRevenue: ref({ amount: 0, currency: 'XOF' }),
    renterCount: ref(0),
  })),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: vi.fn(() => ({ user: { id: 'user-1' } })),
}))

vi.mock('@/composables/useTeamMembers', () => ({
  useTeamMembers: vi.fn(() => ({
    members: ref([{ id: 'user-2', name: 'Team Mate', email: 'mate@example.com' }]),
    loading: ref(false),
    loaded: ref(true),
    error: ref(null),
    load: vi.fn(),
  })),
}))

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: vi.fn(() => ({ hasPermission: () => true })),
}))

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { home: enHome } },
})

// router-link stub so the maintenance deep-link renders inertly.
const RouterLinkStub = { name: 'RouterLink', props: ['to'], template: '<a><slot /></a>' }
const mountOptions = { global: { plugins: [i18n], stubs: { 'router-link': RouterLinkStub } } }

describe('MyWorkView', () => {
  beforeEach(async () => {
    vi.clearAllMocks()
    const { reportingApi } = await import('@/services/reportingApi')
    ;(reportingApi.getMyWork as ReturnType<typeof vi.fn>).mockResolvedValue(mockMyWork)
    // Fresh copies each call — the view assigns items.value = res.items.
    ;(reportingApi.getMyWorkItems as ReturnType<typeof vi.fn>).mockImplementation(async () => ({
      ...mockItems,
      items: mockItems.items.map((i) => ({ ...i })),
      counts: { ...mockItems.counts },
    }))
    const { tasksApi } = await import('@/services/tasksApi')
    ;(tasksApi.completeTask as ReturnType<typeof vi.fn>).mockResolvedValue({ id: 'task-1', status: 'done' } as Task)
  })

  it('shows a loading state before data resolves', async () => {
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    expect(wrapper.text()).toContain('Loading your work')
  })

  it('renders the mockup KPI tiles after load', async () => {
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    // The four mockup tiles: My open tasks (counts.mine), Overdue, Due today,
    // Agency queue (counts.agency, the same number as the Agency queue tab).
    expect(wrapper.text()).toContain('My open tasks')
    expect(wrapper.text()).toContain('Overdue')
    expect(wrapper.text()).toContain('Due today')
    expect(wrapper.text()).toContain('Agency queue')
    expect(wrapper.text()).toContain('7') // due today = to_do_today
  })

  it('shows the agency-queue tab count on the Agency queue card, not the unassigned count', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    vi.mocked(reportingApi.getMyWorkItems).mockResolvedValueOnce({
      ...mockItems,
      counts: { mine: 1, agency: 5, unassigned: 3 },
    } as never)
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    expect(wrapper.find('[data-testid="kpi-agency-queue"]').text()).toContain('5')
    expect(wrapper.find('[data-testid="kpi-agency-queue"]').text()).not.toContain('3')
  })

  it('requests the unified queue for my scope by default', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    mount(MyWorkView, mountOptions)
    await flushPromises()

    expect(reportingApi.getMyWorkItems).toHaveBeenCalledWith('mine', expect.any(Number))
  })

  it('renders both a task row and a maintenance row with scope counts', async () => {
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    // Both sources appear on one board — the P1 fix.
    expect(wrapper.find('[data-testid="work-item-task-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="work-item-mr-1"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Chase overdue rent — Apt A101')
    expect(wrapper.text()).toContain('A/C not cooling — Apt A101')
    // Maintenance row is read-only: its kebab offers "Open request" (links out),
    // not inline task actions.
    const mrRow = wrapper.find('[data-testid="work-item-mr-1"]')
    await mrRow.find('button[aria-label="Actions"]').trigger('click')
    expect(mrRow.text()).toContain('Open request')
    // Agency-queue tab shows the union count (2), not just tasks.
    expect(wrapper.find('[data-testid="scope-all"]').text()).toContain('2')
  })

  it('opens the approval screen from an approval row', async () => {
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    const row = wrapper.find('[data-testid="work-item-pf-1"]')
    expect(row.exists()).toBe(true)
    const link = row.findComponent({ name: 'RouterLink' })
    expect(link.props('to')).toEqual({ name: 'lease-approval-prospect', params: { prospectId: 'prospect-9' } })
    expect(row.find('[data-testid="approval-review-link"]').exists()).toBe(true)
    // No kebab on approval rows.
    expect(row.find('button[aria-label="Actions"]').exists()).toBe(false)
  })

  it('titles a Payment Center item in the reader\'s language and opens the approvals queue', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    vi.mocked(reportingApi.getMyWorkItems).mockResolvedValueOnce({
      ...mockItems,
      items: [{
        id: 'signature:d1', source: 'approval', work_type: 'payment_signature', title: 'Sign a disbursement',
        subtitle: 'Jean-Marc Aney · B20261207-01', status: 'pending_approval', priority: 'high',
        assignee_user_id: 'user-1', is_unassigned: false, editable: false,
        link_entity_type: 'payment_exception', link_entity_id: 'signature:d1',
      }],
    } as never)
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    const row = wrapper.find('[data-testid="work-item-signature:d1"]')
    expect(row.find('[data-testid="approval-title-link"]').text()).toBe('Sign a disbursement')
    expect(row.findComponent({ name: 'RouterLink' }).props('to')).toEqual({ name: 'payment-center', query: { tab: 'approvals' } })
    expect(row.text()).toContain('Finance')
  })

  it('completes a task through the row action', async () => {
    const { tasksApi } = await import('@/services/tasksApi')
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    const row = wrapper.find('[data-testid="work-item-task-1"]')
    // Actions live behind a kebab menu — open it first.
    await row.find('button[aria-label="Actions"]').trigger('click')
    const completeBtn = row.findAll('button').find((b) => b.text() === 'Complete')
    expect(completeBtn).toBeTruthy()
    await completeBtn!.trigger('click')
    await flushPromises()

    expect(tasksApi.completeTask).toHaveBeenCalledWith('task-1')
  })

  it('refetches the agency-queue scope when its tab is clicked', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    await wrapper.find('[data-testid="scope-all"]').trigger('click')
    await flushPromises()

    expect(reportingApi.getMyWorkItems).toHaveBeenLastCalledWith('all', expect.any(Number))
  })

  it('refetches the unassigned scope when its tab is clicked', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    await wrapper.find('[data-testid="scope-unassigned"]').trigger('click')
    await flushPromises()

    expect(reportingApi.getMyWorkItems).toHaveBeenLastCalledWith('unassigned', expect.any(Number))
  })

  it('opens the New Task modal with an assignee field and the 4-level priority scale', async () => {
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    await wrapper.find('[data-testid="new-task-button"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Assignee')
    const priorityOptions = wrapper.find('#task-priority').findAll('option').map((o) => o.text())
    expect(priorityOptions).toEqual(['Low', 'Medium', 'High', 'Critical'])
    const assigneeOptions = wrapper.find('#task-assignee').findAll('option').map((o) => o.text())
    expect(assigneeOptions).toContain('Me')
    expect(assigneeOptions).toContain('Team Mate')
  })

  it('opens the reassign modal from a task row action', async () => {
    const { default: MyWorkView } = await import('../MyWorkView.vue')
    const wrapper = mount(MyWorkView, mountOptions)
    await flushPromises()

    const row = wrapper.find('[data-testid="work-item-task-1"]')
    await row.find('button[aria-label="Actions"]').trigger('click')
    const reassignBtn = row.findAll('button').find((b) => b.text() === 'Reassign')
    expect(reassignBtn).toBeTruthy()
    await reassignBtn!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Reassign task')
    expect(wrapper.text()).toContain('Assign to')
  })
})
