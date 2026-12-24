import { api, isApiError } from '@/lib/api'

/** How often, and for how long, to ask for a PDF still being prepared. */
const RETRY_MS = 3000
const TRIES = 20

interface Generated {
  document_id: string
  status?: string
  download_url?: string
}

/**
 * The lease agreement as a PDF link: POST /documents/generate (the server
 * fills the contract from the lease; French, as the old app asks), then the
 * presigned link, which answers 503 while the PDF is still being prepared.
 */
export async function leaseAgreementUrl(leaseId: string, title: string, wait = RETRY_MS) {
  const doc = await api.post<Generated>('/documents/generate', {
    document_type: 'lease',
    title,
    language: 'fr',
    entity_ref: `lease:${leaseId}`,
    data: {},
  })
  if (doc.download_url && doc.status !== 'rendering') return doc.download_url
  for (let attempt = 1; ; attempt++) {
    try {
      const path = `/documents/${encodeURIComponent(doc.document_id)}/presigned`
      return (await api.get<{ url: string }>(path)).url
    } catch (error) {
      if (!isApiError(error) || error.status !== 503 || attempt >= TRIES) throw error
    }
    await new Promise((resolve) => setTimeout(resolve, wait))
  }
}

export function agreementErrorKey(error: unknown): string {
  const status = isApiError(error) ? error.status : 0
  const E = 'leases.detail.more.agreementErrors'
  if (status === 403) return `${E}.forbidden`
  if (status === 404) return `${E}.noTemplate`
  if (status === 503) return `${E}.preparing`
  return `${E}.generic`
}
