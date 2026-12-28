<script setup lang="ts">
import { computed } from 'vue'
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
import { usePdf } from '@/features/statements/composables/usePdf'
import { downloadBlob } from '@/lib/download'

/**
 * The rent notice's PDF, shown in place with Download. `load` gets it (after
 * asking for its first render when it has none). Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  number: string
  period: string
  load: (signal: AbortSignal) => Promise<Blob>
}>()

const { t } = useI18n()

const { status, url, blob, retry } = usePdf(() => props.load)
const filename = computed(() => `${props.number || 'rent-notice'}.pdf`)
function download() {
  if (blob.value) downloadBlob(blob.value, filename.value)
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-3xl" data-testid="notice-pdf-dialog">
      <DialogHeader class="min-w-0 pr-8">
        <DialogTitle class="truncate">{{ number }}</DialogTitle>
        <DialogDescription>{{ period }}</DialogDescription>
      </DialogHeader>

      <div class="grid h-[65vh] min-w-0 place-items-center overflow-hidden rounded-lg border">
        <div v-if="status === 'loading'" class="flex items-center gap-2 text-muted-foreground">
          <Spinner />
          {{ t('invoices.notice.preparing') }}
        </div>
        <iframe
          v-else-if="status === 'ready' && url"
          :src="url"
          :title="number"
          class="size-full"
          data-testid="notice-pdf-frame"
        />
        <Alert v-else role="alert" class="m-4 w-auto" data-testid="notice-pdf-error">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center gap-3">
            {{ t(`invoices.notice.pdf.${status === 'idle' ? 'error' : status}`) }}
            <Button v-if="status === 'error'" variant="outline" size="sm" @click="retry">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
      </div>

      <DialogFooter>
        <Button variant="outline" shape="pill" class="px-5" @click="open = false">
          {{ t('invoices.close') }}
        </Button>
        <Button
          shape="pill"
          class="px-5"
          :disabled="!blob"
          data-testid="notice-pdf-download"
          @click="download"
        >
          <Download />
          {{ t('invoices.notice.download') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
