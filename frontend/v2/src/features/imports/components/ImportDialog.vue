<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, CircleCheck, Download } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import CsvFileField from '@/components/import/CsvFileField.vue'
import ImportStep from '@/components/import/ImportStep.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Progress } from '@/components/ui/progress'
import { Spinner } from '@/components/ui/spinner'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { readBlobText } from '@/lib/download'
import { formatNumber } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  createImportJob,
  downloadImportTemplate,
  getImportJob,
  importErrorKey,
  importKeys,
  isImportFinished,
} from '../api'
import { previewCsv, type CsvPreview } from '../preview'
import type { ImportEntityType } from '../types'

/**
 * "Import from a CSV": download the template, pick the filled-in file, send
 * it. The import runs in the background; the dialog follows it and shows how
 * many rows were added, skipped (already known) or refused, with each refused
 * row's reason. `done` fires once it has finished, so the list can refresh.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  type: ImportEntityType
  /** i18n key of the columns hint (required and optional columns). */
  columnsKey: string
  /** i18n key of the explanation, when what happens to rows already on file differs. */
  descriptionKey?: string
}>()
const emit = defineEmits<{ done: [] }>()

const { t, locale } = useI18n()

/** Biggest file sent, as the old app's import allowed. */
const MAX_BYTES = 10 * 1024 * 1024
const schema = toTypedSchema(
  z.object({
    file: z
      .instanceof(File, { error: 'imports.validation.fileRequired' })
      .refine((f) => /\.csv$/i.test(f.name), { error: 'imports.validation.csvOnly' })
      .refine((f) => f.size <= MAX_BYTES, { error: 'imports.validation.tooLarge' }),
  }),
)
const { handleSubmit, resetForm, isSubmitting, setFieldValue, errors, values } = useForm({
  validationSchema: schema,
})

const preview = ref<CsvPreview | null>(null)
const reading = ref(false)
/** What is wrong with the file, beyond what the schema says. */
const problem = ref<'notText' | 'noRows' | 'oneFile' | 'unreadable' | null>(null)
/** Only the latest chosen file may set the preview. */
let readToken = 0

function clearFile() {
  readToken++
  preview.value = null
  problem.value = null
  reading.value = false
  resetForm()
}

async function choose(chosen: File | null) {
  clearFile()
  if (!chosen) return
  const token = readToken
  setFieldValue('file', chosen)
  reading.value = true
  try {
    const result = previewCsv(await readBlobText(chosen))
    if (token !== readToken) return
    preview.value = result
    problem.value = result.problem
  } catch {
    if (token === readToken) problem.value = 'unreadable'
  } finally {
    if (token === readToken) reading.value = false
  }
}

function refuseSeveral() {
  clearFile()
  problem.value = 'oneFile'
}

const blockedKey = computed(() => {
  if (errors.value.file) return errors.value.file
  return problem.value ? `imports.validation.${problem.value}` : null
})
const file = computed(() => (values.file instanceof File ? values.file : null))
const ready = computed(() => !!file.value && !!preview.value && !reading.value && !blockedKey.value)
const rowCount = computed(() => preview.value?.rows ?? 0)
const chosenFile = computed(() =>
  ready.value && file.value
    ? {
        name: file.value.name,
        detail: t(
          'imports.preview.rows',
          {
            n: formatNumber(rowCount.value, locale.value),
            kb: formatNumber(Math.max(1, Math.round(file.value.size / 1024)), locale.value),
          },
          rowCount.value,
        ),
      }
    : null,
)

const jobId = ref<string | null>(null)
const errorKey = ref<string | null>(null)
const templateFailed = ref(false)
const downloading = ref(false)

const job = useQuery({
  queryKey: computed(() => importKeys.job(jobId.value ?? '')),
  queryFn: ({ signal }) => getImportJob(jobId.value!, signal),
  enabled: computed(() => !!jobId.value),
  refetchInterval: (query) => (isImportFinished(query.state.data) ? false : 1500),
})
const finished = computed(() => isImportFinished(job.data.value))
const running = computed(() => !!jobId.value && !finished.value)
const rowErrors = computed(() => job.data.value?.validation_errors ?? [])

watch(open, (isOpen) => {
  if (!isOpen) return
  jobId.value = null
  errorKey.value = null
  templateFailed.value = false
  clearFile()
})
watch(finished, (done) => {
  if (done) emit('done')
})

const submit = handleSubmit(async ({ file }) => {
  errorKey.value = null
  try {
    jobId.value = await createImportJob(props.type, file)
  } catch (error) {
    errorKey.value = importErrorKey(error)
  }
})

const counts = computed(() => [
  { key: 'added', value: job.data.value?.successful_records ?? 0 },
  { key: 'skipped', value: job.data.value?.skipped_records ?? 0 },
  { key: 'failed', value: job.data.value?.failed_records ?? 0 },
])

async function downloadTemplate() {
  templateFailed.value = false
  downloading.value = true
  try {
    const blob = await downloadImportTemplate(props.type)
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${props.type}_import_template.csv`
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch {
    templateFailed.value = true
  } finally {
    downloading.value = false
  }
}

function onOpenChange(value: boolean) {
  if (!value && isSubmitting.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="max-h-[92vh] overflow-y-auto sm:max-w-3xl" data-testid="import-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`imports.title.${type}`) }}</DialogTitle>
        <DialogDescription>{{ t(descriptionKey ?? 'imports.description') }}</DialogDescription>
      </DialogHeader>

      <div v-if="!jobId" class="grid min-w-0 gap-6">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="import-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <ImportStep :step="1" heading-id="import-step-1" :title="t('imports.steps.template')">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="min-w-0 flex-1 basis-64 text-sm text-muted-foreground">
              {{ t(columnsKey) }}
            </p>
            <Button
              type="button"
              variant="outline"
              shape="pill"
              size="sm"
              :disabled="downloading"
              data-testid="import-template"
              @click="downloadTemplate"
            >
              <Spinner v-if="downloading" />
              <Download v-else aria-hidden="true" />
              {{ t('imports.template') }}
            </Button>
          </div>
          <p v-if="templateFailed" class="text-sm text-destructive" role="alert">
            {{ t('imports.errors.template') }}
          </p>
        </ImportStep>

        <ImportStep :step="2" heading-id="import-step-2" :title="t('imports.steps.file')">
          <CsvFileField
            name="import"
            :chosen="chosenFile"
            :hint="t('imports.fileHint')"
            :disabled="isSubmitting"
            :reading="reading"
            :invalid="!!blockedKey"
            @choose="choose"
            @several="refuseSeveral"
            @remove="clearFile"
          />
          <Alert v-if="blockedKey" variant="destructive" role="alert" data-testid="import-blocked">
            <CircleAlert />
            <AlertDescription>{{ t(blockedKey) }}</AlertDescription>
          </Alert>
        </ImportStep>

        <ImportStep
          v-if="ready && preview"
          :step="3"
          heading-id="import-step-3"
          :title="t('imports.steps.review')"
          data-testid="import-preview"
        >
          <!-- The first rows, as text only. -->
          <div
            class="overflow-x-auto rounded-lg border focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            role="region"
            tabindex="0"
            :aria-label="t('imports.preview.tableLabel')"
          >
            <Table>
              <TableHeader>
                <TableRow class="bg-muted/40 hover:bg-muted/40">
                  <TableHead class="w-12 text-muted-foreground">
                    {{ t('imports.preview.row') }}
                  </TableHead>
                  <TableHead v-for="(column, c) in preview.columns" :key="c">
                    {{ column }}
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="(row, r) in preview.sample" :key="r" class="hover:bg-transparent">
                  <TableCell class="text-muted-foreground tabular-nums">
                    {{ formatNumber(r + 1, locale) }}
                  </TableCell>
                  <TableCell
                    v-for="(cell, c) in row"
                    :key="c"
                    class="max-w-56 truncate"
                    :title="cell || undefined"
                  >
                    {{ cell }}
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
          <p class="text-xs text-muted-foreground">
            {{
              t('imports.preview.showing', {
                shown: formatNumber(preview.sample.length, locale),
                total: formatNumber(preview.rows, locale),
              })
            }}
            <template v-if="preview.hiddenColumns > 0">
              {{
                t(
                  'imports.preview.moreColumns',
                  { n: formatNumber(preview.hiddenColumns, locale) },
                  preview.hiddenColumns,
                )
              }}
            </template>
          </p>
        </ImportStep>
      </div>

      <div v-else class="grid gap-4" aria-live="polite" data-testid="import-progress">
        <template v-if="!finished">
          <p class="text-sm">{{ t('imports.running') }}</p>
          <Progress :model-value="job.data.value?.progress_percent ?? 0" />
        </template>
        <Alert
          v-else-if="job.data.value?.status === 'failed'"
          variant="destructive"
          role="alert"
          data-testid="import-failed"
        >
          <CircleAlert />
          <AlertTitle>{{ t('imports.failed') }}</AlertTitle>
          <AlertDescription v-if="job.data.value.error_details?.length">
            {{ job.data.value.error_details[0] }}
          </AlertDescription>
        </Alert>
        <template v-else>
          <Alert role="status" data-testid="import-done">
            <CircleCheck class="text-success" />
            <AlertDescription>{{ t('imports.done') }}</AlertDescription>
          </Alert>
          <dl class="grid grid-cols-3 gap-2 text-sm">
            <div
              v-for="count in counts"
              :key="count.key"
              class="grid content-start gap-0.5 rounded-lg border p-2.5"
            >
              <dt class="text-xs text-muted-foreground">{{ t(`imports.counts.${count.key}`) }}</dt>
              <dd class="text-lg tabular-nums">{{ formatNumber(count.value, locale) }}</dd>
            </div>
          </dl>
        </template>
        <p v-if="job.isError.value" class="text-sm text-destructive" role="alert">
          {{ t('imports.errors.status') }}
        </p>

        <div v-if="rowErrors.length" class="grid gap-2">
          <p class="text-sm font-medium">{{ t('imports.rowErrors') }}</p>
          <ul
            class="max-h-48 divide-y overflow-y-auto rounded-lg border text-sm"
            data-testid="import-row-errors"
          >
            <li v-for="(e, i) in rowErrors" :key="i" class="grid gap-0.5 px-3 py-2">
              <span class="font-medium">
                {{ t('imports.row', { row: e.row }) }}
                <span v-if="e.column" class="text-muted-foreground">· {{ e.column }}</span>
              </span>
              <span class="text-muted-foreground">{{ e.message }}</span>
            </li>
          </ul>
        </div>
      </div>

      <DialogFooter class="items-center sm:justify-between">
        <template v-if="!jobId">
          <p
            class="flex items-center gap-1.5 text-sm"
            :class="ready ? 'text-foreground' : 'text-muted-foreground'"
            role="status"
          >
            <CircleCheck v-if="ready" class="size-4 text-success" aria-hidden="true" />
            {{
              ready
                ? t('imports.ready', { n: formatNumber(rowCount, locale) }, rowCount)
                : t('imports.notReady')
            }}
          </p>
          <div class="flex flex-wrap justify-end gap-2">
            <Button
              variant="outline"
              shape="pill"
              :disabled="isSubmitting"
              @click="onOpenChange(false)"
            >
              {{ t('common.cancel') }}
            </Button>
            <Button
              shape="pill"
              :disabled="!ready || isSubmitting"
              data-testid="import-submit"
              @click="submit"
            >
              <Spinner v-if="isSubmitting" />
              {{
                ready
                  ? t('imports.submitN', { n: formatNumber(rowCount, locale) }, rowCount)
                  : t('imports.submit')
              }}
            </Button>
          </div>
        </template>
        <template v-else>
          <span aria-hidden="true" />
          <Button
            shape="pill"
            :variant="running ? 'outline' : 'default'"
            data-testid="import-close"
            @click="open = false"
          >
            {{ t(running ? 'imports.closeRunning' : 'imports.close') }}
          </Button>
        </template>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
