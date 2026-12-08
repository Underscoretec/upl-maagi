/**
 * Columns of the owners table, in display order. To change the table, edit
 * this list; each id has a header in owners.columns.<id> (en + fr) and a cell
 * in OwnersTable.vue.
 */
export const OWNER_COLUMNS = [
  'name',
  'code',
  'type',
  'phone',
  'contact', // PLACEHOLDER data (placeholders.ts)
  'manager', // PLACEHOLDER data (placeholders.ts)
  'properties',
  'status',
] as const

export type OwnerColumn = (typeof OWNER_COLUMNS)[number]
