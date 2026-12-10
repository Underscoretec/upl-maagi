<!--
  AccountStatementPreviewDrawer — lightweight HTML preview of the computed
  Renter Account Statement ledger, for pre-print review WITHOUT generating a
  PDF. Renders in a right-side slide-over (mirrors the PaymentTimelineDrawer
  pattern) rather than a center modal, since this is a quick look rather
  than a document to inspect closely.

  Backend: GET /renters/:id/account-statement/preview (agency) or
  /renters/me/account-statement/preview (renter portal) — both return a
  rendered (NOT persisted — no PDF) text/html document. The parent passes a
  `loader` returning that HTML string so this component stays agnostic of
  which endpoint backs it.

  The HTML is rendered via an iframe `srcdoc` (not `v-html`) — srcdoc gives
  the document its own sandboxed browsing context, so the statement's own
  styles/layout render faithfully without leaking into or being affected by
  the host page's CSS.
-->
<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-150"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-40 bg-black/40"
        data-testid="account-statement-preview-backdrop"
        @click="close"
      />
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-200 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-150 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full"
    >
      <aside
        v-if="modelValue"
        class="fixed inset-y-0 right-0 z-50 flex w-full max-w-3xl flex-col bg-white shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        data-testid="account-statement-preview-drawer"
        @keydown.esc="close"
      >
        <!-- Header -->
        <header class="flex items-center justify-between gap-3 border-b border-gray-200 px-6 py-4">
          <h2 class="truncate text-lg font-semibold text-gray-900">{{ title }}</h2>
          <div class="flex items-center gap-2">
            <button
              v-if="html"
              type="button"
              class="inline-flex items-center rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
              data-testid="account-statement-preview-print"
              @click="printPreview"
            >
              <PrinterIcon class="mr-1.5 h-4 w-4" aria-hidden="true" />{{ t('documents.preview.printOrSave') }}
            </button>
            <button
              type="button"
              class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
              :aria-label="t('common.close')"
              data-testid="account-statement-preview-close"
              @click="close"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </header>
        <p v-if="printError" class="border-b border-gray-200 px-6 py-2 text-sm text-red-700" role="alert">{{ printError }}</p>

        <!-- Body -->
        <div class="relative flex-1 overflow-hidden bg-gray-50">
          <div v-if="loading" class="flex h-full items-center justify-center text-center text-gray-500">
            <div>
              <div class="mx-auto mb-2 h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-primary-600" />
              {{ t('common.loading') }}
            </div>
          </div>

          <div v-else-if="loadError" class="flex h-full items-center justify-center text-center text-gray-500">
            <div>
              <ExclamationTriangleIcon class="mx-auto mb-2 h-8 w-8 text-red-400" />
              <p class="text-sm">{{ t('statements.accountStatement.previewFailed') }}</p>
            </div>
          </div>

          <iframe
            v-else-if="html"
            :srcdoc="html"
            class="absolute inset-0 h-full w-full border-0 bg-white"
            :title="title"
            sandbox=""
            data-testid="account-statement-preview-iframe"
          />
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon, ExclamationTriangleIcon, PrinterIcon } from '@heroicons/vue/24/outline'
import { printHtml } from '@/utils/printHtml'

const props = defineProps<{
  modelValue: boolean
  title: string
  /** Fetches the rendered statement HTML. Set by the parent before opening. */
  loader: (() => Promise<string>) | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
}>()

const { t } = useI18n()

const html = ref<string | null>(null)
const loading = ref(false)
const loadError = ref(false)
const printError = ref('')

// Prints the statement from the browser (which can also save it as PDF).
async function printPreview() {
  if (!html.value) return
  printError.value = ''
  try {
    await printHtml(html.value)
  } catch {
    printError.value = t('documents.preview.printFailed')
  }
}

function close() {
  emit('update:modelValue', false)
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') close()
}

function reset() {
  html.value = null
  loadError.value = false
}

// In-flight version guard — a slow fetch from a previous open must never
// clobber a fresher one (rapid open/close, or query-filter changes between
// opens).
let fetchVersion = 0

async function load() {
  if (!props.loader) return
  const myVersion = ++fetchVersion
  reset()
  loading.value = true
  try {
    const result = await props.loader()
    if (myVersion !== fetchVersion) return // stale; ignore
    html.value = result
  } catch {
    if (myVersion !== fetchVersion) return
    loadError.value = true
  } finally {
    if (myVersion === fetchVersion) {
      loading.value = false
    }
  }
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      load()
      document.addEventListener('keydown', handleKeydown)
    } else {
      document.removeEventListener('keydown', handleKeydown)
      reset()
    }
  },
  { immediate: true },
)

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeydown)
})
</script>
