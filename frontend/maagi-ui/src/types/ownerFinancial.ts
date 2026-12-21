/**
 * MAAGI Owner Financial Management Types
 * Phase 1: Financial Automation Core
 * 
 * This file contains all TypeScript interfaces and types for the owner financial system,
 * including payment scheduling, statements, commissions, and bank transfers.
 */

import type { Money } from './payments'

// ===== CORE FINANCIAL INTERFACES =====

/**
 * Commission calculation types
 */
export type CommissionType = 'PERCENTAGE' | 'FIXED'

export interface Commission {
  type: CommissionType
  rate: number // Percentage (0-100) or fixed amount
  amount?: Money // Calculated commission amount
  description?: string
}

/**
 * Payment schedule timing
 */
export type PaymentScheduleType = 'PAYMENT_11' | 'PAYMENT_20' // 11th and 20th of each month

export interface PaymentSchedule {
  id: string
  type: PaymentScheduleType
  scheduledDate: string // ISO date string
  status: PaymentScheduleStatus
  batchId?: string
  createdAt: string
  updatedAt: string
}

export type PaymentScheduleStatus = 'SCHEDULED' | 'PROCESSING' | 'COMPLETED' | 'FAILED' | 'CANCELLED'

// ===== OWNER PAYMENT SYSTEM =====

export interface OwnerPayment {
  id: string
  ownerId: string
  propertyId: string
  tenantId: string
  
  // Payment details
  rentAmount: Money
  commission: Commission
  netAmount: Money // rentAmount - commission - expenses
  
  // Period information
  month: number // 1-12
  year: number
  periodStart: string // ISO date
  periodEnd: string // ISO date
  
  // Payment processing
  status: OwnerPaymentStatus
  scheduledDate?: string
  processedDate?: string
  paymentMethod: PaymentMethod
  
  // Bank information
  bankAccount: BankAccountInfo
  transferReference?: string
  
  // Expenses and deductions
  expenses: PropertyExpense[]
  totalExpenses: Money
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
  notes?: string
}

export type OwnerPaymentStatus = 
  | 'PENDING'           // Payment calculated but not scheduled
  | 'SCHEDULED'         // Scheduled for next payment cycle
  | 'IN_PROGRESS'       // Being processed
  | 'COMPLETED'         // Successfully paid
  | 'FAILED'            // Payment failed
  | 'DISPUTED'          // Owner disputes the payment
  | 'CANCELLED'         // Payment cancelled

export type PaymentMethod = 
  | 'BANK_TRANSFER'
  | 'CHECK'
  | 'CASH'
  | 'MOBILE_MONEY'

// ===== BANK ACCOUNT MANAGEMENT =====

export interface BankAccountInfo {
  id: string
  ownerId: string
  
  // Bank details
  bankName: string
  accountNumber: string
  accountName: string
  branchCode?: string
  iban?: string
  bic?: string
  
  // Regional banking info
  ribNumber?: string // Relevé d'Identité Bancaire for French system
  accountType: BankAccountType
  currency: string
  
  // Status and validation
  status: BankAccountStatus
  isVerified: boolean
  verifiedAt?: string
  
  // Settings
  isDefault: boolean
  isActive: boolean
  
  // Metadata
  createdAt: string
  updatedAt: string
  lastUsed?: string
}

export type BankAccountType = 'CHECKING' | 'SAVINGS' | 'BUSINESS'
export type BankAccountStatus = 'ACTIVE' | 'INACTIVE' | 'VERIFICATION_REQUIRED' | 'BLOCKED'

// ===== MONTHLY STATEMENTS =====

export interface MonthlyStatement {
  id: string
  ownerId: string

  // Statement period
  month: number // 1-12
  year: number
  statementNumber: string // e.g., "2025-02-001"
  // Backend camelCase aliases for API responses:
  statement_number?: string
  owner_name?: string
  owner_salutation?: string | null
  period?: { start_date?: string; end_date?: string; month?: number; year?: number }
  statement_type?: string
  gross_rental_income?: Money
  net_amount?: Money
  document_path?: string

  // Financial summary
  totalRentCollected: Money
  totalCommission: Money
  totalExpenses: Money
  netAmount: Money

  // Detailed breakdown
  rentDetails: RentDetail[]
  expenseDetails: PropertyExpense[]
  commissionDetails: Commission[]

  // Statement status
  status: StatementStatus | string
  generatedAt: string
  sentAt?: string
  acknowledgedAt?: string

  // Document management
  pdfUrl?: string
  documentId?: string

  // Payment information
  paymentScheduleId?: string
  paymentProcessedAt?: string

  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string

  // Revision chain — Wave 4 (statement supersede)
  revision_number?: number
  supersedes_statement_id?: string | null
  superseded_by_statement_id?: string | null
  superseded_at?: string | null
  supersede_reason?: string
}

export type StatementStatus = 
  | 'DRAFT'
  | 'GENERATED' 
  | 'SENT'
  | 'ACKNOWLEDGED'
  | 'DISPUTED'

export interface RentDetail {
  id: string
  propertyId: string
  propertyAddress: string
  tenantId: string
  tenantName: string
  /** The renter's title code; none for a company. */
  tenantSalutation?: string

  // Rent information
  monthlyRent: Money
  amountCollected: Money
  collectionDate?: string
  paymentMethod: string
  
  // Late fees and penalties
  lateFees?: Money
  penalties?: Money
  
  // Status
  status: RentCollectionStatus
  daysLate?: number
  
  // Notes
  notes?: string
}

export type RentCollectionStatus = 
  | 'COLLECTED'
  | 'PARTIAL'
  | 'PENDING'
  | 'OVERDUE'
  | 'WAIVED'

// ===== PROPERTY EXPENSES =====

export interface PropertyExpense {
  id: string
  propertyId: string
  ownerId: string
  
  // Expense details
  category: ExpenseCategory
  subcategory?: string
  description: string
  amount: Money
  
  // Date and period
  expenseDate: string
  periodStart?: string
  periodEnd?: string
  
  // Vendor/Service provider
  vendorName?: string
  vendorId?: string
  invoiceNumber?: string
  
  // Approval workflow
  status: ExpenseStatus
  approvalRequired: boolean
  approvedBy?: string
  approvedAt?: string
  
  // Documentation
  receipts: DocumentReference[]
  notes?: string
  
  // Allocation
  isRecurring: boolean
  allocationMethod: ExpenseAllocationMethod
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
}

export type ExpenseCategory = 
  | 'MAINTENANCE'
  | 'REPAIRS'
  | 'MANAGEMENT_FEES'
  | 'LEGAL_FEES'
  | 'INSURANCE'
  | 'PROPERTY_TAXES'
  | 'UTILITIES'
  | 'SECURITY'
  | 'CLEANING'
  | 'ADVERTISING'
  | 'OTHER'

export type ExpenseStatus = 
  | 'PENDING_APPROVAL'
  | 'APPROVED'
  | 'REJECTED'
  | 'PAID'
  | 'DISPUTED'

export type ExpenseAllocationMethod = 
  | 'FULL_OWNER'        // Owner pays 100%
  | 'TENANT_PORTION'    // Split between owner and tenant
  | 'INSURANCE_COVERED' // Covered by insurance

export interface DocumentReference {
  id: string
  fileName: string
  fileUrl: string
  fileType: string
  fileSize: number
  uploadedAt: string
}

// ===== TRANSFER ORDER SYSTEM =====

export interface TransferOrder {
  id: string
  batchId: string
  
  // Order details
  orderNumber: string // Sequential number for bank
  scheduledDate: string
  executionDate?: string
  
  // Payments included
  payments: OwnerPayment[]
  totalAmount: Money
  paymentCount: number
  
  // Bank processing
  status: TransferOrderStatus
  bankReference?: string
  processingFee?: Money
  
  // Approval workflow
  preparedBy: string
  approvedBy?: string
  approvedAt?: string
  
  // Error handling
  failedPayments: string[] // Payment IDs that failed
  errorMessage?: string
  
  // Documentation
  transferOrderPdf?: string
  bankReceiptPdf?: string
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export type TransferOrderStatus = 
  | 'DRAFT'
  | 'PENDING_APPROVAL'
  | 'APPROVED'
  | 'SUBMITTED'
  | 'PROCESSING'
  | 'COMPLETED'
  | 'PARTIALLY_FAILED'
  | 'FAILED'
  | 'CANCELLED'

// ===== PAYMENT BATCH PROCESSING =====

export interface PaymentBatch {
  id: string
  
  // Batch information
  scheduleType: PaymentScheduleType
  batchDate: string
  cutoffDate: string // Rents collected by this date are included
  
  // Payments
  ownerPayments: OwnerPayment[]
  totalOwners: number
  totalAmount: Money
  
  // Processing status
  status: PaymentBatchStatus
  transferOrders: TransferOrder[]
  
  // Statistics
  successfulPayments: number
  failedPayments: number
  processingTime?: number // milliseconds
  
  // Metadata
  createdAt: string
  updatedAt: string
  processedAt?: string
  processedBy?: string
}

export type PaymentBatchStatus = 
  | 'CALCULATING'
  | 'READY'
  | 'PROCESSING'
  | 'COMPLETED'
  | 'FAILED'

// ===== API REQUEST/RESPONSE TYPES =====

export interface CreatePaymentBatchRequest {
  scheduleType: PaymentScheduleType
  cutoffDate: string
  includeOwnerIds?: string[]
  excludeOwnerIds?: string[]
  dryRun?: boolean // For preview/validation
  /** P7: when true, statements are automatically delivered to owners upon batch completion. Default false. */
  auto_deliver_statements?: boolean
}

export interface PaymentBatchResponse {
  batch: PaymentBatch
  summary: PaymentBatchSummary
  warnings?: string[]
  errors?: string[]
}

export interface PaymentBatchSummary {
  totalOwners: number
  totalProperties: number
  totalRentCollected: Money
  totalCommissions: Money
  totalExpenses: Money
  netPayouts: Money
  
  // Breakdown by status
  paymentsByStatus: Record<OwnerPaymentStatus, number>
  
  // Issues
  overdueRents: number
  missingBankAccounts: number
  expensesNeedingApproval: number
}

export interface GenerateStatementRequest {
  ownerId: string
  month: number
  year: number
  includeProperties?: string[]
  format?: 'PDF' | 'HTML' | 'JSON'
  /** P9: when false, drops active-lease properties with zero recovered rent. Default true. */
  include_empty?: boolean
}

export interface StatementGenerationResponse {
  statement: MonthlyStatement
  pdfUrl?: string
  htmlContent?: string
  metadata: StatementMetadata
}

export interface StatementMetadata {
  generationTime: number // milliseconds
  propertiesIncluded: number
  transactionsIncluded: number
  totalPages?: number
  fileSize?: number
}

// ===== COMMISSION CALCULATION TYPES =====

export interface CommissionCalculationRequest {
  ownerId: string
  propertyId: string
  rentAmount: Money
  commissionConfig?: CommissionConfig
}

export interface CommissionConfig {
  type: CommissionType
  rate: number
  minimumAmount?: Money
  maximumAmount?: Money
  
  // Tiered commission (percentage changes based on amount)
  tiers?: CommissionTier[]
  
  // Special rules
  firstMonthDiscount?: number
  loyaltyDiscount?: number
  volumeDiscount?: VolumeDiscount
}

export interface CommissionTier {
  threshold: Money
  rate: number
  description?: string
}

export interface VolumeDiscount {
  minimumMonthlyVolume: Money
  discountRate: number
  applicableFrom: string // ISO date
}

export interface CommissionCalculationResponse {
  commission: Commission
  calculation: CommissionCalculation
  appliedRules: string[]
}

export interface CommissionCalculation {
  baseAmount: Money
  baseRate: number
  calculatedAmount: Money
  
  // Adjustments
  discounts: CommissionDiscount[]
  minimumApplied?: boolean
  maximumApplied?: boolean
  
  finalAmount: Money
}

export interface CommissionDiscount {
  type: 'FIRST_MONTH' | 'LOYALTY' | 'VOLUME' | 'CUSTOM'
  description: string
  discountRate: number
  discountAmount: Money
}

// ===== DASHBOARD AND ANALYTICS TYPES =====

export interface FinancialDashboardData {
  period: {
    month: number
    year: number
  }
  
  // Key metrics
  totalRentCollected: Money
  totalCommissions: Money
  totalExpenses: Money
  netRevenue: Money
  
  // Collection performance
  collectionRate: number // percentage
  averageDaysToCollect: number
  overdueAmount: Money
  
  // Owner payments
  scheduledPayments: number
  completedPayments: number
  pendingPayments: number
  totalPayoutAmount: Money
  
  // Trends (compared to previous period)
  trends: FinancialTrends
  
  // Recent activity
  recentPayments: OwnerPayment[]
  recentStatements: MonthlyStatement[]
  upcomingSchedule: PaymentSchedule[]
}

export interface FinancialTrends {
  rentCollectionTrend: TrendData
  commissionTrend: TrendData
  expenseTrend: TrendData
  netRevenueTrend: TrendData
}

export interface TrendData {
  current: number
  previous: number
  percentageChange: number
  direction: 'up' | 'down' | 'stable'
}

// ===== ERROR HANDLING =====

export interface FinancialError {
  code: string
  message: string
  context?: Record<string, any>
}

export type FinancialErrorCode = 
  | 'INSUFFICIENT_BALANCE'
  | 'INVALID_BANK_ACCOUNT'
  | 'COMMISSION_CALCULATION_FAILED'
  | 'STATEMENT_GENERATION_FAILED'
  | 'PAYMENT_PROCESSING_FAILED'
  | 'VALIDATION_ERROR'
  | 'NETWORK_ERROR'

// ===== VALIDATION SCHEMAS =====

export interface ValidationResult {
  isValid: boolean
  errors: ValidationError[]
  warnings: ValidationWarning[]
}

export interface ValidationError {
  field: string
  code: string
  message: string
}

export interface ValidationWarning {
  field: string
  message: string
}

// ===== RENTAL INCOME TYPES =====

export interface RentalIncome {
  id: string
  statementId: string
  propertyId: string
  propertyAddress: string
  propertyReference?: string

  // Rent amounts
  monthlyRent: Money
  rentPeriod: string
  daysInPeriod: number
  rentReceived: Money
  paidDate?: string
  paymentReference?: string
  outstandingAmount?: Money

  // Tenant information
  tenantUserId?: string
  tenantName?: string
  renter_name?: string
  renter_salutation?: string | null

  // Commission
  commissionType: CommissionType
  commissionRate: number
  commissionAmount?: Money

  // Metadata
  notes?: string
  createdAt: string
  updatedAt: string
}

// ===== ADJUSTMENT TYPES =====

export interface Adjustment {
  id: string
  statementId: string

  // Adjustment details
  adjustmentType: string
  description: string
  amount: Money
  isCredit: boolean // true for credit, false for debit

  // Reference (optional link to another entity)
  referenceId?: string
  referenceType?: string

  // Approval workflow
  isApproved: boolean
  approvedBy?: string
  approvedAt?: string
  reason: string
  notes?: string

  // Metadata
  createdAt: string
  updatedAt: string
}

// ===== BALANCE TYPES =====

export interface OwnerBalance {
  ownerId: string
  tenantId: string

  // Balance components
  totalRentalIncome: Money
  totalExpenses: Money
  totalCommission: Money
  totalTaxWithheld: Money
  totalAdjustments: Money

  // Calculated balance
  currentBalance: Money

  // Pending amounts
  pendingIncome: Money
  pendingExpenses: Money

  // Last calculation
  calculatedAt: string
  periodCovered: {
    startDate: string
    endDate: string
  }
}

// ===== FINANCIAL SUMMARY TYPES =====

export interface FinancialSummary {
  ownerId: string
  period: {
    startDate: string
    endDate: string
    month?: number
    year?: number
  }

  // Income breakdown
  grossRentalIncome: Money
  rentCollectionRate: number // percentage
  averageRentPerProperty: Money

  // Expense breakdown
  totalExpenses: Money
  expensesByCategory: Record<ExpenseCategory, Money>
  averageExpensePerProperty: Money

  // Commission
  totalCommission: Money
  averageCommissionRate: number

  // Tax
  totalTaxWithheld: Money
  effectiveTaxRate: number

  // Net amounts
  netAmount: Money
  amountDue: Money

  // Property statistics
  totalProperties: number
  rentedProperties: number
  vacantProperties: number

  // Payment information
  lastPaymentDate?: string
  lastPaymentAmount?: Money
  nextPaymentDate?: string
  estimatedNextPayment?: Money

  // Trends (compared to previous period)
  incomeChange: TrendData
  expenseChange: TrendData
  netAmountChange: TrendData
}

// ===== PAYMENT CENTER KPI (P0a) =====

/** Money shape returned by the Payment Center KPI endpoint. */
export interface KPIMoney {
  amount: number
  currency: string
}

/**
 * Response shape for GET /api/v1/payments/center-kpi.
 * All amounts are in minor units of the tenant's ledger currency.
 */
export interface PaymentCenterKPIResponse {
  period_from: string
  period_to: string
  all_time: boolean
  total_rent_collected: KPIMoney
  total_commissions: KPIMoney
  total_expenses: KPIMoney
  net_revenue: KPIMoney
  collection_rate: number
  average_days_to_collect: number
  overdue_amount: KPIMoney
  has_data: boolean
  transaction_count: number
  /** Present only when has_data=false and the backend embedded an all-time fallback. */
  all_time_fallback?: PaymentCenterKPIResponse
}

// ===== FINANCIAL DASHBOARD KPI (P0b) =====

/**
 * Response shape for GET /api/v1/financial/dashboard-kpi.
 * Mirrors PaymentCenterKPIResponse (P0a) for the Aperçu Financier page.
 */
export interface FinancialDashboardKPIResponse {
  period_from: string
  period_to: string
  all_time: boolean
  total_rent_collected: KPIMoney
  total_commissions: KPIMoney
  /** Agency fee revenue (surcharges/fees), distinct from commission. B-collect-2. */
  total_fees: KPIMoney
  total_expenses: KPIMoney
  net_revenue: KPIMoney
  has_data: boolean
  transaction_count: number
  /** Present only when has_data=false and the backend embedded an all-time fallback. */
  all_time_fallback?: FinancialDashboardKPIResponse
}

// ===== BATCH PAYOUT UX (P6) =====

/**
 * A single planned row in a batch preview.
 * Shown in BatchPayoutPreview.vue before the operator confirms.
 */
export interface BatchPreviewRow {
  owner_id: string
  owner_name: string
  period: string
  amount: KPIMoney
  statement_period_covered: string
}

/**
 * Per-row state returned by GET /api/v1/payment-batches/{id}.
 */
export type BatchRowState = 'queued' | 'running' | 'succeeded' | 'failed'

export interface BatchRow {
  owner_id: string
  owner_name: string
  state: BatchRowState
  amount?: KPIMoney
  error_code?: string
}

/**
 * Response from GET /api/v1/payment-batches/{id}.
 */
export type BatchStatus = 'pending' | 'running' | 'completed' | 'failed'

export interface PaymentBatchDetail {
  id: string
  status: BatchStatus
  created_at: string
  total_rows: number
  succeeded_rows: number
  failed_rows: number
  rows: BatchRow[]
  // P7 fields
  auto_deliver_statements: boolean
  completed_at?: string
  payment_method?: string
  external_reference?: string
  statements_generated: number
  statements_delivered: number
}

/**
 * Response from PATCH /api/v1/payment-batches/{id} {"action":"complete"} (P7).
 */
export interface MarkBatchCompletedResponse {
  batch_id: string
  statements_generated: number
  statements_delivered: number
  statements_failed: number
}

/**
 * Response from PATCH /api/v1/payment-batches/{id} {"action":"retry_failed"}.
 */
export interface RetryFailedResponse {
  retried_count: number
  batch_id: string
}

// ===== EXPORT ALL TYPES =====
// Note: All types are already exported individually above