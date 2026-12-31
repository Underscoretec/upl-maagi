import type { RouteLocationRaw } from 'vue-router'

import type { WorkItem } from './types'

/** A queue item as shown: its title in the reader's language and the page it may open. */
export interface WorkRow {
  item: WorkItem
  title: string
  link?: RouteLocationRaw
}

export type WorkAction = 'start' | 'complete' | 'reassign' | 'time' | 'snooze' | 'cancel'
