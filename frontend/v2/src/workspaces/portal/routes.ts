import type { RouteRecordRaw } from 'vue-router'

import type { UIProfile } from '@/features/auth/workspace'

/** One portal per external user kind: /:locale/portal/{owner,renter,vendor}/... */
const PORTALS = [
  { id: 'owner', profile: 'owner_portal' },
  { id: 'renter', profile: 'renter_portal' },
  { id: 'vendor', profile: 'vendor_portal' },
] as const satisfies readonly { id: string; profile: UIProfile }[]

export const portalRoutes: RouteRecordRaw[] = PORTALS.map(({ id, profile }) => ({
  path: `portal/${id}`,
  component: () => import('../shared/WorkspaceLayout.vue'),
  meta: { requiresAuth: true, profiles: [profile] },
  children: [
    {
      path: '',
      name: `portal.${id}.home`,
      component: () => import('../shared/WorkspaceHomeView.vue'),
      props: { workspace: id },
      meta: { titleKey: `workspace.names.${id}` },
    },
    {
      path: 'notifications',
      name: `portal.${id}.notifications`,
      component: () => import('@/features/notifications/views/NotificationsView.vue'),
      props: { padded: true },
      meta: { titleKey: 'notifications.title' },
    },
  ],
}))
