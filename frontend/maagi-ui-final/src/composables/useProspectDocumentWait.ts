/**
 * Wait for a document the backend auto-generates after a prospect-stage transition
 * (e.g. proposal_invoice on `approved`, invoice on `lease_created`).
 *
 * Mirrors the maagi-ui PoC's sequence:
 *   1. Open a WS connection and subscribe to `document.generated` events for
 *      the target prospect.
 *   2. Trigger the transition (caller responsibility — call this BEFORE the
 *      transition to avoid missing the event on fast generations).
 *   3. If the event arrives → resolve with the matching document(s).
 *   4. If the 10s timeout fires → poll `GET /documents?related_entity=prospect:<id>`
 *      and resolve with whatever it returns.
 *
 * Backend topic: `document.generated`
 * Backend filter: `data.related_entity === "prospect:<id>"` (also accepts `entity_ref`)
 */
import { useAuthStore } from '@/stores/auth'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'

interface WaitOptions {
  /** Optional document_type filter (e.g. "proposal_invoice", "invoice"). */
  documentType?: string
  /** Timeout in ms before falling back to a documents-list poll. Default 10s. */
  timeoutMs?: number
}

function buildWsUrl(token: string): string {
  if (import.meta.env.DEV) {
    return `ws://localhost:8080/ws?token=${encodeURIComponent(token)}`
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}/ws?token=${encodeURIComponent(token)}`
}

export function waitForProspectDocument(
  prospectId: string,
  options: WaitOptions = {},
): Promise<GeneratedDocument[]> {
  const { documentType, timeoutMs = 10000 } = options
  const entityRef = `prospect:${prospectId}`

  return new Promise((resolve) => {
    let resolved = false
    let ws: WebSocket | null = null
    let timer: ReturnType<typeof setTimeout> | null = null

    const finish = (docs: GeneratedDocument[]) => {
      if (resolved) return
      resolved = true
      if (timer) clearTimeout(timer)
      if (ws && ws.readyState === WebSocket.OPEN) ws.close()
      resolve(docs)
    }

    const fallbackPoll = async () => {
      try {
        const res = await documentApi.listDocuments({
          related_entity: entityRef,
          limit: 5,
          sort_by: 'created_at',
          sort_order: 'desc',
        })
        let docs = res.documents || []
        if (documentType) docs = docs.filter((d) => d.document_type === documentType)
        finish(docs)
      } catch {
        finish([])
      }
    }

    // Open a dedicated WS just for this wait window. Closes on resolve/timeout.
    try {
      const token = useAuthStore().accessToken
      if (!token) {
        // No auth → skip WS, just poll on timeout.
        timer = setTimeout(fallbackPoll, timeoutMs)
        return
      }
      ws = new WebSocket(buildWsUrl(token))

      ws.onopen = () => {
        try {
          ws!.send(JSON.stringify({ type: 'subscribe', topic: 'document.generated' }))
        } catch { /* tolerated */ }
      }

      ws.onmessage = async (event) => {
        try {
          const raw = String(event.data || '')
          const lines = raw.split('\n').filter((l) => l.trim())
          for (const line of lines) {
            const msg = JSON.parse(line) as {
              type?: string
              topic?: string
              data?: { related_entity?: string; entity_ref?: string; id?: string; document_id?: string; document_type?: string }
            }
            if (msg.type !== 'event' || msg.topic !== 'document.generated') continue
            const d = msg.data || {}
            const matchesEntity = d.related_entity === entityRef || d.entity_ref === entityRef
            const matchesType = !documentType || d.document_type === documentType
            if (!matchesEntity || !matchesType) continue

            // Event arrived. Fetch the document details so the modal has the
            // full record (download_url, presigned, etc.).
            const docId = d.id || d.document_id
            if (!docId) {
              finish([])
              return
            }
            try {
              const full = await documentApi.getDocument(docId)
              finish(full ? [full] : [])
            } catch {
              // Couldn't fetch full doc — return the partial event payload
              // shaped as a document so the modal can still render something.
              finish([d as unknown as GeneratedDocument])
            }
            return
          }
        } catch { /* tolerated — non-JSON frames, keepalives, etc. */ }
      }

      ws.onerror = () => {
        // WS broke — just rely on the timeout poll.
      }
    } catch {
      // Couldn't even construct the WS → poll on timeout.
    }

    timer = setTimeout(fallbackPoll, timeoutMs)
  })
}
