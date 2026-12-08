import type { RouteRecordRaw } from 'vue-router'

import { AGENCY_PROFILES } from '@/features/auth/workspace'
import { agencyRouteName, allAgencyPages } from './navigation'

/**
 * Agency workspace: /:locale/agency/... (manager, property and finance views
 * share it). One route per menu page (navigation.ts). Pages not built yet show
 * a "coming soon" page; replace the component as each one lands.
 */
const BUILT: Record<string, () => Promise<unknown>> = {
  home: () => import('./views/AgencyHomeView.vue'),
  owners: () => import('@/features/owners/views/OwnersListView.vue'),
  properties: () => import('@/features/properties/views/PropertiesListView.vue'),
}

export const agencyRoutes: RouteRecordRaw[] = [
  {
    path: 'agency',
    component: () => import('./AgencyLayout.vue'),
    meta: { requiresAuth: true, profiles: AGENCY_PROFILES, agencyBrand: true },
    children: allAgencyPages().map(({ page, permissions }) => ({
      path: page.path,
      name: agencyRouteName(page),
      component: BUILT[page.id] ?? (() => import('./views/ComingSoonView.vue')),
      meta: {
        titleKey: `agency.nav.pages.${page.id}`,
        ...(permissions.length > 0 ? { permissions } : {}),
      },
    })),
  },
]
