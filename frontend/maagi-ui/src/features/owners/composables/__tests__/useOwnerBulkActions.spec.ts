import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount } from '@vue/test-utils'
import enOwnerDirectory from '@/locales/enhanced/en/ownerDirectory.json'

const api = vi.hoisted(() => ({ bulkStatus: vi.fn(), groupMemberIds: vi.fn(), addToGroup: vi.fn() }))
const reps = vi.hoisted(() => ({ create: vi.fn() }))
const confirm = vi.hoisted(() => vi.fn())
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }))

vi.mock('@/services/ownerDirectoryApi', () => ({ ownerDirectoryApi: api }))
vi.mock('@/services/ownerRepresentativesApi', () => ({ ownerRepresentativesApi: reps }))
vi.mock('@/composables/useConfirmDialog', () => ({ confirmDialog: confirm }))
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: { getUISchema: vi.fn(async () => ({ empty: true, fields: [] })) } }))

import { useOwnerBulkActions } from '../useOwnerBulkActions'
import type { DirectoryOwner } from '../../utils/ownerDirectory'

const o = (id: string, extra: Partial<DirectoryOwner> = {}): DirectoryOwner => ({
  id, owner_type: 'company', company_name: `Owner ${id}`, owner_code: `P-${id}`, status: 'active', ...extra,
})

function setup(selected: DirectoryOwner[]) {
  const dir = { selectedOwners: ref(selected), announce: vi.fn(), refreshKeeping: vi.fn(async () => {}), patchOwners: vi.fn() }
  let bulk!: ReturnType<typeof useOwnerBulkActions>
  mount(
    defineComponent({
      setup() {
        bulk = useOwnerBulkActions(dir as never, { category: (c) => String(c) })
        return () => null
      },
    }),
    { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: { ownerDirectory: enOwnerDirectory } } })] } },
  )
  return { dir, bulk }
}

beforeEach(() => {
  vi.clearAllMocks()
  confirm.mockResolvedValue(true)
})

describe('bulk status', () => {
  it('reports succeeded, skipped (with the reason) and failed, and keeps the failed rows selected', async () => {
    const { dir, bulk } = setup([o('1'), o('2'), o('3', { status: 'inactive' })])
    api.bulkStatus.mockResolvedValue([
      { owner_id: '1', status: 'success' },
      { owner_id: '2', status: 'failed', error: 'raw backend text' },
    ])
    await bulk.changeStatus('inactive')
    expect(api.bulkStatus).toHaveBeenCalledWith(['1', '2'], 'inactive')
    expect(bulk.outcome.value?.succeeded.map((x) => x.id)).toEqual(['1'])
    expect(bulk.outcome.value?.skipped).toEqual([{ owner: expect.objectContaining({ id: '3' }), reason: 'alreadyInactive' }])
    expect(bulk.outcome.value?.failed.map((x) => x.owner.id)).toEqual(['2'])
    // The rows show the new status at once, so a selection made while the list reloads is judged right.
    expect(dir.patchOwners).toHaveBeenCalledWith(['1'], { status: 'inactive' })
    expect(dir.refreshKeeping).toHaveBeenCalledWith(['2'])
    expect(dir.announce).toHaveBeenCalledWith('Deactivate: 1 done, 1 skipped, 1 failed.')
    expect(toast.error).toHaveBeenCalled()
  })

  it('does nothing when the confirmation is declined', async () => {
    const { bulk } = setup([o('1')])
    confirm.mockResolvedValue(false)
    await bulk.changeStatus('inactive')
    expect(api.bulkStatus).not.toHaveBeenCalled()
    expect(bulk.outcome.value).toBeNull()
  })

  it('a request that fails marks every owner of the chunk failed', async () => {
    const { bulk } = setup([o('1'), o('2')])
    api.bulkStatus.mockRejectedValue(new Error('network'))
    await bulk.changeStatus('inactive')
    expect(bulk.outcome.value?.failed).toHaveLength(2)
  })

  it('sends at most 100 owners per request', async () => {
    const many = Array.from({ length: 130 }, (_, i) => o(String(i)))
    const { bulk } = setup(many)
    api.bulkStatus.mockImplementation(async (ids: string[]) => ids.map((id) => ({ owner_id: id, status: 'success' })))
    await bulk.changeStatus('inactive')
    expect(api.bulkStatus.mock.calls.map((c) => c[0].length)).toEqual([100, 30])
    expect(bulk.outcome.value?.succeeded).toHaveLength(130)
  })
})

describe('assign contact', () => {
  it('sets the person as primary contact of each owner, skipping those who already have them', async () => {
    const { bulk } = setup([o('1'), o('2', { primary_contact: { full_name: 'aya bamba' } }), o('3')])
    reps.create.mockImplementation(async (id: string) => {
      if (id === '3') throw new Error('refused')
      return {}
    })
    await bulk.assignContact({ salutation: 'mrs', full_name: 'Aya Bamba', phone: '+2250707080021' })
    expect(reps.create).toHaveBeenCalledWith('1', { role: 'contact', full_name: 'Aya Bamba', salutation: 'mrs', phone: '+2250707080021', is_primary: true })
    expect(reps.create).toHaveBeenCalledTimes(2)
    expect(bulk.outcome.value?.succeeded.map((x) => x.id)).toEqual(['1'])
    expect(bulk.outcome.value?.skipped.map((x) => [x.owner.id, x.reason])).toEqual([['2', 'alreadyContact']])
    expect(bulk.outcome.value?.failed.map((x) => x.owner.id)).toEqual(['3'])
  })
})

describe('add to group', () => {
  it('skips owners already in the group and adds the rest in one request', async () => {
    const { bulk } = setup([o('1'), o('2')])
    api.groupMemberIds.mockResolvedValue(['2'])
    api.addToGroup.mockResolvedValue(undefined)
    await bulk.addToGroup('g1')
    expect(api.addToGroup).toHaveBeenCalledWith('g1', ['1'])
    expect(bulk.outcome.value?.skipped.map((x) => x.reason)).toEqual(['alreadyInGroup'])
    expect(bulk.outcome.value?.succeeded.map((x) => x.id)).toEqual(['1'])
  })

  it('reports the owners as failed when the group refuses them', async () => {
    const { bulk } = setup([o('1')])
    api.groupMemberIds.mockResolvedValue([])
    api.addToGroup.mockRejectedValue(new Error('no'))
    await bulk.addToGroup('g1')
    expect(bulk.outcome.value?.failed.map((x) => x.owner.id)).toEqual(['1'])
    await flushPromises()
  })
})
