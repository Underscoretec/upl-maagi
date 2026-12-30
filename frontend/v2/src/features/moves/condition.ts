import { z } from 'zod'

import { deleteFile } from '@/features/files/api'
import { getDocumentPdf } from '@/features/renters/api'
import { api, ApiError, isApiError } from '@/lib/api'

import { getMove } from './api'
import type {
  ApiMoveList,
  ConditionItem,
  ConditionReport,
  InspectionTemplate,
  ReportKind,
  SignerRole,
  TemplateEntry,
} from './types'

/** The condition report (état des lieux): its checklist, files, signatures and PDF. */
export const conditionKeys = {
  template: () => ['moves', 'inspection-template'] as const,
  moveIn: (leaseId: string) => ['moves', 'move-in-report', leaseId] as const,
  photo: (id: string) => ['moves', 'photo', id] as const,
}

const movePath = (id: string, suffix: string) => `/move-events/${encodeURIComponent(id)}${suffix}`
const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')

interface ApiEntry {
  key?: string
  code?: string
  label?: string
  unit?: string
  items?: ApiEntry[] | null
}

const entries = (rows: ApiEntry[] | null | undefined): (TemplateEntry & { raw: ApiEntry })[] =>
  (Array.isArray(rows) ? rows : [])
    .map((raw) => ({ key: text(raw?.key) || text(raw?.code), label: text(raw?.label), raw }))
    .filter((entry) => entry.key)

/** GET /move-events/inspection-template: the rooms, items, ratings and meters. */
export async function getInspectionTemplate(signal?: AbortSignal): Promise<InspectionTemplate> {
  const data = await api.get<{
    condition_scale?: ApiEntry[]
    rooms?: ApiEntry[]
    meters?: ApiEntry[] | null
  } | null>('/move-events/inspection-template', { signal })
  const rooms = entries(data?.rooms).map((room) => ({
    key: room.key,
    label: room.label,
    items: entries(room.raw.items).map(({ key, label }) => ({ key, label })),
  }))
  if (!rooms.some((room) => room.items.length)) {
    throw new ApiError(502, 'invalid_response', 'The checklist cannot be read')
  }
  return {
    rooms,
    conditions: entries(data?.condition_scale).map(({ key, label }) => ({ key, label })),
    meters: entries(data?.meters).map(({ key, label, raw }) => ({
      key,
      label,
      unit: text(raw.unit),
    })),
  }
}

const same = (a: { area: string; item: string }, b: { area: string; item: string }) =>
  a.area === b.area && a.item === b.item

/**
 * The checklist's rows, filled from the saved report. Saved rows the checklist
 * no longer has are kept: saving replaces all rows, and would drop them.
 */
export function reportRows(
  template: InspectionTemplate,
  report?: ConditionReport,
): ConditionItem[] {
  const saved = report?.items ?? []
  const rows = template.rooms.flatMap((room) =>
    room.items.map((item) => {
      const at = { area: room.key, item: item.key }
      const found = saved.find((row) => same(row, at))
      return {
        ...at,
        condition: found?.condition ?? '',
        notes: found?.notes ?? '',
        photos: [...(found?.photos ?? [])],
      }
    }),
  )
  const extra = saved.filter((row) => !rows.some((known) => same(known, row)))
  return [...rows, ...extra.map((row) => ({ ...row, photos: [...row.photos] }))]
}

export const NOTES_MAX = 1000

export const reportSchema = z.object({
  items: z.array(
    z.object({
      area: z.string(),
      item: z.string(),
      condition: z.string(),
      notes: z.string().max(NOTES_MAX, 'moves.condition.validation.notes'),
      photos: z.array(z.string()),
    }),
  ),
})

/** PUT /move-events/{id}/condition-report: rows with nothing in them are left out. */
export const saveReport = (id: string, kind: ReportKind, items: ConditionItem[]) =>
  api.put<unknown>(movePath(id, '/condition-report'), {
    kind,
    items: items
      .filter((row) => row.condition || row.notes.trim() || row.photos.length)
      .map(({ photos, notes, ...row }) => ({
        ...row,
        notes: notes.trim(),
        photo_file_ids: photos,
      })),
  })

export const FILE_MAX_BYTES = 10 * 1024 * 1024
export const PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/webp']
export const SIGNATURE_TYPES = ['application/pdf', 'image/jpeg', 'image/png']
export const fileFits = (file: File, types: string[]) =>
  types.includes(file.type) && file.size > 0 && file.size <= FILE_MAX_BYTES

/** POST /files, filed under the handover. Returns the file's id. */
export async function uploadMoveFile(moveId: string, file: File, photo = false) {
  const form = new FormData()
  form.append('file', file)
  form.append('entity_type', 'move_event')
  form.append('entity_id', moveId)
  form.append('category', 'property_inspection')
  if (photo) form.append('process_image', 'true')
  const data = await api.post<{ id?: string; file?: { id?: string } }>('/files', form)
  const fileId = data?.file?.id ?? data?.id
  if (!fileId) throw new ApiError(502, 'invalid_response', 'No file id')
  return fileId
}

export const fetchPhoto = (id: string, signal?: AbortSignal) =>
  api.blob(`/files/${encodeURIComponent(id)}/download`, { signal })

export interface SignaturePayload {
  kind: ReportKind
  role: SignerRole
  method: 'typed' | 'drawn' | 'uploaded_pdf'
  name: string
  file?: File
}

/** The file, then the signature. A file the signature was refused for is removed. */
export async function signReport(moveId: string, payload: SignaturePayload) {
  const fileId = payload.file ? await uploadMoveFile(moveId, payload.file) : undefined
  try {
    await api.post(movePath(moveId, '/condition-report/sign'), {
      kind: payload.kind,
      role: payload.role,
      method: payload.method,
      signatory_name: payload.name,
      signature_file_id: fileId,
    })
  } catch (error) {
    if (fileId) await deleteFile(fileId).catch(() => {})
    throw error
  }
}

/** The lease's move-in report: the completed move-in's, else the latest one's. */
export async function getMoveInReport(leaseId: string, signal?: AbortSignal) {
  const data = await api.get<ApiMoveList | null>('/move-events', {
    query: { lease_id: leaseId, direction: 'move_in', page: 1, page_size: 5 },
    signal,
  })
  const moveIns = data?.items ?? []
  const moveIn = moveIns.find((event) => event.status === 'completed') ?? moveIns[0]
  if (!moveIn?.id) return null
  const detail = await getMove(moveIn.id, signal)
  return detail.reports.find((report) => report.kind === 'entry') ?? null
}

/** POST /documents/generate, then the PDF once the server has rendered it. */
export async function comparisonPdf(leaseId: string, title: string) {
  const doc = await api.post<{ document_id?: string }>('/documents/generate', {
    document_type: 'move_condition_report',
    title,
    entity_ref: `move_inspection:${leaseId}`,
  })
  if (!doc?.document_id) throw new ApiError(502, 'invalid_response', 'No document in the answer')
  return getDocumentPdf(doc.document_id)
}

/** The words for a save, photo or signature the server did not take. */
export function conditionErrorKey(error: unknown): string {
  const E = 'moves.condition.errors'
  if (!isApiError(error)) return `${E}.generic`
  if (error.code === 'network_error') return `${E}.network`
  if (error.status === 400 || error.status === 409) return `${E}.refused`
  if (error.status === 403) return `${E}.forbidden`
  if (error.status === 404) return `${E}.notFound`
  if (error.status === 413) return `${E}.tooLarge`
  if (error.status === 429) return 'moves.errors.rateLimited'
  return `${E}.generic`
}

export function comparisonErrorKey(error: unknown): string {
  const E = 'moves.condition.document.errors'
  const status = isApiError(error) ? error.status : 0
  if (status === 403) return `${E}.forbidden`
  if (status === 404) return `${E}.noTemplate`
  if (isApiError(error) && error.code === 'document_preparing') return `${E}.preparing`
  return `${E}.generic`
}
