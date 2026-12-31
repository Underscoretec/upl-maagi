import { api, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type { MyWork, NewTask, Scope, TaskPatch, WorkQueue } from './types'

export const workKeys = {
  all: ['home', 'work'] as const,
  summary: () => ['home', 'work', 'summary'] as const,
  // Outside `work`: saving a task does not change who there is.
  assignees: () => ['users', 'assignees'] as const,
  queue: (scope: Scope) => ['home', 'work', 'queue', scope] as const,
}

/** The most the queue answers with here (the API allows 200). */
export const QUEUE_LIMIT = 100

const count = (value: unknown) => (typeof value === 'number' && Number.isFinite(value) ? value : 0)

export async function getMyWork(signal?: AbortSignal): Promise<MyWork> {
  const data = await api.get<{
    my_agenda?: MyWork['agenda'] | null
    kpi_counts?: { overdue?: number; to_do_today?: number } | null
    last_updated?: string
  } | null>('/reporting/my-work', { signal })
  if (!data?.kpi_counts) throw new Error('invalid my-work response')
  return {
    agenda: data.my_agenda ?? [],
    overdue: count(data.kpi_counts.overdue),
    due_today: count(data.kpi_counts.to_do_today),
    last_updated: data.last_updated ?? '',
  }
}

export async function getWorkQueue(scope: Scope, signal?: AbortSignal): Promise<WorkQueue> {
  const data = await api.get<Partial<WorkQueue> | null>('/reporting/my-work/items', {
    query: { scope, limit: QUEUE_LIMIT },
    signal,
  })
  if (!data?.counts) throw new Error('invalid work queue response')
  const items = data.items ?? []
  return {
    items,
    total: Math.max(count(data.total), items.length),
    counts: {
      mine: count(data.counts.mine),
      agency: count(data.counts.agency),
      unassigned: count(data.counts.unassigned),
    },
  }
}

export interface Assignee {
  id: string
  name: string
}

/** GET /users answers at most this many at once. */
const USER_PAGE_SIZE = 100
const USER_PAGES_MAX = 10

interface ApiUser {
  id?: string
  first_name?: string
  last_name?: string
  email?: string
}

/** Every user of the agency, by name. `incomplete` when there are more than are read here. */
export async function listAssignees(signal?: AbortSignal) {
  const users: ApiUser[] = []
  let total = 0
  for (let page = 1; page <= USER_PAGES_MAX; page++) {
    const answer = toPaginated(
      await api.get<ApiPaginatedData<ApiUser>>('/users', {
        query: { page, page_size: USER_PAGE_SIZE },
        signal,
      }),
    )
    users.push(...answer.items)
    total = answer.total
    if (!answer.items.length || users.length >= total) break
  }
  const people: Assignee[] = users
    .map((user) => ({
      id: user.id ?? '',
      name:
        [user.first_name, user.last_name].filter(Boolean).join(' ').trim() ||
        (user.email?.trim() ?? ''),
    }))
    .filter((user) => user.id && user.name)
    .sort((a, b) => a.name.localeCompare(b.name))
  return { people, incomplete: total > users.length }
}

export const createTask = (task: NewTask) => api.post('/tasks', task)

export const patchTask = (id: string, patch: TaskPatch) =>
  api.patch(`/tasks/${encodeURIComponent(id)}`, patch)
