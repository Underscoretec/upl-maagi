/**
 * OCR API service — thin wrapper around the generic OCR endpoints.
 *
 * Backend endpoints (see internal/shared/infrastructure/ocr/http/handler.go):
 *   POST   /api/v1/ocr/extract           Synchronous extraction (small files)
 *   POST   /api/v1/ocr/jobs               Async job submission (larger files)
 *   GET    /api/v1/ocr/jobs/:id           Poll job status
 *   GET    /api/v1/ocr/cache              Cache lookup
 *
 * When the backend feature flag `OCREnabled` is off, every endpoint responds
 * with `404 { error: "feature_disabled" }`. Callers should treat that as a
 * "quietly hide OCR UI" signal — never as a hard error.
 */
import type { AxiosProgressEvent } from 'axios'
import { apiClient } from './apiClient'

// ---------------------------------------------------------------------------
// Wire shapes
// ---------------------------------------------------------------------------

/**
 * Sync extraction result (matches Go `providers.ExtractResponse`).
 *
 * `fields` may be one of:
 *   - `Record<string, unknown>`                       — raw values
 *   - `Record<string, {value, confidence}>`           — POC-shaped map
 * We normalise both in `parseOcrFields()`.
 */
export interface OcrExtractResponse {
  fields: Record<string, unknown>
  raw_text?: string
  provider?: string
  pages?: number
  language?: string
  latency_ms?: number
}

export interface OcrField {
  name: string
  value: unknown
  confidence: number
}

/** Sentinel error thrown when OCR is disabled on the backend. */
export class OcrFeatureDisabledError extends Error {
  constructor() {
    super('OCR is not enabled for this tenant')
    this.name = 'OcrFeatureDisabledError'
  }
}

/**
 * Sentinel error thrown when the OCR sidecar (e.g. the PaddleOCR worker
 * container) is unreachable from the API. Symptom: 5xx with a DNS-lookup or
 * connection-refused message referencing the provider URL. Common in dev
 * environments where the sidecar container isn't running (notably on ARM
 * Macs where the PaddleOCR image isn't supported). Consumers should treat
 * this like `OcrFeatureDisabledError` for UX purposes — degrade to plain
 * attachment, no auto-fill — but persist the attachment that already
 * uploaded successfully.
 */
export class OcrServiceUnavailableError extends Error {
  constructor() {
    super('OCR service is currently unavailable')
    this.name = 'OcrServiceUnavailableError'
  }
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function unwrap<T>(response: { data: { data?: T; success?: boolean } & T }): T {
  const body = response.data
  if (body && typeof body === 'object' && 'data' in body && body.data !== undefined) {
    return body.data as T
  }
  return body as T
}

function is404FeatureDisabled(err: unknown): boolean {
  const e = err as {
    response?: { status?: number; data?: { error?: string } }
  }
  return (
    e?.response?.status === 404 &&
    (e.response.data?.error === 'feature_disabled' ||
      // Some deployments may proxy 404s without the body intact.
      !e.response.data)
  )
}

/**
 * Detect the "OCR sidecar unreachable" failure mode. Backend returns 5xx with
 * a `details` string containing the Go HTTP client's network error (DNS
 * lookup failure, connection refused, etc.). Match conservatively on the
 * patterns that indicate the upstream provider couldn't be reached.
 */
function isUpstreamUnavailable(err: unknown): boolean {
  const e = err as {
    response?: { status?: number; data?: { details?: string; message?: string } }
  }
  const status = e?.response?.status
  if (status !== 500 && status !== 502 && status !== 503 && status !== 504) return false
  const details = (e?.response?.data?.details ?? '') + ' ' + (e?.response?.data?.message ?? '')
  return (
    /no such host/i.test(details) ||
    /connection refused/i.test(details) ||
    /dial tcp/i.test(details) ||
    /context deadline exceeded/i.test(details) ||
    /extraction failed/i.test(details) // selfhosted_paddleocr extraction failed: ...
  )
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

/**
 * Upload a raw file via the generic files endpoint.
 *
 * Backend: `POST /api/v1/files` (multipart/form-data, field name "file").
 * Returns the uploaded file's UUID, which is what OCR and expense-receipt
 * endpoints consume.
 */
async function uploadFile(
  file: File,
  opts?: {
    onProgress?: (pct: number) => void
    category?: string
    entityType?: string
    entityId?: string
  },
): Promise<string> {
  const form = new FormData()
  form.append('file', file)
  if (opts?.category) form.append('category', opts.category)
  if (opts?.entityType) form.append('entity_type', opts.entityType)
  if (opts?.entityId) form.append('entity_id', opts.entityId)

  const response = await apiClient.post('/files', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (e: AxiosProgressEvent) => {
      if (opts?.onProgress && e.total) {
        opts.onProgress(Math.round((e.loaded * 100) / e.total))
      }
    },
  })
  const data = unwrap<{ file?: { id?: string }; id?: string }>(response)
  const id = data.file?.id ?? data.id
  if (!id) throw new Error('File upload returned no id')
  return id
}

/**
 * Submit a file for synchronous OCR extraction.
 *
 * Throws:
 *   - `OcrFeatureDisabledError` — backend has OCR turned off.
 *   - `OcrServiceUnavailableError` — backend has OCR enabled but the upstream
 *     provider (e.g. PaddleOCR sidecar) is unreachable. UX-equivalent to
 *     "disabled" but worth distinguishing for clearer telemetry / messaging.
 *   - Other errors bubble up unchanged.
 */
async function extractSync(
  fileId: string,
  documentType: string,
  language: 'fr' | 'en' = 'fr',
): Promise<OcrExtractResponse> {
  try {
    const response = await apiClient.post('/ocr/extract', {
      file_id: fileId,
      document_type: documentType,
      language,
    })
    return unwrap<OcrExtractResponse>(response)
  } catch (err) {
    if (is404FeatureDisabled(err)) throw new OcrFeatureDisabledError()
    if (isUpstreamUnavailable(err)) throw new OcrServiceUnavailableError()
    throw err
  }
}

/**
 * Cheap probe — hits the cache endpoint with dummy params. The backend returns:
 *   - 404 + `feature_disabled`  → OCR is off
 *   - 400 (validation)          → OCR is on, we just gave bad params (good signal)
 *   - 404 + any other body      → no cache hit but OCR is on
 *
 * Never throws; returns a boolean.
 */
async function probeEnabled(): Promise<boolean> {
  try {
    await apiClient.get('/ocr/cache', {
      params: { file_id: '00000000-0000-0000-0000-000000000000', type: 'receipt' },
    })
    return true
  } catch (err) {
    if (is404FeatureDisabled(err)) return false
    // Any non-"feature_disabled" error means the endpoint exists.
    return true
  }
}

/**
 * Normalise a raw `fields` map into `{name, value, confidence}[]`.
 *
 * Handles both shapes the backend / providers may emit:
 *   - `{invoice_number: "INV-1"}`                       (plain values)
 *   - `{invoice_number: {value: "INV-1", confidence: 0.9}}` (confidence-annotated)
 *
 * Fields prefixed with "_" are treated as internal metadata and dropped.
 */
function parseOcrFields(raw: Record<string, unknown> | undefined): OcrField[] {
  if (!raw) return []
  const out: OcrField[] = []
  for (const [name, entry] of Object.entries(raw)) {
    if (name.startsWith('_')) continue
    if (entry && typeof entry === 'object' && 'value' in (entry as Record<string, unknown>)) {
      const obj = entry as { value: unknown; confidence?: number }
      out.push({
        name,
        value: obj.value,
        confidence: typeof obj.confidence === 'number' ? obj.confidence : 1,
      })
    } else {
      out.push({ name, value: entry, confidence: 1 })
    }
  }
  return out.sort((a, b) => b.confidence - a.confidence)
}

// ---------------------------------------------------------------------------
// Public export
// ---------------------------------------------------------------------------

export const ocrApi = {
  uploadFile,
  extractSync,
  probeEnabled,
  parseOcrFields,
}
