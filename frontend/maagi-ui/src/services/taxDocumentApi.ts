/**
 * A taxpayer's documents and the tax certificates (property tax redesign P0.5b); the owners' tax authorizations, the
 * visit sheet and the owner portal's documents (P0.5b2). Wire is snake_case; amounts in minor units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export type DocumentKind = 'notice' | 'statement' | 'receipt' | 'certificate'
export type DocumentStatus = 'held' | 'missing' | 'requested' | 'received' | 'not_available' | 'not_held'

export interface TaxDocument {
  key: string
  kind: DocumentKind
  fiscal_year: number
  status: DocumentStatus
  dossier_id?: string
  asset_label?: string
  properties?: string
  article_number?: string
  accounting_post?: string
  payment_kind?: 'payment_center' | 'owner'
  paid_on?: string
  amount?: number
  currency?: string
  certificate_kind?: string
  held_by?: string
  file_missing?: boolean
  requested_from?: 'owner' | 'tax_office'
  requested_at?: string
  request_id?: string
  reason?: string
  owner_file_id?: string
  owner_note?: string
  received_at?: string
}

export interface CertificateKind {
  code: string
  name: Record<string, string>
  issuer: Record<string, string>
  requirements: Record<string, string[]>
  days_to_issue: number
  default_year: number
  blocked: boolean
}

export interface TaxCertificate {
  id: string
  kind: string
  fiscal_year: number
  issued_on?: string
  issuing_office: string
  valid_until?: string
  valid: boolean
  file_id?: string
  notes: string
  created_at: string
}

export interface TaxpayerDocuments {
  taxpayer_profile_id: string
  owner_id: string
  owner_name: string
  owner_salutation?: string
  owner_code: string
  from_year: number
  to_year: number
  unpaid_due: number
  documents: TaxDocument[]
  counts: Partial<Record<DocumentStatus, number>>
  certificate_kinds: CertificateKind[]
  certificates: TaxCertificate[]
  authorization: TaxAuthorization | null
}

export interface TaxAuthorization {
  id: string
  taxpayer_profile_id: string
  owner_id: string
  kinds: DocumentKind[]
  source: 'contract' | 'owner_portal'
  status: 'proposed' | 'approved' | 'revoked'
  engagement_id?: string
  contract_signed_on?: string
  valid_from: string
  valid_to?: string
  file_id?: string
  approved_at?: string
  revoked_at?: string
  created_at: string
}

export interface AuthorizationBody {
  taxpayer_profile_id: string
  kinds: DocumentKind[]
  source: 'contract' | 'owner_portal'
  contract_signed_on?: string
  valid_from?: string
  valid_to?: string
  file_id?: string
}

export interface OfficeVisitTaxpayer {
  taxpayer_profile_id: string
  owner_name: string
  owner_salutation?: string
  owner_code: string
  account_number: string
  assets: { label: string; reference: string; properties: string }[]
  documents: TaxDocument[]
  authorization: TaxAuthorization | null
}

export interface OfficeVisit {
  accounting_post: string
  generated_at: string
  taxpayers: OfficeVisitTaxpayer[]
}

export interface OwnerTaxDocuments {
  taxpayers: { taxpayer_profile_id: string; requested: TaxDocument[]; held: TaxDocument[] }[]
  authorizations: TaxAuthorization[]
}

export interface OwnerTaxReportFile {
  dossier_id: string
  asset_label: string
  properties: string
  article_number: string
  assessed: number
  estimated: boolean
  paid: { total: number; from_reserve: number; by_owner: number; credits_withholding: number; credits_relief: number }
  remaining: number
  arrears: number
  overdue_amount: number
  next_due_date?: string
  next_due_amount: number
  catch_up_date?: string
  catch_up_amount: number
  reasons: string[]
  owner_note: string
  payments: { date: string; amount: number; source: string; receipt_number?: string }[]
}

export interface OwnerTaxReport {
  owner_id: string
  owner_name: string
  owner_salutation?: string
  owner_code: string
  fiscal_year: number
  currency: string
  schedule: 'quarterly' | 'half_yearly'
  generated_at: string
  files: OwnerTaxReportFile[]
  totals: { assessed: number; paid: number; credits: number; remaining: number; arrears: number; overdue: number }
  reserve_available: number
  set_asides: { month: string; amount: number; shortfall: number }[]
  set_aside_total: number
  next_due: { dossier_id: string; asset_label: string; due_date: string; amount: number }[]
  documents: { held: number; being_collected: number; missing: number; not_available: number }
  certificates: { kind: string; name: Record<string, string>; fiscal_year: number; valid_until?: string; valid: boolean }[]
  services: { service: string; description: string; performed_on: string; quantity: number; amount: number }[]
  services_total: number
}

export interface OwnerTaxReportRecord {
  id: string
  fiscal_year: number
  period_key: string
  trigger: 'schedule' | 'on_demand'
  document_id?: string
  sent_at?: string
  sent_to?: string
  created_at: string
  pdf_url?: string
  pdf_status?: string
}

export interface OwnerTaxReportView {
  report: OwnerTaxReport
  history: OwnerTaxReportRecord[]
  pdf_url?: string
}

export interface DocumentPackQuery {
  from_year?: number
  to_year?: number
  kinds?: DocumentKind[]
  lang?: string
}

function normalizeReport(v: OwnerTaxReportView): OwnerTaxReportView {
  const r = v.report
  return {
    ...v,
    history: v.history ?? [],
    report: {
      ...r,
      files: (r.files ?? []).map((f) => ({ ...f, reasons: f.reasons ?? [], payments: f.payments ?? [] })),
      set_asides: r.set_asides ?? [],
      next_due: r.next_due ?? [],
      certificates: r.certificates ?? [],
      services: r.services ?? []
    }
  }
}

/** Saves a downloaded file (a ZIP pack) under its server-given name. */
function saveBlob(data: Blob, disposition: string | undefined, fallback: string): void {
  const match = /filename="([^"]+)"/.exec(disposition ?? '')
  const url = URL.createObjectURL(data)
  const a = document.createElement('a')
  a.href = url
  a.download = match?.[1] ?? fallback
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

/** A download that failed carries its JSON error as a blob: read it back so the error code reaches the screen. */
async function rethrowBlobError(err: unknown): Promise<never> {
  const e = err as { response?: { data?: unknown } }
  if (e.response?.data instanceof Blob) {
    try {
      e.response.data = JSON.parse(await e.response.data.text())
    } catch {
      // not JSON: leave it
    }
  }
  throw err
}

function packParams(q: DocumentPackQuery): Record<string, string | number | undefined> {
  return { from_year: q.from_year || undefined, to_year: q.to_year || undefined, kinds: q.kinds?.length ? q.kinds.join(',') : undefined, lang: q.lang }
}

export type TaxServiceCode = 'history_reconstruction' | 'history_year' | 'document_collection' | 'certificate' | 'representation'

export interface TaxServicePrice {
  service: TaxServiceCode
  unit: 'once' | 'year' | 'visit' | 'certificate' | 'case'
  amount: number
  currency: string
  signed?: boolean
  signed_on?: string
}

export interface OwnerTaxServices {
  owner_id: string
  signed_on?: string
  services: TaxServicePrice[]
}

export interface TaxServiceItem {
  id: string
  owner_id: string
  taxpayer_profile_id?: string
  service: TaxServiceCode
  fiscal_year: number
  quantity: number
  unit_amount: number
  amount: number
  currency: string
  description: string
  performed_on: string
  charged: boolean
  created_at: string
}

export interface TaxServiceReportRow {
  owner_id?: string
  owner_name: string
  owner_salutation?: string
  owner_code: string
  work: Partial<Record<TaxServiceCode, number>>
  fees: number
  minutes: number
  tasks_done: number
  fee_per_hour: number
  unassigned?: boolean
}

export interface TaxServiceReport {
  fiscal_year: number
  currency: string
  rows: TaxServiceReportRow[]
  fees: number
  minutes: number
}

export interface ArrearsPlan {
  id: string
  taxpayer_profile_id: string
  owner_id: string
  reference: string
  agreed_on: string
  total: number
  currency: string
  file_id?: string
  notes: string
  status: 'active' | 'cancelled'
  progress: {
    covered: number
    paid: number
    overdue: number
    dates: { date: string; amount: number; remaining: number; overdue: boolean }[]
    next_date?: string
    next_amount: number
  }
  created_at: string
}

export interface ArrearsPlans {
  fiscal_year: number
  arrears: number
  plans: ArrearsPlan[]
}

export type DocumentAction = 'request_at_office' | 'request_from_owner' | 'send_back' | 'mark_not_available' | 'reset'

export interface CertificateBody {
  taxpayer_profile_id?: string
  kind: string
  fiscal_year: number
  issued_on?: string
  issuing_office?: string
  valid_until?: string
  file_id?: string
  notes?: string
}

function normalize(d: TaxpayerDocuments): TaxpayerDocuments {
  return {
    ...d,
    documents: d.documents ?? [],
    counts: d.counts ?? {},
    certificate_kinds: d.certificate_kinds ?? [],
    certificates: d.certificates ?? [],
    authorization: d.authorization ?? null
  }
}

function normalizeOwner(d: OwnerTaxDocuments): OwnerTaxDocuments {
  return {
    taxpayers: (d.taxpayers ?? []).map((tp) => ({ ...tp, requested: tp.requested ?? [], held: tp.held ?? [] })),
    authorizations: d.authorizations ?? []
  }
}

export const taxDocumentApi = {
  async get(profileId: string, fromYear?: number): Promise<TaxpayerDocuments> {
    const response = await apiClient.get<ApiResponse<TaxpayerDocuments>>(`/tax/accounts/${profileId}/documents`, {
      params: { from_year: fromYear || undefined }
    })
    return normalize(handleApiResponse(response))
  },

  async update(
    profileId: string,
    body: { action: DocumentAction; keys: string[]; reason?: string; note?: string; from_year?: number }
  ): Promise<TaxpayerDocuments> {
    const response = await apiClient.patch<ApiResponse<TaxpayerDocuments>>(`/tax/accounts/${profileId}/documents`, body)
    return normalize(handleApiResponse(response))
  },

  async createCertificate(body: CertificateBody): Promise<TaxCertificate> {
    const response = await apiClient.post<ApiResponse<TaxCertificate>>('/tax/certificates', body)
    return handleApiResponse(response)
  },

  async updateCertificate(id: string, body: Partial<CertificateBody>): Promise<TaxCertificate> {
    const response = await apiClient.patch<ApiResponse<TaxCertificate>>(`/tax/certificates/${id}`, body)
    return handleApiResponse(response)
  },

  async deleteCertificate(id: string): Promise<void> {
    const response = await apiClient.delete<ApiResponse<unknown>>(`/tax/certificates/${id}`)
    handleApiResponse(response)
  },

  async createAuthorization(body: AuthorizationBody): Promise<TaxAuthorization> {
    const response = await apiClient.post<ApiResponse<TaxAuthorization>>('/tax/authorizations', body)
    return handleApiResponse(response)
  },

  async revokeAuthorization(id: string): Promise<TaxAuthorization> {
    const response = await apiClient.patch<ApiResponse<TaxAuthorization>>(`/tax/authorizations/${id}`, { action: 'revoke' })
    return handleApiResponse(response)
  },

  async officeVisit(accountingPost: string): Promise<OfficeVisit> {
    const response = await apiClient.get<ApiResponse<OfficeVisit>>('/tax/office-visits', { params: { accounting_post: accountingPost || 'none' } })
    const v = handleApiResponse(response)
    return {
      ...v,
      taxpayers: (v.taxpayers ?? []).map((tp) => ({ ...tp, assets: tp.assets ?? [], documents: tp.documents ?? [], authorization: tp.authorization ?? null }))
    }
  },

  async myDocuments(): Promise<OwnerTaxDocuments> {
    const response = await apiClient.get<ApiResponse<OwnerTaxDocuments>>('/owners/me/tax/documents')
    return normalizeOwner(handleApiResponse(response))
  },

  async answerMyDocument(body: {
    taxpayer_profile_id: string
    key: string
    action: 'upload' | 'not_held'
    file_id?: string
    note?: string
  }): Promise<OwnerTaxDocuments> {
    const response = await apiClient.patch<ApiResponse<OwnerTaxDocuments>>('/owners/me/tax/documents', body)
    return normalizeOwner(handleApiResponse(response))
  },

  async myDocumentFile(taxpayerProfileId: string, key: string): Promise<string> {
    const response = await apiClient.get<ApiResponse<{ url: string; expires_at: string }>>('/owners/me/tax/documents/file', {
      params: { taxpayer_profile_id: taxpayerProfileId, key }
    })
    return handleApiResponse(response).url
  },

  async ownerReport(ownerId: string, fiscalYear?: number): Promise<OwnerTaxReportView> {
    const response = await apiClient.get<ApiResponse<OwnerTaxReportView>>('/tax/owner-reports', { params: { owner_id: ownerId, fiscal_year: fiscalYear || undefined } })
    return normalizeReport(handleApiResponse(response))
  },

  async printOwnerReport(ownerId: string, fiscalYear: number, send: boolean): Promise<OwnerTaxReportRecord> {
    const response = await apiClient.post<ApiResponse<OwnerTaxReportRecord>>('/tax/owner-reports', { owner_id: ownerId, fiscal_year: fiscalYear, send })
    return handleApiResponse(response)
  },

  async ownerReportFile(reportId: string, ownerId: string): Promise<string> {
    const response = await apiClient.get<ApiResponse<{ url: string }>>(`/tax/owner-reports/${reportId}/file`, { params: { owner_id: ownerId } })
    return handleApiResponse(response).url
  },

  async downloadDocumentPack(profileId: string, q: DocumentPackQuery): Promise<void> {
    const response = await apiClient
      .get(`/tax/accounts/${profileId}/document-pack`, { params: packParams(q), responseType: 'blob' })
      .catch(rethrowBlobError)
    saveBlob(response.data as Blob, response.headers['content-disposition'] as string | undefined, 'documents.zip')
  },

  async myReport(fiscalYear?: number): Promise<OwnerTaxReportView> {
    const response = await apiClient.get<ApiResponse<OwnerTaxReportView>>('/owners/me/tax/report', { params: { fiscal_year: fiscalYear || undefined } })
    return normalizeReport(handleApiResponse(response))
  },

  async downloadMyDocumentPack(profileId: string, q: DocumentPackQuery): Promise<void> {
    const response = await apiClient
      .get('/owners/me/tax/document-pack', { params: { taxpayer_profile_id: profileId, ...packParams(q) }, responseType: 'blob' })
      .catch(rethrowBlobError)
    saveBlob(response.data as Blob, response.headers['content-disposition'] as string | undefined, 'documents.zip')
  },

  async servicePrices(): Promise<TaxServicePrice[]> {
    const response = await apiClient.get<ApiResponse<TaxServicePrice[]>>('/tax/service-prices')
    return handleApiResponse(response) ?? []
  },

  async setServicePrices(prices: { service: TaxServiceCode; amount: number }[]): Promise<TaxServicePrice[]> {
    const response = await apiClient.put<ApiResponse<TaxServicePrice[]>>('/tax/service-prices', { prices })
    return handleApiResponse(response) ?? []
  },

  async ownerServices(ownerId: string): Promise<OwnerTaxServices> {
    const response = await apiClient.get<ApiResponse<OwnerTaxServices>>('/tax/owner-services', { params: { owner_id: ownerId } })
    const v = handleApiResponse(response)
    return { ...v, services: v.services ?? [] }
  },

  async setOwnerServices(body: { owner_id: string; signed_on?: string; services: { service: TaxServiceCode; amount: number }[] }): Promise<OwnerTaxServices> {
    const response = await apiClient.put<ApiResponse<OwnerTaxServices>>('/tax/owner-services', body)
    const v = handleApiResponse(response)
    return { ...v, services: v.services ?? [] }
  },

  async serviceItems(q: { owner_id?: string; fiscal_year?: number }): Promise<TaxServiceItem[]> {
    const response = await apiClient.get<ApiResponse<TaxServiceItem[]>>('/tax/service-items', { params: q })
    return handleApiResponse(response) ?? []
  },

  async recordWork(body: {
    owner_id: string
    taxpayer_profile_id?: string
    service: TaxServiceCode
    quantity?: number
    description?: string
    performed_on?: string
  }): Promise<TaxServiceItem> {
    const response = await apiClient.post<ApiResponse<TaxServiceItem>>('/tax/service-items', body)
    return handleApiResponse(response)
  },

  async deleteWork(id: string): Promise<void> {
    const response = await apiClient.delete<ApiResponse<unknown>>(`/tax/service-items/${id}`)
    handleApiResponse(response)
  },

  async serviceReport(fiscalYear?: number): Promise<TaxServiceReport> {
    const response = await apiClient.get<ApiResponse<TaxServiceReport>>('/tax/service-report', { params: { fiscal_year: fiscalYear || undefined } })
    const v = handleApiResponse(response)
    return { ...v, rows: v.rows ?? [] }
  },

  async recordOfficeVisit(accountingPost: string, visitedOn?: string): Promise<{ taxpayers: number; recorded: number }> {
    const response = await apiClient.post<ApiResponse<{ taxpayers: number; recorded: number }>>('/tax/office-visits', {
      accounting_post: accountingPost === 'none' ? '' : accountingPost,
      visited_on: visitedOn
    })
    return handleApiResponse(response)
  },

  async arrearsPlans(profileId: string): Promise<ArrearsPlans> {
    const response = await apiClient.get<ApiResponse<ArrearsPlans>>(`/tax/accounts/${profileId}/arrears-plans`)
    const v = handleApiResponse(response)
    return { ...v, plans: (v.plans ?? []).map((p) => ({ ...p, progress: { ...p.progress, dates: p.progress?.dates ?? [] } })) }
  },

  async createArrearsPlan(body: {
    taxpayer_profile_id: string
    reference?: string
    agreed_on: string
    dates: { due_date: string; amount: number }[]
    file_id?: string
    notes?: string
  }): Promise<ArrearsPlan> {
    const response = await apiClient.post<ApiResponse<ArrearsPlan>>('/tax/arrears-plans', body)
    return handleApiResponse(response)
  },

  async updateArrearsPlan(id: string, body: { action: 'cancel' | 'update'; reference?: string; notes?: string; file_id?: string }): Promise<ArrearsPlan> {
    const response = await apiClient.patch<ApiResponse<ArrearsPlan>>(`/tax/arrears-plans/${id}`, body)
    return handleApiResponse(response)
  },

  async decideMyAuthorization(id: string, action: 'approve' | 'revoke'): Promise<TaxAuthorization> {
    const response = await apiClient.patch<ApiResponse<TaxAuthorization>>(`/owners/me/tax/authorizations/${id}`, { action })
    return handleApiResponse(response)
  }
}
