/**
 * Build HTML from an uploaded PDF and the user's field layout.
 * Renders each PDF page to an image and overlays Handlebars merge fields at the placed positions.
 * Used when saving a PDF-based template so the backend receives real HTML (same design as the PDF).
 */

import type { PdfTemplateLayout, PdfFieldDef } from '@/types/pdfTemplate'

const RENDER_SCALE = 2

const GENERIC_FIELD_TYPES = ['text', 'date', 'number', 'image']

/**
 * Sanitize field name for use as a Handlebars data path (e.g. data.invoiceNumber).
 * Backend expects keys like invoiceNumber, dueDate, etc.
 * When the name is a generic type (text, date, number, image), use a unique key per field
 * so multiple fields of the same type get distinct data keys (e.g. data.field_abc123).
 */
function safeDataKey(name: string, id: string): string {
  const trimmed = (name || '').trim()
  const genericType = trimmed && GENERIC_FIELD_TYPES.includes(trimmed.toLowerCase())
  if (genericType) {
    const shortId = id.replace(/[^a-zA-Z0-9_]/g, '_').slice(-12) || 'f'
    return `field_${shortId}`
  }
  if (!trimmed) return `field_${id.replace(/[^a-zA-Z0-9_]/g, '_').slice(-12) || 'f'}`
  const slug = trimmed
    .replace(/\s+/g, '_')
    .replace(/[^a-zA-Z0-9_]/g, '')
  return slug || `field_${id.replace(/[^a-zA-Z0-9_]/g, '_').slice(-12) || 'f'}`
}

/**
 * Handlebars expression for a field so document generation can fill it (e.g. {{data.invoiceNumber}}).
 */
export function fieldToHandlebarsPath(field: PdfFieldDef): string {
  const key = safeDataKey(field.name, field.id)
  return `{{data.${key}}}`
}

/** Minimal type for pdf.js document/page to avoid strict dependency on pdfjs-dist typings. */
interface PdfJsPage {
  getViewport: (opts: { scale: number }) => { width: number; height: number }
  render: (opts: { canvasContext: CanvasRenderingContext2D; viewport: { width: number; height: number } }) => { promise: Promise<void> }
}

/**
 * Render a single PDF page to a PNG data URL using pdf.js.
 */
async function renderPageToDataUrl(
  doc: { getPage: (n: number) => Promise<PdfJsPage> },
  pageNumber: number
): Promise<{ dataUrl: string; width: number; height: number }> {
  const page = await doc.getPage(pageNumber) as PdfJsPage
  const viewport = page.getViewport({ scale: RENDER_SCALE })
  const width = Math.round(viewport.width)
  const height = Math.round(viewport.height)

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Canvas 2d context not available')

  const renderTask = page.render({
    canvasContext: ctx,
    viewport,
  })
  await renderTask.promise

  const dataUrl = canvas.toDataURL('image/png')
  return { dataUrl, width, height }
}

/**
 * Build one HTML document from the PDF buffer and the field layout.
 * - Each page becomes a container with the page as background image and positioned merge fields.
 * - Field positions (x, y, width, height as %) are applied within each page container.
 * Uses pdfjs-dist (getDocument) so the PDF.js worker may need to be configured by the app (e.g. vue-pdf-embed).
 */
export async function buildHtmlFromPdfAndLayout(
  pdfBuffer: ArrayBuffer,
  pdfLayout: PdfTemplateLayout
): Promise<string> {
  const { getDocument } = await import('pdfjs-dist')
  const loadingTask = getDocument({ data: pdfBuffer })
  const doc = await loadingTask.promise

  const pageContainers: string[] = []

  for (const pageLayout of pdfLayout.pages) {
    const pageNum = pageLayout.number
    const { dataUrl, width, height } = await renderPageToDataUrl(doc as unknown as { getPage: (n: number) => Promise<PdfJsPage> }, pageNum)

    const fieldsHtml = (pageLayout.fields || [])
      .map((f: PdfFieldDef) => {
        const expr = fieldToHandlebarsPath(f)
        const left = f.x
        const top = f.y
        const w = f.width
        const h = f.height
        const align = f.align || 'left'
        const fontSize = f.fontSize ? `${f.fontSize}px` : 'inherit'
        const style = `position:absolute;left:${left}%;top:${top}%;width:${w}%;height:${h}%;text-align:${align};font-size:${fontSize};display:flex;align-items:center;overflow:hidden;`
        return `<div class="pdf-field" style="${style}" data-field-id="${escapeHtml(f.id)}">${expr}</div>`
      })
      .join('\n')

    const pageHtml = `
    <div class="pdf-page" style="position:relative;width:${width}px;height:${height}px;margin:0 auto 20px;page-break-after:always;background:url(${dataUrl}) no-repeat 0 0/100% 100%;">
      ${fieldsHtml}
    </div>`
    pageContainers.push(pageHtml)
  }

  const styleBlock = `
  <style>
    body { margin: 0; padding: 20px; font-family: sans-serif; }
    .pdf-page { box-sizing: border-box; }
    .pdf-field { box-sizing: border-box; }
    @media print {
      .pdf-page { page-break-after: always; }
      .pdf-page:last-child { page-break-after: auto; }
    }
  </style>`

  return `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  ${styleBlock}
</head>
<body>
  ${pageContainers.join('\n')}
</body>
</html>`
}

function escapeHtml(s: string): string {
  const div = document.createElement('div')
  div.textContent = s
  return div.innerHTML
}
