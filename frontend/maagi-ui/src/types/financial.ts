export interface Invoice {
  id: string
  invoiceNumber: string
  propertyId: string
  propertyName?: string
  propertyAddress?: string
  tenantId?: string
  tenantName?: string
  tenantEmail?: string
  leaseId?: string
  type: InvoiceType
  status: InvoiceStatus
  issueDate: string
  dueDate: string
  paidDate?: string
  amount: number
  taxAmount?: number
  totalAmount: number
  currency: string
  description?: string
  lineItems: InvoiceLineItem[]
  payments: InvoicePayment[]
  discounts?: InvoiceDiscount[]
  lateFees?: LateFee[]
  notes?: string
  attachments?: InvoiceAttachment[]
  recurringSchedule?: RecurringSchedule
  remindersSent: number
  lastReminderDate?: string
  createdBy: string
  createdAt: string
  updatedAt: string
}

export type InvoiceType = 
  | 'rent'
  | 'utilities'
  | 'maintenance'
  | 'late_fee'
  | 'security_deposit'
  | 'pet_fee'
  | 'parking'
  | 'amenities'
  | 'other'

export type InvoiceStatus = 
  | 'draft'
  | 'pending'
  | 'sent'
  | 'viewed'
  | 'partial_paid'
  | 'paid'
  | 'overdue'
  | 'cancelled'
  | 'refunded'

export interface InvoiceLineItem {
  id: string
  description: string
  quantity: number
  unitPrice: number
  totalPrice: number
  taxRate?: number
  taxAmount?: number
  category?: string
  propertyId?: string
  leaseId?: string
  maintenanceRequestId?: string
}

export interface InvoicePayment {
  id: string
  invoiceId: string
  amount: number
  paymentDate: string
  paymentMethod: PaymentMethod
  transactionId?: string
  reference?: string
  status: PaymentStatus
  processingFee?: number
  notes?: string
  createdBy: string
}

export type PaymentMethod = 
  | 'bank_transfer'
  | 'credit_card'
  | 'debit_card'
  | 'check'
  | 'cash'
  | 'online_payment'
  | 'mobile_payment'
  | 'cryptocurrency'

export type PaymentStatus = 
  | 'pending'
  | 'processing'
  | 'completed'
  | 'failed'
  | 'refunded'
  | 'cancelled'

export interface InvoiceDiscount {
  id: string
  type: 'percentage' | 'fixed'
  value: number
  amount: number
  description: string
  code?: string
}

export interface LateFee {
  id: string
  amount: number
  daysOverdue: number
  appliedDate: string
  description: string
}

export interface InvoiceAttachment {
  id: string
  filename: string
  url: string
  size: number
  mimeType: string
  uploadedAt: string
  uploadedBy: string
}

export interface RecurringSchedule {
  frequency: 'weekly' | 'monthly' | 'quarterly' | 'annually'
  interval: number
  startDate: string
  endDate?: string
  nextDueDate: string
  totalOccurrences?: number
  currentOccurrence: number
}

export interface CreateInvoiceRequest {
  propertyId: string
  tenantId?: string
  leaseId?: string
  type: InvoiceType
  issueDate: string
  dueDate: string
  amount: number
  taxAmount?: number
  currency: string
  description?: string
  lineItems: Omit<InvoiceLineItem, 'id'>[]
  discounts?: Omit<InvoiceDiscount, 'id'>[]
  notes?: string
  recurringSchedule?: Omit<RecurringSchedule, 'currentOccurrence' | 'nextDueDate'>
  sendImmediately?: boolean
}

export interface UpdateInvoiceRequest {
  type?: InvoiceType
  status?: InvoiceStatus
  dueDate?: string
  amount?: number
  taxAmount?: number
  description?: string
  lineItems?: Omit<InvoiceLineItem, 'id'>[]
  discounts?: Omit<InvoiceDiscount, 'id'>[]
  notes?: string
  recurringSchedule?: Omit<RecurringSchedule, 'currentOccurrence' | 'nextDueDate'>
}

export interface InvoiceFilters {
  propertyId?: string
  tenantId?: string
  leaseId?: string
  type?: InvoiceType | InvoiceType[]
  status?: InvoiceStatus | InvoiceStatus[]
  issueDateFrom?: string
  issueDateTo?: string
  dueDateFrom?: string
  dueDateTo?: string
  amountMin?: number
  amountMax?: number
  isOverdue?: boolean
  isPaid?: boolean
  search?: string
  page?: number
  limit?: number
  sortBy?: 'issueDate' | 'dueDate' | 'amount' | 'status' | 'tenantName'
  sortOrder?: 'asc' | 'desc'
}

export interface InvoiceStatistics {
  total: number
  totalAmount: number
  paidAmount: number
  outstandingAmount: number
  overdueAmount: number
  byStatus: Record<InvoiceStatus, { count: number; amount: number }>
  byType: Record<InvoiceType, { count: number; amount: number }>
  averagePaymentTime: number
  collectionRate: number
  monthlyRevenue: number
  projectedRevenue: number
}

export interface PaymentRequest {
  invoiceId: string
  amount: number
  paymentMethod: PaymentMethod
  transactionId?: string
  reference?: string
  notes?: string
}

export interface BulkInvoiceAction {
  invoiceIds: string[]
  action: 'send' | 'mark_paid' | 'cancel' | 'send_reminder'
  paymentDetails?: Omit<PaymentRequest, 'invoiceId'>
}

// Property Tax Types
export interface PropertyTax {
  id: string
  propertyId: string
  propertyName?: string
  propertyAddress?: string
  taxYear: number
  assessedValue: number
  taxableValue: number
  exemptions: TaxExemption[]
  taxRate: number
  annualTaxAmount: number
  installments: TaxInstallment[]
  notices: TaxNotice[]
  appeals?: TaxAppeal[]
  paymentHistory: TaxPaymentHistory[]
  status: PropertyTaxStatus
  jurisdiction: string
  assessor: string
  dueDate: string
  penaltyRate?: number
  interestRate?: number
  createdAt: string
  updatedAt: string
}

export type PropertyTaxStatus = 
  | 'current'
  | 'delinquent'
  | 'partial_paid'
  | 'paid'
  | 'in_appeal'
  | 'exempted'

export interface TaxExemption {
  id: string
  type: 'homestead' | 'senior' | 'veteran' | 'disability' | 'agricultural' | 'other'
  description: string
  exemptionAmount: number
  percentage?: number
  startDate: string
  endDate?: string
  documents: string[]
}

export interface TaxInstallment {
  id: string
  installmentNumber: number
  dueDate: string
  amount: number
  paidAmount?: number
  paidDate?: string
  penaltyAmount?: number
  interestAmount?: number
  status: 'pending' | 'paid' | 'overdue' | 'partial'
}

export interface TaxNotice {
  id: string
  type: 'assessment' | 'bill' | 'delinquent' | 'lien' | 'sale'
  noticeNumber: string
  issueDate: string
  dueDate?: string
  amount?: number
  description: string
  documentUrl?: string
  status: 'active' | 'resolved' | 'appealed'
}

export interface TaxAppeal {
  id: string
  appealDate: string
  reason: string
  requestedValue: number
  currentValue: number
  status: 'submitted' | 'pending' | 'approved' | 'denied'
  hearingDate?: string
  decision?: string
  decisionDate?: string
  documents: string[]
}

export interface TaxPaymentHistory {
  id: string
  paymentDate: string
  amount: number
  installmentIds: string[]
  paymentMethod: PaymentMethod
  transactionReference: string
  receiptUrl?: string
}

export interface CreatePropertyTaxRequest {
  propertyId: string
  taxYear: number
  assessedValue: number
  taxableValue: number
  exemptions?: Omit<TaxExemption, 'id'>[]
  taxRate: number
  jurisdiction: string
  assessor: string
  dueDate: string
  installments?: Omit<TaxInstallment, 'id'>[]
}

export interface UpdatePropertyTaxRequest {
  assessedValue?: number
  taxableValue?: number
  exemptions?: Omit<TaxExemption, 'id'>[]
  taxRate?: number
  status?: PropertyTaxStatus
  dueDate?: string
}

export interface PropertyTaxFilters {
  propertyId?: string
  taxYear?: number
  taxYearFrom?: number
  taxYearTo?: number
  status?: PropertyTaxStatus | PropertyTaxStatus[]
  jurisdiction?: string
  isOverdue?: boolean
  hasExemptions?: boolean
  search?: string
  page?: number
  limit?: number
  sortBy?: 'taxYear' | 'assessedValue' | 'annualTaxAmount' | 'dueDate'
  sortOrder?: 'asc' | 'desc'
}

export interface PropertyTaxStatistics {
  totalProperties: number
  totalAssessedValue: number
  totalTaxableValue: number
  totalTaxAmount: number
  paidAmount: number
  outstandingAmount: number
  byStatus: Record<PropertyTaxStatus, { count: number; amount: number }>
  byJurisdiction: Record<string, { count: number; amount: number }>
  averageTaxRate: number
  totalExemptions: number
  exemptionValue: number
}

// Revenue and Expense Types
export interface Revenue {
  id: string
  propertyId: string
  propertyName?: string
  source: RevenueSource
  category: RevenueCategory
  amount: number
  currency: string
  date: string
  description: string
  invoiceId?: string
  leaseId?: string
  tenantId?: string
  tenantName?: string
  paymentMethod?: PaymentMethod
  transactionId?: string
  taxable: boolean
  taxAmount?: number
  isRecurring: boolean
  recurringSchedule?: RecurringSchedule
  tags?: string[]
  notes?: string
  attachments?: string[]
  createdBy: string
  createdAt: string
  updatedAt: string
}

export type RevenueSource = 
  | 'rent'
  | 'deposit'
  | 'late_fee'
  | 'parking'
  | 'utilities'
  | 'amenities'
  | 'application_fee'
  | 'pet_fee'
  | 'maintenance_reimbursement'
  | 'other'

export type RevenueCategory = 
  | 'rental_income'
  | 'fees'
  | 'deposits'
  | 'reimbursements'
  | 'other_income'

export interface Expense {
  id: string
  propertyId: string
  propertyName?: string
  category: ExpenseCategory
  subcategory?: string
  amount: number
  currency: string
  date: string
  description: string
  vendor?: string
  invoiceNumber?: string
  maintenanceRequestId?: string
  workOrderId?: string
  paymentMethod?: PaymentMethod
  transactionId?: string
  taxDeductible: boolean
  taxAmount?: number
  isRecurring: boolean
  recurringSchedule?: RecurringSchedule
  tags?: string[]
  notes?: string
  receipts?: ExpenseReceipt[]
  approvedBy?: string
  approvedDate?: string
  createdBy: string
  createdAt: string
  updatedAt: string
}

export type ExpenseCategory = 
  | 'maintenance'
  | 'repairs'
  | 'utilities'
  | 'insurance'
  | 'property_tax'
  | 'management_fees'
  | 'marketing'
  | 'legal'
  | 'accounting'
  | 'supplies'
  | 'landscaping'
  | 'cleaning'
  | 'security'
  | 'improvements'
  | 'financing'
  | 'other'

export interface ExpenseReceipt {
  id: string
  filename: string
  url: string
  size: number
  mimeType: string
  uploadedAt: string
  uploadedBy: string
}

export interface CreateRevenueRequest {
  propertyId: string
  source: RevenueSource
  category: RevenueCategory
  amount: number
  currency: string
  date: string
  description: string
  invoiceId?: string
  leaseId?: string
  tenantId?: string
  paymentMethod?: PaymentMethod
  transactionId?: string
  taxable?: boolean
  taxAmount?: number
  isRecurring?: boolean
  recurringSchedule?: Omit<RecurringSchedule, 'currentOccurrence' | 'nextDueDate'>
  tags?: string[]
  notes?: string
}

export interface CreateExpenseRequest {
  propertyId: string
  category: ExpenseCategory
  subcategory?: string
  amount: number
  currency: string
  date: string
  description: string
  vendor?: string
  invoiceNumber?: string
  maintenanceRequestId?: string
  workOrderId?: string
  paymentMethod?: PaymentMethod
  transactionId?: string
  taxDeductible?: boolean
  taxAmount?: number
  isRecurring?: boolean
  recurringSchedule?: Omit<RecurringSchedule, 'currentOccurrence' | 'nextDueDate'>
  tags?: string[]
  notes?: string
  receipts?: File[]
}

export interface FinancialFilters {
  propertyId?: string
  tenantId?: string
  category?: string | string[]
  dateFrom?: string
  dateTo?: string
  amountMin?: number
  amountMax?: number
  isRecurring?: boolean
  search?: string
  page?: number
  limit?: number
  sortBy?: 'date' | 'amount' | 'category' | 'description'
  sortOrder?: 'asc' | 'desc'
}

export interface FinancialReport {
  period: 'week' | 'month' | 'quarter' | 'year'
  startDate: string
  endDate: string
  totalRevenue: number
  totalExpenses: number
  netIncome: number
  profitMargin: number
  revenueBySource: Record<RevenueSource, number>
  expensesByCategory: Record<ExpenseCategory, number>
  monthlyTrends: Array<{
    month: string
    revenue: number
    expenses: number
    netIncome: number
  }>
  topExpenseCategories: Array<{
    category: ExpenseCategory
    amount: number
    percentage: number
  }>
  cashFlow: Array<{
    date: string
    inflow: number
    outflow: number
    balance: number
  }>
}