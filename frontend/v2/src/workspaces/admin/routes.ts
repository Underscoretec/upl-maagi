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
      {
        path: 'notifications',
        name: 'admin.notifications',
        component: () => import('@/features/notifications/views/NotificationsView.vue'),
        props: { padded: true },
        meta: { titleKey: 'notifications.title' },
      },
      {
        path: 'schedules',
        name: 'admin.schedules',
        component: () => import('@/features/schedules/views/SchedulesListView.vue'),
        meta: { titleKey: 'agency.nav.pages.schedules' },
      },
      {
        path: 'schedules/:id',
        name: 'admin.schedules.view',
        component: () => import('@/features/schedules/views/ScheduleDetailView.vue'),
        props: true,
        meta: { titleKey: 'schedules.detail.pageTitle' },
      },
    ],
  },
]
