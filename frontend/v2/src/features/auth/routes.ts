import type { RouteRecordRaw } from 'vue-router'

/**
 * Auth route group: pages shown before sign-in, in the AuthLayout (no app
 * navigation). Mounted under /:locale, so login is /en/login and /fr/login.
 * Add forgot-password, reset-password, invitation… here.
 */
export const authRoutes: RouteRecordRaw[] = [
  {
    path: '',
    component: () => import('@/layouts/AuthLayout.vue'),
    children: [
      {
        path: 'login',
        name: 'login',
        component: () => import('./views/LoginView.vue'),
        meta: { titleKey: 'auth.login.title', guestOnly: true },
      },
    ],
  },
]
