/**
 * The preference switches the app can name. The spec does not list the fields,
 * so a switch is shown only for a true/false field the server actually returns
 * under one of these names; everything else is left as the server has it.
 */
export const PREFERENCE_GROUPS = {
  channels: ['in_app_enabled', 'email_enabled', 'sms_enabled', 'push_enabled'],
  topics: [
    'payment_reminders',
    'maintenance_requests',
    'maintenance_alerts',
    'financial_alerts',
    'rental_alerts',
    'property_alerts',
    'listing_updates',
    'viewing_reminders',
    'system_alerts',
    'system_notifications',
    'marketing_emails',
  ],
  delivery: ['immediate_delivery', 'daily_digest', 'weekly_digest'],
} as const

const KNOWN: readonly string[] = Object.values(PREFERENCE_GROUPS).flat()
/** Set by the server from the session: never sent back (guide §11). */
const SERVER_OWNED = ['id', 'user_id', 'tenant_id', 'created_at', 'updated_at']

export interface NotificationPreferences {
  /** The switches, by the server's own field names. */
  values: Record<string, boolean>
  /** Every editable field as received, so saving keeps what is not shown. */
  fields: Record<string, unknown>
}

export function toPreferences(data: Record<string, unknown>): NotificationPreferences {
  const fields = Object.fromEntries(
    Object.entries(data).filter(([key]) => !SERVER_OWNED.includes(key)),
  )
  const values = Object.fromEntries(
    KNOWN.flatMap((key) => (typeof fields[key] === 'boolean' ? [[key, fields[key]]] : [])),
  ) as Record<string, boolean>
  return { values, fields }
}
