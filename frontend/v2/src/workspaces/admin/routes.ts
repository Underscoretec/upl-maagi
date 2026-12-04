import type { RouteRecordRaw } from 'vue-router'

/** Platform Admin workspace: /:locale/admin/... (MAAGI staff only). */
export const adminRoutes: RouteRecordRaw[] = [
  {
    path: 'admin',
    component: () => import('../shared/WorkspaceLayout.vue'),
    meta: { requiresAuth: true, profiles: ['admin_dashboard'] },
    children: [
      {
        path: '',
        name: 'admin.home',
        component: () => import('../shared/WorkspaceHomeView.vue'),
        props: { workspace: 'admin' },
        meta: { titleKey: 'workspace.names.admin' },
      },
    ],
  },
]
