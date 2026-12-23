<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { CircleAlert, Download } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import { isApiError } from '@/lib/api'
import { downloadBlob } from '@/lib/download'
import { generateStatementDocument, getDocumentPdf } from '../api'
import { renterErrorKey } from '../errors'
import type { StatementFilters } from '../types'

/** The statement's PDF. Mounted only while open. */
const props = defineProps<{
  id: string
  filters: StatementFilters
  title: string
  fileName: string
  /** The document already made for these figures, if any. */
  documentId?: string
}>()
const emit = defineEmits<{ close: []; generated: [documentId: string | undefined] }>()

const { t, locale } = useI18n()
const controller = new AbortController()
const blob = ref<Blob | null>(null)
const url = ref('')
const errorKey = ref<string | null>(null)
let made = props.documentId

async function load() {
  errorKey.value = null
  try {
    if (!made) {
      made = await generateStatementDocument(
        props.id,
        props.title,
        props.filters,
        locale.value.slice(0, 2),
      )
      emit('generated', made)
    }
    const pdf = await getDocumentPdf(made, controller.signal)
    if (controller.signal.aborted) return
    blob.value = pdf
    url.value = URL.createObjectURL(pdf)
  } catch (error) {
    if (controller.signal.aborted) return
    // A PDF that failed to render is made again on retry.
    if (isApiError(error) && error.code === 'document_render_failed') {
      made = undefined
      emit('generated', undefined)
    }
    errorKey.value = renterErrorKey(error)
  }
}
void load()

onBeforeUnmount(() => {
  controller.abort()
  if (url.value) URL.revokeObjectURL(url.value)
})
</script>

<template>
  <Dialog :open="true" @update:open="emit('close')">
    <DialogContent class="sm:max-w-3xl" data-testid="statement-pdf">
      <DialogHeader class="min-w-0 pr-8">
        <DialogTitle class="truncate">{{ title }}</DialogTitle>
        <DialogDescription>{{ t('renters.statement.pdfDescription') }}</DialogDescription>
      </DialogHeader>
      <div class="grid h-[65vh] place-items-center overflow-hidden rounded-lg border">
        <iframe v-if="url" :src="url" :title="title" class="size-full" />
        <Alert v-else-if="errorKey" variant="destructive" role="alert" class="m-4 w-auto">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center gap-3">
            {{ t(errorKey) }}
            <Button variant="outline" size="sm" data-testid="statement-pdf-retry" @click="load">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
        <div v-else class="flex items-center gap-2 text-muted-foreground" role="status">
          <Spinner />{{ t('renters.statement.preparing') }}
        </div>
      </div>
      <DialogFooter v-if="blob">
        <Button @click="downloadBlob(blob!, fileName)">
          <Download aria-hidden="true" />{{ t('renters.statement.download') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
