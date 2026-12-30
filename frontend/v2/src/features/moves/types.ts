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
