import { createRouter, createWebHistory } from 'vue-router'

import { authRoutes } from '@/features/auth/routes'
import { useAuthStore } from '@/features/auth/store'
import type { UIProfile } from '@/features/auth/workspace'
import { applyBrand, hideBrand } from '@/lib/brand'
import { applyLocale, detectLocale, i18n, isLocale, SUPPORTED_LOCALES } from '@/i18n'
import { adminRoutes } from '@/workspaces/admin/routes'
import { agencyRoutes } from '@/workspaces/agency/routes'
import { portalRoutes } from '@/workspaces/portal/routes'
import { trackNavigation } from './progress'

declare module 'vue-router' {
  interface RouteMeta {
    /** i18n key of the page title, shown as "<title> · MAAGI". */
    titleKey?: string
    /** Signed-in users only; others go to the login page and come back after. */
    requiresAuth?: boolean
    /** Signed-out users only (login…); signed-in users go to their workspace. */
    guestOnly?: boolean
    /** UI profiles allowed in this route group; others go to their own workspace. */
    profiles?: readonly UIProfile[]
    /** Permissions ("resource:action") the user must all hold; others go to their workspace home. */
    permissions?: readonly string[]
    /** Agency administrators and owners only; others go to their workspace home. */
    agencyAdmin?: boolean
    /** The menu entry to highlight for a page that is not in the menu itself (e.g. a "new" form). */
    navRoute?: string
    /** Pages in the signed-in agency's colour (the agency workspace); all others keep MAAGI's. */
    agencyBrand?: boolean
  }
}

// Every page lives under /en/... or /fr/...
const localeParam = `:locale(${SUPPORTED_LOCALES.join('|')})`

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: () => `/${detectLocale()}`,
    },
    {
      path: `/${localeParam}`,
      // Route groups: each is a pathless (or prefixed) layout route.
      children: [
        // Public pages, with the navbar. First: on equal paths ('') the first group wins.
        {
          path: '',
          component: () => import('@/layouts/PublicLayout.vue'),
          children: [
            {
              path: '',
              name: 'home',
              component: () => import('@/views/HomeView.vue'),
            },
            {
              path: ':pathMatch(.*)*',
              name: 'not-found',
              component: () => import('@/views/NotFoundView.vue'),
              meta: { titleKey: 'common.notFound.title' },
            },
          ],
        },
        // Sign-in and other pre-auth pages, without the navbar.
        ...authRoutes,
        // The three workspaces (docs/DEVELOPMENT_GUIDE.md §4).
        ...adminRoutes,
        ...agencyRoutes,
        ...portalRoutes,
      ],
    },
    {
      // A path without a locale (e.g. /properties) gets the detected one: /en/properties.
      // Emails from the backend have no locale in the path; some carry ?lang= (renter invitations).
      path: '/:pathMatch(.*)*',
      redirect: (to) => {
        const { lang } = to.query
        return `/${isLocale(lang) ? lang : detectLocale()}${to.fullPath}`
      },
    },
  ],
})

// First, so the progress bar starts before the access guard waits for the session.
trackNavigation(router)

/**
 * The one access guard (docs/DEVELOPMENT_GUIDE.md §4). It is for user
 * experience only: the backend checks every request.
 */
router.beforeEach(async (to) => {
  const { locale } = to.params
  if (isLocale(locale)) applyLocale(locale)

  const { requiresAuth, guestOnly, profiles, permissions, agencyAdmin } = to.meta
  if (!requiresAuth && !guestOnly) return

  const auth = useAuthStore()
  await auth.restore()

  // A new session is shown in the account's language (preferred_language).
  const language = auth.takeLanguage()
  if (language && language !== locale) {
    const { name, params, query, hash } = to
    return { name: name!, params: { ...params, locale: language }, query, hash, replace: true }
  }

  if (requiresAuth && !auth.isAuthenticated) {
    return { name: 'login', params: { locale }, query: { redirect: to.fullPath } }
  }

  const home = auth.homeRouteName
  if (auth.isAuthenticated && !home) {
    // Signed in, but with a profile no workspace serves.
    auth.endSession('logout')
    return { name: 'login', params: { locale }, query: { reason: 'no_workspace' } }
  }
  if (guestOnly && auth.isAuthenticated && home) {
    return { name: home, params: { locale } }
  }
  if (profiles && home && !(auth.profile && profiles.includes(auth.profile))) {
    return { name: home, params: { locale } }
  }
  if (permissions && home && to.name !== home && !permissions.every((p) => auth.can(p))) {
    return { name: home, params: { locale } }
  }
  if (agencyAdmin && home && to.name !== home && !auth.isAgencyAdmin) {
    return { name: home, params: { locale } }
  }
})

router.afterEach((to) => {
  // The agency's colour shows only in its workspace (this also clears one index.html
  // painted for a workspace the user did not reach). Sign-in pages are reached only
  // signed out (e.g. a session that expired before startup): no one's colour is kept.
  if (to.meta.guestOnly) applyBrand(null)
  else if (!to.matched.some((record) => record.meta.agencyBrand)) hideBrand()

  const appName = i18n.global.t('common.appName')
  const { titleKey } = to.meta
  document.title = titleKey ? `${i18n.global.t(titleKey)} · ${appName}` : appName
})

export default router
