/** Every status an invoice can have (financial domain, InvoiceStatus). */
export const INVOICE_STATUSES = [
  'draft',
  'sent',
  'viewed',
  'partial',
  'paid',
  'overdue',
  'cancelled',
  'refunded',
  'disputed',
] as const
export type InvoiceStatus = (typeof INVOICE_STATUSES)[number]

/** How an invoice is marked paid by hand (old app: the same list). */
export const PAYMENT_METHODS = [
  'bank_transfer',
  'cash',
  'check',
  'mobile_money',
  'card',
  'other',
] as const
export type PaymentMethod = (typeof PAYMENT_METHODS)[number]

export interface InvoiceItem {
  id: string
  description: string
  quantity: number
  /** Minor units, as every amount here. */
  unit_price: number
  total_price: number
  tax_rate: number
  tax_amount: number
}

/** One payment applied to the invoice. Only the detail carries them. */
export interface InvoiceAllocation {
  id: string
  payment_id: string
  amount: number
  currency: string
  applied_at: string
  method?: string
  receipt_ref?: string
}

/** GET /invoices and GET /invoices/:id (dto.InvoiceResponse). */
export interface Invoice {
  id: string
  invoice_number: string
  client_id: string
  client_name: string
  client_salutation?: string
  client_email?: string
  title: string
  description?: string
  status: string
  currency: string
  subtotal_amount: number
  tax_amount: number
  total_amount: number
  paid_amount?: number
  outstanding_amount?: number
  tax_rate: number
  /** False where invoices carry no tax (Côte d'Ivoire): no tax line then. */
  show_tax_line?: boolean
  items: InvoiceItem[]
  issue_date: string
  due_date: string
  sent_date?: string
  paid_date?: string
  notes?: string
  terms?: string
  metadata?: Record<string, unknown>
  allocations?: InvoiceAllocation[]
}

export interface InvoicesPage {
  items: Invoice[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

/** What GET /invoices filters on (status, days issued, a search on renter or number). */
export interface InvoiceFilters {
  status: string
  from: string
  to: string
  search: string
  page: number
  pageSize: number
}

/** Rent notice or invoice: what the agency calls the periodic renter document. */
export type DocumentCulture = 'notice_first' | 'invoice_first'

/** The rent notice (avis d'échéance) issued for an invoice's period (GET /rent-notices). */
export interface RentNotice {
  id: string
  statement_number: string
  lease_id: string
  client_id: string
  client_name?: string
  period_start: string
  period_end: string
  current_charge: number
  arrears_total: number
  total_due: number
  currency: string
  invoice_id: string | null
  document_id: string | null
  has_pdf: boolean
  /** "rendering" while a new PDF is being prepared (the earlier one still opens). */
  pdf_status?: 'rendering'
  /** The renter has an email the notice can be sent to. */
  can_send?: boolean
  recipient_email?: string
}

/** One render of a document (GET /documents/:id/revisions), newest first. */
export interface DocumentRevision {
  revision: number
  status: 'rendering' | 'ready' | 'failed'
  reason: string
  template_version?: number
  failure_code?: string
  created_at: string
  updated_at: string
}

export interface SendInvoicePayload {
  recipient_email: string
  message?: string
}

export interface MarkPaidPayload {
  payment_method: PaymentMethod
  payment_reference?: string
}
