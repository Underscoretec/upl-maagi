import { useRoute } from 'vue-router'

/** The pages live in the agency workspace and in platform admin: link within the current one. */
export function useScheduleRoutes() {
  const route = useRoute()
  const workspace = String(route.name).startsWith('admin.') ? 'admin' : 'agency'
  return {
    isAdmin: workspace === 'admin',
    list: { name: `${workspace}.schedules` },
    detail: (id: string) => ({ name: `${workspace}.schedules.view`, params: { id } }),
  }
}
