import { useI18n } from 'vue-i18n'
import type { Permission } from '@/types/user'

/**
 * Humanizes MAAGI permissions for display.
 *
 * Permissions are keyed by `category` and a `slug` of the form
 * `resource:action:scope` (e.g. "listings:*:region"). The backend's `name`
 * ("Listings * Region") and `description` ("Permission to listings * region")
 * are machine-generated from the slug and not user-friendly, and the
 * `resource`/`action` columns are frequently empty — so we derive display
 * values from the slug and localize them via the `roles.perm*` maps.
 */
export function usePermissionLabels() {
  const { t, te } = useI18n()

  const humanize = (key: string) =>
    key.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())

  const parts = (p: Permission) => {
    const segs = (p.slug || '').split(':')
    return {
      resource: p.resource || segs[0] || p.category || 'general',
      action: p.action || segs[1] || '',
      scope: segs[2] || p.scope || '',
    }
  }

  // Group key: prefer the populated `category` column (always set and always in the
  // permCategories map); fall back to the slug's resource segment.
  const groupKey = (p: Permission) => p.category || parts(p).resource

  const categoryLabel = (key: string) =>
    te(`roles.permCategories.${key}`) ? t(`roles.permCategories.${key}`) : humanize(key)

  const actionLabel = (p: Permission) => {
    const a = parts(p).action
    return a && te(`roles.permActions.${a}`) ? t(`roles.permActions.${a}`) : (a ? humanize(a) : '')
  }

  const scopeLabel = (p: Permission) => {
    const s = parts(p).scope
    return s && te(`roles.permScopes.${s}`) ? t(`roles.permScopes.${s}`) : (s ? humanize(s) : '')
  }

  // Primary human label for a permission row (falls back to the machine name).
  const primaryLabel = (p: Permission) => actionLabel(p) || p.name

  return { parts, groupKey, categoryLabel, actionLabel, scopeLabel, primaryLabel }
}
