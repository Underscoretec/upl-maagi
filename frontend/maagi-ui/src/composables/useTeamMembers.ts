/**
 * useTeamMembers — lazy-loads the current tenant's users for assignee pickers.
 *
 * Wraps GET /api/v1/users (userManagementApi.getUsers), which is tenant-scoped
 * and available to any authenticated user, and maps to a compact
 * { id, name, email } shape. Cached per composable instance; call load() once
 * (idempotent). Used by the task New Task form and the board reassign picker.
 */
import { ref } from 'vue'
import { userManagementApi } from '@/services/userManagementApi'

export interface TeamMember {
  id: string
  name: string
  email: string
}

const MEMBER_PAGE_SIZE = 200

export function useTeamMembers() {
  const members = ref<TeamMember[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref<string | null>(null)

  const load = async (): Promise<void> => {
    if (loaded.value || loading.value) return
    loading.value = true
    error.value = null
    try {
      const res = await userManagementApi.getUsers(undefined, undefined, 1, MEMBER_PAGE_SIZE)
      members.value = (res?.users ?? [])
        .map((u: { id: string; firstName?: string; lastName?: string; email?: string }) => ({
          id: u.id,
          name: `${u.firstName ?? ''} ${u.lastName ?? ''}`.trim() || (u.email ?? ''),
          email: u.email ?? ''
        }))
        .filter((m: TeamMember) => !!m.id)
      loaded.value = true
    } catch (err) {
      console.error('[useTeamMembers] failed to load users:', err)
      error.value = err instanceof Error ? err.message : String(err)
    } finally {
      loading.value = false
    }
  }

  return { members, loading, loaded, error, load }
}
