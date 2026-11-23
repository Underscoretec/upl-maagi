/**
 * CSV Import Types for Agency Onboarding Flow
 * Phase 2 - Data Migration & Bulk Import
 *
 * Ported verbatim from the maagi-ui PoC.
 */

export interface ValidationError {
  field: string
  message: string
  code: string
  value?: unknown
}

export interface ImportTemplate {
  id: string
  name: string
  type: 'owners' | 'properties' | 'properties_with_units' | 'prospects' | 'leases' | 'renters' | 'lease_onboarding' | 'tax_records' | 'legacy_combo' | 'documents' | 'renter_payments' | 'owner_disbursements' | 'expenses'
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
  status: 'pending' | 'validating' | 'processing' | 'completed' | 'failed' | 'cancelled'
  validationErrors: ValidationError[]
  processingErrors: ImportError[]
  startedAt?: string
  completedAt?: string
  createdAt: string
  estimatedCompletionTime?: string
  metadata?: Record<string, unknown>
}

export interface ImportError {
  row: number
  field?: string
  message: string
  code: string
  value?: unknown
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
  preview?: unknown[]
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
  warnings: ImportWarning[]
  successfulRecords?: unknown[]
  downloadUrl?: string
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

export const IMPORT_TYPES: ImportType[] = ['owners', 'properties', 'properties_with_units', 'renters', 'leases', 'lease_onboarding', 'tax_records', 'legacy_combo', 'renter_payments', 'owner_disbursements', 'expenses', 'documents']

export const IMPORT_STATUS_LABELS: Record<ImportStatus, string> = {
  pending: 'Pending',
  validating: 'Validating',
  processing: 'Processing',
  completed: 'Completed',
  failed: 'Failed',
  cancelled: 'Cancelled',
}
