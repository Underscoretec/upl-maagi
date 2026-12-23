/** What can be imported from a CSV (import/domain/value_objects.go). */
export type ImportEntityType = 'properties' | 'prospects' | 'renters'

/** import/domain/import_job.go ImportJobStatus. */
export type ImportJobStatus = 'pending' | 'validating' | 'processing' | 'completed' | 'failed'

/** A row the import refused, and why. */
export interface ApiImportRowError {
  row: number
  column: string
  value: string
  message: string
  errors?: string[]
}

/** GET /imports/jobs/:id → data (import_handler_v2.go GetImportJob). */
export interface ApiImportJob {
  id: string
  type: string
  file_name: string
  status: ImportJobStatus | string
  total_records: number
  processed_records: number
  successful_records: number
  failed_records: number
  skipped_records: number
  progress_percent: number
  has_errors: boolean
  error_count: number
  validation_errors: ApiImportRowError[] | null
  error_details?: string[] | null
  created_at: string
  completed_at?: string | null
}
