import type { Component } from 'vue'
import {
  Bell,
  Building2,
  CalendarClock,
  FileText,
  Handshake,
  Receipt,
  UserPlus,
  UserRound,
  Wrench,
} from '@lucide/vue'

/** What a notification is about, at a glance. Unknown types get the bell. */
const ICONS: Record<string, Component> = {
  lease: FileText,
  property: Building2,
  renter: UserRound,
  owner: UserRound,
  prospect: UserPlus,
  engagement: Handshake,
  schedule: CalendarClock,
  payment: Receipt,
  invoice: Receipt,
  maintenance: Wrench,
}

export function notificationIcon(contextType: string | null): Component {
  const key = contextType?.toLowerCase() ?? ''
  return (Object.prototype.hasOwnProperty.call(ICONS, key) && ICONS[key]) || Bell
}
