/**
 * Lease Export API.
 *
 * Backend: GET /api/v1/rental/leases/export (Serge — supports streaming CSV
 * via Content-Disposition: attachment). Query params:
 *   - active_only=true       → only currently-active leases
 *   - include_owner=true     → join owner columns into the CSV
 *   - include_legacy_ids=true → emit the legacy_lease_id column (requires
 *                              sysadmin / admin / agency_admin / agency_owner
 *                              / tenant_admin / staff_admin role)
 *
 * Used to seed the legacy-payments import wizard: agencies download this
 * CSV to get the canonical lease IDs, augment with payment rows, then
 * re-upload via the BulkImportWizard renter_payments path.
 */
import { apiClient } from './apiClient'

export interface LeaseExportOptions {
  activeOnly?: boolean
  includeOwner?: boolean
  includeLegacyIds?: boolean
}

/**
 * Triggers a CSV download. Returns the suggested filename if the backend
 * supplied one in `Content-Disposition`; otherwise a sensible default.
 */
export async function downloadLeasesCsv(options: LeaseExportOptions = {}): Promise<string> {
  const params = new URLSearchParams()
  if (options.activeOnly !== undefined) params.set('active_only', String(options.activeOnly))
  if (options.includeOwner !== undefined) params.set('include_owner', String(options.includeOwner))
  if (options.includeLegacyIds !== undefined)
    params.set('include_legacy_ids', String(options.includeLegacyIds))

  const response = await apiClient.get(`/rental/leases/export?${params.toString()}`, {
    responseType: 'blob',
    headers: { Accept: 'text/csv' },
  })

  // Pull the filename out of Content-Disposition when present (the backend
  // sends one). Fall back to a date-stamped default for older deployments.
  const disp = (response.headers?.['content-disposition'] || response.headers?.['Content-Disposition'] || '') as string
  let filename = `leases-${new Date().toISOString().slice(0, 10)}.csv`
  const match = /filename\*?=(?:UTF-8'')?["']?([^"';]+)["']?/i.exec(disp)
  if (match?.[1]) filename = decodeURIComponent(match[1])

  const blob = response.data as Blob
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)

  return filename
}

export const leaseExportApi = { downloadLeasesCsv }
