import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'
import { leaseApi, type Lease } from './leaseApi'
import { fromMinorUnits } from '@/utils/currency'

/** Normalize date to RFC3339; backend expects e.g. 2006-01-02T15:04:05Z07:00, not date-only. */
function toRFC3339Date(dateStr: string): string {
  if (!dateStr) return dateStr
  if (/^\d{4}-\d{2}-\d{2}T/.test(dateStr)) return dateStr
  return `${dateStr.trim().slice(0, 10)}T00:00:00Z`
}

/**
 * Turn Go-style map string (e.g. "map[city:Dakar country:Senegal district:Almadies street:Rue de la Corniche Ouest]")
 * into a readable address for display (e.g. "Rue de la Corniche Ouest, Almadies, Dakar, Senegal").
 * Exported for use in invoice preview/generation and template context.
 */
export function formatPropertyDisplay(value: string): string {
  const s = (value || '').trim()
  if (!s) return ''
  const mapMatch = s.match(/^map\[(.+)\]$/)
  if (!mapMatch) return s
  const pairs: Record<string, string> = {}
  const re = /(\w+):\s*(.+?)(?=\s+\w+:\s*|$)/g
  const str = mapMatch[1]
  if (str === undefined) return s
  let m: RegExpExecArray | null
  while ((m = re.exec(str)) !== null) {
    const k = m[1]
    const v = m[2]
    if (k !== undefined && v !== undefined) pairs[k] = v.trim()
  }
  const parts = [pairs.street, pairs.district, pairs.city, pairs.country].filter(Boolean)
  return parts.length ? parts.join(', ') : ''
}

/**
 * If value is a Go-style map string, return a formatted address; otherwise return value as-is (for object or plain string).
 */
export function normalizePropertyAddressForTemplate(address: unknown): string | { street?: string; city?: string; district?: string; country?: string } | undefined {
  if (address == null) return undefined
  if (typeof address === 'string') {
    if (address.trim().startsWith('map[')) return formatPropertyDisplay(address)
    return address || undefined
  }
  if (typeof address === 'object' && !Array.isArray(address)) {
    const o = address as Record<string, unknown>
    const street = o.street != null ? String(o.street) : undefined
    const city = o.city != null ? String(o.city) : undefined
    const district = o.district != null ? String(o.district) : undefined
    const country = o.country != null ? String(o.country) : undefined
    if (street || city || district || country) return { street, city, district, country }
  }
  return undefined
}
import type {
  RentalInvoice,
  CreateInvoiceInput,
  UpdateInvoiceInput,
  InvoiceFilters,
  InvoiceListResponse,
  InvoiceSummary,
  InvoiceTemplate,
  PaymentRecord,
  PaymentTerms,
  CreateClientInvoiceRequest,
  UpdateInvoiceStatusRequest,
} from '@/types/invoice'
import type { AxiosErrorResponse } from '@/types/common'

interface DocumentResponse {
  id?: string
  ID?: string
  document_id?: string
  document_number?: string
  DocumentNumber?: string
  number?: string
  Number?: string
  related_entity?: string
  RelatedEntity?: string
  html_content?: string
  HTMLContent?: string
  status?: string
  Status?: string
  generated_at?: string
  GeneratedAt?: string
  sent_at?: string
  SentAt?: string
  title?: string
  Title?: string
  description?: string
  Description?: string
  template_id?: string
  TemplateID?: string
  generated_by?: string
  GeneratedBy?: string
  created_at?: string
  CreatedAt?: string
  updated_at?: string
  UpdatedAt?: string
  metadata?: Record<string, unknown>
}

interface InvoiceLineItemResponse {
  description?: string
  quantity?: number
  unit_price?: number | { amount: number; currency?: string }
  total_price?: number | { amount: number; currency?: string }
  total?: number
  line_type?: string
  period_start?: string
  period_end?: string
  month?: number
}

interface PaymentResponse {
  id?: string
  payment_id?: string
  invoice_id?: string
  payment_date?: string
  paid_at?: string
  created_at?: string
  amount?: number | { amount: number; currency?: string }
  payment_method?: string
  reference?: string
  reference_number?: string
  payment_reference?: string
  notes?: string
  received_by?: string
  created_by?: string
  currency?: string
  status?: string
}

class InvoiceApiService {
  private client = apiClient

  async getInvoices(filters: InvoiceFilters = {}): Promise<InvoiceListResponse> {
    try {
      const filtersWithLease = filters as InvoiceFilters & { lease_id?: string }
      const page = filters.page || 1
      const pageSize = filters.page_size || 20

      // When filtering by renter_id without lease_id: fetch invoices for ALL leases of that renter and merge (backend only supports one related_entity per request)
      if (filters.renter_id && !filtersWithLease.lease_id) {
        const leases = await leaseApi.getLeasesByRenter(filters.renter_id)
        if (!leases?.length) {
          return {
            success: true,
            message: 'Invoices retrieved successfully',
            data: { invoices: [], total: 0, page, page_size: pageSize },
          }
        }
        const limitPerLease = 100
        const responses = await Promise.all(
          leases.map((lease) =>
            this.client.get('/documents', {
              params: {
                document_type: 'invoice',
                related_entity: `lease:${lease.id}`,
                limit: limitPerLease,
                offset: 0,
                ...(filters.status && { status: filters.status }),
              },
            }),
          ),
        )
        const allDocs: DocumentResponse[] = []
        for (const response of responses) {
          const responseData = response.data?.data || response.data
          const docs = responseData.items || responseData.documents || responseData.Documents || []
          allDocs.push(...docs)
        }
        const byCreated = (a: DocumentResponse, b: DocumentResponse) => {
          const ta = new Date(a.created_at || 0).getTime()
          const tb = new Date(b.created_at || 0).getTime()
          return tb - ta
        }
        allDocs.sort(byCreated)
        const total = allDocs.length
        const start = (page - 1) * pageSize
        const paginatedDocs = allDocs.slice(start, start + pageSize)
        const invoices = paginatedDocs.map((doc: DocumentResponse) => this.mapDocumentToInvoice(doc))
        // Enrich with lease data (property/renter) for invoices missing that info
        await this.enrichInvoicesFromLeases(invoices, leases)
        return {
          success: true,
          message: 'Invoices retrieved successfully',
          data: { invoices, total, page, page_size: pageSize },
        }
      }

      const params: Record<string, unknown> = {
        document_type: 'invoice',
      }
      if (filters.page) params.page = filters.page
      if (filters.page_size) params.page_size = filters.page_size
      if (filters.status) params.status = filters.status

      if (filtersWithLease.lease_id) {
        params.related_entity = `lease:${filtersWithLease.lease_id}`
      } else if (filters.property_id) {
        params.related_entity = `property:${filters.property_id}`
      }

      const response = await this.client.get('/documents', {
        params,
      })

      const responseData = response.data?.data || response.data
      const documents = responseData.items || responseData.documents || responseData.Documents || []
      const total = responseData.total || responseData.TotalCount || 0

      const invoices = documents.map((doc: DocumentResponse) => this.mapDocumentToInvoice(doc))

      // Enrich with lease data (property/renter) for invoices missing that info
      await this.enrichInvoicesFromLeases(invoices)

      return {
        success: true,
        message: 'Invoices retrieved successfully',
        data: {
          invoices,
          total,
          page: filters.page || 1,
          page_size: filters.page_size || 20,
        },
      }
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to fetch invoices:', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to fetch invoices',
      )
    }
  }

  /**
   * List invoice documents for the tenant (no related_entity filter),
   * paging with limit/offset and returning a merged array.
   *
   * Intended for renter portal fallback: fetch broadly, then filter client-side.
   */
  async listAllInvoiceDocuments(options?: {
    status?: string
    limitPerPage?: number
    maxDocuments?: number
  }): Promise<RentalInvoice[]> {
    const limit = Math.min(Math.max(options?.limitPerPage ?? 100, 1), 200)
    const maxDocs = Math.max(options?.maxDocuments ?? 500, 1)

    const allDocs: DocumentResponse[] = []
    for (let offset = 0; offset < maxDocs; offset += limit) {
      const response = await this.client.get('/documents', {
        params: {
          document_type: 'invoice',
          limit,
          offset,
          ...(options?.status && { status: options.status }),
        },
      })
      const responseData = response.data?.data || response.data
      const docs = (responseData.items || responseData.documents || responseData.Documents || []) as DocumentResponse[]
      if (!docs.length) break
      allDocs.push(...docs)
      if (docs.length < limit) break
    }

    const invoices = allDocs.map((doc) => this.mapDocumentToInvoice(doc))
    await this.enrichInvoicesFromLeases(invoices)
    return invoices
  }

  private parseInvoiceAmountsFromHtml(htmlContent: string): {
    subtotal: number
    tax_amount: number
    total_amount: number
    currency: string
    amount_due: number
    amount_paid: number
  } {
    const result = {
      subtotal: 0,
      tax_amount: 0,
      total_amount: 0,
      currency: 'XOF',
      amount_due: 0,
      amount_paid: 0,
    }

    if (!htmlContent) return result

    try {
      const currencyMatch = htmlContent.match(/(FCFA|XOF|USD|EUR|CFA)/i)
      if (currencyMatch && currencyMatch[1]) {
        result.currency =
          currencyMatch[1].toUpperCase() === 'FCFA' ? 'XOF' : currencyMatch[1].toUpperCase()
      }

      // Intentionally NO "pick the biggest number" pre-pass here.
      //
      // Previously this function extracted every "NUMBER FCFA/XOF" in the HTML
      // and used the MAX as the invoice total. That caused inflated amounts
      // (e.g. 2,000,000 FCFA showing up in the invoice list) whenever the
      // template rendered any secondary large figure — a yearly projection,
      // a lease total, a prior balance, or a property value. The max picker
      // would grab that number and mask the real total.
      //
      // We now do label-based extraction first (Total / Montant Net à Payer /
      // total-row class / etc.) and only fall back to a best-effort scan as a
      // last resort further down — never before we've tried the labels.

      const extractAmount = (labels: string[], html: string): number => {
        for (const label of labels) {
          // Find the section containing the label (e.g., "Total:", "Subtotal:", "Montant Net à Payer:")
          const labelIndex = html.search(
            new RegExp(`${label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}[:\s]`, 'i'),
          )
          if (labelIndex === -1) continue

          // Extract a substring starting from the label (look at next 300 chars for better coverage)
          const section = html.substring(labelIndex, labelIndex + 300)

          // First try: Look for amount pattern with currency: "150,000 FCFA" or "150000 XOF" etc.
          const amountPattern = /([\d,.\s]+)\s*(?:FCFA|XOF|USD|EUR|CFA)/i
          const match = section.match(amountPattern)

          // If no currency found, try to find amount in table cells or after the label
          if (!match || !match[1]) {
            // Look for amount in table cell after the label: <td>150000</td> or <td>150,000</td>
            const cellPattern = new RegExp(
              `${label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}[^<]*<[^>]*>([^<]*<[^>]*>)?([\\d,.\\s]+)`,
              'i',
            )
            const cellMatch = section.match(cellPattern)
            if (cellMatch && cellMatch[2]) {
              const amountStr = cellMatch[2].replace(/,/g, '').replace(/\s/g, '').trim()
              const amount = parseFloat(amountStr)
              if (!isNaN(amount) && amount >= 0) {
                // Allow 0 but prefer positive amounts
                return amount
              }
            }

            // Also try to find amount in the next table cell after the label
            // Pattern: label...<td>amount</td>
            const nextCellPattern = new RegExp(
              `${label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}[^<]*<td[^>]*>([\\d,.\\s]+)`,
              'i',
            )
            const nextCellMatch = section.match(nextCellPattern)
            if (nextCellMatch && nextCellMatch[1]) {
              const amountStr = nextCellMatch[1].replace(/,/g, '').replace(/\s/g, '').trim()
              const amount = parseFloat(amountStr)
              if (!isNaN(amount) && amount >= 0) {
                return amount
              }
            }
          } else {
            // Found amount with currency
            const amountStr = match[1].replace(/,/g, '').replace(/\s/g, '').trim()
            const amount = parseFloat(amountStr)
            if (!isNaN(amount) && amount > 0) {
              return amount
            }
          }
        }
        return 0
      }

      // Try multiple patterns for "Montant Net à Payer" - it might be in a table row (skip if first pass found total)
      if (result.total_amount === 0) {
        result.total_amount = extractAmount(
          [
            'Total',
            'Montant Net à Payer',
            'Montant Net à payer',
            'Montant',
            'Somme totale',
            'Net à Payer',
          ],
          htmlContent,
        )
      }

      // If still 0, try to find amount in the last table cell of the charges table
      // Look for pattern: "Montant Net à Payer" followed by table cells with amount
      if (result.total_amount === 0) {
        // Pattern 1: Look for "Montant Net à Payer" in a table row, then find the amount in the next cell
        const totalRowPattern1 =
          /Montant Net à Payer[^<]*<td[^>]*>[^<]*<\/td>[^<]*<td[^>]*>([\d,.]+)/i
        const match1 = htmlContent.match(totalRowPattern1)
        if (match1 && match1[1]) {
          const amountStr = match1[1].replace(/,/g, '').replace(/\s/g, '').trim()
          const amount = parseFloat(amountStr)
          if (!isNaN(amount) && amount >= 0) {
            result.total_amount = amount
          }
        }

        // Pattern 2: Look for "Montant Net à Payer" followed by colspan and amount in same row
        if (result.total_amount === 0) {
          const totalRowPattern2 =
            /Montant Net à Payer[^<]*colspan[^>]*>[^<]*<\/td>[^<]*<td[^>]*>([\d,.]+)/i
          const match2 = htmlContent.match(totalRowPattern2)
          if (match2 && match2[1]) {
            const amountStr = match2[1].replace(/,/g, '').replace(/\s/g, '').trim()
            const amount = parseFloat(amountStr)
            if (!isNaN(amount) && amount >= 0) {
              result.total_amount = amount
            }
          }
        }

        // Pattern 3: Look for total-row class and extract amount from last cell (td)
        if (result.total_amount === 0) {
          const totalRowPattern3 = /class="[^"]*total-row[^"]*"[^>]*>.*?<td[^>]*>([\d,.]+)/is
          const match3 = htmlContent.match(totalRowPattern3)
          if (match3 && match3[1]) {
            const amountStr = match3[1].replace(/,/g, '').replace(/\s/g, '').trim()
            const amount = parseFloat(amountStr)
            if (!isNaN(amount) && amount >= 0) {
              result.total_amount = amount
            }
          }
        }

        // Pattern 4: total-row with <span> (e.g. <span>200 FCFA</span>)
        if (result.total_amount === 0) {
          const totalSpanPattern =
            /class="[^"]*totals-row total[^"]*"[^>]*>[\s\S]*?<span>([\d,.\s]+)\s*(?:FCFA|XOF|CFA)<\/span>/i
          const matchSpan = htmlContent.match(totalSpanPattern)
          if (matchSpan && matchSpan[1]) {
            const amountStr = matchSpan[1].replace(/,/g, '').replace(/\s/g, '').trim()
            const amount = parseFloat(amountStr)
            if (!isNaN(amount) && amount >= 0) {
              result.total_amount = amount
            }
          }
        }
      }

      // Fallback: find any "number + FCFA/XOF" in the whole HTML (catches most invoice templates)
      if (result.total_amount === 0) {
        const anyAmountPattern = /(\d[\d,.\s]*)\s*(?:FCFA|XOF|CFA)/gi
        let match: RegExpExecArray | null
        let best = 0
        while ((match = anyAmountPattern.exec(htmlContent)) !== null) {
          const amountStr = (match[1] ?? '').replace(/,/g, '').replace(/\s/g, '').trim()
          const amount = parseFloat(amountStr)
          if (!isNaN(amount) && amount > best && amount < 1e12) {
            best = amount
          }
        }
        if (best > 0) {
          result.total_amount = best
          if (result.subtotal === 0) result.subtotal = best
        }
      }

      result.subtotal = result.subtotal || extractAmount(['Subtotal', 'Sous-total'], htmlContent)

      result.tax_amount = extractAmount(['Tax', 'TVA', 'Taxe'], htmlContent)

      if (result.total_amount > 0 && result.subtotal === 0) {
        result.subtotal = result.total_amount
      }

      // Prefer UNPAID: if content clearly shows UNPAID, never treat as paid
      const hasUnpaid =
        /status[:\s]*<[^>]*>(?:unpaid|UNPAID|pending|PENDING)/i.test(htmlContent) ||
        />\s*UNPAID\s*</i.test(htmlContent) ||
        /<[^>]*>UNPAID<\/[^>]*>/i.test(htmlContent)
      const hasPaid =
        /status[:\s]*<[^>]*>(?:paid|PAID)/i.test(htmlContent) ||
        (/<[^>]*>UNPAID<\/[^>]*>/i.test(htmlContent) === false &&
          /<[^>]*>PAID<\/[^>]*>/i.test(htmlContent))
      const isPaid = hasPaid && !hasUnpaid
      const isUnpaid = hasUnpaid

      if (isPaid) {
        result.amount_paid = result.total_amount
        result.amount_due = 0
      } else if (isUnpaid || result.total_amount > 0) {
        result.amount_due = result.total_amount
        result.amount_paid = 0
      }
    } catch (error) {
      console.warn('Failed to parse invoice amounts from HTML:', error)
    }

    return result
  }

  /**
   * Enrich invoices with property/renter data from their leases.
   * If preloaded leases are provided, uses those; otherwise fetches unique leases.
   */
  private async enrichInvoicesFromLeases(
    invoices: RentalInvoice[],
    preloadedLeases?: Lease[],
  ): Promise<void> {
    // Collect invoices that need enrichment
    const needsEnrichment = invoices.filter(
      (inv) => inv.lease_id && (!inv.property_title || inv.property_title === 'N/A' || !inv.renter_name),
    )
    if (needsEnrichment.length === 0) return

    // Build lease map from preloaded leases or fetch unique ones
    const leaseMap = new Map<string, Record<string, unknown>>()
    if (preloadedLeases) {
      for (const lease of preloadedLeases) {
        leaseMap.set(lease.id, lease as unknown as Record<string, unknown>)
      }
    } else {
      const uniqueLeaseIds = [...new Set(needsEnrichment.map((inv) => inv.lease_id).filter((id): id is string => !!id))]
      const fetched = await Promise.allSettled(
        uniqueLeaseIds.map((id) => leaseApi.getLeaseById(id)),
      )
      for (let i = 0; i < fetched.length; i++) {
        const result = fetched[i]
        if (result && result.status === 'fulfilled' && result.value) {
          leaseMap.set(uniqueLeaseIds[i]!, result.value as unknown as Record<string, unknown>)
        }
      }
    }

    // Enrich each invoice
    for (const inv of needsEnrichment) {
      const lease = leaseMap.get(inv.lease_id!)
      if (!lease) continue
      const prop = lease.property as Record<string, unknown> | undefined
      if (!inv.property_title || inv.property_title === 'N/A') {
        inv.property_title = (prop?.title as string) || (lease.property_name as string) || inv.property_title
      }
      if (!inv.property_code) {
        inv.property_code = (prop?.property_code as string) || (lease.property_code as string) || ''
      }
      if (!inv.property_id) {
        inv.property_id = (lease.property_id as string) || ''
      }
      if (!inv.renter_name) {
        inv.renter_name = (lease.renter_name as string) || ''
      }
      if (!inv.owner_name) {
        inv.owner_name = (lease.owner_name as string) || ''
      }
    }
  }

  private mapDocumentToInvoice(doc: DocumentResponse): RentalInvoice {
    const relatedEntity = doc.RelatedEntity || doc.related_entity || ''
    const propertyMatch = relatedEntity.match(/property:([^,]+)/)
    const renterMatch = relatedEntity.match(/renter:([^,]+)/)

    // Extract property, renter, and owner info from metadata.data (backend stores generation context)
    let propertyTitle = ''
    let propertyCode = ''
    let renterName = ''
    let renterEmail = ''
    let renterPhone = ''
    let ownerName = ''
    let ownerEmail = ''
    if (doc.metadata && typeof doc.metadata === 'object') {
      const meta = doc.metadata as Record<string, unknown>
      if (meta.data && typeof meta.data === 'object') {
        const data = meta.data as Record<string, unknown>
        // Property info
        if (data.property && typeof data.property === 'object') {
          const prop = data.property as Record<string, unknown>
          if (typeof prop.title === 'string') propertyTitle = prop.title
          if (typeof prop.address === 'string' && !propertyTitle) propertyTitle = prop.address
          if (typeof prop.property_code === 'string') propertyCode = prop.property_code
        }
        // Renter/customer info (template uses data.customer)
        const customer = (data.customer || data.renter || data.tenant) as Record<string, unknown> | undefined
        if (customer && typeof customer === 'object') {
          if (typeof customer.name === 'string') renterName = customer.name
          if (typeof customer.email === 'string') renterEmail = customer.email
          if (typeof customer.phone === 'string') renterPhone = customer.phone
        }
        // Direct renter fields
        if (!renterName && typeof data.renter_name === 'string') renterName = data.renter_name
        if (!renterName && typeof data.client_name === 'string') renterName = data.client_name
        // Owner info
        const owner = data.owner as Record<string, unknown> | undefined
        if (owner && typeof owner === 'object') {
          if (typeof owner.name === 'string') ownerName = owner.name
          if (typeof owner.email === 'string') ownerEmail = owner.email
        }
        if (!ownerName && typeof data.owner_name === 'string') ownerName = data.owner_name
      }
    }
    if (!propertyTitle && (doc.Title || doc.title)) {
      const docTitle = (doc.Title || doc.title) as string
      const genericTitles = /^(invoice\s*document|invoice|rental\s*invoice)$/i
      if (!genericTitles.test(docTitle.trim())) propertyTitle = docTitle
    }

    let htmlContent = doc.HTMLContent || doc.html_content || ''
    if (typeof htmlContent !== 'string') htmlContent = ''

    if (htmlContent) {
      // Decode Unicode escapes (API may send \u003c as literal 6 chars) and HTML entities
      htmlContent = htmlContent
        .replace(/\\u003c/g, '<')
        .replace(/\\u003e/g, '>')
        .replace(/\\u0026/g, '&')
        .replace(/\\u0022/g, '"')
        .replace(/\\u0027/g, "'")
      htmlContent = htmlContent
        .replace(/&lt;/g, '<')
        .replace(/&gt;/g, '>')
        .replace(/&amp;/g, '&')
        .replace(/&quot;/g, '"')
        .replace(/&#39;/g, "'")
    }

    // When backend doesn't persist metadata.data, parse from rendered HTML
    if (!propertyTitle && htmlContent) {
      const propertyTitleMatch =
        htmlContent.match(/Property\s*<\/h3>\s*<address[^>]*>\s*<strong>([^<]+)/i) ||
        htmlContent.match(/Property[:\s]*<\/[^>]+>[\s\S]*?<[^>]+>([^<]+)/i) ||
        htmlContent.match(/<strong>([^<]+)<\/strong>\s*<\/?address/i)
      if (propertyTitleMatch?.[1]) {
        propertyTitle = propertyTitleMatch[1].trim()
      }
    }

    // Parse renter/customer name from HTML: "Bill To" section -> <strong>Name</strong>
    if (!renterName && htmlContent) {
      const billToMatch =
        htmlContent.match(/Bill\s*To\s*<\/h3>\s*<address[^>]*>\s*<strong>([^<]+)/i) ||
        htmlContent.match(/Locataire\s*<\/h3>\s*<address[^>]*>\s*<strong>([^<]+)/i) ||
        htmlContent.match(/Bill\s*To[:\s]*<\/[^>]+>[\s\S]*?<strong>([^<]+)/i) ||
        htmlContent.match(/Tenant[:\s]*<\/[^>]+>[\s\S]*?<strong>([^<]+)/i)
      if (billToMatch?.[1]) {
        renterName = billToMatch[1].trim()
      }
    }

    // Try to get amounts from metadata first
    let amounts = {
      subtotal: 0,
      tax_amount: 0,
      total_amount: 0,
      currency: 'XOF',
      amount_due: 0,
      amount_paid: 0,
    }
    if (doc.metadata && typeof doc.metadata === 'object') {
      const metadata = doc.metadata as Record<string, unknown>
      // Check if metadata has amount information
      if (metadata.data && typeof metadata.data === 'object') {
        const data = metadata.data as Record<string, unknown>
        const cur = (data.currency && typeof data.currency === 'string') ? data.currency : 'XOF'
        if (data.total !== undefined) {
          const v = typeof data.total === 'number' ? data.total : 0
          amounts.total_amount = fromMinorUnits(v, cur)
        }
        if (data.subtotal !== undefined) {
          const v = typeof data.subtotal === 'number' ? data.subtotal : 0
          amounts.subtotal = fromMinorUnits(v, cur)
        }
        if (data.taxAmount !== undefined || data.tax_amount !== undefined) {
          const v = typeof (data.taxAmount || data.tax_amount) === 'number'
            ? ((data.taxAmount || data.tax_amount) as number) : 0
          amounts.tax_amount = fromMinorUnits(v, cur)
        }
        if (data.amountDue !== undefined || data.amount_due !== undefined) {
          const v = typeof (data.amountDue || data.amount_due) === 'number'
            ? ((data.amountDue || data.amount_due) as number) : 0
          amounts.amount_due = fromMinorUnits(v, cur)
        }
        if (data.paidAmount !== undefined || data.paid_amount !== undefined) {
          const v = typeof (data.paidAmount || data.paid_amount) === 'number'
            ? ((data.paidAmount || data.paid_amount) as number) : 0
          amounts.amount_paid = fromMinorUnits(v, cur)
        }
        if (data.currency && typeof data.currency === 'string') {
          amounts.currency = data.currency
        }
      }
    }

    // If amounts are still 0, try parsing from HTML
    if (amounts.total_amount === 0) {
      const htmlAmounts = this.parseInvoiceAmountsFromHtml(htmlContent)
      // Only use HTML amounts if they're greater than 0 (HTML might show 0.00 if template wasn't populated)
      if (htmlAmounts.total_amount > 0) {
        amounts = htmlAmounts
      }
    }

    let invoiceStatus:
      | 'draft'
      | 'sent'
      | 'viewed'
      | 'unpaid'
      | 'paid'
      | 'overdue'
      | 'cancelled'
      | 'generated' = 'draft'
    let statusFoundInHtml = false

    if (htmlContent) {
      // Look for status in HTML - patterns like: <div class="value">UNPAID</div> or Status: PAID
      // First try to find Status label followed by value
      let statusMatch = htmlContent.match(/Status[:\s]*<[^>]*>([^<]+)/i)

      // If not found, look for value div that contains status keywords
      if (!statusMatch || !statusMatch[1]?.trim()) {
        // Look for: <div class="value">UNPAID</div> or similar
        statusMatch = htmlContent.match(
          /<[^>]*class="[^"]*value[^"]*"[^>]*>([^<]*(?:PAID|UNPAID|PENDING|SENT|DRAFT|OVERDUE|CANCELLED|GENERATED)[^<]*)</i,
        )
      }

      // Also try to find status in the section after "Status" label
      if (!statusMatch || !statusMatch[1]?.trim()) {
        const statusSection = htmlContent.match(/Status[:\s]*<[^>]*>.*?<[^>]*>([^<]+)</is)
        if (statusSection && statusSection[1]) {
          statusMatch = statusSection
        }
      }

      if (statusMatch && statusMatch[1]) {
        const statusText = statusMatch[1].trim().toUpperCase()
        statusFoundInHtml = true
        // Check UNPAID before PAID so "UNPAID" is not misclassified as paid
        if (statusText.includes('UNPAID') || statusText.includes('PENDING')) {
          invoiceStatus = 'unpaid'
        } else if (
          (statusText === 'PAID' || /^PAID\s*$/i.test(statusText)) &&
          !statusText.includes('UNPAID')
        ) {
          invoiceStatus = 'paid'
        } else if (statusText.includes('OVERDUE')) {
          invoiceStatus = 'overdue'
        } else if (statusText.includes('CANCELLED') || statusText.includes('CANCELED')) {
          invoiceStatus = 'cancelled'
        } else if (statusText.includes('SENT')) {
          invoiceStatus = 'sent'
        } else if (statusText.includes('DRAFT')) {
          invoiceStatus = 'draft'
        } else if (statusText.includes('GENERATED')) {
          invoiceStatus = 'generated'
        }
      }
    }

    // If we couldn't determine status from HTML, check the document status
    if (!statusFoundInHtml || invoiceStatus === 'draft') {
      const docStatus = (doc.Status || doc.status || 'generated').toLowerCase()
      if (docStatus === 'sent') invoiceStatus = 'sent'
      else if (docStatus === 'archived') invoiceStatus = 'cancelled'
      else if (docStatus === 'generated') {
        // Keep "generated" status as-is
        invoiceStatus = 'generated'
      }
    }

    // Safeguard: if HTML clearly shows UNPAID (e.g. <div>UNPAID</div>), never show paid
    if (invoiceStatus === 'paid' && htmlContent && />\s*UNPAID\s*</i.test(htmlContent)) {
      invoiceStatus = 'unpaid'
    }

    if (htmlContent && htmlContent.length > 100 && amounts.total_amount === 0) {
      console.warn('HTML content available but amounts not parsed:', {
        htmlLength: htmlContent.length,
        htmlPreview: htmlContent.substring(0, 500),
        hasTotal: /Total/i.test(htmlContent),
        hasMontant: /Montant/i.test(htmlContent),
        amounts,
      })
    }

    let invoiceDate = doc.GeneratedAt || doc.generated_at || new Date().toISOString()
    let dueDate = new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString()

    if (htmlContent) {
      const invoiceDateMatch =
        htmlContent.match(/Invoice Date[:\s]*<[^>]*>([^<]+)/i) ||
        htmlContent.match(/Date[:\s]*<[^>]*>([^<]+)/i)
      if (invoiceDateMatch && invoiceDateMatch[1]) {
        try {
          const dateStr = invoiceDateMatch[1].trim()
          const parsedDate = new Date(dateStr)
          if (!isNaN(parsedDate.getTime())) {
            invoiceDate = parsedDate.toISOString()
          }
        } catch (e) {}
      }

      const dueDateMatch = htmlContent.match(/Due Date[:\s]*<[^>]*>([^<]+)/i)
      if (dueDateMatch && dueDateMatch[1]) {
        try {
          const dateStr = dueDateMatch[1].trim()
          const parsedDate = new Date(dateStr)
          if (!isNaN(parsedDate.getTime())) {
            dueDate = parsedDate.toISOString()
          }
        } catch (e) {}
      }
    }

    return {
      id: doc.ID || doc.id || doc.document_id || '',
      invoice_number: doc.DocumentNumber || doc.document_number || doc.number || '',
      property_id: propertyMatch && propertyMatch[1] ? propertyMatch[1] : '',
      property_code: propertyCode,
      property_title: propertyTitle.startsWith('map[')
        ? formatPropertyDisplay(propertyTitle) || ''
        : propertyTitle,
      renter_id: renterMatch && renterMatch[1] ? renterMatch[1] : '',
      renter_name: renterName,
      renter_email: renterEmail,
      renter_phone: renterPhone,
      owner_id: '',
      owner_name: ownerName,
      owner_email: ownerEmail,
      lease_id: relatedEntity.match(/lease:([^,]+)/)?.[1] || '',
      invoice_date: invoiceDate,
      due_date: dueDate,
      status: invoiceStatus,
      invoice_type: 'rent',
      is_first_payment: false,
      payment_terms: {
        country_code: 'CI',
        country_name: "Côte d'Ivoire",
        advance_months: 2,
        security_deposit_months: 1,
        subsequent_months: 1,
        grace_period_days: 0,
      },
      line_items: [],
      subtotal: amounts.subtotal,
      tax_amount: amounts.tax_amount,
      total_amount: amounts.total_amount,
      currency: amounts.currency,
      amount_paid: amounts.amount_paid,
      amount_due: amounts.amount_due,
      payment_history: [],
      country_code: 'CI',
      template_id: doc.TemplateID || doc.template_id || '',
      notes: (() => { const v = doc.Description || doc.description || ''; return typeof v === 'string' ? v : JSON.stringify(v); })(),
      generated_by: doc.GeneratedBy || doc.generated_by || '',
      generated_at: doc.GeneratedAt || doc.generated_at || new Date().toISOString(),
      sent_at: doc.SentAt || doc.sent_at || undefined,
      paid_at: undefined,
      metadata: {},
      created_at: doc.CreatedAt || doc.created_at || new Date().toISOString(),
      updated_at: doc.UpdatedAt || doc.updated_at || new Date().toISOString(),
    }
  }

  async getInvoiceById(id: string): Promise<RentalInvoice> {
    // Validate that id is a valid UUID to prevent route conflicts
    // Reject common invalid values like "return", "pay", etc.
    if (!id || typeof id !== 'string' || id.length < 32) {
      throw new Error(`Invalid invoice ID: expected a valid UUID, got "${id}"`)
    }

    // Check for UUID format (basic validation)
    const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
    if (!uuidRegex.test(id)) {
      throw new Error(`Invalid invoice ID format: expected UUID format, got "${id}"`)
    }

    try {
      const response = await this.client.get(`/documents/${id}`)

      const documentData = response.data?.data || response.data

      const invoice = this.mapDocumentToInvoice(documentData)

      // If amounts are still 0, try to fetch from financial invoice API using invoice number
      if (invoice.total_amount === 0 && invoice.invoice_number) {
        try {
          // Try to get invoice from financial API by invoice number
          const financialResponse = await this.client.get('/invoices', {
            params: {
              invoice_number: invoice.invoice_number,
              page_size: 1,
            },
          })

          const financialData = financialResponse.data?.data
          if (financialData && financialData.invoices && financialData.invoices.length > 0) {
            const financialInvoice = financialData.invoices[0]
            const cur = financialInvoice.currency || invoice.currency || 'XOF'
            // Convert backend minor-unit amounts to display using ISO 4217 exponents
            if (financialInvoice.total_amount) {
              invoice.total_amount = typeof financialInvoice.total_amount === 'number'
                ? fromMinorUnits(financialInvoice.total_amount, cur) : 0
            }
            if (financialInvoice.subtotal_amount) {
              invoice.subtotal = typeof financialInvoice.subtotal_amount === 'number'
                ? fromMinorUnits(financialInvoice.subtotal_amount, cur) : 0
            }
            if (financialInvoice.tax_amount) {
              invoice.tax_amount = typeof financialInvoice.tax_amount === 'number'
                ? fromMinorUnits(financialInvoice.tax_amount, cur) : 0
            }
            if (financialInvoice.outstanding_amount !== undefined) {
              invoice.amount_due = typeof financialInvoice.outstanding_amount === 'number'
                ? fromMinorUnits(financialInvoice.outstanding_amount, cur) : 0
            }
            if (financialInvoice.paid_amount !== undefined) {
              invoice.amount_paid = typeof financialInvoice.paid_amount === 'number'
                ? fromMinorUnits(financialInvoice.paid_amount, cur) : 0
            }
            if (financialInvoice.currency) {
              invoice.currency = financialInvoice.currency
            }
          }
        } catch (financialError) {
          // Silently fail - we'll just use the amounts from document (which might be 0)
          console.warn('Failed to fetch invoice from financial API:', financialError)
        }
      }

      return invoice
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to fetch invoice:', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to fetch invoice',
      )
    }
  }

  private mapInvoiceResponse(data: Record<string, unknown>): RentalInvoice {
    const items = (data.items || data.line_items || []) as InvoiceLineItemResponse[]
    const lineItems = items.map((item) => ({
      description: item.description || '',
      quantity: item.quantity || 0,
      unit_price:
        typeof item.unit_price === 'number' ? item.unit_price : item.unit_price?.amount || 0,
      total:
        typeof item.total_price === 'number'
          ? item.total_price
          : item.total_price?.amount || item.total || 0,
      line_type: (item.line_type || 'other') as
        | 'rent'
        | 'deposit'
        | 'security'
        | 'utilities'
        | 'maintenance'
        | 'penalty'
        | 'other',
      period_start: item.period_start,
      period_end: item.period_end,
      month: item.month !== undefined ? String(item.month) : undefined,
    }))

    const payments = (data.payment_history || data.payments || []) as PaymentResponse[]
    const paymentHistory = payments.map((payment) => ({
      id: payment.id || payment.payment_id || '',
      invoice_id: (payment.invoice_id || (data.id as string) || '') as string,
      payment_date:
        payment.payment_date || payment.paid_at || payment.created_at || new Date().toISOString(),
      amount: typeof payment.amount === 'number' ? payment.amount : payment.amount?.amount || 0,
      currency: payment.currency || (data.currency as string) || 'XOF',
      payment_method: (payment.payment_method || 'other') as
        | 'cash'
        | 'bank_transfer'
        | 'mobile_money'
        | 'check'
        | 'card'
        | 'other',
      reference_number: payment.reference_number || payment.payment_reference || undefined,
      notes: payment.notes || undefined,
      received_by: payment.received_by || payment.created_by || '',
      status: (payment.status || 'confirmed') as 'pending' | 'confirmed' | 'reversed',
      created_at: payment.created_at || new Date().toISOString(),
    }))

    // Map the invoice
    const id = (data.id as string) || ''
    const invoiceNumber = (data.invoice_number as string) || ''
    const propertyId = (data.property_id as string) || (data.propertyID as string) || ''
    const propertyCode = (data.property_code as string) || ''
    const propertyTitle = (data.property_title as string) || (data.title as string) || ''
    const renterId = (data.renter_id as string) || (data.client_id as string) || ''
    const renterName = (data.renter_name as string) || (data.client_name as string) || ''
    const renterEmail = (data.renter_email as string) || (data.client_email as string) || ''
    const renterPhone = (data.renter_phone as string) || (data.client_phone as string) || ''
    const ownerId = (data.owner_id as string) || ''
    const ownerName = (data.owner_name as string) || ''
    const ownerEmail = (data.owner_email as string) || ''
    const invoiceDate =
      (data.invoice_date as string) || (data.issue_date as string) || new Date().toISOString()
    const dueDate = (data.due_date as string) || new Date().toISOString()
    const status = (data.status || 'draft') as
      | 'draft'
      | 'sent'
      | 'viewed'
      | 'paid'
      | 'overdue'
      | 'cancelled'
    const invoiceType = (data.invoice_type || data.type || 'rent') as
      | 'rent'
      | 'deposit'
      | 'maintenance'
      | 'penalty'
      | 'other'
    const isFirstPayment = (data.is_first_payment as boolean) || false
    const countryCode = (data.country_code as string) || 'CI'
    const templateId = (data.template_id as string) || undefined
    const notes = (data.notes as string) || ''
    const generatedBy = (data.generated_by as string) || (data.created_by as string) || ''
    const generatedAt =
      (data.generated_at as string) || (data.created_at as string) || new Date().toISOString()
    const sentAt = (data.sent_at as string) || (data.sent_date as string) || undefined
    const paidAt = (data.paid_at as string) || (data.paid_date as string) || undefined
    const metadata = (data.metadata as Record<string, unknown>) || {}
    const createdAt = (data.created_at as string) || new Date().toISOString()
    const updatedAt = (data.updated_at as string) || new Date().toISOString()

    const subtotalAmount =
      typeof data.subtotal === 'number'
        ? data.subtotal
        : (data.subtotal_amount as { amount?: number })?.amount ||
          (data.subtotal_amount as number) ||
          0
    const taxAmount =
      typeof data.tax_amount === 'number'
        ? data.tax_amount
        : (data.tax_amount as { amount?: number })?.amount || (data.taxAmount as number) || 0
    const totalAmount =
      typeof data.total_amount === 'number'
        ? data.total_amount
        : (data.total_amount as { amount?: number })?.amount || (data.totalAmount as number) || 0
    const currency = (data.currency as string) || 'XOF'
    const amountPaid =
      typeof data.amount_paid === 'number'
        ? data.amount_paid
        : (data.paid_amount as { amount?: number })?.amount || (data.paidAmount as number) || 0
    const amountDue =
      typeof data.amount_due === 'number'
        ? data.amount_due
        : (data.outstanding_amount as { amount?: number })?.amount ||
          (data.outstandingAmount as number) ||
          0

    const paymentTerms = (data.payment_terms as PaymentTerms) || {
      country_code: countryCode,
      country_name: "Côte d'Ivoire",
      advance_months: 2,
      security_deposit_months: 1,
      subsequent_months: 1,
      grace_period_days: 0,
    }

    return {
      id,
      invoice_number: invoiceNumber,
      property_id: propertyId,
      property_code: propertyCode,
      property_title: propertyTitle,
      renter_id: renterId,
      renter_name: renterName,
      renter_email: renterEmail,
      renter_phone: renterPhone,
      owner_id: ownerId,
      owner_name: ownerName,
      owner_email: ownerEmail,
      invoice_date: invoiceDate,
      due_date: dueDate,
      status,
      invoice_type: invoiceType,
      is_first_payment: isFirstPayment,
      payment_terms: paymentTerms,
      line_items: lineItems,
      subtotal: subtotalAmount,
      tax_amount: taxAmount,
      total_amount: totalAmount,
      currency,
      amount_paid: amountPaid,
      amount_due: amountDue,
      payment_history: paymentHistory,
      country_code: countryCode,
      template_id: templateId,
      notes,
      generated_by: generatedBy,
      generated_at: generatedAt,
      sent_at: sentAt,
      paid_at: paidAt,
      metadata,
      created_at: createdAt,
      updated_at: updatedAt,
    }
  }

  async createInvoice(input: CreateInvoiceInput): Promise<RentalInvoice> {
    try {
      // Calculate line item totals
      const lineItems = input.line_items.map((item) => ({
        description: item.description,
        quantity: item.quantity,
        unit_price: item.unit_price,
        tax_rate: 0, // Default tax rate
      }))

      // Calculate subtotal
      const subtotal = lineItems.reduce((sum, item) => sum + item.quantity * item.unit_price, 0)

      // Backend expects RFC3339 datetimes (e.g. 2006-01-02T00:00:00Z), not date-only YYYY-MM-DD
      const dueDateRFC3339 = toRFC3339Date(input.due_date)
      const invoiceDateRFC3339 = toRFC3339Date(input.invoice_date)

      // Transform rental invoice format to client-based invoice format for backend
      const clientInvoicePayload = {
        client_id: input.owner_id, // Use owner as client (UUID validated)
        client_name: `Property Owner ${input.owner_id.substring(0, 8)}`,
        client_email: 'invoice@maagi-demo.com', // Use a valid default email
        title: `${input.invoice_type.toUpperCase()} Invoice - ${input.is_first_payment ? 'First Payment' : 'Regular Payment'}`,
        description:
          input.notes || `${input.invoice_type} payment for property ${input.property_id}`,
        due_date: dueDateRFC3339,
        currency: 'XOF', // Default currency
        tax_rate: 0,
        items: lineItems,
        notes: input.notes,
        metadata: {
          // Store rental-specific data in metadata
          property_id: input.property_id,
          renter_id: input.renter_id, // Store renter in metadata
          owner_id: input.owner_id,
          invoice_type: input.invoice_type,
          is_first_payment: input.is_first_payment,
          country_code: input.country_code,
          payment_terms: input.payment_terms,
          invoice_date: invoiceDateRFC3339,
        },
      }

      const response = await this.client.post('/invoices', clientInvoicePayload)

      // Transform response back to RentalInvoice format
      const backendInvoice = response.data.data
      const rentalInvoice = {
        ...backendInvoice,
        property_id: input.property_id,
        renter_id: input.renter_id,
        owner_id: input.owner_id,
        invoice_type: input.invoice_type,
        is_first_payment: input.is_first_payment,
        payment_terms: input.payment_terms,
        line_items: lineItems.map((item, idx) => ({
          description: item.description,
          quantity: item.quantity,
          unit_price: item.unit_price,
          total: item.quantity * item.unit_price,
          line_type: input.line_items[idx]?.line_type || 'rent',
        })),
      } as RentalInvoice

      // Emit event for invoice creation
      if (backendInvoice?.id) {
        eventBus.emit('invoice:created', {
          invoiceId: backendInvoice.id,
          invoice: rentalInvoice,
        })
        eventBus.emit('data:refresh:invoices', {})

        // Show success toast
        toast.success(
          {
            key: 'toasts.invoice.created',
            fallback: 'Invoice created successfully',
          },
          {
            timeout: 4000,
          },
        )
      }

      return rentalInvoice
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to create invoice:', error)
      console.error('Error details:', axiosError?.response?.data)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to create invoice'),
        context: 'invoiceApi.createInvoice',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.invoice.createFailed',
          fallback: 'Failed to create invoice',
        },
        {
          timeout: 5000,
        },
      )

      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to create invoice',
      )
    }
  }

  async updateInvoice(input: UpdateInvoiceInput): Promise<RentalInvoice> {
    try {
      const { id, ...payload } = input
      const response = await this.client.put(`/invoices/${id}`, payload)
      const invoice = response.data.data

      // Emit event for invoice update
      eventBus.emit('invoice:updated', {
        invoiceId: id,
        invoice,
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:invoices', {})

      return invoice
    } catch (error: unknown) {
      console.error('Failed to update invoice:', error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to update invoice'),
        context: 'invoiceApi.updateInvoice',
      })
      const axiosError = error as AxiosErrorResponse
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to update invoice',
      )
    }
  }

  async deleteInvoice(id: string): Promise<void> {
    try {
      await this.client.delete(`/invoices/${id}`)

      // Emit data refresh event
      eventBus.emit('data:refresh:invoices', {})
    } catch (error: unknown) {
      console.error('Failed to delete invoice:', error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to delete invoice'),
        context: 'invoiceApi.deleteInvoice',
      })
      const axiosError = error as AxiosErrorResponse
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to delete invoice',
      )
    }
  }

  async sendInvoice(id: string): Promise<RentalInvoice> {
    try {
      const response = await this.client.post(`/invoices/${id}/send`)
      const invoice = response.data.data

      // Emit event for invoice sent
      eventBus.emit('invoice:sent', {
        invoiceId: id,
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:invoices', {})

      // Show success toast
      toast.success(
        {
          key: 'toasts.invoice.sent',
          fallback: 'Invoice sent successfully',
        },
        {
          timeout: 4000,
        },
      )

      return invoice
    } catch (error: unknown) {
      console.error('Failed to send invoice:', error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to send invoice'),
        context: 'invoiceApi.sendInvoice',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.invoice.sendFailed',
          fallback: 'Failed to send invoice',
        },
        {
          timeout: 5000,
        },
      )

      const axiosError = error as AxiosErrorResponse
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to send invoice',
      )
    }
  }

  async updateInvoiceStatus(id: string, status: string): Promise<RentalInvoice> {
    try {
      const response = await this.client.put(`/invoices/${id}/status`, { status })
      const invoice = response.data.data

      // Emit event for invoice update
      eventBus.emit('invoice:updated', {
        invoiceId: id,
        invoice,
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:invoices', {})

      return invoice
    } catch (error: unknown) {
      console.error('Failed to update invoice status:', error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to update invoice status'),
        context: 'invoiceApi.updateInvoiceStatus',
      })
      const axiosError = error as AxiosErrorResponse
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message ||
          'Failed to update invoice status',
      )
    }
  }

  async markInvoicePaid(id: string): Promise<RentalInvoice> {
    try {
      const response = await this.client.post(`/invoices/${id}/mark-paid`)
      const invoice = response.data.data

      // Emit event for invoice paid
      const amount = invoice.total_amount || invoice.amount_due || 0
      eventBus.emit('invoice:paid', {
        invoiceId: id,
        amount,
      })

      // Also emit payment received event
      eventBus.emit('payment:received', {
        paymentId: `invoice-${id}`,
        amount,
        currency: invoice.currency || 'XOF',
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:invoices', {})

      // Show success toast
      toast.success(
        {
          key: 'toasts.invoice.markedAsPaid',
          fallback: 'Invoice marked as paid',
        },
        {
          timeout: 4000,
        },
      )

      return invoice
    } catch (error: unknown) {
      console.error('Failed to mark invoice as paid:', error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to mark invoice as paid'),
        context: 'invoiceApi.markInvoicePaid',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.invoice.markPaidFailed',
          fallback: 'Failed to mark invoice as paid',
        },
        {
          timeout: 5000,
        },
      )

      const axiosError = error as AxiosErrorResponse
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message ||
          'Failed to mark invoice as paid',
      )
    }
  }

  async cancelInvoice(id: string): Promise<RentalInvoice> {
    try {
      const response = await this.client.post(`/invoices/${id}/cancel`)
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to cancel invoice:', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message || 'Failed to cancel invoice',
      )
    }
  }

  async getInvoiceStats(): Promise<any> {
    try {
      const response = await this.client.get('/invoices/stats')
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to fetch invoice stats:', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message ||
          'Failed to fetch invoice stats',
      )
    }
  }

  // Financial API (client-based invoices)
  async createClientInvoice(input: CreateClientInvoiceRequest): Promise<any> {
    try {
      const response = await this.client.post('/invoices', input)
      return response.data
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to create client invoice:', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message ||
          'Failed to create client invoice',
      )
    }
  }

  async updateInvoiceStatusV1(id: string, body: UpdateInvoiceStatusRequest): Promise<any> {
    try {
      const response = await this.client.put(`/invoices/${id}/status`, body)
      return response.data
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to update invoice status (v1):', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message ||
          'Failed to update invoice status',
      )
    }
  }

  // Receipt Generation and Delivery
  // NOTE: Receipt endpoints are not yet implemented in the backend
  // These methods will be enabled once backend endpoints are available:
  // - GET /api/v1/invoices/:id/receipt
  // - POST /api/v1/invoices/:id/receipt/send-email
  // - POST /api/v1/invoices/:id/receipt/send-sms
  // - POST /api/v1/invoices/:id/receipt/send-whatsapp

  async generateReceiptPDF(invoiceId: string): Promise<Blob> {
    throw new Error(
      'Receipt generation is not yet implemented in the backend. Please contact support.',
    )
  }

  async downloadReceiptPDF(invoiceId: string): Promise<void> {
    throw new Error(
      'Receipt download is not yet implemented in the backend. Please contact support.',
    )
  }

  async sendReceiptEmail(invoiceId: string): Promise<void> {
    throw new Error(
      'Receipt email sending is not yet implemented in the backend. Please contact support.',
    )
  }

  async sendReceiptSMS(invoiceId: string): Promise<void> {
    throw new Error(
      'Receipt SMS sending is not yet implemented in the backend. Please contact support.',
    )
  }

  async sendReceiptWhatsApp(invoiceId: string): Promise<void> {
    throw new Error(
      'Receipt WhatsApp sending is not yet implemented in the backend. Please contact support.',
    )
  }

  async getInvoiceSummary(
    filters: {
      property_id?: string
      start_date?: string
      end_date?: string
    } = {},
  ): Promise<InvoiceSummary> {
    try {
      const response = await this.client.get('/reporting/financial-summary', {
        params: filters,
      })
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as AxiosErrorResponse
      console.error('Failed to fetch invoice summary:', error)
      throw new Error(
        (axiosError?.response?.data as { message?: string })?.message ||
          'Failed to fetch invoice summary',
      )
    }
  }

  async getInvoicesCount(filters?: InvoiceFilters): Promise<number> {
    try {
      const response = await this.getInvoices(filters || {})
      return response.data.total || 0
    } catch (error) {
      console.error('Failed to fetch invoices count:', error)
      return 0
    }
  }

  // Invoice Templates (not implemented in backend yet)
  async getTemplates(): Promise<InvoiceTemplate[]> {
    console.warn('⚠️ Invoice templates endpoint not implemented yet')
    return []
  }

  async getTemplateById(id: string): Promise<InvoiceTemplate> {
    console.warn('⚠️ Invoice templates endpoint not implemented yet')
    throw new Error('Invoice templates not implemented yet')
  }

  async createTemplate(
    template: Omit<InvoiceTemplate, 'id' | 'created_at' | 'updated_at'>,
  ): Promise<InvoiceTemplate> {
    console.warn('⚠️ Invoice templates endpoint not implemented yet')
    throw new Error('Invoice templates not implemented yet')
  }

  async updateTemplate(id: string, template: Partial<InvoiceTemplate>): Promise<InvoiceTemplate> {
    console.warn('⚠️ Invoice templates endpoint not implemented yet')
    throw new Error('Invoice templates not implemented yet')
  }

  async deleteTemplate(id: string): Promise<void> {
    console.warn('⚠️ Invoice templates endpoint not implemented yet')
    throw new Error('Invoice templates not implemented yet')
  }

  // Generate invoice based on template
  async generateInvoiceFromTemplate(data: {
    template_id: string
    property_id: string
    renter_id: string
    owner_id: string
    invoice_date: string
    due_date: string
    invoice_type: 'rent' | 'deposit' | 'maintenance' | 'penalty' | 'other'
    monthly_rent?: number
    metadata?: Record<string, unknown>
  }): Promise<RentalInvoice> {
    try {
      // Get template (client-side for now, until backend is ready)
      const { InvoiceTemplateService } = await import('./invoiceTemplateService')
      const template = InvoiceTemplateService.getTemplateById(data.template_id)

      if (!template) {
        throw new Error(`Template with ID ${data.template_id} not found`)
      }

      if (!data.monthly_rent) {
        throw new Error('Monthly rent is required for template-based generation')
      }

      // Generate line items from template
      const lineItems = InvoiceTemplateService.generateLineItemsFromTemplate(
        template,
        data.monthly_rent,
        data.invoice_date,
      )

      // Create invoice input
      const invoiceInput: CreateInvoiceInput = {
        property_id: data.property_id,
        renter_id: data.renter_id,
        owner_id: data.owner_id,
        invoice_date: data.invoice_date,
        due_date: data.due_date,
        invoice_type: data.invoice_type,
        is_first_payment: template.template_type === 'first_payment',
        country_code: template.country_code,
        template_id: template.id,
        line_items: lineItems,
        payment_terms: template.payment_terms,
        metadata: data.metadata,
      }

      // Use the standard create invoice endpoint
      return await this.createInvoice(invoiceInput)
    } catch (error: unknown) {
      const errorMessage = error instanceof Error ? error.message : String(error)
      console.error('Failed to generate invoice from template:', error)
      throw new Error(errorMessage || 'Failed to generate invoice from template')
    }
  }
}

export const invoiceApi = new InvoiceApiService()
