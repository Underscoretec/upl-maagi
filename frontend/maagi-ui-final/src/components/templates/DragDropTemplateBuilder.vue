<script setup lang="ts">
import { ref, onMounted, computed, watch, onUnmounted } from 'vue'
import {
  Type,
  Image as ImageIcon,
  Square,
  CircleIcon,
  Minus,
  Trash2,
  Copy,
  Move,
  GripVertical,
  Undo2,
  Redo2,
  Plus,
  X,
  Table as TableIcon,
  Code
} from 'lucide-vue-next'
import { getVariablesByDocumentType, commonHelpers } from '@/utils/handlebarsHelpers'

interface TableData {
  rows: number
  cols: number
  headers: boolean
  data: string[][]
}

interface TemplateElement {
  id: string
  type: 'text' | 'heading' | 'image' | 'table' | 'variable' | 'divider'
  content: string
  tableData?: TableData
  styles: {
    fontSize?: number
    fontWeight?: string
    color?: string
    backgroundColor?: string
    textAlign?: string
    padding?: string
    paddingTop?: string
    paddingRight?: string
    paddingBottom?: string
    paddingLeft?: string
    margin?: string
    marginTop?: string
    marginRight?: string
    marginBottom?: string
    marginLeft?: string
    width?: string
    height?: string
    borderWidth?: string
    borderStyle?: string
    borderColor?: string
    borderRadius?: string
    boxShadow?: string
    zIndex?: number
  }
  position: { x: number; y: number }
}

interface HistoryState {
  elements: TemplateElement[]
  timestamp: number
}

const props = defineProps<{
  modelValue: string
  documentType?: string
  initialHtml?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:html': [html: string]
  'update:css': [css: string]
}>()

const elements = ref<TemplateElement[]>([])
const selectedElementId = ref<string | null>(null)
const isDragging = ref(false)
const dragOffset = ref({ x: 0, y: 0 })
const canvasRef = ref<HTMLDivElement>()
const showVariablePicker = ref(false)
const showImageUpload = ref(false)
const imageUploadUrl = ref('')
const history = ref<HistoryState[]>([])
const historyIndex = ref(-1)
const maxHistorySize = 50

// Computed selected element
const selectedElement = computed(() => {
  return elements.value.find(el => el.id === selectedElementId.value) || null
})

const hasInitialHtml = computed(() => !!(props.initialHtml && props.initialHtml.trim()))

// Computed undo/redo availability
const canUndo = computed(() => historyIndex.value > 0)
const canRedo = computed(() => historyIndex.value < history.value.length - 1)

// Generate unique ID
const generateId = () => `el-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`

function getElementStyle(element: TemplateElement): Record<string, string | number> {
  const s = element.styles
  const style: Record<string, string | number> = {
    left: element.position.x + 'px',
    top: element.position.y + 'px',
  }
  if (s.fontSize != null) style.fontSize = s.fontSize + 'px'
  if (s.fontWeight != null) style.fontWeight = s.fontWeight
  if (s.color != null) style.color = s.color
  if (s.backgroundColor != null) style.backgroundColor = s.backgroundColor
  if (s.textAlign != null) style.textAlign = s.textAlign
  if (s.padding != null) style.padding = s.padding
  if (s.margin != null) style.margin = s.margin
  if (s.width != null) style.width = s.width
  if (s.height != null) style.height = s.height
  if (s.borderWidth != null) style.borderWidth = s.borderWidth
  if (s.borderStyle != null) style.borderStyle = s.borderStyle
  if (s.borderColor != null) style.borderColor = s.borderColor
  if (s.borderRadius != null) style.borderRadius = s.borderRadius
  if (s.boxShadow != null) style.boxShadow = s.boxShadow
  if (s.zIndex != null) style.zIndex = s.zIndex
  return style
}

// Save state to history
const saveToHistory = () => {
  const state: HistoryState = {
    elements: JSON.parse(JSON.stringify(elements.value)),
    timestamp: Date.now(),
  }

  // Remove any future states if we're not at the end
  if (historyIndex.value < history.value.length - 1) {
    history.value = history.value.slice(0, historyIndex.value + 1)
  }

  history.value.push(state)
  historyIndex.value = history.value.length - 1

  // Limit history size
  if (history.value.length > maxHistorySize) {
    history.value.shift()
    historyIndex.value = history.value.length - 1
  }
}

// Undo
const undo = () => {
  if (!canUndo.value) return

  historyIndex.value--
  const historyEntry = history.value[historyIndex.value]
  if (historyEntry) {
    elements.value = JSON.parse(JSON.stringify(historyEntry.elements))
    exportToHtml()
  }
}

// Redo
const redo = () => {
  if (!canRedo.value) return

  historyIndex.value++
  const historyEntry = history.value[historyIndex.value]
  if (historyEntry) {
    elements.value = JSON.parse(JSON.stringify(historyEntry.elements))
    exportToHtml()
  }
}

// Keyboard shortcuts
const handleKeyDown = (e: KeyboardEvent) => {
  if ((e.metaKey || e.ctrlKey) && e.key === 'z' && !e.shiftKey) {
    e.preventDefault()
    undo()
  } else if ((e.metaKey || e.ctrlKey) && (e.key === 'y' || (e.key === 'z' && e.shiftKey))) {
    e.preventDefault()
    redo()
  }
}

onMounted(() => {
  document.addEventListener('keydown', handleKeyDown)
  saveToHistory() // Initial state
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyDown)
})

// Add new element
const addElement = (type: TemplateElement['type']) => {
  const newElement: TemplateElement = {
    id: generateId(),
    type,
    content: type === 'heading' ? 'Heading' : type === 'variable' ? '{{data.fieldName}}' : type === 'table' ? '' : 'Text content',
    tableData: type === 'table' ? {
      rows: 2,
      cols: 2,
      headers: true,
      data: [['Header 1', 'Header 2'], ['Cell 1', 'Cell 2']],
    } : undefined,
    styles: {
      fontSize: type === 'heading' ? 24 : 16,
      fontWeight: type === 'heading' ? 'bold' : 'normal',
      color: '#000000',
      textAlign: 'left',
      padding: '10px',
      margin: '10px',
      width: type === 'table' ? '400px' : 'auto',
      borderWidth: '1px',
      borderStyle: 'solid',
      borderColor: '#ddd',
      borderRadius: '0px',
      boxShadow: 'none',
      zIndex: 1,
    },
    position: { x: 50, y: elements.value.length * 100 + 50 },
  }
  elements.value.push(newElement)
  selectedElementId.value = newElement.id
  saveToHistory()
  exportToHtml()
}

// Delete element
const deleteElement = (id: string) => {
  elements.value = elements.value.filter(el => el.id !== id)
  if (selectedElementId.value === id) {
    selectedElementId.value = null
  }
  saveToHistory()
  exportToHtml()
}

// Duplicate element
const duplicateElement = (id: string) => {
  const element = elements.value.find(el => el.id === id)
  if (element) {
    const newElement: TemplateElement = {
      ...JSON.parse(JSON.stringify(element)),
      id: generateId(),
      position: {
        x: element.position.x + 20,
        y: element.position.y + 20,
      },
    }
    elements.value.push(newElement)
    selectedElementId.value = newElement.id
    saveToHistory()
    exportToHtml()
  }
}

// Start drag
const startDrag = (e: MouseEvent, elementId: string) => {
  const element = elements.value.find(el => el.id === elementId)
  if (!element) return

  isDragging.value = true
  selectedElementId.value = elementId
  dragOffset.value = {
    x: e.clientX - element.position.x,
    y: e.clientY - element.position.y,
  }

  document.addEventListener('mousemove', handleDrag)
  document.addEventListener('mouseup', stopDrag)
  e.preventDefault()
}

// Handle drag
const handleDrag = (e: MouseEvent) => {
  if (!isDragging.value || !selectedElementId.value) return

  const element = elements.value.find(el => el.id === selectedElementId.value)
  if (element) {
    element.position.x = e.clientX - dragOffset.value.x
    element.position.y = e.clientY - dragOffset.value.y
  }
}

// Stop drag
const stopDrag = () => {
  isDragging.value = false
  document.removeEventListener('mousemove', handleDrag)
  document.removeEventListener('mouseup', stopDrag)
  saveToHistory()
  exportToHtml()
}

// Update element content
const updateContent = (id: string, content: string) => {
  const element = elements.value.find(el => el.id === id)
  if (element) {
    element.content = content
    saveToHistory()
    exportToHtml()
  }
}

// Update element style
const updateStyle = (id: string, styleKey: string, value: string | number) => {
  const element = elements.value.find(el => el.id === id)
  if (element) {
    const key = styleKey as keyof TemplateElement['styles']
    // Type-safe assignment based on the style key
    if (key === 'fontSize' && typeof value === 'number') {
      element.styles.fontSize = value
    } else if (typeof value === 'string') {
      (element.styles as Record<string, string | number | undefined>)[key] = value
    }
    saveToHistory()
    exportToHtml()
  }
}

// Table operations
const addTableRow = (elementId: string) => {
  const element = elements.value.find(el => el.id === elementId)
  if (element && element.tableData) {
    const newRow = Array(element.tableData.cols).fill('')
    element.tableData.data.push(newRow)
    element.tableData.rows++
    saveToHistory()
    exportToHtml()
  }
}

const addTableColumn = (elementId: string) => {
  const element = elements.value.find(el => el.id === elementId)
  if (element && element.tableData) {
    element.tableData.data.forEach(row => row.push(''))
    element.tableData.cols++
    saveToHistory()
    exportToHtml()
  }
}

const deleteTableRow = (elementId: string) => {
  const element = elements.value.find(el => el.id === elementId)
  if (element && element.tableData && element.tableData.rows > 1) {
    element.tableData.data.pop()
    element.tableData.rows--
    saveToHistory()
    exportToHtml()
  }
}

const deleteTableColumn = (elementId: string) => {
  const element = elements.value.find(el => el.id === elementId)
  if (element && element.tableData && element.tableData.cols > 1) {
    element.tableData.data.forEach(row => row.pop())
    element.tableData.cols--
    saveToHistory()
    exportToHtml()
  }
}

const updateTableCell = (elementId: string, row: number, col: number, value: string) => {
  const element = elements.value.find(el => el.id === elementId)
  if (element && element.tableData && element.tableData.data[row]) {
    element.tableData.data[row][col] = value
    saveToHistory()
    exportToHtml()
  }
}

// Image upload
const handleImageUpload = (e: Event) => {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    const reader = new FileReader()
    reader.onload = (e) => {
      const result = e.target?.result as string
      if (selectedElement.value && selectedElement.value.type === 'image') {
        selectedElement.value.content = result
        saveToHistory()
        exportToHtml()
      }
    }
    reader.readAsDataURL(file)
  }
}

const handleImageUrl = () => {
  if (selectedElement.value && selectedElement.value.type === 'image' && imageUploadUrl.value) {
    selectedElement.value.content = imageUploadUrl.value
    imageUploadUrl.value = ''
    showImageUpload.value = false
    saveToHistory()
    exportToHtml()
  }
}

// Insert variable
const insertVariable = (variable: string) => {
  if (selectedElement.value) {
    const currentContent = selectedElement.value.content || ''
    selectedElement.value.content = currentContent + variable
    showVariablePicker.value = false
    saveToHistory()
    exportToHtml()
  }
}

// Get available variables (map string[] to { name, description, example } for template)
const availableVariables = computed(() => {
  const vars = props.documentType ? getVariablesByDocumentType(props.documentType) : []
  return vars.map((v) => ({ name: v, description: '', example: `{{${v}}}` }))
})

// Export to HTML and CSS
const exportToHtml = () => {
  let html = ''
  let css = ''

  elements.value.forEach((element, index) => {
    const id = `template-el-${index}`
    const styles = element.styles

    // Build style string
    const styleParts: string[] = []
    if (styles.fontSize) styleParts.push(`font-size: ${styles.fontSize}px`)
    if (styles.fontWeight) styleParts.push(`font-weight: ${styles.fontWeight}`)
    if (styles.color) styleParts.push(`color: ${styles.color}`)
    if (styles.backgroundColor) styleParts.push(`background-color: ${styles.backgroundColor}`)
    if (styles.textAlign) styleParts.push(`text-align: ${styles.textAlign}`)

    // Padding
    if (styles.padding) {
      styleParts.push(`padding: ${styles.padding}`)
    } else {
      if (styles.paddingTop) styleParts.push(`padding-top: ${styles.paddingTop}`)
      if (styles.paddingRight) styleParts.push(`padding-right: ${styles.paddingRight}`)
      if (styles.paddingBottom) styleParts.push(`padding-bottom: ${styles.paddingBottom}`)
      if (styles.paddingLeft) styleParts.push(`padding-left: ${styles.paddingLeft}`)
    }

    // Margin
    if (styles.margin) {
      styleParts.push(`margin: ${styles.margin}`)
    } else {
      if (styles.marginTop) styleParts.push(`margin-top: ${styles.marginTop}`)
      if (styles.marginRight) styleParts.push(`margin-right: ${styles.marginRight}`)
      if (styles.marginBottom) styleParts.push(`margin-bottom: ${styles.marginBottom}`)
      if (styles.marginLeft) styleParts.push(`margin-left: ${styles.marginLeft}`)
    }

    if (styles.width) styleParts.push(`width: ${styles.width}`)
    if (styles.height) styleParts.push(`height: ${styles.height}`)
    if (styles.borderWidth && styles.borderStyle && styles.borderColor) {
      styleParts.push(`border: ${styles.borderWidth} ${styles.borderStyle} ${styles.borderColor}`)
    }
    if (styles.borderRadius) styleParts.push(`border-radius: ${styles.borderRadius}`)
    if (styles.boxShadow && styles.boxShadow !== 'none') styleParts.push(`box-shadow: ${styles.boxShadow}`)
    if (styles.zIndex) styleParts.push(`z-index: ${styles.zIndex}`)

    css += `
      #${id} {
        position: absolute;
        left: ${element.position.x}px;
        top: ${element.position.y}px;
        ${styleParts.join('; ')}
      }
    `

    switch (element.type) {
      case 'heading':
        html += `<h${styles.fontSize === 24 ? '1' : '2'} id="${id}">${element.content}</h${styles.fontSize === 24 ? '1' : '2'}>`
        break
      case 'text':
        html += `<p id="${id}">${element.content}</p>`
        break
      case 'variable':
        html += `<span id="${id}">${element.content}</span>`
        break
      case 'image':
        html += `<img id="${id}" src="${element.content}" alt="Image" style="max-width: 100%; height: auto;" />`
        break
      case 'divider':
        html += `<hr id="${id}" />`
        break
      case 'table':
        if (element.tableData) {
          let tableHtml = `<table id="${id}" style="border-collapse: collapse;">`
          if (element.tableData.headers && element.tableData.data.length > 0 && element.tableData.data[0]) {
            tableHtml += '<thead><tr>'
            element.tableData.data[0].forEach(cell => {
              tableHtml += `<th style="border: 1px solid #ddd; padding: 8px;">${cell}</th>`
            })
            tableHtml += '</tr></thead>'
          }
          tableHtml += '<tbody>'
          const startRow = element.tableData.headers ? 1 : 0
          for (let i = startRow; i < element.tableData.data.length; i++) {
            const row = element.tableData.data[i]
            if (row) {
              tableHtml += '<tr>'
              row.forEach(cell => {
                tableHtml += `<td style="border: 1px solid #ddd; padding: 8px;">${cell}</td>`
              })
            }
            tableHtml += '</tr>'
          }
          tableHtml += '</tbody></table>'
          html += tableHtml
        }
        break
    }
  })

  const fullHtml = `
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body {
      margin: 0;
      padding: 20px;
      position: relative;
      min-height: 800px;
    }
    ${css}
  </style>
</head>
<body>
  ${html}
</body>
</html>
  `.trim()

  emit('update:html', html)
  emit('update:css', css)
  emit('update:modelValue', fullHtml)
}

// Load from HTML
const loadFromHtml = (htmlString: string) => {
  // For Advanced defaults: when initialHtml provided and no elements exist, seed modelValue
  if (htmlString && !elements.value.length) {
    emit('update:modelValue', htmlString)
  }
}

// Watch for external changes (only if we don't have elements yet)
let isInitialized = false

watch(() => props.modelValue, (newValue) => {
  // Only load if we haven't initialized and have no elements
  if (newValue && !isInitialized && elements.value.length === 0) {
    // Don't try to parse existing HTML - just start fresh
    // User can build new template from scratch
    isInitialized = true
  }
}, { immediate: true })

onMounted(() => {
  // Initialize with empty canvas if no elements
  if (elements.value.length === 0) {
    // If initialHtml is provided (default template), seed it
    if (props.initialHtml) {
      loadFromHtml(props.initialHtml)
    } else {
      exportToHtml()
    }
    isInitialized = true
  }
})
</script>

<template>
  <div class="drag-drop-builder">
    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-section">
        <h3 class="text-sm font-semibold">Advanced Mode - Drag & Drop Builder</h3>
      </div>
      <div class="toolbar-section">
        <!-- Undo/Redo -->
        <button @click="undo" :disabled="!canUndo" class="toolbar-btn" title="Undo (Ctrl+Z)">
          <Undo2 class="h-4 w-4" />
        </button>
        <button @click="redo" :disabled="!canRedo" class="toolbar-btn" title="Redo (Ctrl+Y)">
          <Redo2 class="h-4 w-4" />
        </button>

        <div class="toolbar-divider"></div>

        <!-- Element buttons -->
        <button @click="addElement('heading')" class="toolbar-btn" title="Add Heading">
          <Type class="h-4 w-4" />
        </button>
        <button @click="addElement('text')" class="toolbar-btn" title="Add Text">
          <Type class="h-4 w-4" />
        </button>
        <button @click="showVariablePicker = true" class="toolbar-btn" title="Insert Variable">
          <Code class="h-4 w-4" />
        </button>
        <button @click="addElement('image')" class="toolbar-btn" title="Add Image">
          <ImageIcon class="h-4 w-4" />
        </button>
        <button @click="addElement('table')" class="toolbar-btn" title="Add Table">
          <TableIcon class="h-4 w-4" />
        </button>
        <button @click="addElement('divider')" class="toolbar-btn" title="Add Divider">
          <Minus class="h-4 w-4" />
        </button>

        <div class="toolbar-divider"></div>

        <button
          v-if="selectedElementId"
          @click="duplicateElement(selectedElementId)"
          class="toolbar-btn"
          title="Duplicate"
        >
          <Copy class="h-4 w-4" />
        </button>
        <button
          v-if="selectedElementId"
          @click="deleteElement(selectedElementId)"
          class="toolbar-btn text-red-600"
          title="Delete"
        >
          <Trash2 class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Main Area -->
    <div class="main-area">
      <!-- Left Sidebar - Properties -->
      <div class="sidebar sidebar-left">
        <div class="sidebar-header">
          <h4>Properties</h4>
        </div>
        <div class="sidebar-content">
          <!-- Content -->
          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Content</label>
            <textarea
              v-model="selectedElement.content"
              @input="updateContent(selectedElement.id, selectedElement.content)"
              class="property-input"
              rows="3"
            ></textarea>
          </div>

          <!-- Image Upload -->
          <div v-if="selectedElement && selectedElement.type === 'image'" class="property-group">
            <label class="property-label">Image Source</label>
            <button @click="showImageUpload = true" class="property-btn">Upload or Enter URL</button>
            <div v-if="showImageUpload" class="image-upload-modal">
              <div class="image-upload-content">
                <input
                  type="file"
                  accept="image/*"
                  @change="handleImageUpload"
                  class="property-input mb-2"
                />
                <div class="flex gap-2">
                  <input
                    v-model="imageUploadUrl"
                    type="text"
                    placeholder="Or enter image URL"
                    class="property-input flex-1"
                  />
                  <button @click="handleImageUrl" class="property-btn">Use URL</button>
                </div>
                <button @click="showImageUpload = false" class="property-btn mt-2">Cancel</button>
              </div>
            </div>
          </div>

          <!-- Table Editor -->
          <div v-if="selectedElement && selectedElement.type === 'table' && selectedElement.tableData" class="property-group">
            <label class="property-label">Table Structure</label>
            <div class="table-controls">
              <div class="flex gap-2 mb-2">
                <button @click="addTableRow(selectedElement.id)" class="property-btn-small">
                  <Plus class="h-3 w-3" /> Row
                </button>
                <button @click="deleteTableRow(selectedElement.id)" class="property-btn-small" :disabled="selectedElement.tableData.rows <= 1">
                  <X class="h-3 w-3" /> Row
                </button>
              </div>
              <div class="flex gap-2 mb-2">
                <button @click="addTableColumn(selectedElement.id)" class="property-btn-small">
                  <Plus class="h-3 w-3" /> Col
                </button>
                <button @click="deleteTableColumn(selectedElement.id)" class="property-btn-small" :disabled="selectedElement.tableData.cols <= 1">
                  <X class="h-3 w-3" /> Col
                </button>
              </div>
              <label class="flex items-center gap-2 mt-2">
                <input
                  type="checkbox"
                  v-model="selectedElement.tableData.headers"
                  @change="exportToHtml"
                />
                <span class="text-xs">Has Headers</span>
              </label>
            </div>
            <div class="table-editor">
              <table class="table-preview">
                <tr v-for="(row, rowIndex) in selectedElement.tableData.data" :key="rowIndex">
                  <td v-for="(cell, colIndex) in row" :key="colIndex">
                    <input
                      :value="cell"
                      @input="updateTableCell(selectedElement.id, rowIndex, colIndex, ($event.target as HTMLInputElement).value)"
                      class="table-cell-input"
                    />
                  </td>
                </tr>
              </table>
            </div>
          </div>

          <!-- Typography -->
          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Font Size</label>
            <input
              v-model.number="selectedElement.styles.fontSize"
              @change="updateStyle(selectedElement.id, 'fontSize', selectedElement.styles.fontSize || 16)"
              type="number"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Text Color</label>
            <input
              v-model="selectedElement.styles.color"
              @change="updateStyle(selectedElement.id, 'color', selectedElement.styles.color || '#000000')"
              type="color"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement && selectedElement.type !== 'divider' && selectedElement.type !== 'image'" class="property-group">
            <label class="property-label">Background Color</label>
            <input
              v-model="selectedElement.styles.backgroundColor"
              @change="updateStyle(selectedElement.id, 'backgroundColor', selectedElement.styles.backgroundColor || 'transparent')"
              type="color"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Text Align</label>
            <select
              v-model="selectedElement.styles.textAlign"
              @change="updateStyle(selectedElement.id, 'textAlign', selectedElement.styles.textAlign || 'left')"
              class="property-input"
            >
              <option value="left">Left</option>
              <option value="center">Center</option>
              <option value="right">Right</option>
              <option value="justify">Justify</option>
            </select>
          </div>

          <!-- Spacing -->
          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Padding</label>
            <input
              v-model="selectedElement.styles.padding"
              @change="updateStyle(selectedElement.id, 'padding', selectedElement.styles.padding || '0px')"
              type="text"
              placeholder="10px or 10px 5px"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Margin</label>
            <input
              v-model="selectedElement.styles.margin"
              @change="updateStyle(selectedElement.id, 'margin', selectedElement.styles.margin || '0px')"
              type="text"
              placeholder="10px or 10px 5px"
              class="property-input"
            />
          </div>

          <!-- Size -->
          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Width</label>
            <input
              v-model="selectedElement.styles.width"
              @change="updateStyle(selectedElement.id, 'width', selectedElement.styles.width || 'auto')"
              type="text"
              placeholder="auto, 100px, 50%"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Height</label>
            <input
              v-model="selectedElement.styles.height"
              @change="updateStyle(selectedElement.id, 'height', selectedElement.styles.height || 'auto')"
              type="text"
              placeholder="auto, 100px"
              class="property-input"
            />
          </div>

          <!-- Border -->
          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Border Width</label>
            <input
              v-model="selectedElement.styles.borderWidth"
              @change="updateStyle(selectedElement.id, 'borderWidth', selectedElement.styles.borderWidth || '0px')"
              type="text"
              placeholder="1px"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Border Style</label>
            <select
              v-model="selectedElement.styles.borderStyle"
              @change="updateStyle(selectedElement.id, 'borderStyle', selectedElement.styles.borderStyle || 'solid')"
              class="property-input"
            >
              <option value="none">None</option>
              <option value="solid">Solid</option>
              <option value="dashed">Dashed</option>
              <option value="dotted">Dotted</option>
              <option value="double">Double</option>
            </select>
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Border Color</label>
            <input
              v-model="selectedElement.styles.borderColor"
              @change="updateStyle(selectedElement.id, 'borderColor', selectedElement.styles.borderColor || '#000000')"
              type="color"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Border Radius</label>
            <input
              v-model="selectedElement.styles.borderRadius"
              @change="updateStyle(selectedElement.id, 'borderRadius', selectedElement.styles.borderRadius || '0px')"
              type="text"
              placeholder="5px"
              class="property-input"
            />
          </div>

          <!-- Effects -->
          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Box Shadow</label>
            <input
              v-model="selectedElement.styles.boxShadow"
              @change="updateStyle(selectedElement.id, 'boxShadow', selectedElement.styles.boxShadow || 'none')"
              type="text"
              placeholder="0 2px 4px rgba(0,0,0,0.1)"
              class="property-input"
            />
          </div>

          <div v-if="selectedElement" class="property-group">
            <label class="property-label">Z-Index</label>
            <input
              v-model.number="selectedElement.styles.zIndex"
              @change="updateStyle(selectedElement.id, 'zIndex', selectedElement.styles.zIndex || 1)"
              type="number"
              class="property-input"
            />
          </div>

          <div v-if="!selectedElement" class="property-group">
            <p class="text-xs text-muted-foreground">Click an element to edit properties</p>
          </div>
        </div>
      </div>

      <!-- Canvas Area -->
      <div class="canvas-area" ref="canvasRef">
        <template v-if="elements.length === 0">
          <div v-if="hasInitialHtml" class="default-preview">
            <iframe
              :srcdoc="props.modelValue"
              class="preview-iframe"
              frameborder="0"
            ></iframe>
          </div>
          <div v-else class="empty-canvas">
            <p class="text-muted-foreground">Click toolbar buttons to add elements</p>
            <p class="text-xs text-muted-foreground mt-2">Drag elements to position them</p>
          </div>
        </template>

        <template v-else>
          <div
            v-for="element in elements"
            :key="element.id"
            :class="['canvas-element', { 'selected': selectedElementId === element.id }]"
            :style="getElementStyle(element)"
            @click="selectedElementId = element.id"
            @mousedown="startDrag($event, element.id)"
          >
            <div class="element-handle">
              <GripVertical class="h-4 w-4" />
            </div>
            <div class="element-content">
              <span v-if="element.type === 'heading' || element.type === 'text' || element.type === 'variable'">
                {{ element.content }}
              </span>
              <img v-else-if="element.type === 'image'" :src="element.content || '/placeholder-image.jpg'" alt="Image" />
              <hr v-else-if="element.type === 'divider'" />
              <table v-else-if="element.type === 'table' && element.tableData" class="canvas-table">
                <tr v-for="(row, rowIndex) in element.tableData.data" :key="rowIndex">
                  <td v-for="(cell, colIndex) in row" :key="colIndex">{{ cell || '&nbsp;' }}</td>
                </tr>
              </table>
            </div>
          </div>
        </template>
      </div>
    </div>

    <!-- Variable Picker Modal -->
    <div v-if="showVariablePicker" class="modal-overlay" @click="showVariablePicker = false">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>Insert Handlebars Variable</h3>
          <button @click="showVariablePicker = false" class="modal-close">
            <X class="h-4 w-4" />
          </button>
        </div>
        <div class="modal-body">
          <div v-if="availableVariables.length > 0">
            <div v-for="variable in availableVariables" :key="variable.name" class="variable-item" @click="insertVariable(variable.example)">
              <div class="variable-name">{{ variable.name }}</div>
              <div class="variable-description">{{ variable.description }}</div>
              <div class="variable-example">{{ variable.example }}</div>
            </div>
          </div>
          <div v-else class="text-sm text-muted-foreground p-4">
            <p>No variables available. Select a document type to see variables.</p>
          </div>
          <div class="mt-4 pt-4 border-t">
            <h4 class="text-sm font-semibold mb-2">Common Helpers</h4>
            <div v-for="helper in commonHelpers" :key="helper.name" class="variable-item">
              <div class="variable-name">{{ helper.name }}</div>
              <div class="variable-description">{{ helper.description }}</div>
              <div class="variable-example">{{ helper.example }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.drag-drop-builder {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  background: #f5f5f5;
  overflow: hidden;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 1rem;
  background: white;
  border-bottom: 1px solid hsl(var(--border));
  flex-shrink: 0;
}

.toolbar-section {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.toolbar-btn {
  padding: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: white;
  cursor: pointer;
  transition: all 0.15s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.toolbar-btn:hover:not(:disabled) {
  background: hsl(var(--accent));
}

.toolbar-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.toolbar-divider {
  width: 1px;
  height: 24px;
  background: hsl(var(--border));
  margin: 0 0.25rem;
}

.main-area {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.sidebar {
  width: 280px;
  background: white;
  border-right: 1px solid hsl(var(--border));
  overflow-y: auto;
  overflow-x: hidden;
}

.sidebar-header {
  padding: 1rem;
  border-bottom: 1px solid hsl(var(--border));
  font-weight: 600;
  font-size: 0.875rem;
}

.sidebar-content {
  padding: 1rem;
}

.property-group {
  margin-bottom: 1rem;
}

.property-label {
  display: block;
  font-size: 0.75rem;
  font-weight: 600;
  margin-bottom: 0.5rem;
  color: hsl(var(--foreground));
}

.property-input {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  font-size: 0.875rem;
}

.property-btn {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--accent));
  cursor: pointer;
  font-size: 0.875rem;
}

.property-btn:hover {
  background: hsl(var(--accent) / 0.8);
}

.property-btn-small {
  padding: 0.25rem 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: white;
  cursor: pointer;
  font-size: 0.75rem;
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.property-btn-small:hover:not(:disabled) {
  background: hsl(var(--accent));
}

.property-btn-small:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.image-upload-modal {
  position: absolute;
  z-index: 1000;
  background: white;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  padding: 1rem;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  margin-top: 0.5rem;
}

.image-upload-content {
  display: flex;
  flex-direction: column;
}

.table-controls {
  margin-bottom: 1rem;
}

.table-editor {
  max-height: 200px;
  overflow: auto;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
}

.table-preview {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.75rem;
}

.table-preview td {
  border: 1px solid hsl(var(--border));
  padding: 0.25rem;
}

.table-cell-input {
  width: 100%;
  border: none;
  padding: 0.25rem;
  font-size: 0.75rem;
  background: transparent;
}

.canvas-area {
  flex: 1;
  background: #e5e5e5;
  background-image:
    linear-gradient(45deg, #f0f0f0 25%, transparent 25%),
    linear-gradient(-45deg, #f0f0f0 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #f0f0f0 75%),
    linear-gradient(-45deg, transparent 75%, #f0f0f0 75%);
  background-size: 20px 20px;
  background-position: 0 0, 0 10px, 10px -10px, -10px 0px;
  position: relative;
  overflow: auto;
  cursor: crosshair;
}

.default-preview {
  position: absolute;
  inset: 0;
  background: white;
  border: 1px solid hsl(var(--border));
  border-radius: 6px;
  overflow: hidden;
}

.default-preview .preview-iframe {
  width: 100%;
  height: 100%;
  border: none;
}

.canvas-element {
  position: absolute;
  min-width: 100px;
  min-height: 30px;
  background: white;
  border: 2px solid transparent;
  border-radius: 4px;
  cursor: move;
  user-select: none;
  display: flex;
  align-items: flex-start;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.canvas-element.selected {
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

.element-handle {
  padding: 4px;
  background: #f0f0f0;
  border-radius: 4px 0 0 4px;
  cursor: grab;
  display: flex;
  align-items: center;
  color: #666;
}

.element-handle:active {
  cursor: grabbing;
}

.element-content {
  flex: 1;
  padding: 8px;
  min-height: 20px;
}

.canvas-element img {
  max-width: 200px;
  max-height: 200px;
  display: block;
}

.canvas-table {
  border-collapse: collapse;
  font-size: 0.75rem;
}

.canvas-table td {
  border: 1px solid #ddd;
  padding: 4px 8px;
}

.empty-canvas {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: hsl(var(--muted-foreground));
}

.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 0.5rem;
  width: 90%;
  max-width: 600px;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.2);
}

.modal-header {
  padding: 1rem;
  border-bottom: 1px solid hsl(var(--border));
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.modal-header h3 {
  font-size: 1rem;
  font-weight: 600;
}

.modal-close {
  padding: 0.25rem;
  border: none;
  background: transparent;
  cursor: pointer;
  border-radius: 0.25rem;
}

.modal-close:hover {
  background: hsl(var(--accent));
}

.modal-body {
  padding: 1rem;
  overflow-y: auto;
  flex: 1;
}

.variable-item {
  padding: 0.75rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  margin-bottom: 0.5rem;
  cursor: pointer;
  transition: all 0.15s;
}

.variable-item:hover {
  background: hsl(var(--accent));
  border-color: hsl(var(--border));
}

.variable-name {
  font-weight: 600;
  font-size: 0.875rem;
  margin-bottom: 0.25rem;
}

.variable-description {
  font-size: 0.75rem;
  color: hsl(var(--muted-foreground));
  margin-bottom: 0.25rem;
}

.variable-example {
  font-size: 0.75rem;
  font-family: monospace;
  color: #3b82f6;
  background: #f0f0f0;
  padding: 0.25rem 0.5rem;
  border-radius: 0.25rem;
}

.flex {
  display: flex;
}

.gap-2 {
  gap: 0.5rem;
}

.mb-2 {
  margin-bottom: 0.5rem;
}

.mt-2 {
  margin-top: 0.5rem;
}

.mt-4 {
  margin-top: 1rem;
}

.pt-4 {
  padding-top: 1rem;
}

.p-4 {
  padding: 1rem;
}

.flex-1 {
  flex: 1;
}

.items-center {
  align-items: center;
}

.border-t {
  border-top: 1px solid hsl(var(--border));
}

.text-sm {
  font-size: 0.875rem;
}

.text-xs {
  font-size: 0.75rem;
}

.text-muted-foreground {
  color: hsl(var(--muted-foreground));
}

.font-semibold {
  font-weight: 600;
}
</style>

