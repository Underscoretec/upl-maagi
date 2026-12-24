import { api, ApiError, isApiError } from '@/lib/api'
import { neutralizeCsvColumns, parseCsv } from '@/lib/csv'
import { readBlobText } from '@/lib/download'

/** GET /leases/export returns at most this many leases (lease_handler_crud.go). */
export const LEASE_EXPORT_LIMIT = 10000

/** Columns people typed: made safe to open in a spreadsheet. */
const TEXT_COLUMNS = [
  'lease_number',
  'renter_code',
  'renter_name',
  'renter_email',
  'renter_phone',
  'property_code',
  'property_name',
  'property_address',
  'unit_number',
  'owner_code',
  'owner_name',
  'owner_email',
  'legacy_lease_id',
  'legacy_lease_number',
  'legacy_renter_id',
  'legacy_property_id',
  'legacy_unit_id',
  'legacy_owner_id',
]

export interface LeaseExportOptions {
  /** The list's status filter; wins over activeOnly. */
  status?: string
  activeOnly: boolean
  includeRenter: boolean
  includeProperty: boolean
  includeOwner: boolean
  /** Needs tenant:bulk_import. */
  includeLegacyIds: boolean
}

export async function exportLeasesCsv(options: LeaseExportOptions) {
  const blob = await api.blob('/leases/export', {
    query: {
      status: options.status,
      active_only: !options.status && options.activeOnly ? 'true' : undefined,
      include_renter: String(options.includeRenter),
      include_property: String(options.includeProperty),
      include_owner: String(options.includeOwner),
      include_legacy_ids: options.includeLegacyIds ? 'true' : undefined,
    },
  })
  const invalid = () => new ApiError(502, 'export_invalid', 'The answer is not a CSV file')
  if (blob.type && !/csv|text\/plain/i.test(blob.type)) throw invalid()
  const text = await readBlobText(blob)
  if (!(text.split('\n', 1)[0] ?? '').includes('lease_number')) throw invalid()
  const rows = parseCsv(text).length - 1
  return {
    // The mark at the start makes Excel read the accents.
    file: new Blob(['\uFEFF', neutralizeCsvColumns(text, TEXT_COLUMNS)], {
      type: 'text/csv;charset=utf-8',
    }),
    rows,
    truncated: rows >= LEASE_EXPORT_LIMIT,
  }
}

export function leaseExportErrorKey(error: unknown): string {
  const E = 'leases.export.errors'
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
