import type { Router } from 'vue-router'

import type { UIProfile } from '@/features/auth/workspace'
import { AGENCY_PROFILES } from '@/features/auth/workspace'
import type { Notification } from './types'

/**
 * Where a notification leads. The API's `action_url` is deliberately ignored:
 * only a known record type with a well-formed id becomes a link, to one of our
 * own routes, and only for someone allowed to open it.
 */
const AGENCY_TARGETS: Record<string, string> = {
  lease: 'agency.leases.view',
  property: 'agency.properties.view',
  renter: 'agency.renters.detail',
  owner: 'agency.owners.detail',
  prospect: 'agency.prospects.view',
  engagement: 'agency.engagements.view',
  schedule: 'agency.schedules.view',
}
const ADMIN_TARGETS: Record<string, string> = { schedule: 'admin.schedules.view' }

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export interface Viewer {
  profile: UIProfile | null
  can: (permission: string) => boolean
}

export function notificationLink(
  notification: Notification,
  viewer: Viewer,
  router: Router,
  now = Date.now(),
): { name: string; params: { id: string } } | null {
  const { context_type: type, context_id: id, expires_at: expires } = notification
  if (!type || !id || !UUID.test(id) || !viewer.profile) return null
  if (expires && new Date(expires).getTime() < now) return null

  const targets = (AGENCY_PROFILES as readonly UIProfile[]).includes(viewer.profile)
    ? AGENCY_TARGETS
    : viewer.profile === 'admin_dashboard'
      ? ADMIN_TARGETS
      : {} // The portals have no record pages yet.
  const key = type.toLowerCase()
  const name = Object.prototype.hasOwnProperty.call(targets, key) ? targets[key] : undefined
  if (!name) return null

  // The route declares who may open it; ask it rather than repeating the list here.
  const route = router.getRoutes().find((r) => r.name === name)
  if (!route || !(route.meta.permissions ?? []).every((p) => viewer.can(p))) return null
  return { name, params: { id } }
}
