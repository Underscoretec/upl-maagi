<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Loader2, Eye, RefreshCw } from 'lucide-vue-next'
import Handlebars from 'handlebars'
import { registerDocumentHandlebarsHelpers } from '@/utils/handlebarsHelpers'
import { replaceMergeFieldsWithPlaceholders } from '@/utils/templatePreviewPlaceholders'

const { i18next } = useTranslation()
registerDocumentHandlebarsHelpers()

interface Props {
  templateHtml: string
  templateData?: Record<string, unknown>
  /** Full Handlebars context (e.g. { data, branding }). When set, used as-is; otherwise { data: templateData } */
  templateContext?: Record<string, unknown>
  /** When true, show merge fields as styled placeholders instead of compiling with data */
  showMergeFieldsOnly?: boolean
  isLoading?: boolean
  showRefresh?: boolean
  class?: string
  isRendered?: boolean // If true, HTML is already rendered and should be displayed directly
  useShadowDom?: boolean // Use Shadow DOM for complete style isolation
}

const props = withDefaults(defineProps<Props>(), {
  templateData: () => ({}),
  templateContext: undefined,
  showMergeFieldsOnly: false,
  isLoading: false,
  showRefresh: true,
  class: '',
  isRendered: false,
  useShadowDom: true, // Default to true for better isolation
})

const emit = defineEmits<{
  refresh: []
}>()

const previewHtml = ref('')
const isGenerating = ref(false)
const shadowContainer = ref<HTMLElement | null>(null)
let shadowRoot: ShadowRoot | null = null

const generatePreview = async () => {
  if (!props.templateHtml?.trim()) {
    previewHtml.value = ''
    return
  }

  isGenerating.value = true
  try {
    // If HTML is already rendered, just use it directly
    if (props.isRendered) {
      previewHtml.value = props.templateHtml
      return
    }

    // Show merge fields as styled placeholders (no fake data) when requested or when no context
    const hasContext = props.templateContext != null || (props.templateData != null && Object.keys(props.templateData).length > 0)
    if (props.showMergeFieldsOnly || !hasContext) {
      previewHtml.value = replaceMergeFieldsWithPlaceholders(props.templateHtml)
      return
    }

    // Otherwise, compile and render the Handlebars template
    const template = Handlebars.compile(props.templateHtml)
    const baseContext =
      props.templateContext !== undefined && props.templateContext !== null
        ? props.templateContext
        : { data: props.templateData || {} }
    const context = { ...baseContext, locale: i18next.language || 'en' }
    const rendered = template(context)

    previewHtml.value = rendered
  } catch (error: unknown) {
    console.error('Failed to generate preview:', error)
    // If rendering fails, show the raw template with a warning
    previewHtml.value = `
      <div style="padding: 20px; background: #fef3c7; border: 1px solid #f59e0b; border-radius: 8px; margin: 20px;">
        <p style="color: #92400e; font-weight: bold; margin-bottom: 10px;">⚠️ Preview Error</p>
        <p style="color: #78350f;">The template contains syntax errors. Showing raw template:</p>
      </div>
      ${props.templateHtml}
    `
  } finally {
    isGenerating.value = false
  }
}

// Watch for changes to template, data, or context
watch(
  () => [props.templateHtml, props.templateData, props.templateContext, props.isRendered, props.showMergeFieldsOnly],
  () => {
    generatePreview()
  },
  { deep: true, immediate: true }
)

const handleRefresh = () => {
  emit('refresh')
  generatePreview()
}

// Update Shadow DOM content
const updateShadowContent = () => {
  if (!props.useShadowDom || !shadowContainer.value || !previewHtml.value) return

  if (!shadowRoot) {
    shadowRoot = shadowContainer.value.attachShadow({ mode: 'open' })
  }

  // Inject base styles for consistent rendering
  const baseStyles = `
    <style>
      :host {
        display: block;
        width: 100%;
        height: 100%;
        overflow: auto;
      }
      /* Base document styles */
      body {
        margin: 0;
        padding: 20px 24px;
        font-family: sans-serif;
        width: 100%;
        max-width: 100%;
        overflow-x: auto;
        word-wrap: break-word;
      }
      * {
        box-sizing: border-box;
      }
      /* Ensure tables wrap properly */
      table {
        width: 100%;
        max-width: 100%;
        table-layout: auto;
        border-collapse: collapse;
        word-wrap: break-word;
      }
      /* Ensure text wraps */
      p, div, span, td, th {
        word-wrap: break-word;
        overflow-wrap: break-word;
        max-width: 100%;
      }
      /* Prevent horizontal overflow */
      img {
        max-width: 100%;
        height: auto;
      }
    </style>
  `

  shadowRoot.innerHTML = baseStyles + previewHtml.value
}

// Watch for preview HTML changes to update shadow DOM
watch(() => previewHtml.value, () => {
  if (props.useShadowDom) {
    updateShadowContent()
  }
})

onMounted(() => {
  if (props.useShadowDom && previewHtml.value) {
    updateShadowContent()
  }
})
</script>

<template>
  <div :class="['template-preview-container', props.class]">
    <div v-if="showRefresh" class="flex items-center justify-between mb-4">
      <div class="flex items-center gap-2">
        <Eye class="h-4 w-4 text-muted-foreground" />
        <span class="text-sm font-medium text-foreground">Template Preview</span>
      </div>
      <button
        v-if="showRefresh"
        @click="handleRefresh"
        :disabled="isGenerating || isLoading"
        class="inline-flex items-center gap-2 px-3 py-1.5 text-sm text-muted-foreground hover:text-foreground border border-border rounded-md hover:bg-accent transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <Loader2 v-if="isGenerating || isLoading" class="h-3 w-3 animate-spin" />
        <RefreshCw v-else class="h-3 w-3" />
        Refresh
      </button>
    </div>

    <div class="preview-content-wrapper">
      <div v-if="isGenerating || isLoading" class="flex items-center justify-center py-12">
        <Loader2 class="h-5 w-5 animate-spin text-primary" />
        <span class="ml-2 text-sm text-muted-foreground">Generating preview...</span>
      </div>
      <div v-else-if="previewHtml">
        <!-- Use Shadow DOM for complete style isolation -->
        <div v-if="useShadowDom" ref="shadowContainer" class="shadow-preview-wrapper"></div>
        <!-- Fallback to regular v-html if Shadow DOM is disabled -->
        <div v-else class="preview-isolated-container">
          <div v-html="previewHtml" class="preview-content"></div>
        </div>
      </div>
      <div v-else class="flex items-center justify-center py-12 text-muted-foreground">
        <div class="text-center">
          <Eye class="h-12 w-12 mx-auto mb-4 opacity-50" />
          <p>Preview will appear here</p>
          <p class="text-xs mt-2">Template content is required to generate preview</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.template-preview-container {
  background-color: white;
  border-radius: 0.5rem;
  border: 1px solid hsl(var(--border));
}

.preview-content-wrapper {
  overflow: auto;
  padding: 1.5rem;
  max-height: 800px;
}

/* Shadow DOM wrapper - provides complete style isolation */
.shadow-preview-wrapper {
  width: 100%;
  min-height: 400px;
  max-height: 800px;
  overflow: auto;
}

/* Fallback isolated container for when Shadow DOM is disabled */
.preview-isolated-container {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
  /* Create a new stacking context to prevent style leakage */
  transform: translateZ(0);
  will-change: contents;
}

.preview-content {
  /* Preserve document styles while preventing leakage */
  font-family: var(--font-document); /* Use Public Sans for document previews */
  color: #000;
  font-size: 14px;
  line-height: 1.5;
  display: block;
  width: 100%;
}

.preview-content * {
  max-width: 100%;
  box-sizing: border-box;
}

/* Ensure proper styling for invoice previews and documents */
.preview-content table {
  width: 100%;
  border-collapse: collapse;
  margin: 0;
}

.preview-content img {
  max-width: 100%;
  height: auto;
}

/* Prevent prose styles from leaking out */
.preview-isolated-container :deep(.prose) {
  max-width: 100%;
}

.preview-isolated-container :deep(.prose *) {
  max-width: 100%;
}
</style>

