/**
 * CSV Import Types for Agency Onboarding Flow
 * Phase 2 - Data Migration & Bulk Import
 */

import type { ValidationError } from './api'

export interface ImportTemplate {
  id: string
  name: string
  type: 'owners' | 'properties' | 'properties_with_units' | 'prospects' | 'leases' | 'renters' | 'lease_onboarding' | 'tax_records' | 'legacy_combo' | 'documents' | 'renter_payments' | 'owner_disbursements' | 'expenses' | 'invoices'
  description: string
  headers: string[]
  sampleData: string[][]
  exampleFileUrl?: string
  requiredFields: string[]
  optionalFields: string[]
  supportedFormats?: string[]
}

export interface ImportJob {
  id: string
  tenantId: string
  type: string
  fileName: string
  totalRecords: number
  processedRecords: number
  successfulRecords: number
  failedRecords: number
  // Records intentionally not created (e.g. duplicates / already-exists,
  // policy-resolved collisions). Kept distinct from failedRecords so
  // total === successful + failed + skipped reconciles for operators.
  skippedRecords: number
  status: 'pending' | 'validating' | 'processing' | 'completed' | 'failed' | 'cancelled'
  validationErrors: ValidationError[]
  processingErrors: ImportError[]
  // Per-row skips, populated by the detail view from the job report so the
  // ImportProgress skipped-details table can render them alongside errors.
  skippedRows?: ImportSkippedRow[]
  startedAt?: string
  completedAt?: string
  createdAt: string
  estimatedCompletionTime?: string
  metadata?: Record<string, any>
}

export interface ImportError {
  row: number
  field?: string
  message: string
  code: string
  value?: any
}

export interface ImportWarning {
  row: number
  field?: string
  message: string
  code: string
  severity: 'low' | 'medium' | 'high'
}

export interface ValidationResult {
  valid: boolean
  totalRecords: number
  validRecords: number
  invalidRecords: number
  errors: ImportError[]
  warnings: ImportWarning[]
  preview?: any[]
}

// A row the import intentionally SKIPPED (duplicate / policy-resolved collision
// / validate-only) rather than created or failed. Surfaced so operators can
// view/download skipped rows the same way they can failed ones.
export interface ImportSkippedRow {
  row: number
  identifier?: string
  reason: string
}

export interface ImportReport {
  jobId: string
  summary: {
    totalRecords: number
    successfulRecords: number
    failedRecords: number
    skippedRecords: number
    duration: string
  }
  errors: ImportError[]
  skipped: ImportSkippedRow[]
  warnings: ImportWarning[]
  successfulRecords?: any[]
  downloadUrl?: string
  // Populated only when the job was run with dry_run=true. The detail modal
  // surfaces this via ImportPreviewReport.vue and hides the standard import
  // progress section so the "X records imported successfully" copy doesn't
  // mislead operators into thinking real data was written.
  preview?: ImportPreviewReport
}

export interface StartImportPayload {
  file: File
  type: string
  options?: {
    skipDuplicates?: boolean
    updateExisting?: boolean
    validateOnly?: boolean
  }
}

export interface ImportProgress {
  jobId: string
  status: ImportJob['status']
  progress: number
  currentRecord: number
  totalRecords: number
  message?: string
}

export type ImportType = ImportTemplate['type']
export type ImportStatus = ImportJob['status']

export const IMPORT_TYPES: ImportType[] = ['owners', 'properties', 'properties_with_units', 'renters', 'leases', 'lease_onboarding', 'tax_records', 'legacy_combo', 'invoices', 'renter_payments', 'owner_disbursements', 'expenses', 'documents']

/**
 * Preview warning entry returned by the dry-run aggregator.
 * Keys match the backend snake_case JSON shape exactly.
 */
export interface ImportPreviewWarning {
  row: number
  type: string
  message: string
  /** Values for the translated message of `type`, when it has one. */
  params?: Record<string, string>
}

/**
 * Payment schedule aggregate produced during a dry-run.
 * Keys match the backend snake_case JSON shape exactly (§9.5 coupling mitigation).
 */
export interface ImportPreviewPaymentSchedule {
  total_payments: number
  total_amount: { amount: number; currency: string }
  earliest_due_date?: string // ISO 8601
  latest_due_date?: string   // ISO 8601
  suppressed_leases: number
}

/**
 * Preview report returned under the `preview` key of
 * GET /api/v1/imports/jobs/:id/report when the job was run with dryRun=true.
 *
 * ALL keys are snake_case to match the backend JSON output from Phase 2.
 * Do NOT camelCase these — the interface is the contract between Phase 2 and Phase 3.
 */
export interface ImportPreviewReport {
  dry_run: boolean
  total_rows: number
  valid_rows: number
  rejected_rows: number
  rejection_reasons?: Record<string, number>   // e.g. { "owner_email is required": 4 }
  would_create: Record<string, number>          // entity_type → count, e.g. { "owner": 115 }
  would_use_existing: Record<string, number>    // entity_type → count
  payment_schedule?: ImportPreviewPaymentSchedule
  warnings?: ImportPreviewWarning[]
}

export const IMPORT_STATUS_LABELS: Record<ImportStatus, string> = {
  pending: 'Pending',
  validating: 'Validating',
  processing: 'Processing',
  completed: 'Completed',
  failed: 'Failed',
  cancelled: 'Cancelled'
}
