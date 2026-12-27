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
import { downloadBlob } from '@/lib/download'
import { statementPdf } from '../api'
import { usePdf } from '../composables/usePdf'
import type { OwnerMonthStatement } from '../types'

/**
 * A saved statement's PDF (GET …/statements/{id}/pdf), shown in place with
 * Download. Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  ownerId: string
  statement: Pick<OwnerMonthStatement, 'id' | 'statement_number'>
  name: string
}>()

const { t } = useI18n()

const { status, url, blob, retry } = usePdf(
  () => (signal) => statementPdf(props.ownerId, props.statement.id, signal),
)
const filename = computed(() => `${props.statement.statement_number || 'statement'}.pdf`)
function download() {
  if (blob.value) downloadBlob(blob.value, filename.value)
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-3xl" data-testid="statements-pdf-dialog">
      <DialogHeader class="min-w-0 pr-8">
        <DialogTitle class="truncate">{{ statement.statement_number }}</DialogTitle>
        <DialogDescription>{{ name }}</DialogDescription>
      </DialogHeader>

      <div class="grid h-[65vh] min-w-0 place-items-center overflow-hidden rounded-lg border">
        <div v-if="status === 'loading'" class="flex items-center gap-2 text-muted-foreground">
          <Spinner />
          {{ t('statements.pdf.loading') }}
        </div>
        <iframe
          v-else-if="status === 'ready' && url"
          :src="url"
          :title="statement.statement_number"
          class="size-full"
          data-testid="statements-pdf-frame"
        />
        <Alert v-else role="alert" class="m-4 w-auto" data-testid="statements-pdf-error">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center gap-3">
            {{ t(`statements.pdf.${status === 'idle' ? 'error' : status}`) }}
            <Button v-if="status === 'error'" variant="outline" size="sm" @click="retry">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
      </div>

      <DialogFooter>
        <Button variant="outline" shape="pill" class="px-5" @click="open = false">
          {{ t('statements.close') }}
        </Button>
        <Button
          shape="pill"
          class="px-5"
          :disabled="!blob"
          data-testid="statements-pdf-download"
          @click="download"
        >
          <Download />
          {{ t('statements.pdf.download') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
