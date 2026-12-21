/**
 * Waiting for a document's PDF.
 *
 * Generating or regenerating a document runs as a background job. The API
 * waits a few seconds for it; when the PDF isn't ready by then it answers
 * 202 with `status: "rendering"` and the screen shows "Preparing the PDF…".
 *
 * `waitForDocumentReady` resolves when the PDF is ready and rejects when the
 * render failed. It listens for the `document.rendered` and
 * `document.render_failed` notices on the notifications stream, and reads the
 * document's revisions every few seconds in case a notice is missed.
 *
 * A screen waits at most `timeoutMs`; it then gets DocumentStillPreparingError
 * and tells the user the PDF is on its way. The document stays watched: when
 * it is ready (or fails) a toast says so, with a download action.
 */

import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { useToast } from '@/composables/useToast'
import { translate } from '@/i18n/enhancedI18n'
import { apiErrorMessage } from '@/utils/apiErrorMessage'

export const DEFAULT_SCREEN_WAIT_MS = 60_000
/** How long a document stays watched after the screen stopped waiting. */
const BACKGROUND_WATCH_MS = 10 * 60_000
const POLL_INTERVAL_MS = 3_000

export class DocumentStillPreparingError extends Error {
  readonly documentId: string
  constructor(documentId: string) {
    super('The PDF is still being prepared')
    this.name = 'DocumentStillPreparingError'
    this.documentId = documentId
  }
}

export class DocumentRenderFailedError extends Error {
  /** A render failure code (render_timeout, render_failed, render_template_error). */
  readonly code: string
  constructor(code: string) {
    super('The PDF could not be prepared')
    this.name = 'DocumentRenderFailedError'
    this.code = code || 'render_failed'
  }
}

export interface RenderTarget {
  documentId: string
  documentNumber?: string
  /** The revision being rendered; when unknown, the document's latest. */
  revision?: number
}

/** One render of a document (GET /documents/:id/revisions), newest first. */
export interface DocumentRevision {
  revision: number
  status: 'rendering' | 'ready' | 'failed'
  reason: 'first_issue' | 'regenerate' | 'existing'
  template_version: number
  failure_code?: string
  created_at: string
  updated_at: string
}

interface Watch {
  target: RenderTarget
  screens: Array<{ resolve: () => void; reject: (err: Error) => void }>
  /** Set once no screen waits any more: the user is told by toast. */
  background: boolean
  expiresAt: number
}

const client = createApiClient({ timeout: 15000 })
const watches = new Map<string, Watch>()
let source: EventSource | null = null
let pollTimer: ReturnType<typeof setInterval> | null = null

function token(): string | null {
  return localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
}

function openStream(): void {
  if (source || typeof EventSource === 'undefined') return
  const tk = token()
  if (!tk) return
  source = new EventSource(`/api/v1/realtime/sse/notifications?token=${encodeURIComponent(tk)}`)
  source.onmessage = (event: MessageEvent) => {
    try {
      const payload = JSON.parse(event.data) as { type?: string; data?: Record<string, unknown> }
      const documentId = String(payload.data?.document_id ?? '')
      const revision = Number(payload.data?.revision ?? 0)
      if (payload.type === 'document.rendered') settle(documentId, revision, null)
      if (payload.type === 'document.render_failed') {
        settle(documentId, revision, String(payload.data?.failure_code ?? 'render_failed'))
      }
    } catch {
      // Not a document notice
    }
  }
  // EventSource reconnects by itself; the poll covers the gap.
}

function startPolling(): void {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    void pollAll()
  }, POLL_INTERVAL_MS)
}

function stopIfIdle(): void {
  if (watches.size > 0) return
  source?.close()
  source = null
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = null
}

/** The document's renders, newest first. */
export async function listDocumentRevisions(documentId: string): Promise<DocumentRevision[]> {
  return latestRevisions(documentId)
}

async function latestRevisions(documentId: string): Promise<DocumentRevision[]> {
  const response = await client.get<ApiResponse<{ revisions: DocumentRevision[] }>>(
    `/documents/${documentId}/revisions`
  )
  return handleApiResponse(response).revisions ?? []
}

async function pollAll(): Promise<void> {
  const now = Date.now()
  for (const [documentId, watch] of watches) {
    if (watch.background && now > watch.expiresAt) {
      watches.delete(documentId)
      continue
    }
    try {
      const revisions = await latestRevisions(documentId)
      const rev = watch.target.revision
        ? revisions.find((r) => r.revision === watch.target.revision)
        : revisions[0]
      if (!rev || rev.status === 'rendering') continue
      settle(documentId, rev.revision, rev.status === 'failed' ? rev.failure_code || 'render_failed' : null)
    } catch {
      // Try again on the next round
    }
  }
  stopIfIdle()
}

/** Ends the watch of a document: failureCode null means its PDF is ready. */
function settle(documentId: string, revision: number, failureCode: string | null): void {
  const watch = watches.get(documentId)
  if (!watch) return
  if (watch.target.revision && revision && revision < watch.target.revision) return
  watches.delete(documentId)
  for (const screen of watch.screens) {
    if (failureCode) screen.reject(new DocumentRenderFailedError(failureCode))
    else screen.resolve()
  }
  if (watch.background) notifyInBackground(watch.target, failureCode)
  stopIfIdle()
}

function notifyInBackground(target: RenderTarget, failureCode: string | null): void {
  const toast = useToast()
  const name = target.documentNumber || translate('documents.rendering.thisDocument')
  if (failureCode) {
    toast.error(renderFailureMessage(failureCode), translate('documents.rendering.failedTitle', { name }))
    return
  }
  toast.success(translate('documents.rendering.readyMessage'), translate('documents.rendering.readyTitle', { name }), {
    duration: 15000,
    action: {
      label: translate('documents.rendering.download'),
      onClick: () => {
        void openDocumentPdf(target.documentId)
      }
    }
  })
}

/** The user-facing reason for a render failure code. */
export function renderFailureMessage(code: string): string {
  const key = `documents.renderFailures.reasons.${code}`
  const text = translate(key)
  return text === key ? translate('documents.renderFailures.reasons.render_failed') : text
}

/**
 * The message for an error from generating a document: the PDF still on its
 * way, a failed render's reason, or the API error's translated code.
 */
export function documentErrorMessage(
  err: unknown,
  t: (key: string, params?: Record<string, unknown>) => string,
  fallbackKey: string,
): string {
  if (err instanceof DocumentStillPreparingError) return t('documents.rendering.stillPreparing')
  if (err instanceof DocumentRenderFailedError) return renderFailureMessage(err.code)
  return apiErrorMessage(err, t, fallbackKey)
}

/**
 * Opens a generated document's PDF. Right after a click the browser allows a
 * new tab; after a wait for the PDF it would block it, so a toast offers the
 * download instead.
 */
export function openGeneratedPdf(url: string, opts: { afterWait: boolean; name?: string }): void {
  if (!opts.afterWait) {
    window.open(url, '_blank', 'noopener')
    return
  }
  const name = opts.name || translate('documents.rendering.thisDocument')
  useToast().success(translate('documents.rendering.readyMessage'), translate('documents.rendering.readyTitle', { name }), {
    duration: 15000,
    action: { label: translate('documents.rendering.download'), onClick: () => window.open(url, '_blank', 'noopener') }
  })
}

/** A fresh download link for the document's current PDF. */
export async function documentDownloadUrl(documentId: string): Promise<string> {
  const response = await client.get<ApiResponse<{ url: string }>>(`/documents/${documentId}/presigned`)
  return handleApiResponse(response).url
}

export async function openDocumentPdf(documentId: string): Promise<void> {
  const url = await documentDownloadUrl(documentId)
  window.open(url, '_blank')
}

/**
 * Waits until the document's PDF is ready. Rejects with
 * DocumentRenderFailedError when the render failed, or
 * DocumentStillPreparingError after timeoutMs (the document then stays
 * watched and a toast tells the user when it is ready).
 */
export function waitForDocumentReady(target: RenderTarget, timeoutMs = DEFAULT_SCREEN_WAIT_MS): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    let watch = watches.get(target.documentId)
    if (!watch) {
      watch = { target, screens: [], background: false, expiresAt: 0 }
      watches.set(target.documentId, watch)
    }
    watch.background = false
    let done = false
    const screen = {
      resolve: () => {
        done = true
        clearTimeout(timer)
        resolve()
      },
      reject: (err: Error) => {
        done = true
        clearTimeout(timer)
        reject(err)
      }
    }
    const timer = setTimeout(() => {
      if (done) return
      const current = watches.get(target.documentId)
      if (current) {
        current.screens = current.screens.filter((s) => s !== screen)
        if (current.screens.length === 0) {
          current.background = true
          current.expiresAt = Date.now() + BACKGROUND_WATCH_MS
        }
      }
      reject(new DocumentStillPreparingError(target.documentId))
    }, timeoutMs)
    watch.screens.push(screen)
    openStream()
    startPolling()
  })
}

/** Test hook: forget every watch and close the stream. */
export function resetDocumentRenderWatches(): void {
  watches.clear()
  stopIfIdle()
}
