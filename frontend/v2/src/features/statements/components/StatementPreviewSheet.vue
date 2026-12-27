<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, Download, FilePlus2, LoaderCircle } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { downloadBlob } from '@/lib/download'
import { formatMoney, formatMonth } from '@/lib/format'
import { previewStatement, previewStatementPdf, statementErrorKey, statementKeys } from '../api'
import { usePdf } from '../composables/usePdf'
import { monthRange } from '../display'
import type { StatementMoney } from '../types'

/**
 * What an owner's statement for the month would say, computed now and saved
 * nowhere: the four totals (GET …/statements/preview), then the statement
 * itself as a PDF marked PREVIEW (GET …/preview/pdf; the HTML version is not
 * shown, API HTML never goes into the page). Generate saves it as the month's
 * statement. Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  ownerId: string
  name: string
  /** YYYY-MM. */
  period: string
  /** A generation is running. */
  generating?: boolean
}>()
const emit = defineEmits<{ generate: [] }>()

const { t, te, locale } = useI18n()

const range = computed(() => monthRange(props.period))
const preview = useQuery({
  queryKey: computed(() => statementKeys.preview(props.ownerId, range.value)),
  queryFn: ({ signal }) => previewStatement(props.ownerId, range.value, signal),
})
const { status, url, blob, retry } = usePdf(
  () => (signal) => previewStatementPdf(props.ownerId, range.value, locale.value, signal),
)

const TOTALS = ['gross_rental_income', 'agency_commission', 'total_expenses', 'net_amount'] as const
const money = (m: StatementMoney | undefined) => (m ? formatMoney(m, locale.value) : '—')
const month = computed(() => {
  const text = formatMonth(props.period, locale.value)
  return text.charAt(0).toLocaleUpperCase(locale.value) + text.slice(1)
})
function download() {
  if (blob.value)
    downloadBlob(blob.value, `${t('statements.preview.filename')}-${props.period}.pdf`)
}
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent
      class="w-full gap-0 data-[side=right]:sm:max-w-3xl"
      data-testid="statements-preview-sheet"
    >
      <SheetHeader class="border-b px-6 py-5">
        <SheetTitle>{{ t('statements.preview.title', { name }) }}</SheetTitle>
        <SheetDescription>{{ month }} · {{ t('statements.preview.description') }}</SheetDescription>
      </SheetHeader>

      <div class="grid min-h-0 flex-1 auto-rows-max content-start gap-5 overflow-y-auto px-6 py-5">
        <Alert v-if="preview.isError.value" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(statementErrorKey(preview.error.value, te)) }}</AlertDescription>
        </Alert>
        <dl
          v-else
          class="grid grid-cols-2 gap-px overflow-hidden rounded-lg border bg-border sm:grid-cols-4"
          data-testid="statements-preview-totals"
        >
          <div v-for="key in TOTALS" :key="key" class="grid gap-1 bg-background px-4 py-3">
            <dt class="text-xs text-muted-foreground">
              {{ t(`statements.preview.totals.${key}`) }}
            </dt>
            <dd>
              <Skeleton v-if="preview.isPending.value" class="h-5 w-24" />
              <span
                v-else
                class="tabular-nums"
                :class="key === 'net_amount' ? 'font-semibold' : 'font-medium'"
                :data-testid="`statements-preview-${key}`"
              >
                {{ money(preview.data.value?.totals[key]) }}
              </span>
            </dd>
          </div>
        </dl>

        <div class="grid h-[60vh] min-w-0 place-items-center overflow-hidden rounded-lg border">
          <div v-if="status === 'loading'" class="flex items-center gap-2 text-muted-foreground">
            <Spinner />
            {{ t('statements.pdf.loading') }}
          </div>
          <iframe
            v-else-if="status === 'ready' && url"
            :src="url"
            :title="t('statements.preview.title', { name })"
            class="size-full"
            data-testid="statements-preview-frame"
          />
          <Alert v-else role="alert" class="m-4 w-auto">
            <CircleAlert />
            <AlertDescription class="flex flex-wrap items-center gap-3">
              {{ t(`statements.pdf.${status === 'idle' ? 'error' : status}`) }}
              <Button v-if="status === 'error'" variant="outline" size="sm" @click="retry">
                {{ t('common.retry') }}
              </Button>
            </AlertDescription>
          </Alert>
        </div>
      </div>

      <SheetFooter class="mt-0 flex-row justify-end gap-2 border-t px-6 py-4">
        <Button variant="outline" shape="pill" class="px-5" @click="open = false">
          {{ t('statements.close') }}
        </Button>
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="!blob"
          data-testid="statements-preview-download"
          @click="download"
        >
          <Download />
          {{ t('statements.pdf.download') }}
        </Button>
        <Button
          shape="pill"
          class="px-5"
          :disabled="generating"
          data-testid="statements-preview-generate"
          @click="emit('generate')"
        >
          <LoaderCircle v-if="generating" class="animate-spin" aria-hidden="true" />
          <FilePlus2 v-else />
          {{ t('statements.preview.generate') }}
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
