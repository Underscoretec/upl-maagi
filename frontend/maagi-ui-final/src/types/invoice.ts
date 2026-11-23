export interface RentalInvoice {
  id: string
  invoice_number: string
  lease_id?: string
  property_id: string
  property_code?: string
  property_title?: string
  renter_id: string
  renter_name: string
  renter_email?: string
  renter_phone?: string
  owner_id: string
  owner_name: string
  owner_email?: string
  invoice_date: string
  due_date: string
  status: 'draft' | 'generated' | 'sent' | 'viewed' | 'unpaid' | 'paid' | 'overdue' | 'cancelled'
  invoice_type: 'rent' | 'deposit' | 'maintenance' | 'penalty' | 'other'
  is_first_payment: boolean
  payment_terms: PaymentTerms
  line_items: InvoiceLineItem[]
  subtotal: number
  tax_amount: number
  total_amount: number
  currency: string
  amount_paid: number
  amount_due: number
  payment_history: PaymentRecord[]
  country_code: string
  template_id?: string
  notes?: string
  generated_by: string
  generated_at: string
  sent_at?: string
  paid_at?: string
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface PaymentTerms {
  country_code: string
  country_name: string
  advance_months: number // e.g., 2 for Côte d'Ivoire first payment
  security_deposit_months: number // e.g., 1 or 2 months
  subsequent_months: number // Usually 1 for regular monthly payment
  grace_period_days: number
  late_fee_percent?: number
  late_fee_fixed?: number
}

export interface InvoiceLineItem {
  description: string
  quantity: number
  unit_price: number
  total: number
  line_type: 'rent' | 'deposit' | 'security' | 'utilities' | 'maintenance' | 'penalty' | 'other'
  period_start?: string
  period_end?: string
  month?: string
}

export interface InvoiceTemplate {
  id: string
  name: string
  description: string
  country_code: string
  country_name: string
  template_type: 'standard' | 'first_payment' | 'regular_monthly' | 'custom'
  default_line_items: TemplateLineItem[]
  payment_terms: PaymentTerms
  is_active: boolean
  created_by: string
  created_at: string
  updated_at: string
}

export interface TemplateLineItem {
  description: string
  quantity: number
  unit_price: number
  line_type: 'rent' | 'deposit' | 'security' | 'utilities' | 'maintenance' | 'penalty' | 'other'
  is_required: boolean
  calculation_rule?: 'fixed' | 'monthly_rent' | 'percentage'
  calculation_value?: number // For percentage rules
}

export interface PaymentRecord {
  id: string
  invoice_id: string
  payment_date: string
  amount: number
  currency: string
  payment_method: 'cash' | 'bank_transfer' | 'mobile_money' | 'check' | 'card' | 'other'
  reference_number?: string
  notes?: string
  received_by: string
  status: 'pending' | 'confirmed' | 'reversed'
  created_at: string
}

export interface CreateInvoiceInput {
  property_id: string
  renter_id: string
  owner_id: string
  invoice_date: string
  due_date: string
  invoice_type: 'rent' | 'deposit' | 'maintenance' | 'penalty' | 'other'
  is_first_payment: boolean
  country_code: string
  template_id?: string
  line_items: Omit<InvoiceLineItem, 'total'>[]
  payment_terms: PaymentTerms
  notes?: string
  metadata?: Record<string, unknown>
}

export interface UpdateInvoiceInput extends Partial<CreateInvoiceInput> {
  id: string
  status?: 'draft' | 'generated' | 'sent' | 'viewed' | 'unpaid' | 'paid' | 'overdue' | 'cancelled'
}

export interface InvoiceFilters {
  property_id?: string
  renter_id?: string
  lease_id?: string
  owner_id?: string
  status?: 'draft' | 'generated' | 'sent' | 'viewed' | 'unpaid' | 'paid' | 'overdue' | 'cancelled'
  country_code?: string
  start_date?: string
  end_date?: string
  is_first_payment?: boolean
  page?: number
  page_size?: number
}

export interface InvoiceListResponse {
  success: boolean
  message?: string
  data: {
    invoices: RentalInvoice[]
    total: number
    page: number
    page_size: number
  }
}

export interface InvoiceSummary {
  total_invoiced: number
  total_paid: number
  total_outstanding: number
  currency: string
  by_status: Record<string, number>
  by_month: Array<{
    month: string
    invoiced: number
    paid: number
  }>
}

// Financial API (client-based invoices) types
export interface FinancialInvoiceItem {
  description: string
  quantity: number
  unit_price: number
  tax_rate?: number
}

export interface CreateClientInvoiceRequest {
  client_id: string
  client_name: string
  client_email?: string
  title: string
  description?: string
  due_date: string
  currency: 'XOF' | 'EUR' | 'USD'
  tax_rate?: number
  items: FinancialInvoiceItem[]
  notes?: string
  terms?: string
  payment_methods?: Array<'orange_money' | 'wave' | 'bank_transfer' | 'cash' | 'card'>
  metadata?: Record<string, unknown>
}

export interface UpdateInvoiceStatusRequest {
  status: 'draft' | 'sent' | 'viewed' | 'unpaid' | 'paid' | 'overdue' | 'cancelled'
  notes?: string
}

export interface InitiatePaymentRequest {
  // Backend expects amount as a number (int64), not an object
  amount: number
  currency?: 'XOF' | 'EUR' | 'USD'
  payment_method: 'orange_money' | 'wave' | 'bank_transfer' | 'cash' | 'card'
  payment_type: string
  provider: string
  payer: {
    name: string
    email: string
    phone: string
  }
  payer_id?: string
  payee_id?: string
  invoice_id?: string
  description?: string
  metadata?: Record<string, unknown>
}

// Country-specific payment rules
export const COUNTRY_PAYMENT_RULES: Record<string, PaymentTerms> = {
  CI: {
    // Côte d'Ivoire
    country_code: 'CI',
    country_name: "Côte d'Ivoire",
    advance_months: 2, // First payment: 2 months + current month = 3 months total
    security_deposit_months: 1,
    subsequent_months: 1, // Regular monthly payments
    grace_period_days: 5,
    late_fee_percent: 5,
  },
  SN: {
    // Senegal
    country_code: 'SN',
    country_name: 'Senegal',
    advance_months: 1,
    security_deposit_months: 1,
    subsequent_months: 1,
    grace_period_days: 5,
    late_fee_percent: 5,
  },
  GH: {
    // Ghana
    country_code: 'GH',
    country_name: 'Ghana',
    advance_months: 1,
    security_deposit_months: 2,
    subsequent_months: 1,
    grace_period_days: 7,
    late_fee_percent: 5,
  },
}

// Helper to get payment rules by country
export const getPaymentTerms = (countryCode: string): PaymentTerms => {
  return (
    COUNTRY_PAYMENT_RULES[countryCode.toUpperCase()] || {
      country_code: countryCode.toUpperCase(),
      country_name: countryCode,
      advance_months: 1,
      security_deposit_months: 1,
      subsequent_months: 1,
      grace_period_days: 5,
      late_fee_percent: 5,
    }
  )
}

// Helper to calculate first payment amount
export const calculateFirstPayment = (
  monthlyRent: number,
  terms: PaymentTerms,
): {
  advancePayment: number // e.g., 2 months worth
  currentMonth: number // Current month's rent
  securityDeposit: number
  total: number
} => {
  const advancePayment = monthlyRent * terms.advance_months
  const currentMonth = monthlyRent
  const securityDeposit = monthlyRent * terms.security_deposit_months
  const total = advancePayment + currentMonth + securityDeposit

  return {
    advancePayment,
    currentMonth,
    securityDeposit,
    total,
  }
}

// Helper to calculate regular monthly payment
export const calculateRegularPayment = (monthlyRent: number, terms: PaymentTerms): number => {
  return monthlyRent * terms.subsequent_months
}
