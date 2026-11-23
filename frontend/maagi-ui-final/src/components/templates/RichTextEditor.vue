<script setup lang="ts">
import { ref, watch, onBeforeUnmount, computed } from 'vue'
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Underline from '@tiptap/extension-underline'
import TextAlign from '@tiptap/extension-text-align'
import Link from '@tiptap/extension-link'
import Image from '@tiptap/extension-image'
import { Table } from '@tiptap/extension-table'
import { TableRow } from '@tiptap/extension-table-row'
import { TableCell } from '@tiptap/extension-table-cell'
import { TableHeader } from '@tiptap/extension-table-header'
import Strike from '@tiptap/extension-strike'
import HorizontalRule from '@tiptap/extension-horizontal-rule'
import Color from '@tiptap/extension-color'
import { TextStyle } from '@tiptap/extension-text-style'
import {
  Bold,
  Italic,
  Underline as UnderlineIcon,
  List,
  ListOrdered,
  Heading1,
  Heading2,
  Heading3,
  Quote,
  Code,
  Undo,
  Redo,
  AlignLeft,
  AlignCenter,
  AlignRight,
  AlignJustify,
  Strikethrough,
  Minus,
  Table as TableIcon,
  Palette,
  Highlighter,
} from 'lucide-vue-next'

const props = defineProps<{
  modelValue: string
  placeholder?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

// Extract body content from full HTML document
const extractBodyContent = (html: string): string => {
  if (!html || !html.trim()) return '<p></p>'

  // If it's a full HTML document, extract body content
  if (html.includes('<body>') || html.includes('<body ')) {
    const bodyMatch = html.match(/<body[^>]*>([\s\S]*)<\/body>/i)
    if (bodyMatch && bodyMatch[1]) {
      const bodyContent = bodyMatch[1].trim()
      // Return body content or a paragraph if empty
      return bodyContent || '<p></p>'
    }
  }

  // If it already has HTML structure but no body tag, return as is
  if (html.includes('<!doctype') || html.includes('<html')) {
    return html
  }

  // Return the content as-is if it's just body content
  return html
}

// Convert editor HTML to full HTML format (for parent component)
const wrapInHtmlStructure = (bodyContent: string): string => {
  if (!bodyContent.trim()) return ''

  // If it already has full structure, return as is
  if (bodyContent.includes('<!doctype') || bodyContent.includes('<html')) {
    return bodyContent
  }

  // Return just the body content - parent will wrap it
  return bodyContent
}

// Reactive state to trigger toolbar updates
const editorState = ref(0)

// Track if we're initializing to prevent unwanted updates
const isInitializing = ref(true)

// Get initial content - if modelValue exists, use it; otherwise use empty paragraph
const getInitialContent = () => {
  if (props.modelValue && props.modelValue.trim()) {
    return extractBodyContent(props.modelValue)
  }
  return '<p></p>'
}

const editor = useEditor({
  content: getInitialContent(),
  extensions: [
    StarterKit,
    Underline,
    Strike,
    HorizontalRule,
    TextStyle,
    Color,
    TextAlign.configure({
      types: ['heading', 'paragraph'],
    }),
    Link.configure({
      openOnClick: false,
    }),
    Image,
    Table.configure({
      resizable: true,
      HTMLAttributes: {
        class: 'border-collapse border border-border',
      },
    }),
    TableRow.configure({
      HTMLAttributes: {
        class: 'border border-border',
      },
    }),
    TableHeader.configure({
      HTMLAttributes: {
        class: 'border border-border bg-muted font-semibold',
      },
    }),
    TableCell.configure({
      HTMLAttributes: {
        class: 'border border-border px-4 py-2',
      },
    }),
  ],
  onCreate: () => {
    // Mark initialization as complete after a small delay
    setTimeout(() => {
      isInitializing.value = false
    }, 100)
  },
  onUpdate: ({ editor }) => {
    // Don't emit updates during initialization
    if (isInitializing.value) return

    const html = editor.getHTML()
    const wrappedHtml = wrapInHtmlStructure(html)
    emit('update:modelValue', wrappedHtml)
    // Trigger reactivity for toolbar buttons
    editorState.value++
  },
  onSelectionUpdate: () => {
    // Trigger reactivity when selection changes
    editorState.value++
  },
})

// Watch for external changes
watch(
  () => props.modelValue,
  (newValue) => {
    if (editor.value && !isInitializing.value) {
      const bodyContent = extractBodyContent(newValue)
      const currentContent = editor.value.getHTML()

      // Only update if content actually changed to avoid infinite loops
      if (currentContent !== bodyContent) {
        // Temporarily mark as initializing to prevent update emission
        const wasInitializing = isInitializing.value
        isInitializing.value = true
        editor.value.commands.setContent(bodyContent, { emitUpdate: false })
        // Restore the initialization state
        setTimeout(() => {
          isInitializing.value = wasInitializing
        }, 50)
      }
    }
  },
)

// Insert Handlebars variable
const insertHandlebars = (template: string) => {
  if (!editor.value) return

  editor.value.chain().focus().insertContent(template).run()
}

// Toolbar button handlers
const toggleBold = () => editor.value?.chain().focus().toggleBold().run()
const toggleItalic = () => editor.value?.chain().focus().toggleItalic().run()
const toggleUnderline = () => editor.value?.chain().focus().toggleUnderline().run()
const toggleHeading1 = () => editor.value?.chain().focus().toggleHeading({ level: 1 }).run()
const toggleHeading2 = () => editor.value?.chain().focus().toggleHeading({ level: 2 }).run()
const toggleHeading3 = () => editor.value?.chain().focus().toggleHeading({ level: 3 }).run()
const toggleBulletList = () => editor.value?.chain().focus().toggleBulletList().run()
const toggleOrderedList = () => editor.value?.chain().focus().toggleOrderedList().run()
const toggleBlockquote = () => editor.value?.chain().focus().toggleBlockquote().run()
const toggleCode = () => editor.value?.chain().focus().toggleCode().run()
const toggleStrike = () => editor.value?.chain().focus().toggleStrike().run()
const insertHorizontalRule = () => editor.value?.chain().focus().setHorizontalRule().run()
const insertTable = () => {
  editor.value?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()
}
// Table operations available but not in toolbar (can be added to dropdown menu later)
// const addColumnBefore = () => editor.value?.chain().focus().addColumnBefore().run()
// const addColumnAfter = () => editor.value?.chain().focus().addColumnAfter().run()
// const deleteColumn = () => editor.value?.chain().focus().deleteColumn().run()
// const addRowBefore = () => editor.value?.chain().focus().addRowBefore().run()
// const addRowAfter = () => editor.value?.chain().focus().addRowAfter().run()
// const deleteRow = () => editor.value?.chain().focus().deleteRow().run()
// const deleteTable = () => editor.value?.chain().focus().deleteTable().run()
const setTextAlign = (align: 'left' | 'center' | 'right' | 'justify') => {
  editor.value?.chain().focus().setTextAlign(align).run()
}
const undo = () => editor.value?.chain().focus().undo().run()
const redo = () => editor.value?.chain().focus().redo().run()

// Color functions
const showTextColorPicker = ref(false)
const showHighlightColorPicker = ref(false)
const textColor = ref('#000000')
const highlightColor = ref('#ffff00')

const setTextColor = (color: string) => {
  editor.value?.chain().focus().setColor(color).run()
  textColor.value = color
  showTextColorPicker.value = false
}

const setHighlightColor = (color: string) => {
  editor.value?.chain().focus().setMark('textStyle', { backgroundColor: color }).run()
  highlightColor.value = color
  showHighlightColorPicker.value = false
}

const removeTextColor = () => {
  editor.value?.chain().focus().unsetColor().run()
  showTextColorPicker.value = false
}

const removeHighlightColor = () => {
  editor.value?.chain().focus().unsetMark('textStyle').run()
  showHighlightColorPicker.value = false
}

// Predefined color palette
const colorPalette = [
  '#000000', '#333333', '#666666', '#999999', '#CCCCCC', '#FFFFFF',
  '#FF0000', '#FF6600', '#FFCC00', '#33FF00', '#00CCFF', '#0066FF', '#6600FF', '#FF00FF',
  '#CC0000', '#CC6600', '#CC9900', '#00CC00', '#0099CC', '#0000CC', '#6600CC', '#CC00CC',
  '#990000', '#996600', '#999900', '#009900', '#009999', '#000099', '#330099', '#990099',
]

const currentTextColor = computed(() => {
  void editorState.value
  if (!editor.value) return null
  return editor.value.getAttributes('textStyle').color || null
})

const currentHighlightColor = computed(() => {
  void editorState.value
  if (!editor.value) return null
  return editor.value.getAttributes('textStyle').backgroundColor || null
})

// Reactive computed properties for active states
// Using editorState to ensure reactivity
const isBold = computed(() => {
  void editorState.value // Track dependency
  if (!editor.value) return false
  return editor.value.isActive('bold')
})
const isItalic = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('italic')
})
const isUnderline = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('underline')
})
const isHeading1 = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('heading', { level: 1 })
})
const isHeading2 = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('heading', { level: 2 })
})
const isHeading3 = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('heading', { level: 3 })
})
const isBulletList = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('bulletList')
})
const isOrderedList = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('orderedList')
})
const isBlockquote = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('blockquote')
})
const isCode = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('code')
})
const isStrike = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('strike')
})
const isTable = computed(() => {
  void editorState.value
  if (!editor.value) return false
  return editor.value.isActive('table')
})
const textAlign = computed((): 'left' | 'center' | 'right' | 'justify' | null => {
  void editorState.value
  if (!editor.value) return null
  if (editor.value.isActive({ textAlign: 'left' })) return 'left'
  if (editor.value.isActive({ textAlign: 'center' })) return 'center'
  if (editor.value.isActive({ textAlign: 'right' })) return 'right'
  if (editor.value.isActive({ textAlign: 'justify' })) return 'justify'
  return null
})

onBeforeUnmount(() => {
  editor.value?.destroy()
})
</script>

<template>
  <div v-if="editor" class="rich-text-editor border border-border rounded-lg bg-background flex flex-col">
    <!-- Toolbar -->
    <div class="toolbar border-b border-border p-2 flex items-center gap-1 flex-wrap bg-muted/30">
      <!-- Text Formatting -->
      <button
        type="button"
        @click="toggleBold"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isBold ? 'bg-accent' : ''
        ]"
        title="Bold (Ctrl+B)"
      >
        <Bold class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleItalic"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isItalic ? 'bg-accent' : ''
        ]"
        title="Italic (Ctrl+I)"
      >
        <Italic class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleUnderline"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isUnderline ? 'bg-accent' : ''
        ]"
        title="Underline (Ctrl+U)"
      >
        <UnderlineIcon class="h-4 w-4" />
      </button>
      <div class="w-px h-6 bg-border mx-1" />

      <!-- Headings -->
      <button
        type="button"
        @click="toggleHeading1"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isHeading1 ? 'bg-accent' : ''
        ]"
        title="Heading 1"
      >
        <Heading1 class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleHeading2"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isHeading2 ? 'bg-accent' : ''
        ]"
        title="Heading 2"
      >
        <Heading2 class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleHeading3"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isHeading3 ? 'bg-accent' : ''
        ]"
        title="Heading 3"
      >
        <Heading3 class="h-4 w-4" />
      </button>
      <div class="w-px h-6 bg-border mx-1" />

      <!-- Lists -->
      <button
        type="button"
        @click="toggleBulletList"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isBulletList ? 'bg-accent' : ''
        ]"
        title="Bullet List"
      >
        <List class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleOrderedList"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isOrderedList ? 'bg-accent' : ''
        ]"
        title="Numbered List"
      >
        <ListOrdered class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleBlockquote"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isBlockquote ? 'bg-accent' : ''
        ]"
        title="Quote"
      >
        <Quote class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleCode"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isCode ? 'bg-accent' : ''
        ]"
        title="Code"
      >
        <Code class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="toggleStrike"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isStrike ? 'bg-accent' : ''
        ]"
        title="Strikethrough"
      >
        <Strikethrough class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="insertHorizontalRule"
        class="p-2 hover:bg-accent rounded transition-colors"
        title="Horizontal Rule"
      >
        <Minus class="h-4 w-4" />
      </button>
      <div class="w-px h-6 bg-border mx-1" />

      <!-- Table Controls -->
      <button
        type="button"
        @click="insertTable"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          isTable ? 'bg-accent' : ''
        ]"
        title="Insert Table"
      >
        <TableIcon class="h-4 w-4" />
      </button>
      <div class="w-px h-6 bg-border mx-1" />

      <!-- Text Alignment -->
      <button
        type="button"
        @click="setTextAlign('left')"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          textAlign === 'left' ? 'bg-accent' : ''
        ]"
        title="Align Left"
      >
        <AlignLeft class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="setTextAlign('center')"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          textAlign === 'center' ? 'bg-accent' : ''
        ]"
        title="Align Center"
      >
        <AlignCenter class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="setTextAlign('right')"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          textAlign === 'right' ? 'bg-accent' : ''
        ]"
        title="Align Right"
      >
        <AlignRight class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="setTextAlign('justify')"
        :class="[
          'p-2 hover:bg-accent rounded transition-colors',
          textAlign === 'justify' ? 'bg-accent' : ''
        ]"
        title="Justify"
      >
        <AlignJustify class="h-4 w-4" />
      </button>
      <div class="w-px h-6 bg-border mx-1" />

      <!-- Color Controls -->
      <div class="relative">
        <button
          type="button"
          @click="showTextColorPicker = !showTextColorPicker"
          :class="[
            'p-2 hover:bg-accent rounded transition-colors',
            currentTextColor ? 'bg-accent' : ''
          ]"
          :style="currentTextColor ? { color: currentTextColor } : {}"
          title="Text Color"
        >
          <Palette class="h-4 w-4" />
        </button>
        <div
          v-if="showTextColorPicker"
          class="absolute top-full left-0 mt-1 bg-card border border-border rounded-lg shadow-lg p-3 z-50"
          style="min-width: 200px;"
        >
          <div class="grid grid-cols-8 gap-1 mb-2">
            <button
              v-for="color in colorPalette"
              :key="color"
              @click="setTextColor(color)"
              :class="[
                'w-6 h-6 rounded border border-border hover:scale-110 transition-transform',
                currentTextColor === color ? 'ring-2 ring-primary' : ''
              ]"
              :style="{ backgroundColor: color }"
              :title="color"
            />
          </div>
          <div class="flex items-center gap-2">
            <input
              type="color"
              v-model="textColor"
              @change="setTextColor(textColor)"
              class="w-full h-8 rounded border border-border cursor-pointer"
            />
            <button
              @click="removeTextColor"
              class="px-2 py-1 text-xs rounded border border-border hover:bg-accent"
            >
              Clear
            </button>
          </div>
        </div>
      </div>
      <div class="relative">
        <button
          type="button"
          @click="showHighlightColorPicker = !showHighlightColorPicker"
          :class="[
            'p-2 hover:bg-accent rounded transition-colors',
            currentHighlightColor ? 'bg-accent' : ''
          ]"
          :style="currentHighlightColor ? { backgroundColor: currentHighlightColor } : {}"
          title="Highlight Color"
        >
          <Highlighter class="h-4 w-4" />
        </button>
        <div
          v-if="showHighlightColorPicker"
          class="absolute top-full left-0 mt-1 bg-card border border-border rounded-lg shadow-lg p-3 z-50"
          style="min-width: 200px;"
        >
          <div class="grid grid-cols-8 gap-1 mb-2">
            <button
              v-for="color in colorPalette"
              :key="color"
              @click="setHighlightColor(color)"
              :class="[
                'w-6 h-6 rounded border border-border hover:scale-110 transition-transform',
                currentHighlightColor === color ? 'ring-2 ring-primary' : ''
              ]"
              :style="{ backgroundColor: color }"
              :title="color"
            />
          </div>
          <div class="flex items-center gap-2">
            <input
              type="color"
              v-model="highlightColor"
              @change="setHighlightColor(highlightColor)"
              class="w-full h-8 rounded border border-border cursor-pointer"
            />
            <button
              @click="removeHighlightColor"
              class="px-2 py-1 text-xs rounded border border-border hover:bg-accent"
            >
              Clear
            </button>
          </div>
        </div>
      </div>
      <div class="w-px h-6 bg-border mx-1" />

      <!-- Handlebars Variables -->
      <button
        type="button"
        @click="insertHandlebars('{{data.fieldName}}')"
        class="p-2 hover:bg-accent rounded transition-colors text-xs font-mono"
        title="Insert Handlebars variable"
      >
        { }
      </button>
      <button
        type="button"
        @click="insertHandlebars('{{formatDate data.date \'DD MMM YYYY\'}}')"
        class="p-2 hover:bg-accent rounded transition-colors text-xs font-mono"
        title="Insert date formatter"
      >
        📅
      </button>
      <button
        type="button"
        @click="insertHandlebars('{{formatCurrency data.amount data.currency}}')"
        class="p-2 hover:bg-accent rounded transition-colors text-xs font-mono"
        title="Insert currency formatter"
      >
        💰
      </button>

      <div class="flex-1" />

      <!-- Undo/Redo -->
      <button
        type="button"
        @click="undo"
        :disabled="!editor?.can().undo()"
        class="p-2 hover:bg-accent rounded transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        title="Undo (Ctrl+Z)"
      >
        <Undo class="h-4 w-4" />
      </button>
      <button
        type="button"
        @click="redo"
        :disabled="!editor?.can().redo()"
        class="p-2 hover:bg-accent rounded transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        title="Redo (Ctrl+Y)"
      >
        <Redo class="h-4 w-4" />
      </button>
    </div>

    <!-- Editor -->
    <div class="flex-1 overflow-y-auto">
      <EditorContent :editor="editor" class="editor-content" />
    </div>
  </div>
</template>

<style scoped>
.rich-text-editor {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.toolbar {
  flex-shrink: 0;
}

/* Tiptap Editor Styles */
:deep(.ProseMirror) {
  outline: none;
  min-height: 700px;
  padding: 1rem;
}

:deep(.ProseMirror:focus) {
  outline: none;
}

:deep(.ProseMirror p.is-editor-empty:first-child::before) {
  content: attr(data-placeholder);
  float: left;
  color: hsl(var(--muted-foreground));
  pointer-events: none;
  height: 0;
}

:deep(.ProseMirror p) {
  margin: 0.5em 0;
}

:deep(.ProseMirror p:first-child) {
  margin-top: 0;
}

:deep(.ProseMirror p:last-child) {
  margin-bottom: 0;
}

:deep(.ProseMirror h1) {
  font-size: 2em;
  font-weight: bold;
  margin: 0.67em 0;
}

:deep(.ProseMirror h2) {
  font-size: 1.5em;
  font-weight: bold;
  margin: 0.75em 0;
}

:deep(.ProseMirror h3) {
  font-size: 1.17em;
  font-weight: bold;
  margin: 0.83em 0;
}

:deep(.ProseMirror ul),
:deep(.ProseMirror ol) {
  margin: 0.5em 0;
  padding-left: 2em;
}

:deep(.ProseMirror blockquote) {
  border-left: 4px solid hsl(var(--border));
  padding-left: 1em;
  margin: 0.5em 0;
  color: hsl(var(--muted-foreground));
}

:deep(.ProseMirror code) {
  background-color: hsl(var(--muted));
  padding: 0.2em 0.4em;
  border-radius: 0.25rem;
  font-size: 0.9em;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

:deep(.ProseMirror a) {
  color: hsl(var(--primary));
  text-decoration: underline;
  cursor: pointer;
}

:deep(.ProseMirror img) {
  max-width: 100%;
  height: auto;
  margin: 1em 0;
}

:deep(.ProseMirror table) {
  border-collapse: collapse;
  margin: 1em 0;
  table-layout: fixed;
  width: 100%;
}

:deep(.ProseMirror table td),
:deep(.ProseMirror table th) {
  min-width: 1em;
  border: 1px solid hsl(var(--border));
  padding: 0.5em;
  vertical-align: top;
  box-sizing: border-box;
  position: relative;
}

:deep(.ProseMirror table th) {
  font-weight: bold;
  text-align: left;
  background-color: hsl(var(--muted));
}

:deep(.ProseMirror table .selectedCell:after) {
  z-index: 2;
  position: absolute;
  content: "";
  left: 0; right: 0; top: 0; bottom: 0;
  background: rgba(200, 200, 255, 0.4);
  pointer-events: none;
}

:deep(.ProseMirror table .column-resize-handle) {
  position: absolute;
  right: -2px;
  top: 0;
  bottom: -2px;
  width: 4px;
  background-color: hsl(var(--primary));
  pointer-events: none;
}

:deep(.ProseMirror hr) {
  border: none;
  border-top: 2px solid hsl(var(--border));
  margin: 2em 0;
}

:deep(.ProseMirror[style*="text-align: left"]) {
  text-align: left;
}

:deep(.ProseMirror[style*="text-align: center"]) {
  text-align: center;
}

:deep(.ProseMirror[style*="text-align: right"]) {
  text-align: right;
}

:deep(.ProseMirror[style*="text-align: justify"]) {
  text-align: justify;
}

:deep(.ProseMirror [style*="background-color"]) {
  /* Background color/highlight styles are applied inline */
  padding: 0.1em 0.2em;
  border-radius: 0.2em;
}
</style>
