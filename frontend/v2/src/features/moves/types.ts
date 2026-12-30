export const MOVE_DIRECTIONS = ['move_in', 'move_out'] as const
export type MoveDirection = (typeof MOVE_DIRECTIONS)[number]

export const MOVE_STATUSES = [
  'scheduled',
  'in_progress',
  'inspection_done',
  'completed',
  'cancelled',
] as const
export type MoveStatus = (typeof MOVE_STATUSES)[number]

export interface CreateMovePayload {
  lease_id: string
  direction: MoveDirection
  scheduled_at?: string
}

export interface ApiMoveEvent {
  id?: string
  direction?: string
  status?: string
  scheduled_at?: string
  renter_name?: string
  renter_salutation?: string
  property_title?: string
}

export interface ApiMoveList {
  items?: ApiMoveEvent[] | null
  total?: number
  page_size?: number
}

export interface MoveRow {
  id: string
  direction: string
  status: string
  scheduledAt: string
  renter: string
  salutation: string
  property: string
}

export interface MovePage {
  rows: MoveRow[]
  total: number
  pageSize: number
  totalPages: number
}

export interface MoveSummary {
  moveIns: number
  moveOuts: number
  inProgress: number
  overdue: number
  completed: number
}

export interface MoveFilters {
  direction?: MoveDirection
  status?: MoveStatus
  page: number
  pageSize: number
}

export type MoveAction = 'start' | 'complete_inspection' | 'complete' | 'cancel'

export interface ApiMoveDetail extends ApiMoveEvent {
  lease_id?: string
  started_at?: string
  completed_at?: string
  notes?: string
  condition_reports?: ApiConditionReport[] | null
  meter_readings?:
    | { id?: string; utility?: string; value?: number; unit?: string; read_at?: string | null }[]
    | null
  key_custody?:
    | {
        id?: string
        label?: string
        count?: number
        action?: string
        occurred_at?: string | null
      }[]
    | null
}

export interface MoveDetail extends MoveRow {
  leaseId: string
  reports: ConditionReport[]
  meters: MeterReading[]
  keys: KeyCustody[]
  startedAt: string
  completedAt: string
  notes: string
}

export interface MeterReading {
  id: string
  utility: string
  /** Null when the server sent none: not the same as 0. */
  value: number | null
  unit: string
  readAt: string
}

export const KEY_ACTIONS = ['handed_over', 'returned'] as const
export type KeyAction = (typeof KEY_ACTIONS)[number]

export interface KeyCustody {
  id: string
  label: string
  count: number
  action: string
  occurredAt: string
}

export const REPORT_KINDS = ['entry', 'exit'] as const
export type ReportKind = (typeof REPORT_KINDS)[number]
export const SIGNER_ROLES = ['renter', 'agency'] as const
export type SignerRole = (typeof SIGNER_ROLES)[number]

export interface ConditionItem {
  area: string
  item: string
  condition: string
  notes: string
  photos: string[]
}

export interface ConditionSignature {
  role: string
  name: string
  signedAt: string
}

export interface ConditionReport {
  kind: string
  items: ConditionItem[]
  signatures: ConditionSignature[]
}

export interface ApiConditionReport {
  kind?: string
  items?: (Partial<Omit<ConditionItem, 'photos'>> & { photo_file_ids?: string[] })[] | null
  signatures?: { role?: string; signatory_name?: string; signed_at?: string }[] | null
}

/** A code to store and, when the agency gave one, the words to show for it. */
export interface TemplateEntry {
  key: string
  label: string
}

export interface InspectionTemplate {
  conditions: TemplateEntry[]
  rooms: (TemplateEntry & { items: TemplateEntry[] })[]
  meters: (TemplateEntry & { unit: string })[]
}
