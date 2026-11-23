<script setup lang="ts">
/**
 * Fabric.js canvas template editor: 3-column layout, components + dynamic data (left),
 * full-width canvas with design/preview toggle (center), contextual properties (right).
 * Exports HTML (SVG wrapper) for document generation.
 */
import { ref, watch, onMounted, onUnmounted, computed, nextTick } from 'vue'
import {
  MousePointer2,
  Type,
  Square,
  Circle,
  Minus,
  ImagePlus,
  Variable,
  Trash2,
  ChevronDown,
  ArrowUp,
  ArrowDown,
  ChevronUp,
  Table as TableIcon,
  CircleDot,
  Triangle as TriangleIcon,
  ArrowRight,
  AlignHorizontalJustifyStart,
  AlignHorizontalJustifyCenter,
  AlignHorizontalJustifyEnd,
  Eye,
  Code,
  Undo2,
  Redo2,
  ListOrdered,
} from 'lucide-vue-next'
import { getMergeFieldsForDocumentType } from '@/data/templateMergeFields'
import Button from '@/components/ui/Button.vue'

const CANVAS_MARGIN = 40
const canvasWidth = ref(595)
const canvasHeight = ref(842)
const maxContentWidth = computed(() => canvasWidth.value - CANVAS_MARGIN * 2)

const DRAFT_KEY_PREFIX = 'maagi_canvas_draft_'
function getDraftKey(): string {
  const type = props.documentType || 'invoice'
  const name = (props.templateName || 'new').trim() || 'new'
  return `${DRAFT_KEY_PREFIX}${type}_${name}`
}
let draftSaveTimeout: ReturnType<typeof setTimeout> | null = null

/** Custom property on Fabric objects: when true, export replaces this group with real HTML table ({{#each data.items}}). */
const LINE_ITEMS_PLACEHOLDER_KEY = 'dataLineItemsPlaceholder'
/** Custom property: configurable table (rows/cols + per-cell text or merge field). When selected, open table config popup. */
const MAAGI_TABLE_KEY = 'maagiConfigurableTable'
const tableConfigPanelHint = 'Set dimensions and each cell: type text or use "Insert field" to add a data field (e.g. {{data.invoiceNumber}}). Content is used when generating documents.'
const tableCellPlaceholder = 'Text or {{data.xxx}}'

type ViewMode = 'design' | 'preview'
const viewMode = ref<ViewMode>('design')
const canvasContainerRef = ref<HTMLElement | null>(null)

const MAX_HISTORY = 50
const historyStates = ref<string[]>([])
const historyIndex = ref(-1)
const isRestoringHistory = ref(false)

import type { StarterPresetId } from '@/data/starterTemplates'

const props = withDefaults(
  defineProps<{
    documentType?: string
    templateName?: string
    initialHtml?: string
    /** Apply a predesigned layout when canvas is ready (blank = start from scratch) */
    starterPreset?: StarterPresetId
  }>(),
  { documentType: 'invoice', templateName: '', initialHtml: '', starterPreset: 'blank' }
)

const canvasEl = ref<HTMLCanvasElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const showMergeFieldPanel = ref(false)
const mergeFieldSearch = ref('')
const showTableDialog = ref(false)
const tableRows = ref(3)
const tableCols = ref(3)
/** Shown when a configurable table is selected. Rows/cols + per-cell content (text or {{data.xxx}}). */
const showTableConfigPanel = ref(false)
const tableConfigRows = ref(3)
const tableConfigCols = ref(3)
/** tableConfigCells[r][c] = cell content (plain text or Handlebars e.g. {{data.invoiceNumber}}) */
const tableConfigCells = ref<string[][]>([])
/** Column widths in px (one per column). Used for layout and export so content stays within bounds. */
const tableConfigColWidths = ref<number[]>([])
/** Row heights in px (one per row). Used for layout and export so content stays within bounds. */
const tableConfigRowHeights = ref<number[]>([])
const DEFAULT_CELL_WIDTH = 80
const DEFAULT_CELL_HEIGHT = 28
const MIN_CELL_SIZE = 20
/** The Fabric Group we're editing (maagi table). */
let selectedTableGroupRef: import('fabric').Group | null = null

let fabricCanvas: import('fabric').Canvas | null = null
let fabricModule: typeof import('fabric') | null = null
/** When editing a textbox that was inside a group, we regroup on editing:exited. */
let editingFromGroup: import('fabric').Group | null = null

// Default style (used when adding new shapes)
const defaultFill = ref('#f1f5f9')
const defaultStroke = ref('#64748b')
const defaultStrokeWidth = ref(1)
const defaultOpacity = ref(1)
const defaultFontSize = ref(16)
const defaultFontFamily = ref('Arial')
const defaultFontWeight = ref('normal')
const defaultFontStyle = ref('normal')
const defaultTextAlign = ref('left')

// Properties panel (synced from selection)
const selectedFill = ref('#f1f5f9')
const selectedStroke = ref('#64748b')
const selectedStrokeWidth = ref(1)
const selectedOpacity = ref(1)
const selectedFontSize = ref(16)
const selectedFontFamily = ref('Arial')
const selectedFontWeight = ref('normal')
const selectedFontStyle = ref('normal')
const selectedTextAlign = ref('left')
const isTextObject = ref(false)
const noFill = ref(false)
const noStroke = ref(false)

type Tool = 'select' | 'text' | 'rect' | 'circle' | 'ellipse' | 'triangle' | 'line' | 'arrow' | 'table' | 'image' | 'merge'
const activeTool = ref<Tool>('select')
const lineStart = ref<{ x: number; y: number } | null>(null)

const mergeFields = computed(() => {
  const list = getMergeFieldsForDocumentType(props.documentType)
  const q = mergeFieldSearch.value.trim().toLowerCase()
  if (!q) return list
  return list.filter(
    (f) =>
      f.label.toLowerCase().includes(q) ||
      f.path.toLowerCase().includes(q)
  )
})

const mergeFieldsByGroup = computed(() => {
  const byGroup: Record<string, typeof mergeFields.value> = {}
  for (const f of mergeFields.value) {
    const g = f.group ?? 'General'
    if (!byGroup[g]) byGroup[g] = []
    byGroup[g].push(f)
  }
  return byGroup
})

// Bump so Vue recomputes hasSelection when Fabric selection changes (Fabric is not reactive)
const selectionVersion = ref(0)
const hasSelection = computed(() => {
  selectionVersion.value
  return !!fabricCanvas?.getActiveObject()
})
const canUndo = computed(() => !isRestoringHistory.value && historyIndex.value > 0)
const canRedo = computed(() => !isRestoringHistory.value && historyIndex.value >= 0 && historyIndex.value < historyStates.value.length - 1)

function getCenter() {
  if (!fabricCanvas) return { x: 300, y: 400 }
  const center = fabricCanvas.getCenterPoint?.() ?? { x: 300, y: 400 }
  const x = (center as { x?: number; left?: number }).x ?? (center as { x?: number; left?: number }).left ?? 300
  const y = (center as { y?: number; top?: number }).y ?? (center as { y?: number; top?: number }).top ?? 400
  return { x, y }
}

function saveHistory() {
  if (!fabricCanvas || isRestoringHistory.value) return
  const json = JSON.stringify(fabricCanvas.toObject())
  let states = historyStates.value
  if (historyIndex.value < states.length - 1) {
    states = states.slice(0, historyIndex.value + 1)
  }
  states = [...states, json]
  if (states.length > MAX_HISTORY) states = states.slice(-MAX_HISTORY)
  historyStates.value = states
  historyIndex.value = states.length - 1
  scheduleDraftPersist()
}

function scheduleDraftPersist() {
  if (draftSaveTimeout) clearTimeout(draftSaveTimeout)
  draftSaveTimeout = setTimeout(() => {
    draftSaveTimeout = null
    persistDraft()
  }, 600)
}

function persistDraft() {
  if (!fabricCanvas) return
  try {
    const json = JSON.stringify(fabricCanvas.toObject())
    const payload = JSON.stringify({
      json,
      canvasWidth: canvasWidth.value,
      canvasHeight: canvasHeight.value,
    })
    localStorage.setItem(getDraftKey(), payload)
  } catch (_) {
    // localStorage full or disabled
  }
}

function clearDraft() {
  try {
    localStorage.removeItem(getDraftKey())
  } catch (_) {}
}

async function loadState(json: string) {
  if (!fabricCanvas || !fabricModule) return
  isRestoringHistory.value = true
  try {
    await fabricCanvas.loadFromJSON(json)
    fabricCanvas.requestRenderAll()
    syncPropertiesFromSelection()
  } finally {
    isRestoringHistory.value = false
  }
}

async function undo() {
  if (!canUndo.value) return
  historyIndex.value--
  const state = historyStates.value[historyIndex.value]
  if (state) await loadState(state)
}

async function redo() {
  if (!canRedo.value) return
  historyIndex.value++
  const state = historyStates.value[historyIndex.value]
  if (state) await loadState(state)
}

function setTool(tool: Tool) {
  activeTool.value = tool
  lineStart.value = null
  if (tool !== 'merge') showMergeFieldPanel.value = false
  if (fabricCanvas) {
    fabricCanvas.defaultCursor = tool === 'select' ? 'default' : 'crosshair'
    fabricCanvas.hoverCursor = tool === 'select' ? 'move' : 'crosshair'
  }
}

function syncPropertiesFromSelection() {
  const obj = fabricCanvas?.getActiveObject() as any
  if (!obj) {
    isTextObject.value = false
    return
  }
  const fill = obj.fill ?? defaultFill.value
  const stroke = obj.stroke ?? defaultStroke.value
  selectedFill.value = fill === 'transparent' || fill === '' ? defaultFill.value : fill
  selectedStroke.value = stroke === 'transparent' || stroke === '' ? defaultStroke.value : stroke
  noFill.value = fill === 'transparent' || fill === ''
  noStroke.value = stroke === 'transparent' || stroke === ''
  selectedStrokeWidth.value = obj.strokeWidth ?? defaultStrokeWidth.value
  selectedOpacity.value = obj.opacity ?? 1
  isTextObject.value = obj.type === 'textbox' || obj.type === 'i-text' || obj.type === 'text'
  if (isTextObject.value) {
    selectedFontSize.value = obj.fontSize ?? 16
    selectedFontFamily.value = obj.fontFamily ?? 'Arial'
    selectedFontWeight.value = obj.fontWeight ?? 'normal'
    selectedFontStyle.value = obj.fontStyle ?? 'normal'
    selectedTextAlign.value = obj.textAlign ?? 'left'
  }
}

function applyFill(v: string) {
  const obj = fabricCanvas?.getActiveObject() as any
  if (obj) {
    obj.set('fill', v)
    fabricCanvas?.requestRenderAll()
  }
  noFill.value = v === 'transparent' || v === ''
  selectedFill.value = noFill.value ? defaultFill.value : v
  if (!noFill.value) defaultFill.value = v
}

function applyStroke(v: string) {
  const obj = fabricCanvas?.getActiveObject() as any
  if (obj) {
    obj.set('stroke', v)
    fabricCanvas?.requestRenderAll()
  }
  noStroke.value = v === 'transparent' || v === ''
  selectedStroke.value = noStroke.value ? defaultStroke.value : v
  if (!noStroke.value) defaultStroke.value = v
}

function setNoFill(enabled: boolean) {
  const v = enabled ? 'transparent' : selectedFill.value
  applyFill(v)
}

function setNoStroke(enabled: boolean) {
  const v = enabled ? 'transparent' : selectedStroke.value
  applyStroke(v)
}

function applyStrokeWidth(v: number) {
  const obj = fabricCanvas?.getActiveObject() as any
  if (obj) {
    obj.set('strokeWidth', v)
    fabricCanvas?.requestRenderAll()
  }
  selectedStrokeWidth.value = v
  defaultStrokeWidth.value = v
}

function applyOpacity(v: number) {
  const obj = fabricCanvas?.getActiveObject() as any
  if (obj) {
    obj.set('opacity', v)
    fabricCanvas?.requestRenderAll()
  }
  selectedOpacity.value = v
  defaultOpacity.value = v
}

function applyTextStyle(prop: string, value: string | number) {
  const obj = fabricCanvas?.getActiveObject() as any
  if (obj && (obj.type === 'textbox' || obj.type === 'i-text' || obj.type === 'text')) {
    obj.set(prop, value)
    fabricCanvas?.requestRenderAll()
  }
  if (prop === 'fontSize') selectedFontSize.value = value as number
  if (prop === 'fontFamily') selectedFontFamily.value = value as string
  if (prop === 'fontWeight') selectedFontWeight.value = value as string
  if (prop === 'fontStyle') selectedFontStyle.value = value as string
  if (prop === 'textAlign') selectedTextAlign.value = value as string
}

function insertMergeField(path: string) {
  if (!fabricCanvas || !fabricModule) return
  const { Textbox } = fabricModule
  const { x, y } = getCenter()
  const maxWidth = canvasWidth.value - CANVAS_MARGIN * 2
  const width = Math.min(260, maxWidth)
  const left = Math.max(CANVAS_MARGIN, Math.min(x - width / 2, canvasWidth.value - CANVAS_MARGIN - width))
  const text = new Textbox(path, {
    left,
    top: y - 12,
    width,
    fontSize: defaultFontSize.value,
    fontFamily: defaultFontFamily.value,
    fill: defaultStroke.value,
  })
  fabricCanvas.add(text)
  fabricCanvas.setActiveObject(text)
  clampObjectToCanvas(text)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(text))
  showMergeFieldPanel.value = false
  syncPropertiesFromSelection()
  saveHistory()
}

function addText() {
  if (!fabricCanvas || !fabricModule) return
  const { Textbox } = fabricModule
  const { x, y } = getCenter()
  const width = Math.min(200, maxContentWidth.value)
  const left = Math.max(CANVAS_MARGIN, Math.min(x - width / 2, canvasWidth.value - CANVAS_MARGIN - width))
  const top = Math.max(CANVAS_MARGIN, Math.min(y - 12, canvasHeight.value - 24))
  const text = new Textbox('Text', {
    left,
    top,
    width,
    fontSize: defaultFontSize.value,
    fontFamily: defaultFontFamily.value,
    fill: defaultStroke.value,
    opacity: defaultOpacity.value,
  })
  fabricCanvas.add(text)
  fabricCanvas.setActiveObject(text)
  clampObjectToCanvas(text)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(text))
  syncPropertiesFromSelection()
  saveHistory()
}

function addRect() {
  if (!fabricCanvas || !fabricModule) return
  const { Rect } = fabricModule
  const { x, y } = getCenter()
  const rect = new Rect({
    left: x - 50,
    top: y - 30,
    width: 100,
    height: 60,
    fill: defaultFill.value,
    stroke: defaultStroke.value,
    strokeWidth: defaultStrokeWidth.value,
    opacity: defaultOpacity.value,
  })
  fabricCanvas.add(rect)
  fabricCanvas.setActiveObject(rect)
  clampObjectToCanvas(rect)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(rect))
  syncPropertiesFromSelection()
  saveHistory()
}

function addCircle() {
  if (!fabricCanvas || !fabricModule) return
  const { Circle } = fabricModule
  const { x, y } = getCenter()
  const circle = new Circle({
    left: x - 40,
    top: y - 40,
    radius: 40,
    fill: defaultFill.value,
    stroke: defaultStroke.value,
    strokeWidth: defaultStrokeWidth.value,
    opacity: defaultOpacity.value,
  })
  fabricCanvas.add(circle)
  fabricCanvas.setActiveObject(circle)
  clampObjectToCanvas(circle)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(circle))
  syncPropertiesFromSelection()
  saveHistory()
}

function addEllipse() {
  if (!fabricCanvas || !fabricModule) return
  const { Ellipse } = fabricModule
  const { x, y } = getCenter()
  const ellipse = new Ellipse({
    left: x - 50,
    top: y - 30,
    rx: 50,
    ry: 30,
    fill: defaultFill.value,
    stroke: defaultStroke.value,
    strokeWidth: defaultStrokeWidth.value,
    opacity: defaultOpacity.value,
  })
  fabricCanvas.add(ellipse)
  fabricCanvas.setActiveObject(ellipse)
  clampObjectToCanvas(ellipse)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(ellipse))
  syncPropertiesFromSelection()
  saveHistory()
}

function addTriangle() {
  if (!fabricCanvas || !fabricModule) return
  const { Triangle } = fabricModule
  const { x, y } = getCenter()
  const tri = new Triangle({
    left: x - 40,
    top: y - 40,
    width: 80,
    height: 80,
    fill: defaultFill.value,
    stroke: defaultStroke.value,
    strokeWidth: defaultStrokeWidth.value,
    opacity: defaultOpacity.value,
  })
  fabricCanvas.add(tri)
  fabricCanvas.setActiveObject(tri)
  clampObjectToCanvas(tri)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(tri))
  syncPropertiesFromSelection()
  saveHistory()
}

function addLine(x1: number, y1: number, x2: number, y2: number, withArrow = false) {
  if (!fabricCanvas || !fabricModule) return
  const { Line, Group, Triangle } = fabricModule
  const line = new Line(
    [x1, y1, x2, y2],
    { stroke: defaultStroke.value, strokeWidth: defaultStrokeWidth.value, opacity: defaultOpacity.value }
  )
  if (withArrow) {
    const headLen = 14
    const angleDeg = (Math.atan2(y2 - y1, x2 - x1) * 180) / Math.PI
    const arrowHead = new Triangle({
      width: headLen * 2,
      height: headLen * 2,
      left: x2,
      top: y2,
      originX: 'center',
      originY: 'center',
      fill: defaultStroke.value,
      stroke: defaultStroke.value,
      strokeWidth: defaultStrokeWidth.value,
      angle: angleDeg + 90,
    })
    const g = new Group([line, arrowHead], { subTargetCheck: false })
    fabricCanvas.add(g)
    fabricCanvas.setActiveObject(g)
    clampObjectToCanvas(g)
    nextTick(() => ensureObjectVisible(g))
  } else {
    fabricCanvas.add(line)
    fabricCanvas.setActiveObject(line)
    clampObjectToCanvas(line)
    nextTick(() => ensureObjectVisible(line))
  }
  fabricCanvas.requestRenderAll()
  syncPropertiesFromSelection()
  saveHistory()
}

function getDefaultTableHeaders(cols: number): string[] {
  const docType = props.documentType ?? 'invoice'
  if (docType === 'statement' && cols >= 3)
    return ['Date', 'Description', 'Amount', ...Array.from({ length: Math.max(0, cols - 3) }, (_, i) => `Col ${i + 4}`)]
  if (docType === 'invoice' && cols >= 4)
    return ['Item', 'Qty', 'Unit price', 'Total', ...Array.from({ length: Math.max(0, cols - 4) }, (_, i) => `Col ${i + 5}`)]
  return Array.from({ length: cols }, (_, i) => `Header ${i + 1}`)
}

function isMaagiTable(obj: import('fabric').FabricObject | undefined): obj is import('fabric').Group {
  if (!obj || (obj as unknown as Record<string, unknown>)[LINE_ITEMS_PLACEHOLDER_KEY]) return false
  return (obj as unknown as Record<string, unknown>)[MAAGI_TABLE_KEY] === true
}

/** Read rows, cols, cell texts, and column/row sizes from a maagi table Group. */
function loadTableConfigFromGroup(group: import('fabric').Group): {
  rows: number
  cols: number
  cells: string[][]
  colWidths: number[]
  rowHeights: number[]
} {
  const g = group as unknown as Record<string, unknown>
  const rows = Math.max(1, (g.maagiTableRows as number) ?? 3)
  const cols = Math.max(1, (g.maagiTableCols as number) ?? 3)
  const objects = group.getObjects()
  const cells: string[][] = Array.from({ length: rows }, () => Array(cols).fill(''))
  const textObjects = objects.filter((o) => (o as unknown as { type?: string }).type === 'textbox')
  for (let i = 0; i < textObjects.length && i < rows * cols; i++) {
    const r = Math.floor(i / cols)
    const c = i % cols
    const obj = textObjects[i] as unknown as { get?: (k: string) => unknown; text?: string }
    const text = typeof obj.get === 'function' ? obj.get('text') : obj.text
    const row = cells[r]
    if (row && (typeof text === 'string' || text === undefined)) row[c] = text ?? ''
  }
  const colWidths = (g.maagiTableColWidths as number[] | undefined) ?? Array(cols).fill(DEFAULT_CELL_WIDTH)
  const rowHeights = (g.maagiTableRowHeights as number[] | undefined) ?? Array(rows).fill(DEFAULT_CELL_HEIGHT)
  return {
    rows,
    cols,
    cells,
    colWidths: colWidths.slice(0, cols).map((w) => Math.max(MIN_CELL_SIZE, Number(w) || DEFAULT_CELL_WIDTH)),
    rowHeights: rowHeights.slice(0, rows).map((h) => Math.max(MIN_CELL_SIZE, Number(h) || DEFAULT_CELL_HEIGHT)),
  }
}

/** Build a new table group with given dimensions, cell values, and column/row sizes. */
function buildTableGroup(
  rows: number,
  cols: number,
  cells: string[][],
  colWidths: number[],
  rowHeights: number[],
  left: number,
  top: number
): import('fabric').Group {
  const { Rect, Textbox, Group } = fabricModule!
  const w = (c: number) => Math.max(MIN_CELL_SIZE, colWidths[c] ?? DEFAULT_CELL_WIDTH)
  const h = (r: number) => Math.max(MIN_CELL_SIZE, rowHeights[r] ?? DEFAULT_CELL_HEIGHT)
  let x = left
  let y = top
  const cellsFlat: import('fabric').FabricObject[] = []
  for (let r = 0; r < rows; r++) {
    x = left
    const rowH = h(r)
    for (let c = 0; c < cols; c++) {
      const cellW = w(c)
      const val = cells[r]?.[c] ?? ''
      const rect = new Rect({
        left: x,
        top: y,
        width: cellW,
        height: rowH,
        fill: r === 0 ? '#e2e8f0' : '#ffffff',
        stroke: defaultStroke.value,
        strokeWidth: defaultStrokeWidth.value,
      })
      const text = new Textbox(val, {
        left: x + 4,
        top: y + 4,
        width: Math.max(2, cellW - 8),
        height: Math.max(2, rowH - 8),
        fontSize: 11,
        fontFamily: 'Arial',
        fill: '#334155',
      })
      cellsFlat.push(rect, text)
      x += cellW
    }
    y += rowH
  }
  const tableGroup = new Group(cellsFlat, { subTargetCheck: true }) as import('fabric').Group & Record<string, unknown>
  tableGroup.set(MAAGI_TABLE_KEY, true)
  tableGroup.set('maagiTableRows', rows)
  tableGroup.set('maagiTableCols', cols)
  tableGroup.set('maagiTableColWidths', colWidths.slice(0, cols).map((v) => Math.max(MIN_CELL_SIZE, Number(v) || DEFAULT_CELL_WIDTH)))
  tableGroup.set('maagiTableRowHeights', rowHeights.slice(0, rows).map((v) => Math.max(MIN_CELL_SIZE, Number(v) || DEFAULT_CELL_HEIGHT)))
  return tableGroup
}

/** Normalize tableConfigCells, tableConfigColWidths, tableConfigRowHeights to match rows/cols. */
function normalizeTableConfigCells() {
  const rows = Math.max(1, Math.min(20, tableConfigRows.value))
  const cols = Math.max(1, Math.min(10, tableConfigCols.value))
  const prevCells = tableConfigCells.value
  const prevWidths = tableConfigColWidths.value
  const prevHeights = tableConfigRowHeights.value
  tableConfigCells.value = Array.from({ length: rows }, (_, r) =>
    Array.from({ length: cols }, (_, c) => prevCells[r]?.[c] ?? '')
  )
  tableConfigColWidths.value = Array.from({ length: cols }, (_, c) =>
    Math.max(MIN_CELL_SIZE, prevWidths[c] ?? DEFAULT_CELL_WIDTH)
  )
  tableConfigRowHeights.value = Array.from({ length: rows }, (_, r) =>
    Math.max(MIN_CELL_SIZE, prevHeights[r] ?? DEFAULT_CELL_HEIGHT)
  )
}

/** Apply current table config to the selected table; rebuild if dimensions or sizes changed. */
function applyTableConfig() {
  if (!fabricCanvas || !fabricModule || !selectedTableGroupRef) return
  normalizeTableConfigCells()
  const rows = Math.max(1, Math.min(20, tableConfigRows.value))
  const cols = Math.max(1, Math.min(10, tableConfigCols.value))
  const colWidths = tableConfigColWidths.value.map((v) => Math.max(MIN_CELL_SIZE, v))
  const rowHeights = tableConfigRowHeights.value.map((v) => Math.max(MIN_CELL_SIZE, v))
  const group = selectedTableGroupRef
  const g = group as unknown as Record<string, unknown>
  const oldRows = (g.maagiTableRows as number) ?? rows
  const oldCols = (g.maagiTableCols as number) ?? cols
  const oldColWidths = (g.maagiTableColWidths as number[] | undefined) ?? []
  const oldRowHeights = (g.maagiTableRowHeights as number[] | undefined) ?? []
  const dimensionsChanged = rows !== oldRows || cols !== oldCols
  const sizesChanged =
    colWidths.length !== oldColWidths.length ||
    rowHeights.length !== oldRowHeights.length ||
    colWidths.some((w, i) => (oldColWidths[i] ?? 0) !== w) ||
    rowHeights.some((h, i) => (oldRowHeights[i] ?? 0) !== h)
  const rect = getAbsoluteBoundingRect(group)
  const objects = group.getObjects()
  if (dimensionsChanged || sizesChanged) {
    const cells = tableConfigCells.value
    const newCells: string[][] = Array.from({ length: rows }, (_, r) =>
      Array.from({ length: cols }, (_, c) => cells[r]?.[c] ?? '')
    )
    const index = fabricCanvas.getObjects().indexOf(group)
    fabricCanvas.remove(group)
    const newGroup = buildTableGroup(rows, cols, newCells, colWidths, rowHeights, rect.left, rect.top)
    fabricCanvas.insertAt(index, newGroup)
    fabricCanvas.setActiveObject(newGroup)
    selectedTableGroupRef = newGroup as unknown as import('fabric').Group
    fabricCanvas.requestRenderAll()
  } else {
    const textObjects = objects.filter((o) => (o as unknown as { type?: string }).type === 'textbox')
    for (let i = 0; i < textObjects.length && i < rows * cols; i++) {
      const r = Math.floor(i / cols)
      const c = i % cols
      const obj = textObjects[i] as unknown as { set: (k: string, v: unknown) => void; initDimensions?: () => void }
      const val = tableConfigCells.value[r]?.[c] ?? ''
      if (obj) {
        obj.set('text', val)
        obj.initDimensions?.()
      }
    }
    group.setCoords()
    fabricCanvas.requestRenderAll()
  }
  saveHistory()
}

function openTableConfigForGroup(group: import('fabric').Group) {
  selectedTableGroupRef = group
  const { rows, cols, cells, colWidths, rowHeights } = loadTableConfigFromGroup(group)
  tableConfigRows.value = rows
  tableConfigCols.value = cols
  tableConfigCells.value = cells.map((row) => [...row])
  tableConfigColWidths.value = [...colWidths]
  tableConfigRowHeights.value = [...rowHeights]
  showTableConfigPanel.value = true
}

function closeTableConfigPanel() {
  showTableConfigPanel.value = false
  selectedTableGroupRef = null
}

function setTableConfigCell(r: number, c: number, value: string) {
  const rows = tableConfigCells.value
  if (!rows[r]) rows[r] = []
  rows[r][c] = value
  tableConfigCells.value = [...rows]
}

function insertMergeFieldIntoCell(r: number, c: number, path: string) {
  setTableConfigCell(r, c, path)
}

function setTableConfigColWidth(c: number, value: number) {
  const arr = [...tableConfigColWidths.value]
  arr[c] = Math.max(MIN_CELL_SIZE, value)
  tableConfigColWidths.value = arr
}

function setTableConfigRowHeight(r: number, value: number) {
  const arr = [...tableConfigRowHeights.value]
  arr[r] = Math.max(MIN_CELL_SIZE, value)
  tableConfigRowHeights.value = arr
}

/** Build HTML for a maagi configurable table so export uses fixed sizes and overflow control for document generation. */
function getMaagiTableHtml(
  rows: number,
  cols: number,
  cells: string[][],
  colWidths: number[],
  rowHeights: number[]
): string {
  const totalWidth = colWidths.slice(0, cols).reduce((a, v) => a + Math.max(MIN_CELL_SIZE, v), 0)
  const cellStyle =
    'box-sizing:border-box;overflow:hidden;word-wrap:break-word;word-break:break-word;padding:4px;font-size:11px;font-family:Arial;border:1px solid #94a3b8;'
  const headerStyle = cellStyle + 'background:#e2e8f0;color:#334155;'
  const bodyStyle = cellStyle + 'background:#fff;color:#334155;'
  let html = `<table style="border-collapse:collapse;table-layout:fixed;width:${totalWidth}px;">`
  for (let r = 0; r < rows; r++) {
    html += '<tr>'
    for (let c = 0; c < cols; c++) {
      const w = Math.max(MIN_CELL_SIZE, colWidths[c] ?? DEFAULT_CELL_WIDTH)
      const h = Math.max(MIN_CELL_SIZE, rowHeights[r] ?? DEFAULT_CELL_HEIGHT)
      const style = r === 0 ? headerStyle : bodyStyle
      const content = cells[r]?.[c] ?? ''
      const tag = r === 0 ? 'th' : 'td'
      html += `<${tag} style="${style}width:${w}px;min-width:${w}px;max-width:${w}px;height:${h}px;min-height:${h}px;max-height:${h}px;" width="${w}" height="${h}">${escapeHtml(content)}</${tag}>`
    }
    html += '</tr>'
  }
  html += '</table>'
  return html
}

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

/** Read maagi table data from a group for export. */
function getMaagiTableData(group: import('fabric').FabricObject): {
  rows: number
  cols: number
  cells: string[][]
  colWidths: number[]
  rowHeights: number[]
} | null {
  const g = group as unknown as Record<string, unknown>
  if (g[MAAGI_TABLE_KEY] !== true) return null
  const rows = Math.max(1, (g.maagiTableRows as number) ?? 3)
  const cols = Math.max(1, (g.maagiTableCols as number) ?? 3)
  const colWidths = (g.maagiTableColWidths as number[] | undefined) ?? Array(cols).fill(DEFAULT_CELL_WIDTH)
  const rowHeights = (g.maagiTableRowHeights as number[] | undefined) ?? Array(rows).fill(DEFAULT_CELL_HEIGHT)
  const { cells } = loadTableConfigFromGroup(group as import('fabric').Group)
  return { rows, cols, cells, colWidths, rowHeights }
}

function addTable() {
  if (!fabricCanvas || !fabricModule) return
  const rows = Math.max(1, Math.min(20, tableRows.value))
  const cols = Math.max(1, Math.min(10, tableCols.value))
  const headerLabels = getDefaultTableHeaders(cols)
  const colWidths = Array(cols).fill(DEFAULT_CELL_WIDTH)
  const rowHeights = Array(rows).fill(DEFAULT_CELL_HEIGHT)
  const totalW = colWidths.reduce((a, b) => a + b, 0)
  const totalH = rowHeights.reduce((a, b) => a + b, 0)
  const { x, y } = getCenter()
  const left = x - totalW / 2
  const top = y - totalH / 2
  const cells: string[][] = Array.from({ length: rows }, (_, r) =>
    r === 0 ? [...headerLabels] : Array(cols).fill('')
  )
  const tableGroup = buildTableGroup(rows, cols, cells, colWidths, rowHeights, left, top)
  fabricCanvas.add(tableGroup)
  fabricCanvas.setActiveObject(tableGroup)
  clampObjectToCanvas(tableGroup)
  fabricCanvas.requestRenderAll()
  nextTick(() => {
    ensureObjectVisible(tableGroup)
    openTableConfigForGroup(tableGroup as unknown as import('fabric').Group)
  })
  showTableDialog.value = false
  syncPropertiesFromSelection()
  saveHistory()
}

/** HTML for the line-items table: replaced at export so {{#each data.items}} fills rows when generating. */
function getLineItemsTableHtml(): string {
  return `<table class="items-table" style="width:100%;border-collapse:collapse;font-size:11px;">
<thead><tr style="background:#e2e8f0;">
<th style="text-align:left;padding:8px;border:1px solid #cbd5e1;">Item</th>
<th style="text-align:center;padding:8px;border:1px solid #cbd5e1;">Qty</th>
<th style="text-align:right;padding:8px;border:1px solid #cbd5e1;">Unit price</th>
<th style="text-align:right;padding:8px;border:1px solid #cbd5e1;">Total</th>
</tr></thead>
<tbody>
{{#each data.items}}
<tr>
<td style="padding:8px;border:1px solid #e2e8f0;">{{name}}</td>
<td style="text-align:center;padding:8px;border:1px solid #e2e8f0;">{{#if quantity}}{{quantity}}{{else}}1{{/if}}</td>
<td style="text-align:right;padding:8px;border:1px solid #e2e8f0;">{{formatCurrency unitPrice ../data.currency}}</td>
<td style="text-align:right;padding:8px;border:1px solid #e2e8f0;">{{formatCurrency totalAmount ../data.currency}}</td>
</tr>
{{/each}}
</tbody>
</table>`
}

/** Adds a placeholder that exports as the real line-items HTML table ({{#each data.items}}). Use for invoices. */
function addLineItemsTablePlaceholder() {
  if (!fabricCanvas || !fabricModule) return
  const { Rect, Textbox, Group } = fabricModule
  const cellW = 120
  const cellH = 24
  const cols = 4
  const rows = 2
  const left = CANVAS_MARGIN
  const top = 260
  const totalW = cols * cellW
  const totalH = rows * cellH
  const cells: import('fabric').FabricObject[] = []
  const headers = ['Item', 'Qty', 'Unit price', 'Total']
  for (let c = 0; c < cols; c++) {
    const rect = new Rect({
      left: left + c * cellW,
      top,
      width: cellW,
      height: cellH,
      fill: '#e2e8f0',
      stroke: '#94a3b8',
      strokeWidth: 1,
    })
    const text = new Textbox(headers[c] ?? `Header ${c + 1}`, {
      left: left + c * cellW + 4,
      top: top + 4,
      width: cellW - 8,
      height: cellH - 8,
      fontSize: 10,
      fontFamily: 'Arial',
      fill: '#334155',
    })
    cells.push(rect, text)
  }
  for (let r = 1; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      const rect = new Rect({
        left: left + c * cellW,
        top: top + r * cellH,
        width: cellW,
        height: cellH,
        fill: '#f8fafc',
        stroke: '#e2e8f0',
        strokeWidth: 1,
      })
      const hint = new Textbox(r === 1 && c === 0 ? 'Filled when generating' : '', {
        left: left + c * cellW + 4,
        top: top + r * cellH + 4,
        width: cellW - 8,
        height: cellH - 8,
        fontSize: 9,
        fontFamily: 'Arial',
        fill: '#94a3b8',
      })
      cells.push(rect, hint)
    }
  }
  const tableGroup = new Group(cells, { subTargetCheck: true }) as import('fabric').FabricObject & { set: (key: string, value: unknown) => void }
  tableGroup.set(LINE_ITEMS_PLACEHOLDER_KEY, true)
  fabricCanvas.add(tableGroup)
  fabricCanvas.setActiveObject(tableGroup)
  clampObjectToCanvas(tableGroup)
  fabricCanvas.requestRenderAll()
  nextTick(() => ensureObjectVisible(tableGroup))
  syncPropertiesFromSelection()
  saveHistory()
}

/** Add a text object at a fixed position (for starter presets) */
function addTextAt(
  left: number,
  top: number,
  content: string,
  opts?: { width?: number; fontSize?: number; fill?: string },
) {
  if (!fabricCanvas || !fabricModule) return
  const { Textbox } = fabricModule
  const width = opts?.width ?? 200
  const text = new Textbox(content, {
    left,
    top,
    width,
    fontSize: opts?.fontSize ?? defaultFontSize.value,
    fontFamily: defaultFontFamily.value,
    fill: opts?.fill ?? defaultStroke.value,
  })
  fabricCanvas.add(text)
  fabricCanvas.requestRenderAll()
}

/** Add a horizontal line (for starter presets) */
function addHorizontalLine(y: number, x1: number, x2: number) {
  if (!fabricCanvas || !fabricModule) return
  addLine(x1, y, x2, y, false)
}

/** Apply a predesigned starter layout. Call after initCanvas(). */
function applyStarterPreset(presetId: StarterPresetId) {
  if (!fabricCanvas || !fabricModule || presetId === 'blank') return
  const M = 40
  const W = canvasWidth.value - M * 2

  if (presetId === 'invoice-simple' || presetId === 'invoice-table') {
    addTextAt(M, 28, 'INVOICE', { width: 200, fontSize: 24, fill: '#1e293b' })
    addHorizontalLine(58, M, canvasWidth.value - M)
    addTextAt(M, 78, 'Invoice #', { width: 70, fontSize: 11 })
    addTextAt(M + 75, 78, '{{data.invoiceNumber}}', { width: 180, fontSize: 11 })
    addTextAt(M, 102, 'Date', { width: 70, fontSize: 11 })
    addTextAt(M + 75, 102, '{{data.invoiceDate}}', { width: 120, fontSize: 11 })
    addTextAt(M, 126, 'Due date', { width: 70, fontSize: 11 })
    addTextAt(M + 75, 126, '{{data.dueDate}}', { width: 120, fontSize: 11 })
    addTextAt(M, 165, 'Bill to', { width: 50, fontSize: 12 })
    addTextAt(M, 185, '{{data.renter.name}}', { width: 220, fontSize: 11 })
    addTextAt(M, 205, '{{data.renter.email}}', { width: 220, fontSize: 10 })
    addTextAt(M, 222, '{{data.property.title}}', { width: 220, fontSize: 10 })
    addTextAt(W - 120, 78, 'Total', { width: 60, fontSize: 12 })
    addTextAt(W - 115, 98, '{{data.total}} {{data.currency}}', { width: 110, fontSize: 11 })
    if (presetId === 'invoice-table') {
      addLineItemsTablePlaceholder()
    }
    fabricCanvas.requestRenderAll()
    return
  }

  if (presetId === 'statement-simple') {
    addTextAt(M, 28, 'ACCOUNT STATEMENT', { width: 280, fontSize: 22, fill: '#1e293b' })
    addHorizontalLine(58, M, canvasWidth.value - M)
    addTextAt(M, 78, 'Period', { width: 60, fontSize: 11 })
    addTextAt(M + 65, 78, '{{data.period}}', { width: 150, fontSize: 11 })
    addTextAt(M, 105, 'Property', { width: 60, fontSize: 11 })
    addTextAt(M + 65, 105, '{{data.property.title}}', { width: 220, fontSize: 11 })
    addTextAt(M, 135, 'Tenant', { width: 60, fontSize: 11 })
    addTextAt(M + 65, 135, '{{data.renter.name}}', { width: 220, fontSize: 11 })
    addTextAt(M, 175, 'Balance due', { width: 80, fontSize: 12 })
    addTextAt(M + 85, 175, '{{data.balanceDue}} {{data.currency}}', { width: 120, fontSize: 11 })
    fabricCanvas.requestRenderAll()
  }
}

function deleteSelected() {
  if (!fabricCanvas) return
  const active = fabricCanvas.getActiveObject()
  if (active) {
    fabricCanvas.remove(active)
    fabricCanvas.discardActiveObject()
    fabricCanvas.requestRenderAll()
    saveHistory()
  }
}

async function duplicateSelected() {
  if (!fabricCanvas) return
  const active = fabricCanvas.getActiveObject()
  if (!active) return
  try {
    const cloned = await active.clone()
    cloned.set({ left: (active.left ?? 0) + 20, top: (active.top ?? 0) + 20 })
    fabricCanvas.add(cloned)
    fabricCanvas.setActiveObject(cloned)
    fabricCanvas.requestRenderAll()
    syncPropertiesFromSelection()
    saveHistory()
  } catch (_) {
    // clone can fail for some object types
  }
}

function getObjectsToMove(): import('fabric').FabricObject[] {
  const active = fabricCanvas?.getActiveObject()
  if (!active) return []
  const type = (active as any).type
  if (type === 'activeSelection') {
    return (active as any).getObjects?.() ?? [active]
  }
  return [active]
}

function bringToFront() {
  if (!fabricCanvas) return
  const objects = getObjectsToMove()
  if (objects.length === 0) return
  objects.forEach((obj) => fabricCanvas!.bringObjectToFront(obj))
  objects.forEach((o) => o.setCoords())
  fabricCanvas.requestRenderAll()
  saveHistory()
}

function sendToBack() {
  if (!fabricCanvas) return
  const objects = getObjectsToMove()
  if (objects.length === 0) return
  objects.forEach((obj) => fabricCanvas!.sendObjectToBack(obj))
  objects.forEach((o) => o.setCoords())
  fabricCanvas.requestRenderAll()
  saveHistory()
}

function bringForward() {
  if (!fabricCanvas) return
  const objects = getObjectsToMove()
  if (objects.length === 0) return
  objects.forEach((obj) => fabricCanvas!.bringObjectForward(obj))
  objects.forEach((o) => o.setCoords())
  fabricCanvas.requestRenderAll()
  saveHistory()
}

function sendBackward() {
  if (!fabricCanvas) return
  const objects = getObjectsToMove()
  if (objects.length === 0) return
  objects.forEach((obj) => fabricCanvas!.sendObjectBackwards(obj))
  objects.forEach((o) => o.setCoords())
  fabricCanvas.requestRenderAll()
  saveHistory()
}

function alignSelectedLeft() {
  const obj = fabricCanvas?.getActiveObject()
  if (!obj || !fabricCanvas) return
  const rect = getAbsoluteBoundingRect(obj)
  const dx = CANVAS_MARGIN - rect.left
  obj.set('left', (obj.left ?? 0) + dx)
  obj.setCoords()
  fabricCanvas.requestRenderAll()
  saveHistory()
}
function alignSelectedCenter() {
  const obj = fabricCanvas?.getActiveObject()
  if (!obj || !fabricCanvas) return
  const rect = getAbsoluteBoundingRect(obj)
  const centerX = rect.left + rect.width / 2
  const dx = canvasWidth.value / 2 - centerX
  obj.set('left', (obj.left ?? 0) + dx)
  obj.setCoords()
  fabricCanvas.requestRenderAll()
  saveHistory()
}
function alignSelectedRight() {
  const obj = fabricCanvas?.getActiveObject()
  if (!obj || !fabricCanvas) return
  const rect = getAbsoluteBoundingRect(obj)
  const rightEdge = rect.left + rect.width
  const dx = (canvasWidth.value - CANVAS_MARGIN) - rightEdge
  obj.set('left', (obj.left ?? 0) + dx)
  obj.setCoords()
  fabricCanvas.requestRenderAll()
  saveHistory()
}
function distributeSelectedVertically() {
  const active = fabricCanvas?.getActiveObject()
  if (!active || !fabricCanvas) return
  const objects = active.type === 'activeSelection' ? (active as any).getObjects() : [active]
  if (objects.length < 2) return
  const sorted = [...objects].sort((a: any, b: any) => (a.top ?? 0) - (b.top ?? 0))
  const first = sorted[0]
  const last = sorted[sorted.length - 1]
  const top0 = first.top ?? 0
  const bottomN = (last.top ?? 0) + ((last as any).height ?? 0)
  const gap = (bottomN - top0) / (sorted.length - 1)
  sorted.forEach((obj: any, i) => {
    if (i === 0) return
    const h = obj.height ?? 0
    obj.set('top', top0 + i * gap - h / 2)
  })
  fabricCanvas.requestRenderAll()
}

const previewHtml = ref('')
function buildPreviewWithSampleData(): string {
  const html = getExportedHtml()
  if (!html) return ''
  const sample: Record<string, string> = {
    'data.invoiceNumber': 'INV-2026-001',
    'data.invoiceDate': '2026-02-10',
    'data.dueDate': '2026-02-28',
    'data.status': 'unpaid',
    'data.currency': 'XOF',
    'data.subtotal': '350,000',
    'data.taxAmount': '0',
    'data.total': '350,000',
    'data.amountPaid': '0',
    'data.balanceDue': '350,000',
    'data.renter.name': 'John Tenant',
    'data.renter.email': 'tenant@example.com',
    'data.renter.phone': '+221 77 123 4567',
    'data.owner.name': 'Amadou Diop',
    'data.property.title': 'Villa Moderne à Almadies',
    'data.property.address': '123 Appartment Str, Almadies, Dakar',
    'data.property.property_code': 'TST03-DEMO3-X',
  }
  let out = html
  for (const [key, value] of Object.entries(sample)) {
    const re = new RegExp(`\\{\\{${key.replace(/\./g, '\\.')}\\}\\}`, 'g')
    out = out.replace(re, value)
  }
  out = out.replace(/\{\{[^}]+}\}/g, '—')
  return out
}
function refreshPreview() {
  previewHtml.value = buildPreviewWithSampleData()
}

function isTextLike(obj: import('fabric').FabricObject): boolean {
  const t = (obj as any).type
  return t === 'textbox' || t === 'i-text' || t === 'text'
}

function handleCanvasDblClick(e: import('fabric').TPointerEventInfo<import('fabric').TPointerEvent>) {
  if (!fabricCanvas || !fabricModule) return
  const info = fabricCanvas.findTarget(e.e)
  const target = info?.target
  const subTargets = info?.subTargets ?? []
  const textObj = isTextLike(target as import('fabric').FabricObject)
    ? (target as import('fabric').FabricObject)
    : subTargets.find((o) => isTextLike(o)) as import('fabric').FabricObject | undefined
  if (!textObj || !isTextLike(textObj)) return
  const textObjAny = textObj as import('fabric').FabricObject & { group?: import('fabric').Group; enterEditing?: () => void; once: (event: string, fn: () => void) => void; off: (event: string, fn: () => void) => void }
  const group = textObjAny.group
  if (group && isMaagiTable(group)) {
    fabricCanvas.setActiveObject(group)
    openTableConfigForGroup(group)
    return
  }
  if (group) {
    editingFromGroup = group
    ;(group as import('fabric').Group).exitGroup(textObj, true)
    fabricCanvas.add(textObj)
    fabricCanvas.setActiveObject(textObj)
    textObj.setCoords()
    const onceExited = () => {
      if (!fabricCanvas || !editingFromGroup) return
      fabricCanvas.remove(textObj)
      editingFromGroup.add(textObj)
      if (!fabricCanvas.getObjects().includes(editingFromGroup)) fabricCanvas.add(editingFromGroup)
      fabricCanvas.setActiveObject(editingFromGroup)
      editingFromGroup.setCoords()
      fabricCanvas.requestRenderAll()
      saveHistory()
      editingFromGroup = null
      textObjAny.off('editing:exited', onceExited)
    }
    textObjAny.once('editing:exited', onceExited)
  }
  textObjAny.enterEditing?.()
  fabricCanvas.requestRenderAll()
}

function handleCanvasMouseDown(e: any) {
  if (!fabricCanvas || !fabricModule) return
  const pt = e.pointer
  if (activeTool.value === 'line' || activeTool.value === 'arrow') {
    if (!lineStart.value) {
      lineStart.value = { x: pt.x, y: pt.y }
    } else {
      addLine(lineStart.value.x, lineStart.value.y, pt.x, pt.y, activeTool.value === 'arrow')
      lineStart.value = null
      setTool('select')
    }
    return
  }
  if (activeTool.value === 'text') {
    addText()
    setTool('select')
    return
  }
  if (activeTool.value === 'rect') {
    addRect()
    setTool('select')
    return
  }
  if (activeTool.value === 'circle') {
    addCircle()
    setTool('select')
    return
  }
  if (activeTool.value === 'ellipse') {
    addEllipse()
    setTool('select')
    return
  }
  if (activeTool.value === 'triangle') {
    addTriangle()
    setTool('select')
    return
  }
}

function triggerImageUpload() {
  fileInputRef.value?.click()
}

function handleImageUpload(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !fabricCanvas || !fabricModule) return
  const reader = new FileReader()
  reader.onload = () => {
    const dataUrl = reader.result as string
    if (!dataUrl) return
    fabricModule!.FabricImage.fromURL(dataUrl).then((img) => {
      img.scaleToWidth(200)
      img.set('opacity', defaultOpacity.value)
      fabricCanvas!.add(img)
      fabricCanvas!.setActiveObject(img)
      clampObjectToCanvas(img)
      fabricCanvas!.requestRenderAll()
      nextTick(() => ensureObjectVisible(img))
      syncPropertiesFromSelection()
      saveHistory()
    })
  }
  reader.readAsDataURL(file)
  input.value = ''
}

function getAbsoluteBoundingRect(obj: import('fabric').FabricObject): { left: number; top: number; width: number; height: number } {
  return (obj as import('fabric').FabricObject & { getBoundingRect(absolute?: boolean): { left: number; top: number; width: number; height: number } }).getBoundingRect(true)
}

/** Scroll the canvas container so the object is in view (for the editor). */
function ensureObjectVisible(obj: import('fabric').FabricObject) {
  const container = canvasContainerRef.value
  if (!container || !fabricCanvas) return
  const rect = getAbsoluteBoundingRect(obj)
  const el = canvasEl.value
  if (!el) return
  const wrapper = el.parentElement as HTMLElement | null
  if (!wrapper) return
  const wr = wrapper.getBoundingClientRect()
  const cr = container.getBoundingClientRect()
  const objLeftInContent = container.scrollLeft + (wr.left - cr.left) + rect.left
  const objTopInContent = container.scrollTop + (wr.top - cr.top) + rect.top
  const objRightInContent = objLeftInContent + rect.width
  const objBottomInContent = objTopInContent + rect.height
  const pad = 24
  let scrollLeft = container.scrollLeft
  let scrollTop = container.scrollTop
  if (objLeftInContent < scrollLeft + pad) scrollLeft = Math.max(0, objLeftInContent - pad)
  else if (objRightInContent > scrollLeft + container.clientWidth - pad) scrollLeft = Math.min(container.scrollWidth - container.clientWidth, objRightInContent - container.clientWidth + pad)
  if (objTopInContent < scrollTop + pad) scrollTop = Math.max(0, objTopInContent - pad)
  else if (objBottomInContent > scrollTop + container.clientHeight - pad) scrollTop = Math.min(container.scrollHeight - container.clientHeight, objBottomInContent - container.clientHeight + pad)
  container.scrollLeft = scrollLeft
  container.scrollTop = scrollTop
}

function applyCanvasDimensions() {
  if (!fabricCanvas) return
  const w = Math.max(200, Math.min(2000, canvasWidth.value))
  const h = Math.max(200, Math.min(3000, canvasHeight.value))
  canvasWidth.value = w
  canvasHeight.value = h
  fabricCanvas.setDimensions({ width: w, height: h })
  fabricCanvas.requestRenderAll()
  saveHistory()
}

function setCanvasPreset(w: number, h: number) {
  canvasWidth.value = w
  canvasHeight.value = h
  applyCanvasDimensions()
}

/** Clamp an object (or group) so its bounding box stays within the canvas. */
function clampObjectToCanvas(obj: import('fabric').FabricObject) {
  const rect = getAbsoluteBoundingRect(obj)
  let dx = 0
  let dy = 0
  if (rect.left < 0) dx = -rect.left
  else if (rect.left + rect.width > canvasWidth.value) dx = canvasWidth.value - (rect.left + rect.width)
  if (rect.top < 0) dy = -rect.top
  else if (rect.top + rect.height > canvasHeight.value) dy = canvasHeight.value - (rect.top + rect.height)
  if (dx !== 0 || dy !== 0) {
    obj.set({
      left: (obj.left ?? 0) + dx,
      top: (obj.top ?? 0) + dy,
    })
    obj.setCoords()
  }
  // For text, also cap width so it doesn't exceed canvas
  const o = obj as any
  if (o.type === 'textbox' && o.width != null) {
    const scaleX = obj.scaleX ?? 1
    const currentW = o.width * scaleX
    const maxW = canvasWidth.value - CANVAS_MARGIN - (obj.left ?? 0)
    if (currentW > maxW && maxW > 0) {
      obj.set('width', Math.max(40, maxW / scaleX))
      obj.setCoords()
    }
  }
}

async function initCanvas() {
  const el = canvasEl.value
  if (!el) return
  fabricModule = await import('fabric')
  const { Canvas } = fabricModule
  fabricCanvas = new Canvas(el, {
    width: canvasWidth.value,
    height: canvasHeight.value,
    selection: true,
    backgroundColor: '#ffffff',
  })
  fabricCanvas.on('mouse:down', handleCanvasMouseDown)
  fabricCanvas.on('mouse:dblclick', handleCanvasDblClick)
  fabricCanvas.on('selection:created', (e) => {
    selectionVersion.value++
    syncPropertiesFromSelection()
    const first = e.selected?.[0]
    if (first) {
      nextTick(() => ensureObjectVisible(first))
      if (isMaagiTable(first)) nextTick(() => openTableConfigForGroup(first))
    }
  })
  fabricCanvas.on('selection:updated', (e) => {
    selectionVersion.value++
    syncPropertiesFromSelection()
    const first = e.selected?.[0]
    if (first && isMaagiTable(first)) openTableConfigForGroup(first)
  })
  fabricCanvas.on('selection:cleared', () => {
    selectionVersion.value++
    isTextObject.value = false
    noFill.value = false
    noStroke.value = false
    selectedFill.value = defaultFill.value
    selectedStroke.value = defaultStroke.value
    selectedStrokeWidth.value = defaultStrokeWidth.value
    selectedOpacity.value = defaultOpacity.value
    closeTableConfigPanel()
  })
  fabricCanvas.on('object:modified', () => {
    const active = fabricCanvas?.getActiveObject()
    if (active) clampObjectToCanvas(active)
    saveHistory()
  })
  // Constrain during drag so element cannot leave the white canvas
  fabricCanvas.on('object:moving', (e) => {
    const obj = e.target
    if (!obj) return
    const rect = getAbsoluteBoundingRect(obj)
    let dx = 0
    let dy = 0
    if (rect.left < 0) dx = -rect.left
    else if (rect.left + rect.width > canvasWidth.value) dx = canvasWidth.value - (rect.left + rect.width)
    if (rect.top < 0) dy = -rect.top
    else if (rect.top + rect.height > canvasHeight.value) dy = canvasHeight.value - (rect.top + rect.height)
    if (dx !== 0 || dy !== 0) {
      obj.set({ left: (obj.left ?? 0) + dx, top: (obj.top ?? 0) + dy })
      obj.setCoords()
    }
  })
  // Constrain during resize so bounding box cannot exceed canvas (nudge position only; full clamp on object:modified)
  fabricCanvas.on('object:scaling', (e) => {
    const obj = e.target
    if (!obj) return
    const rect = getAbsoluteBoundingRect(obj)
    let dx = 0
    let dy = 0
    if (rect.left < 0) dx = -rect.left
    else if (rect.left + rect.width > canvasWidth.value) dx = canvasWidth.value - (rect.left + rect.width)
    if (rect.top < 0) dy = -rect.top
    else if (rect.top + rect.height > canvasHeight.value) dy = canvasHeight.value - (rect.top + rect.height)
    if (dx !== 0 || dy !== 0) {
      obj.set({ left: (obj.left ?? 0) + dx, top: (obj.top ?? 0) + dy })
      obj.setCoords()
    }
  })
}

function getExportedHtml(): string {
  if (!fabricCanvas) return ''
  const objects = fabricCanvas.getObjects()
  type TableOverlay = { index: number; left: number; top: number; width: number; height: number; html: string }
  const overlays: TableOverlay[] = []
  const toRemove: { index: number; ref: import('fabric').FabricObject }[] = []
  objects.forEach((obj, index) => {
    const r = obj as unknown as Record<string, unknown>
    if (r[LINE_ITEMS_PLACEHOLDER_KEY] === true) {
      const rect = (obj as import('fabric').FabricObject & { getBoundingRect(absolute?: boolean): { left: number; top: number; width: number; height: number } }).getBoundingRect(true)
      overlays.push({ index, left: rect.left, top: rect.top, width: rect.width, height: rect.height, html: getLineItemsTableHtml() })
      toRemove.push({ index, ref: obj })
    } else if (r[MAAGI_TABLE_KEY] === true) {
      const tableData = getMaagiTableData(obj)
      if (tableData) {
        const rect = (obj as import('fabric').FabricObject & { getBoundingRect(absolute?: boolean): { left: number; top: number; width: number; height: number } }).getBoundingRect(true)
        const html = getMaagiTableHtml(tableData.rows, tableData.cols, tableData.cells, tableData.colWidths, tableData.rowHeights)
        overlays.push({ index, left: rect.left, top: rect.top, width: rect.width, height: rect.height, html })
        toRemove.push({ index, ref: obj })
      }
    }
  })
  toRemove.sort((a, b) => b.index - a.index).forEach(({ ref }) => {
    fabricCanvas!.remove(ref)
  })
  const svg = fabricCanvas.toSVG({
    encoding: 'UTF-8',
    viewBox: { x: 0, y: 0, width: canvasWidth.value, height: canvasHeight.value },
  })
  toRemove.sort((a, b) => a.index - b.index).forEach(({ index, ref }) => {
    fabricCanvas!.insertAt(index, ref)
  })
  fabricCanvas.requestRenderAll()
  const tableOverlaysHtml = overlays
    .map(
      (o) =>
        `<div class="template-table-overlay" style="position:absolute;left:${Math.round(o.left)}px;top:${Math.round(o.top)}px;width:${Math.round(o.width)}px;height:${Math.round(o.height)}px;overflow:hidden;box-sizing:border-box;">${o.html}</div>`
    )
    .join('\n')
  return `<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"></head>
<body style="margin:0;padding:0;">
<div class="template-canvas" style="width:${canvasWidth.value}px;height:${canvasHeight.value}px;position:relative;background:#fff;overflow:hidden;box-sizing:border-box;">
${svg}
${tableOverlaysHtml}
</div>
</body>
</html>`.trim()
}

function handleKeydown(e: KeyboardEvent) {
  if (viewMode.value !== 'design') return
  const target = e.target as HTMLElement
  if (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable) return
  if (e.key === 'Delete' || e.key === 'Backspace') {
    e.preventDefault()
    deleteSelected()
    return
  }
  if (e.ctrlKey || e.metaKey) {
    if (e.key === 'z') {
      e.preventDefault()
      if (e.shiftKey) redo()
      else undo()
      return
    }
    if (e.key === 'y') {
      e.preventDefault()
      redo()
    }
  }
}

onMounted(async () => {
  await nextTick()
  await initCanvas()
  let restoredDraft = false
  try {
    const raw = localStorage.getItem(getDraftKey())
    if (raw && fabricCanvas) {
      const draft = JSON.parse(raw) as { json?: string; canvasWidth?: number; canvasHeight?: number }
      if (draft.json) {
        if (draft.canvasWidth != null && draft.canvasHeight != null) {
          canvasWidth.value = Math.max(200, Math.min(2000, draft.canvasWidth))
          canvasHeight.value = Math.max(200, Math.min(3000, draft.canvasHeight))
          fabricCanvas.setDimensions({ width: canvasWidth.value, height: canvasHeight.value })
        }
        await loadState(draft.json)
        restoredDraft = (fabricCanvas?.getObjects().length ?? 0) > 0
      }
    }
  } catch (_) {
    // no draft or invalid
  }
  if (!restoredDraft && fabricCanvas?.getObjects().length === 0 && props.starterPreset && props.starterPreset !== 'blank') {
    applyStarterPreset(props.starterPreset)
  }
  fabricCanvas?.requestRenderAll()
  saveHistory()
  window.addEventListener('keydown', handleKeydown)
})

watch(viewMode, (mode) => {
  if (mode === 'preview') refreshPreview()
})

watch([tableConfigRows, tableConfigCols], () => {
  if (showTableConfigPanel.value) normalizeTableConfigCells()
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  if (fabricCanvas) {
    fabricCanvas.off('mouse:down', handleCanvasMouseDown)
    fabricCanvas.off('mouse:dblclick', handleCanvasDblClick)
    fabricCanvas.off('selection:created', syncPropertiesFromSelection)
    fabricCanvas.off('selection:updated', syncPropertiesFromSelection)
    fabricCanvas.off('selection:cleared')
    fabricCanvas.dispose()
    fabricCanvas = null
  }
  fabricModule = null
})

defineExpose({
  getExportedHtml,
  clearDraft,
})
</script>

<template>
  <div class="flex flex-col h-full bg-muted/30">
    <input ref="fileInputRef" type="file" accept="image/*" class="hidden" @change="handleImageUpload" />

    <!-- Top: Toolbars -->
    <div class="shrink-0 flex border-b border-border bg-card">
      <!-- Left: Components -->
      <div class="w-[220px] border-r border-border p-2">
        <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">Components</div>
        <div class="flex flex-wrap gap-1">
          <Button variant="ghost" size="icon" title="Select" :class="activeTool === 'select' ? 'bg-primary/10 text-primary' : ''" @click="setTool('select')">
            <MousePointer2 class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Text" @click="setTool('text'); addText(); setTool('select')">
            <Type class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Rectangle" @click="setTool('rect'); addRect(); setTool('select')">
            <Square class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Circle" @click="setTool('circle'); addCircle(); setTool('select')">
            <Circle class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Ellipse" @click="setTool('ellipse'); addEllipse(); setTool('select')">
            <CircleDot class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Triangle" @click="setTool('triangle'); addTriangle(); setTool('select')">
            <TriangleIcon class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Line" @click="setTool('line')">
            <Minus class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Arrow" @click="setTool('arrow')">
            <ArrowRight class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Table" @click="showTableDialog = true">
            <TableIcon class="h-4 w-4" />
          </Button>
          <Button
            v-if="documentType === 'invoice'"
            variant="ghost"
            size="icon"
            title="Line items table (repeats per item when generating)"
            @click="addLineItemsTablePlaceholder(); setTool('select')"
          >
            <ListOrdered class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="Image" @click="triggerImageUpload">
            <ImagePlus class="h-4 w-4" />
          </Button>
        </div>
      </div>

      <!-- Center: Undo, Redo, View Mode Toggle -->
      <div class="flex-1 flex items-center gap-2 px-3 py-2">
        <Button variant="ghost" size="icon" title="Undo (Ctrl+Z)" :disabled="!canUndo" @click="undo">
          <Undo2 class="h-4 w-4" />
        </Button>
        <Button variant="ghost" size="icon" title="Redo (Ctrl+Shift+Z)" :disabled="!canRedo" @click="redo">
          <Redo2 class="h-4 w-4" />
        </Button>
        <span class="w-px h-5 bg-border" />
        <div class="flex rounded-lg border border-border p-0.5 bg-muted/50">
          <button
            type="button"
            class="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md transition-colors"
            :class="viewMode === 'design' ? 'bg-background shadow text-foreground' : 'text-muted-foreground hover:text-foreground'"
            @click="viewMode = 'design'"
          >
            <Code class="h-3.5 w-3.5" />
            Design
          </button>
          <button
            type="button"
            class="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md transition-colors"
            :class="viewMode === 'preview' ? 'bg-background shadow text-foreground' : 'text-muted-foreground hover:text-foreground'"
            @click="viewMode = 'preview'; refreshPreview()"
          >
            <Eye class="h-3.5 w-3.5" />
            Preview
          </button>
        </div>
        <span class="text-xs text-muted-foreground">{{ viewMode === 'design' ? 'Edit layout and place merge fields' : 'Live data preview' }}</span>
      </div>

      <!-- Right: Properties -->
      <div class="w-[272px] border-l border-border p-2">
        <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">Properties</div>
        <div class="flex flex-wrap gap-1">
          <Button variant="ghost" size="sm" title="Delete (Del)" :disabled="!hasSelection" @click="deleteSelected">
            <Trash2 class="h-3 w-3" />
          </Button>
          <Button variant="ghost" size="sm" title="Align left" :disabled="!hasSelection" @click="alignSelectedLeft">
            <AlignHorizontalJustifyStart class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="sm" title="Align center" :disabled="!hasSelection" @click="alignSelectedCenter">
            <AlignHorizontalJustifyCenter class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="sm" title="Align right" :disabled="!hasSelection" @click="alignSelectedRight">
            <AlignHorizontalJustifyEnd class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>

    <!-- Bottom: Main Content Area -->
    <div class="flex flex-1 min-h-0">
      <!-- Left: Dynamic Data -->
      <div class="w-[220px] shrink-0 border-r border-border bg-card overflow-y-auto p-2">
        <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2 flex items-center gap-1">
          <Variable class="h-3 w-3" />
          Dynamic data
        </div>
        <input v-model="mergeFieldSearch" type="text" placeholder="Search..." class="w-full px-2 py-1.5 text-xs border border-border rounded mb-2 bg-background" />
        <div class="space-y-3">
          <div v-for="(fields, group) in mergeFieldsByGroup" :key="group" class="space-y-1">
            <div class="text-[10px] font-medium text-muted-foreground px-1">{{ group }}</div>
            <button
              v-for="f in fields"
              :key="f.path"
              type="button"
              class="w-full text-left px-2 py-1.5 text-xs rounded hover:bg-muted truncate border border-transparent hover:border-border"
              @click="insertMergeField(f.path)"
            >
              {{ f.label }}
            </button>
          </div>
        </div>
      </div>

      <!-- Center: Canvas (fixed size, 1:1) or Preview. v-show keeps canvas in DOM so Fabric stays bound. -->
      <div class="flex-1 min-w-0 flex flex-col min-h-0">
        <div v-show="viewMode === 'design'" ref="canvasContainerRef" class="flex-1 min-h-[500px] overflow-auto flex items-center justify-center bg-muted/30 p-4">
          <div
            class="shadow-lg border border-border shrink-0 bg-white"
            :style="{ width: canvasWidth + 'px', height: canvasHeight + 'px' }"
          >
            <canvas
              ref="canvasEl"
              :width="canvasWidth"
              :height="canvasHeight"
              class="block w-full h-full"
              style="display: block; width: 100%; height: 100%;"
            />
          </div>
        </div>
        <div v-show="viewMode === 'preview'" class="flex-1 min-h-0 overflow-auto flex items-center justify-center bg-muted/30 p-4">
          <div
            v-if="previewHtml"
            class="shadow-lg border border-border bg-white shrink-0 overflow-hidden"
            :style="{ width: canvasWidth + 'px', height: canvasHeight + 'px' }"
          >
            <iframe
              :srcdoc="previewHtml"
              class="block w-full h-full border-0"
              :style="{ width: canvasWidth + 'px', height: canvasHeight + 'px' }"
              title="Preview"
            />
          </div>
          <div v-else class="flex items-center justify-center h-64 text-sm text-muted-foreground">Switch to Design, add content, then switch back to Preview.</div>
        </div>
      </div>

      <!-- Right: Detailed Properties -->
      <div class="w-[272px] shrink-0 border-l border-border bg-card overflow-y-auto p-3 space-y-4">
        <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">Fill &amp; Stroke</div>
        <div class="space-y-2">
          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="text-xs text-muted-foreground">Fill</label>
              <button
                type="button"
                class="text-xs text-primary hover:underline"
                :class="noFill ? 'font-medium' : ''"
                @click="setNoFill(!noFill)"
              >
                {{ noFill ? 'No color' : 'None' }}
              </button>
            </div>
            <div class="flex items-center gap-2">
              <input
                :value="noFill ? '#f1f5f9' : selectedFill"
                type="color"
                class="w-10 h-8 rounded border border-border cursor-pointer"
                :disabled="noFill"
                @input="!noFill && applyFill(($event.target as HTMLInputElement).value)"
              >
              <input
                :value="noFill ? '—' : selectedFill"
                type="text"
                class="flex-1 px-2 py-1 text-xs border border-border rounded bg-background"
                :disabled="noFill"
                @change="!noFill && applyFill(($event.target as HTMLInputElement).value)"
              >
            </div>
          </div>
          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="text-xs text-muted-foreground">Stroke</label>
              <button
                type="button"
                class="text-xs text-primary hover:underline"
                :class="noStroke ? 'font-medium' : ''"
                @click="setNoStroke(!noStroke)"
              >
                {{ noStroke ? 'No color' : 'None' }}
              </button>
            </div>
            <div class="flex items-center gap-2">
              <input
                :value="noStroke ? '#64748b' : selectedStroke"
                type="color"
                class="w-10 h-8 rounded border border-border cursor-pointer"
                :disabled="noStroke"
                @input="!noStroke && applyStroke(($event.target as HTMLInputElement).value)"
              >
              <input
                :value="noStroke ? '—' : selectedStroke"
                type="text"
                class="flex-1 px-2 py-1 text-xs border border-border rounded bg-background"
                :disabled="noStroke"
                @change="!noStroke && applyStroke(($event.target as HTMLInputElement).value)"
              >
            </div>
          </div>
          <div>
            <label class="text-xs text-muted-foreground block mb-1">Stroke width</label>
            <input
              v-model.number="selectedStrokeWidth"
              type="number"
              min="0"
              max="50"
              class="w-full px-2 py-1 text-xs border border-border rounded bg-background"
              @change="applyStrokeWidth(selectedStrokeWidth)"
            >
          </div>
          <div>
            <label class="text-xs text-muted-foreground block mb-1">Opacity</label>
            <input
              v-model.number="selectedOpacity"
              type="number"
              min="0"
              max="1"
              step="0.1"
              class="w-full px-2 py-1 text-xs border border-border rounded bg-background"
              @change="applyOpacity(selectedOpacity)"
            >
          </div>
        </div>
        <template v-if="isTextObject">
          <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground pt-2">Text</div>
          <div class="space-y-2">
            <div>
              <label class="text-xs text-muted-foreground block mb-1">Font</label>
              <select
                :value="selectedFontFamily"
                class="w-full px-2 py-1 text-xs border border-border rounded bg-background"
                @change="applyTextStyle('fontFamily', ($event.target as HTMLSelectElement).value)"
              >
                <option value="Arial">Arial</option>
                <option value="Helvetica">Helvetica</option>
                <option value="Times New Roman">Times New Roman</option>
                <option value="Georgia">Georgia</option>
                <option value="Courier New">Courier New</option>
                <option value="Verdana">Verdana</option>
              </select>
            </div>
            <div>
              <label class="text-xs text-muted-foreground block mb-1">Size</label>
              <input
                v-model.number="selectedFontSize"
                type="number"
                min="8"
                max="120"
                class="w-full px-2 py-1 text-xs border border-border rounded bg-background"
                @change="applyTextStyle('fontSize', selectedFontSize)"
              >
            </div>
            <div class="flex gap-1">
              <Button
                variant="ghost"
                size="sm"
                class="flex-1 text-xs"
                :class="selectedFontWeight === 'bold' ? 'bg-primary/10' : ''"
                @click="applyTextStyle('fontWeight', selectedFontWeight === 'bold' ? 'normal' : 'bold')"
              >
                B
              </Button>
              <Button
                variant="ghost"
                size="sm"
                class="flex-1 text-xs"
                :class="selectedFontStyle === 'italic' ? 'bg-primary/10' : ''"
                @click="applyTextStyle('fontStyle', selectedFontStyle === 'italic' ? 'normal' : 'italic')"
              >
                I
              </Button>
            </div>
            <div>
              <label class="text-xs text-muted-foreground block mb-1">Align</label>
              <div class="flex gap-1">
                <Button variant="ghost" size="sm" class="flex-1 text-xs" :class="selectedTextAlign === 'left' ? 'bg-primary/10' : ''" @click="applyTextStyle('textAlign', 'left')">L</Button>
                <Button variant="ghost" size="sm" class="flex-1 text-xs" :class="selectedTextAlign === 'center' ? 'bg-primary/10' : ''" @click="applyTextStyle('textAlign', 'center')">C</Button>
                <Button variant="ghost" size="sm" class="flex-1 text-xs" :class="selectedTextAlign === 'right' ? 'bg-primary/10' : ''" @click="applyTextStyle('textAlign', 'right')">R</Button>
              </div>
            </div>
          </div>
        </template>

        <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground pt-2">Layer</div>
        <div class="flex flex-wrap gap-1">
          <Button variant="ghost" size="sm" title="Bring to front" :disabled="!hasSelection" @click="bringToFront"><ArrowUp class="h-4 w-4" /></Button>
          <Button variant="ghost" size="sm" title="Send to back" :disabled="!hasSelection" @click="sendToBack"><ArrowDown class="h-4 w-4" /></Button>
          <Button variant="ghost" size="sm" title="Bring forward" :disabled="!hasSelection" @click="bringForward"><ChevronUp class="h-4 w-4" /></Button>
          <Button variant="ghost" size="sm" title="Send backward" :disabled="!hasSelection" @click="sendBackward"><ChevronDown class="h-4 w-4" /></Button>
        </div>
        <div class="flex gap-1 pt-1">
          <Button variant="ghost" size="sm" class="flex-1 text-xs" title="Duplicate" :disabled="!hasSelection" @click="duplicateSelected">Duplicate</Button>
        </div>

        <template v-if="!hasSelection">
          <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground pt-2">Page</div>
          <div class="text-xs text-muted-foreground">{{ canvasWidth }} × {{ canvasHeight }} px</div>
          <div class="flex gap-2 mt-2">
            <div class="flex items-center gap-1">
              <label class="text-[10px] text-muted-foreground w-8">W</label>
              <input
                v-model.number="canvasWidth"
                type="number"
                min="200"
                max="2000"
                class="w-14 px-1.5 py-0.5 text-xs border border-border rounded bg-background"
                @change="applyCanvasDimensions"
              >
            </div>
            <div class="flex items-center gap-1">
              <label class="text-[10px] text-muted-foreground w-8">H</label>
              <input
                v-model.number="canvasHeight"
                type="number"
                min="200"
                max="3000"
                class="w-14 px-1.5 py-0.5 text-xs border border-border rounded bg-background"
                @change="applyCanvasDimensions"
              >
            </div>
          </div>
          <div class="flex flex-wrap gap-1 mt-1">
            <Button variant="ghost" size="sm" class="text-[10px] h-6" @click="setCanvasPreset(595, 842)">A4</Button>
            <Button variant="ghost" size="sm" class="text-[10px] h-6" @click="setCanvasPreset(612, 792)">Letter</Button>
          </div>
        </template>
      </div>
    </div>

    <!-- Table dialog (insert new table) -->
    <div
      v-if="showTableDialog"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      @click.self="showTableDialog = false"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl p-4 w-64">
        <h3 class="text-sm font-semibold mb-3">Insert table</h3>
        <div class="space-y-2">
          <div>
            <label class="text-xs text-muted-foreground block">Rows</label>
            <input v-model.number="tableRows" type="number" min="1" max="20" class="w-full px-2 py-1 text-sm border border-border rounded" />
          </div>
          <div>
            <label class="text-xs text-muted-foreground block">Columns</label>
            <input v-model.number="tableCols" type="number" min="1" max="10" class="w-full px-2 py-1 text-sm border border-border rounded" />
          </div>
        </div>
        <div class="flex gap-2 mt-4">
          <Button variant="outline" class="flex-1" @click="showTableDialog = false">Cancel</Button>
          <Button class="flex-1" @click="addTable">Insert</Button>
        </div>
      </div>
    </div>

    <!-- Table configuration (when a table is selected: set rows/cols and each cell = text or merge field) -->
    <div
      v-if="showTableConfigPanel"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      @click.self="closeTableConfigPanel"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl p-4 max-w-2xl w-full max-h-[85vh] flex flex-col">
        <h3 class="text-sm font-semibold mb-3">Table configuration</h3>
        <p class="text-xs text-muted-foreground mb-3">{{ tableConfigPanelHint }}</p>
        <div class="flex gap-4 mb-3">
          <div>
            <label class="text-xs text-muted-foreground block">Rows</label>
            <input v-model.number="tableConfigRows" type="number" min="1" max="20" class="w-20 px-2 py-1 text-sm border border-border rounded" />
          </div>
          <div>
            <label class="text-xs text-muted-foreground block">Columns</label>
            <input v-model.number="tableConfigCols" type="number" min="1" max="10" class="w-20 px-2 py-1 text-sm border border-border rounded" />
          </div>
        </div>
        <div class="mb-3 space-y-2">
          <div class="text-xs font-medium text-muted-foreground">Column widths (px) — content is constrained when generating documents</div>
          <div class="flex flex-wrap gap-2">
            <div v-for="ci in tableConfigCols" :key="'cw-' + ci" class="flex items-center gap-1">
              <label class="text-[10px] text-muted-foreground w-6">C{{ ci }}</label>
              <input
                :value="(tableConfigColWidths[ci - 1] ?? DEFAULT_CELL_WIDTH)"
                type="number"
                :min="MIN_CELL_SIZE"
                class="w-16 px-2 py-1 text-xs border border-border rounded"
                @input="setTableConfigColWidth(ci - 1, Number(($event.target as HTMLInputElement).value))"
              />
            </div>
          </div>
        </div>
        <div class="mb-3 space-y-2">
          <div class="text-xs font-medium text-muted-foreground">Row heights (px) — content is constrained when generating documents</div>
          <div class="flex flex-wrap gap-2">
            <div v-for="ri in tableConfigRows" :key="'rh-' + ri" class="flex items-center gap-1">
              <label class="text-[10px] text-muted-foreground w-6">R{{ ri }}</label>
              <input
                :value="(tableConfigRowHeights[ri - 1] ?? DEFAULT_CELL_HEIGHT)"
                type="number"
                :min="MIN_CELL_SIZE"
                class="w-16 px-2 py-1 text-xs border border-border rounded"
                @input="setTableConfigRowHeight(ri - 1, Number(($event.target as HTMLInputElement).value))"
              />
            </div>
          </div>
        </div>
        <div class="flex-1 min-h-0 overflow-auto border border-border rounded p-2 bg-muted/20">
          <div class="space-y-2">
            <div v-for="ri in tableConfigRows" :key="ri" class="flex gap-2 flex-wrap">
              <template v-for="ci in tableConfigCols" :key="ci">
                <div class="flex flex-col gap-0.5 min-w-[140px]">
                  <div class="text-[10px] text-muted-foreground">Row {{ ri }}, Col {{ ci }}</div>
                  <div class="flex gap-1">
                    <input
                      :value="(tableConfigCells[ri - 1] || [])[ci - 1]"
                      type="text"
                      class="flex-1 min-w-0 px-2 py-1 text-xs border border-border rounded bg-background"
                      :placeholder="tableCellPlaceholder"
                      @input="setTableConfigCell(ri - 1, ci - 1, ($event.target as HTMLInputElement).value)"
                    />
                    <div class="relative group">
                      <Button variant="outline" size="sm" class="shrink-0 h-7 px-1.5" title="Insert data field">
                        <Variable class="h-3 w-3" />
                      </Button>
                      <div class="absolute left-0 top-full mt-1 z-10 hidden group-hover:block w-48 max-h-48 overflow-auto bg-popover border border-border rounded shadow-lg py-1">
                        <button
                          v-for="f in mergeFields"
                          :key="f.path"
                          type="button"
                          class="w-full text-left px-2 py-1 text-xs hover:bg-muted truncate"
                          @click="insertMergeFieldIntoCell(ri - 1, ci - 1, f.path)"
                        >
                          {{ f.label }}
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </div>
        <div class="flex gap-2 mt-4 shrink-0">
          <Button variant="outline" @click="closeTableConfigPanel">Cancel</Button>
          <Button @click="applyTableConfig(); closeTableConfigPanel()">Apply & close</Button>
          <Button variant="secondary" @click="applyTableConfig">Apply</Button>
        </div>
      </div>
    </div>
  </div>
</template>
