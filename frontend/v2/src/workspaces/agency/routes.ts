import type { RouteRecordRaw } from 'vue-router'

import { AGENCY_PROFILES } from '@/features/auth/workspace'

/** Agency workspace: /:locale/agency/... (manager, property and finance views share it). */
export const agencyRoutes: RouteRecordRaw[] = [
  {
    path: 'agency',
    component: () => import('../shared/WorkspaceLayout.vue'),
    meta: { requiresAuth: true, profiles: AGENCY_PROFILES },
    children: [
      {
        path: '',
        name: 'agency.home',
        component: () => import('../shared/WorkspaceHomeView.vue'),
        props: { workspace: 'agency' },
        meta: { titleKey: 'workspace.names.agency' },
      },
    ],
  },
]
