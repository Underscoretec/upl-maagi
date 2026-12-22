/**
 * Columns of the owners table, in display order. To change the table, edit
 * this list; each id has a header in owners.columns.<id> (en + fr) and a cell
 * in OwnersTable.vue. The contact person and manager columns return when the
 * API has staff assignment (the owner's agency contact and manager).
 */
export const OWNER_COLUMNS = ['name', 'code', 'type', 'phone', 'properties', 'status'] as const

export type OwnerColumn = (typeof OWNER_COLUMNS)[number]
