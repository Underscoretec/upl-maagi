// Move-ins / Move-outs (handover) types.
// Backend: /api/v1/move-events
// (internal/modules/rental/presentation/handlers/move_event_handler.go)

export type MoveDirection = 'move_in' | 'move_out'
export type MoveStatus = 'scheduled' | 'in_progress' | 'inspection_done' | 'completed' | 'cancelled'
export type ConditionReportKind = 'entry' | 'exit'
export type KeyAction = 'handed_over' | 'returned'

export interface MoveEvent {
  id: string
  lease_id: string
  direction: MoveDirection
  status: MoveStatus
  scheduled_at?: string
  started_at?: string
  completed_at?: string
  assignee_id?: string
  notes: string
  /** Display-only, populated on the queue list via a join. */
  renter_name?: string
  renter_salutation?: string
  property_title?: string
  created_at: string
  updated_at: string
}

export interface ConditionItem {
  id?: string
  area: string
  item: string
  condition: string
  notes: string
  photo_file_ids?: string[]
}

export type SignatureRole = 'renter' | 'agency'
export type SignatureMethod = 'typed' | 'drawn' | 'uploaded_pdf' | 'esign'

export interface ConditionSignature {
  id: string
  role: SignatureRole
  method: SignatureMethod
  signatory_name: string
  signed_by?: string
  signature_file_id?: string
  signed_at?: string
}

export interface ConditionReport {
  id: string
  move_event_id: string
  kind: ConditionReportKind
  signed_by?: string
  signed_at?: string
  acceptance?: Record<string, unknown>
  items: ConditionItem[]
  signatures: ConditionSignature[]
}

export interface SignConditionReportRequest {
  kind: ConditionReportKind
  role: SignatureRole
  method?: SignatureMethod
  signatory_name?: string
  signature_file_id?: string
}

export interface MeterReading {
  id: string
  utility: string
  value: number
  unit: string
  read_at?: string
  photo_file_id?: string
}

export interface KeyCustody {
  id: string
  label: string
  count: number
  holder_id?: string
  action: KeyAction
  occurred_at?: string
}

export interface MoveEventDetail extends MoveEvent {
  condition_reports: ConditionReport[]
  meter_readings: MeterReading[]
  key_custody: KeyCustody[]
}

export interface MoveEventSummary {
  scheduled_move_ins: number
  scheduled_move_outs: number
  in_progress: number
  completed_recent: number
  overdue: number
}

export interface ListMoveEventsResponse {
  items: MoveEvent[]
  total: number
  page: number
  page_size: number
}

export interface CreateMoveEventRequest {
  lease_id: string
  direction: MoveDirection
  scheduled_at?: string
  assignee_id?: string
  notes?: string
}

export interface SaveConditionReportRequest {
  kind: ConditionReportKind
  signed_by?: string
  /** true → sign as the current user (server-side). */
  sign?: boolean
  acceptance?: Record<string, unknown>
  items: ConditionItem[]
}

export interface MeterReadingRequest {
  utility: string
  value: number
  unit?: string
  read_at?: string
  photo_file_id?: string
}

export interface KeyCustodyRequest {
  label: string
  count: number
  holder_id?: string
  action: KeyAction
  occurred_at?: string
}

// ── Configurable inspection template ──────────────────────────────────────────
// Server-resolved checklist for the condition report (rooms → items), condition
// scale, and meters. Values are stable CODES the UI localizes (moveEvents.areas.*
// / items.* / conditions.* / utilities.*), falling back to the optional label.

export interface InspectionConditionOption {
  code: string
  label?: string
}

export interface InspectionMeter {
  code: string
  unit?: string
  label?: string
}

export interface InspectionItem {
  key: string
  label?: string
}

export interface InspectionRoom {
  key: string
  label?: string
  items: InspectionItem[]
}

export interface MoveInspectionTemplate {
  furnished: boolean
  condition_scale: InspectionConditionOption[]
  meters: InspectionMeter[]
  rooms: InspectionRoom[]
}

/** Editor payload: the resolved template, the raw L2 override, and the L0 default. */
export interface InspectionTemplateEditor {
  effective: MoveInspectionTemplate
  override: MoveInspectionTemplate
  default: MoveInspectionTemplate
  has_override: boolean
}

/** Money as returned by the deposit settlement calc (minor units). */
export interface Money {
  amount: number
  currency: string
}

/** Subset of the lease settlement calculation surfaced in the move-out drawer. */
export interface DepositSettlement {
  security_deposit_held: Money
  deductions_total: Money
  net_balance: Money
  finalized: boolean
}

// ── Move-out final settlement (solde de tout compte) ──────────────────────────
export type SettlementSection = 'unpaid_rent' | 'charges' | 'utility_bills' | 'restoration_works' | 'other'
export type SettlementStatus = 'draft' | 'shared' | 'finalized'
export type SettlementDirection = 'refund_to_renter' | 'owed_by_renter' | 'zero'

export interface SettlementLine {
  id?: string
  section: SettlementSection
  label: string
  amount: Money
  source?: 'auto' | 'manual'
  bareme_ref?: string
  evidence_file_id?: string
  work_order_id?: string
}

export interface LeaseSettlement {
  id: string
  lease_id: string
  move_event_id?: string
  renter_id: string
  property_id: string
  security_deposit: Money
  /** Who holds the deposit (from the lease). */
  deposit_custody?: string
  lines: SettlementLine[]
  resources_total: Money
  expenses_total: Money
  solde: Money
  direction: SettlementDirection
  status: SettlementStatus
  refund_deadline?: string
  exit_inspection_ref?: string
  notes?: string
  persisted: boolean
}

export interface SaveSettlementRequest {
  refund_deadline?: string
  exit_inspection_ref?: string
  notes?: string
  lines: SettlementLine[]
}

/** A standard charge (barème item) used to pre-fill a restoration line. */
export interface ChargeScheduleItem {
  code: string
  label: string
  default_amount: Money
}

/** Barème editor payload: resolved effective schedule + the tenant's L2 override. */
export interface ChargeScheduleEditor {
  effective: ChargeScheduleItem[]
  override: ChargeScheduleItem[]
}
