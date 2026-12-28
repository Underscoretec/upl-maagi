import { api } from '@/lib/api'
import { ApiError, isApiError } from '@/lib/api/errors'
import type {
  DocumentCulture,
  DocumentRevision,
  Invoice,
  InvoiceFilters,
  InvoicesPage,
  MarkPaidPayload,
  RentNotice,
  SendInvoicePayload,
} from './types'

export const invoiceKeys = {
  all: ['invoices'] as const,
  list: (filters: InvoiceFilters) => ['invoices', 'list', filters] as const,
  detail: (id: string) => ['invoices', 'detail', id] as const,
  notice: (invoiceId: string) => ['invoices', 'notice', invoiceId] as const,
  revisions: (documentId: string) => ['invoices', 'revisions', documentId] as const,
  culture: ['invoices', 'culture'] as const,
}

const at = (id: string) => encodeURIComponent(id)

/** Go sends nil slices as null: an invoice always has its lists. */
function normalize(invoice: Invoice): Invoice {
  return { ...invoice, items: invoice.items ?? [], allocations: invoice.allocations ?? [] }
}

/**
 * One page of invoices (GET /invoices, financial:read): by status, the days
 * issued and a search on the renter or the number, as the old list.
 */
export async function listInvoices(
  filters: InvoiceFilters,
  signal?: AbortSignal,
): Promise<InvoicesPage> {
  const data = await api.get<Partial<InvoicesPage> | null>('/invoices', {
    query: {
      status: filters.status || undefined,
      from_date: filters.from || undefined,
      to_date: filters.to || undefined,
      q: filters.search.trim() || undefined,
      page: filters.page,
      page_size: filters.pageSize,
    },
    signal,
  })
  return {
    items: (data?.items ?? []).map(normalize),
    total: data?.total ?? 0,
    page: data?.page ?? filters.page,
    page_size: data?.page_size ?? filters.pageSize,
    total_pages: data?.total_pages ?? 0,
  }
}

/** One invoice with its lines and the payments applied to it. */
export async function getInvoice(id: string, signal?: AbortSignal): Promise<Invoice> {
  return normalize(await api.get<Invoice>(`/invoices/${at(id)}`, { signal }))
}

/**
 * The invoice as the renter's document (GET /invoices/:id/preview). The
 * backend answers HTML; it is shown in a sandboxed frame, so nothing in it runs.
 */
export function previewInvoice(id: string, signal?: AbortSignal): Promise<Blob> {
  return api.blob(`/invoices/${at(id)}/preview`, { signal })
}

/** PATCH /invoices/:id {action: send}: emails the invoice (financial:update). */
export function sendInvoice(id: string, payload: SendInvoicePayload) {
  return api.patch<Invoice>(`/invoices/${at(id)}`, { action: 'send', ...payload })
}

/** PATCH /invoices/:id {action: mark-paid}: settles the invoice in full by hand. */
export function markInvoicePaid(id: string, payload: MarkPaidPayload) {
  return api.patch<Invoice>(`/invoices/${at(id)}`, { action: 'mark-paid', ...payload })
}

/** PATCH /invoices/:id {action: cancel}. */
export function cancelInvoice(id: string) {
  return api.patch<Invoice>(`/invoices/${at(id)}`, { action: 'cancel' })
}

/**
 * Whether the agency calls the renter's periodic document a rent notice or an
 * invoice (GET /settings/renter-document-culture; its swagger says /tenants/current). A rent notice until
 * known, and on any error, as the old app.
 */
export async function getDocumentCulture(signal?: AbortSignal): Promise<DocumentCulture> {
  try {
    const data = await api.get<{ renter_document_culture?: string } | null>(
      '/settings/renter-document-culture',
      { signal },
    )
    return data?.renter_document_culture === 'invoice_first' ? 'invoice_first' : 'notice_first'
  } catch (error) {
    if (signal?.aborted) throw error
    return 'notice_first'
  }
}

/** The rent notice issued for the invoice's period, or null (a one-off invoice has none). */
export async function getRentNotice(
  invoiceId: string,
  signal?: AbortSignal,
): Promise<RentNotice | null> {
  const data = await api.get<{ items?: RentNotice[] | null } | null>('/rent-notices', {
    query: { invoice_id: invoiceId, page_size: 1 },
    signal,
  })
  return data?.items?.[0] ?? null
}

/**
 * PATCH /rent-notices/:id: generate its first PDF, render it again (it keeps
 * its number), or email the renter that it is ready (financial:update).
 */
export function rentNoticeAction(id: string, action: 'generate' | 'regenerate' | 'send') {
  return api.patch<RentNotice>(`/rent-notices/${at(id)}`, { action })
}

/** The notice's PDF. */
export async function rentNoticePdf(id: string, signal?: AbortSignal): Promise<Blob> {
  const blob = await api.blob(`/rent-notices/${at(id)}/document/content`, { signal })
  if (!blob.type.includes('pdf')) {
    throw new ApiError(502, 'invalid_response', 'The document is not a PDF')
  }
  return blob
}

/** Each render of a document, newest first. */
export async function listRevisions(
  documentId: string,
  signal?: AbortSignal,
): Promise<DocumentRevision[]> {
  const data = await api.get<{ revisions?: DocumentRevision[] | null } | null>(
    `/documents/${at(documentId)}/revisions`,
    { signal },
  )
  return data?.revisions ?? []
}

/** The message for a failed call: its code when known, else the fallback. */
export function invoiceErrorKey(
  error: unknown,
  te: (key: string) => boolean,
  fallback = 'invoices.errors.generic',
): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'invoices.errors.forbidden'
    if (error.code === 'network_error') return 'invoices.errors.network'
    const key = `invoices.errors.codes.${error.code}`
    if (error.code && te(key)) return key
  }
  return fallback
}
