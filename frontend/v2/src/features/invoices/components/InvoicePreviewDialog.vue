<script setup lang="ts">
import { shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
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
import { readBlobText } from '@/lib/download'
import { previewInvoice } from '../api'

/**
 * The invoice as the renter's document (old app: Preview → rent notice). The
 * backend renders it as HTML: it is shown in a frame sandboxed with no
 * permission at all, so no script or form in it can run or reach the app.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ invoiceId: string; number: string }>()

const { t } = useI18n()

const status = shallowRef<'loading' | 'ready' | 'error'>('loading')
const html = shallowRef('')
const attempt = shallowRef(0)

watch(
  [open, attempt, () => props.invoiceId],
  async ([isOpen], _previous, onCleanup) => {
    html.value = ''
    if (!isOpen) return
    const controller = new AbortController()
    onCleanup(() => controller.abort())
    status.value = 'loading'
    try {
      const text = await readBlobText(await previewInvoice(props.invoiceId, controller.signal))
      if (controller.signal.aborted) return
      html.value = text
      status.value = text.trim() ? 'ready' : 'error'
    } catch {
      if (!controller.signal.aborted) status.value = 'error'
    }
  },
  { immediate: true },
)
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-4xl" data-testid="invoice-preview-dialog">
      <DialogHeader class="min-w-0 pr-8">
        <DialogTitle class="truncate">{{ t('invoices.preview.title') }}</DialogTitle>
        <DialogDescription>{{ number }}</DialogDescription>
      </DialogHeader>

      <div
        class="grid h-[70vh] min-w-0 place-items-center overflow-hidden rounded-lg border bg-white"
      >
        <div v-if="status === 'loading'" class="flex items-center gap-2 text-muted-foreground">
          <Spinner />
          {{ t('invoices.preview.loading') }}
        </div>
        <iframe
          v-else-if="status === 'ready'"
          :srcdoc="html"
          sandbox=""
          referrerpolicy="no-referrer"
          :title="t('invoices.preview.title')"
          class="size-full"
          data-testid="invoice-preview-frame"
        />
        <Alert v-else role="alert" class="m-4 w-auto" data-testid="invoice-preview-error">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center gap-3">
            {{ t('invoices.preview.failed') }}
            <Button variant="outline" size="sm" @click="attempt++">{{ t('common.retry') }}</Button>
          </AlertDescription>
        </Alert>
      </div>

      <DialogFooter>
        <Button variant="outline" shape="pill" class="px-5" @click="open = false">
          {{ t('invoices.close') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
