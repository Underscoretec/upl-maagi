import type { RouteLocation, RouteRecordRaw } from 'vue-router'

/**
 * Auth route group: pages shown before sign-in, in the AuthLayout (no app
 * navigation). Mounted under /:locale, so login is /en/login and /fr/login.
 *
 * The backend's emails link to /invitations/accept?token= and
 * /reset-password?token= (team_invitation_service.go, password_reset_service.go);
 * the router adds the locale. Those two are open to signed-in users too: a
 * link opened in a browser that is signed in must still work.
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
      {
        path: 'forgot-password',
        name: 'forgot-password',
        component: () => import('./views/ForgotPasswordView.vue'),
        meta: { titleKey: 'auth.forgot.title', guestOnly: true },
      },
      {
        path: 'reset-password',
        name: 'reset-password',
        component: () => import('./views/ResetPasswordView.vue'),
        meta: { titleKey: 'auth.reset.title' },
      },
      {
        path: 'invitations/accept',
        name: 'invitation-accept',
        component: () => import('./views/AcceptInvitationView.vue'),
        meta: { titleKey: 'auth.invitation.title' },
      },
      // Addresses in emails already sent (renter invitations used the second).
      ...['invitation/accept', 'rental/invitations/accept'].map((path) => ({
        path,
        redirect: (to: RouteLocation) => ({ ...to, name: 'invitation-accept', path: undefined }),
      })),
    ],
  },
]
