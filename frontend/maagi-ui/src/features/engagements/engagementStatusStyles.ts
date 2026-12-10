import type { EngagementStatus } from '@/types/engagement'

/** One colour scheme for every place an engagement status shows (badges, summary pills, filter pills, KPI tints). */
export const STATUS_STYLES: Record<EngagementStatus, { badge: string; text: string }> = {
  draft: { badge: 'bg-gray-100 text-gray-700', text: 'text-gray-600' },
  scheduled: { badge: 'bg-blue-100 text-blue-800', text: 'text-blue-600' },
  active: { badge: 'bg-green-100 text-green-800', text: 'text-green-600' },
  paused: { badge: 'bg-yellow-100 text-yellow-800', text: 'text-yellow-600' },
  closed: { badge: 'bg-red-100 text-red-800', text: 'text-red-600' }
}

export const STATUS_ORDER: EngagementStatus[] = ['active', 'scheduled', 'paused', 'draft', 'closed']
