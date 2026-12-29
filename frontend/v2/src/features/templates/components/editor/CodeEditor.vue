<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'
import { basicSetup } from 'codemirror'
import { html } from '@codemirror/lang-html'
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { Compartment, EditorState } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { tags } from '@lezer/highlight'

/**
 * HTML/Handlebars code with highlighting, line numbers and search (CodeMirror).
 * Loaded only with the Code tab (defineAsyncComponent in the editor).
 */
const props = defineProps<{ modelValue: string; readonly?: boolean; label: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const host = useTemplateRef<HTMLDivElement>('host')
const editable = new Compartment()
let view: EditorView | null = null

const theme = EditorView.theme({
  '&': {
    fontSize: '12.5px',
    height: '100%',
    backgroundColor: 'var(--color-background)',
    color: 'var(--color-foreground)',
  },
  '.cm-gutters': {
    backgroundColor: 'var(--color-muted)',
    color: 'var(--color-muted-foreground)',
    borderRight: '1px solid var(--color-border)',
  },
  '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'transparent' },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace' },
  '.cm-cursor': { borderLeftColor: 'var(--color-foreground)' },
  '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': {
    backgroundColor: 'color-mix(in oklab, var(--color-primary) 25%, transparent)',
  },
})

/**
 * Code colours from the app's tag tokens, readable in light and dark mode
 * (CodeMirror's default colours are made for a white page only).
 */
const colours = HighlightStyle.define([
  { tag: [tags.tagName, tags.angleBracket], color: 'var(--color-tag-success-foreground)' },
  { tag: [tags.attributeName, tags.propertyName], color: 'var(--color-tag-warning-foreground)' },
  { tag: [tags.attributeValue, tags.string], color: 'var(--color-tag-danger-foreground)' },
  {
    tag: [tags.number, tags.atom, tags.bool, tags.unit, tags.keyword, tags.className],
    color: 'var(--color-tag-info-foreground)',
  },
  { tag: [tags.comment, tags.meta, tags.documentMeta], color: 'var(--color-muted-foreground)' },
  { tag: [tags.definitionKeyword, tags.modifier], color: 'var(--color-tag-violet-foreground)' },
  { tag: tags.invalid, color: 'var(--color-destructive)' },
])

onMounted(() => {
  if (!host.value) return
  view = new EditorView({
    parent: host.value,
    state: EditorState.create({
      doc: props.modelValue,
      extensions: [
        basicSetup,
        html(),
        theme,
        syntaxHighlighting(colours),
        EditorView.lineWrapping,
        editable.of([
          EditorState.readOnly.of(!!props.readonly),
          EditorView.editable.of(!props.readonly),
        ]),
        EditorView.contentAttributes.of({ 'aria-label': props.label }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) emit('update:modelValue', update.state.doc.toString())
        }),
      ],
    }),
  })
})

watch(
  () => props.modelValue,
  (value) => {
    if (view && value !== view.state.doc.toString()) {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } })
    }
  },
)
watch(
  () => props.readonly,
  (readonly) =>
    view?.dispatch({
      effects: editable.reconfigure([
        EditorState.readOnly.of(!!readonly),
        EditorView.editable.of(!readonly),
      ]),
    }),
)
onBeforeUnmount(() => view?.destroy())
</script>

<template>
  <div
    ref="host"
    class="h-full min-h-80 overflow-hidden rounded-sm border"
    data-testid="template-code-editor"
  />
</template>
