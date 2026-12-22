<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  CircleAlert,
  CircleCheck,
  Download,
  FileText,
  LoaderCircle,
  TriangleAlert,
  Upload,
  X,
} from '@lucide/vue'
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
import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { downloadBlob, readBlobText } from '@/lib/download'
import { formatNumber } from '@/lib/format'
import {
  checkImportFile,
  OWNER_IMPORT_MAX_BYTES,
  OWNER_IMPORT_MAX_ROWS,
  ownerImportTemplate,
  previewOwnerImport,
  type ImportPreview,
  type ImportResult,
} from '../importFile'

/**
 * "Import owners" in three steps: get the template, choose a CSV (drop it or browse),
 * review its first rows, then import. The file is looked at here only to catch what
 * cannot work (not a CSV, empty, too big, too many rows, binary, several files) and to
 * warn about columns the import may not read; the server decides the rest. The outcome
 * is shown as counts and row numbers: the server's own wording never reaches the page.
 * While the import runs, the dialog cannot be closed and nothing can be sent twice.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  pending: boolean
  /** i18n key of a failed request (nothing is known to be created). */
  errorKey: string | null
  /** The outcome of the last import, when it ran. */
  result: ImportResult | null
}>()
const emit = defineEmits<{ submit: [file: File]; again: [] }>()

const { t, locale } = useI18n()

const file = ref<File | null>(null)
const fileProblem = ref<string | null>(null)
const preview = ref<ImportPreview | null>(null)
const reading = ref(false)
const dragging = ref(false)
const input = ref<HTMLInputElement | null>(null)
/** Only the latest chosen file may set the preview (a slow read of an older one is dropped). */
let readToken = 0

function reset() {
  readToken++
  file.value = null
  fileProblem.value = null
  preview.value = null
  reading.value = false
  dragging.value = false
  if (input.value) input.value.value = ''
}

// A fresh dialog each time it opens.
watch(open, (isOpen) => {
  if (isOpen) reset()
})

/** A file chosen with the picker or dropped: check it, read it, show what is in it. */
async function choose(chosen: File | null) {
  const token = ++readToken
  file.value = null
  fileProblem.value = null
  preview.value = null
  if (!chosen) return
  const problem = checkImportFile(chosen)
  if (problem) {
    fileProblem.value = problem
    return
  }
  reading.value = true
  try {
    const text = await readBlobText(chosen)
    if (token !== readToken) return
    const result = previewOwnerImport(text)
    preview.value = result
    // A file with a problem is not kept: nothing can be sent.
    if (!result.problem) file.value = chosen
  } catch {
    if (token === readToken) fileProblem.value = 'unreadable'
  } finally {
    if (token === readToken) reading.value = false
  }
}

const onPick = (event: Event) => void choose((event.target as HTMLInputElement).files?.[0] ?? null)

function onDragOver(event: DragEvent) {
  if (props.pending || !event.dataTransfer?.types.includes('Files')) return
  event.preventDefault()
  dragging.value = true
}
function onDragLeave(event: DragEvent) {
  // Moving over a child of the zone also fires "leave": stay highlighted then.
  if (!(event.currentTarget as Node).contains(event.relatedTarget as Node | null)) {
    dragging.value = false
  }
}
function onDrop(event: DragEvent) {
  event.preventDefault()
  dragging.value = false
  if (props.pending) return
  const files = event.dataTransfer?.files
  if (!files || files.length === 0) return
  if (files.length > 1) {
    readToken++
    file.value = null
    preview.value = null
    fileProblem.value = 'oneFile'
    return
  }
  void choose(files[0] ?? null)
}

/** The reason the chosen file cannot be sent, as an i18n key, or null. */
const blockedKey = computed(() => {
  if (fileProblem.value) return `owners.import.file.${fileProblem.value}`
  if (preview.value?.problem) return `owners.import.file.${preview.value.problem}`
  return null
})

const canSubmit = computed(
  () => !!file.value && !reading.value && !props.pending && !blockedKey.value,
)

function submit() {
  if (!canSubmit.value || !file.value) return
  emit('submit', file.value)
}

function downloadTemplate() {
  downloadBlob(
    new Blob(['\uFEFF', ownerImportTemplate()], { type: 'text/csv;charset=utf-8' }),
    'owners-import-template.csv',
  )
}

function onOpenChange(value: boolean) {
  if (!props.pending) open.value = value
}

function importAnother() {
  reset()
  emit('again')
}

const mb = formatNumber(OWNER_IMPORT_MAX_BYTES / (1024 * 1024), locale.value)
const maxRows = formatNumber(OWNER_IMPORT_MAX_ROWS, locale.value)
const SHOWN_ROWS = 20
const shownRows = computed(() => props.result?.failedRows.slice(0, SHOWN_ROWS) ?? [])
const hiddenRows = computed(() => Math.max(0, (props.result?.failedRows.length ?? 0) - SHOWN_ROWS))
const size = computed(() =>
  file.value ? formatNumber(Math.max(1, Math.round(file.value.size / 1024)), locale.value) : '',
)
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[92vh] overflow-y-auto sm:max-w-3xl"
      data-testid="owner-import-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('owners.import.title') }}</DialogTitle>
        <DialogDescription>{{ t('owners.import.description') }}</DialogDescription>
      </DialogHeader>

      <!-- The outcome -->
      <div v-if="result" class="grid gap-3" data-testid="owner-import-result">
        <Alert :variant="result.created === 0 ? 'destructive' : 'default'" role="status">
          <CircleAlert v-if="result.created === 0" />
          <TriangleAlert v-else-if="result.failed > 0 || result.warned > 0" class="text-warning" />
          <CircleCheck v-else class="text-success" />
          <AlertDescription data-testid="owner-import-summary">
            {{
              result.created === 0
                ? t('owners.import.result.none')
                : t(
                    'owners.import.result.created',
                    { n: formatNumber(result.created, locale) },
                    result.created,
                  )
            }}
          </AlertDescription>
        </Alert>
        <dl class="grid grid-cols-3 gap-2 text-sm">
          <div class="grid gap-0.5 rounded-lg border p-2.5">
            <dt class="text-xs text-muted-foreground uppercase">
              {{ t('owners.import.result.createdLabel') }}
            </dt>
            <dd class="text-lg tabular-nums" data-testid="owner-import-created">
              {{ formatNumber(result.created, locale) }}
            </dd>
          </div>
          <div class="grid gap-0.5 rounded-lg border p-2.5">
            <dt class="text-xs text-muted-foreground uppercase">
              {{ t('owners.import.result.skippedLabel') }}
            </dt>
            <dd class="text-lg tabular-nums" data-testid="owner-import-skipped">
              {{ formatNumber(result.skipped, locale) }}
            </dd>
          </div>
          <div class="grid gap-0.5 rounded-lg border p-2.5">
            <dt class="text-xs text-muted-foreground uppercase">
              {{ t('owners.import.result.failedLabel') }}
            </dt>
            <dd class="text-lg tabular-nums" data-testid="owner-import-failed">
              {{ formatNumber(result.failed, locale) }}
            </dd>
          </div>
        </dl>
        <p
          v-if="result.warned > 0"
          class="text-sm text-muted-foreground"
          data-testid="owner-import-warned"
        >
          {{
            t(
              'owners.import.result.warned',
              { n: formatNumber(result.warned, locale) },
              result.warned,
            )
          }}
        </p>
        <div v-if="result.failed > 0" class="grid gap-1.5 text-sm" data-testid="owner-import-rows">
          <p class="font-medium">{{ t('owners.import.result.failedRows') }}</p>
          <p v-if="shownRows.length" class="text-muted-foreground">
            {{ shownRows.map((row) => formatNumber(row, locale)).join(', ')
            }}<template v-if="hiddenRows > 0">
              {{
                t(
                  'owners.import.result.andMore',
                  { n: formatNumber(hiddenRows, locale) },
                  hiddenRows,
                )
              }}</template
            >
          </p>
          <p class="text-xs text-muted-foreground">{{ t('owners.import.result.fixHint') }}</p>
        </div>
      </div>

      <!-- The steps -->
      <div v-else class="grid gap-6">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-import-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <!-- 1. Template -->
        <section class="grid gap-2.5" aria-labelledby="owner-import-step-1">
          <h3 id="owner-import-step-1" class="flex items-center gap-2 text-sm font-medium">
            <span
              class="flex size-6 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
              aria-hidden="true"
              >1</span
            >
            {{ t('owners.import.steps.template') }}
          </h3>
          <div class="flex flex-wrap items-center justify-between gap-3 pl-8">
            <p class="min-w-0 flex-1 basis-64 text-sm text-muted-foreground">
              {{ t('owners.import.templateHint') }}
            </p>
            <Button
              type="button"
              variant="outline"
              shape="pill"
              size="sm"
              data-testid="owner-import-template"
              @click="downloadTemplate"
            >
              <Download aria-hidden="true" />
              {{ t('owners.import.template') }}
            </Button>
          </div>
        </section>

        <!-- 2. File -->
        <section class="grid gap-2.5" aria-labelledby="owner-import-step-2">
          <h3 id="owner-import-step-2" class="flex items-center gap-2 text-sm font-medium">
            <span
              class="flex size-6 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
              aria-hidden="true"
              >2</span
            >
            {{ t('owners.import.steps.file') }}
          </h3>
          <div class="grid gap-3 pl-8">
            <!-- The file that was chosen -->
            <div
              v-if="file && preview"
              class="flex items-center gap-3 rounded-xl border bg-muted/30 p-3"
              data-testid="owner-import-chosen"
            >
              <span
                class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-success/10 text-success"
                aria-hidden="true"
              >
                <FileText class="size-5" />
              </span>
              <div class="grid min-w-0 flex-1 gap-0.5 text-sm">
                <p class="font-medium wrap-break-word" data-testid="owner-import-filename">
                  {{ file.name }}
                </p>
                <p class="text-muted-foreground" data-testid="owner-import-rowcount">
                  {{
                    t(
                      'owners.import.preview.rows',
                      { n: formatNumber(preview.rows, locale), kb: size },
                      preview.rows,
                    )
                  }}
                </p>
              </div>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                :disabled="pending"
                :aria-label="t('owners.import.preview.removeFile')"
                data-testid="owner-import-remove"
                @click="reset"
              >
                <X aria-hidden="true" />
              </Button>
            </div>

            <!-- Drop zone: a label for the real file input, so it works with the keyboard too -->
            <label
              v-else
              for="owner-import-file"
              class="flex cursor-pointer flex-col items-center gap-2 rounded-xl border-2 border-dashed px-6 py-8 text-center transition-colors focus-within:border-primary focus-within:ring-3 focus-within:ring-ring/50 hover:bg-muted/40 motion-reduce:transition-none"
              :class="[
                dragging && 'border-primary bg-primary/5',
                blockedKey && !dragging && 'border-destructive/60',
                pending && 'pointer-events-none opacity-60',
              ]"
              data-testid="owner-import-dropzone"
              @dragover="onDragOver"
              @dragleave="onDragLeave"
              @drop="onDrop"
            >
              <span
                class="flex size-11 items-center justify-center rounded-full bg-muted text-muted-foreground"
                aria-hidden="true"
              >
                <LoaderCircle v-if="reading" class="size-5 animate-spin" />
                <Upload v-else class="size-5" />
              </span>
              <span class="text-sm font-medium">
                {{ dragging ? t('owners.import.drop.release') : t('owners.import.drop.title') }}
              </span>
              <span class="text-sm text-muted-foreground">
                {{ t('owners.import.drop.or') }}
                <span class="font-medium text-primary underline underline-offset-4">{{
                  t('owners.import.drop.browse')
                }}</span>
              </span>
              <span class="text-xs text-muted-foreground">
                {{ t('owners.import.file.hint', { mb, rows: maxRows }) }}
              </span>
              <input
                id="owner-import-file"
                ref="input"
                type="file"
                accept=".csv,text/csv"
                class="sr-only"
                :disabled="pending"
                :aria-label="t('owners.import.file.label')"
                :aria-invalid="!!blockedKey"
                data-testid="owner-import-file"
                @change="onPick"
              />
            </label>

            <p v-if="reading" class="text-sm text-muted-foreground" role="status">
              {{ t('owners.import.file.reading') }}
            </p>
            <Alert
              v-if="blockedKey"
              variant="destructive"
              role="alert"
              data-testid="owner-import-blocked"
            >
              <CircleAlert />
              <AlertDescription>{{ t(blockedKey, { mb, rows: maxRows }) }}</AlertDescription>
            </Alert>
          </div>
        </section>

        <!-- 3. Review -->
        <section
          v-if="file && preview && !blockedKey"
          class="grid gap-2.5"
          aria-labelledby="owner-import-step-3"
          data-testid="owner-import-preview"
        >
          <h3 id="owner-import-step-3" class="flex items-center gap-2 text-sm font-medium">
            <span
              class="flex size-6 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
              aria-hidden="true"
              >3</span
            >
            {{ t('owners.import.preview.title') }}
          </h3>
          <div class="grid gap-3 pl-8">
            <Alert v-if="preview.noEmail" role="status" data-testid="owner-import-noemail">
              <TriangleAlert class="text-warning" />
              <AlertDescription>{{ t('owners.import.preview.noEmail') }}</AlertDescription>
            </Alert>
            <Alert v-if="preview.unread.length" role="status" data-testid="owner-import-unread">
              <TriangleAlert class="text-warning" />
              <AlertDescription class="wrap-break-word">
                {{ t('owners.import.preview.unread', { columns: preview.unread.join(', ') }) }}
              </AlertDescription>
            </Alert>

            <!-- The first rows, as text only. Row numbers are the ones the report uses. -->
            <div
              class="overflow-x-auto rounded-lg border focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              role="region"
              tabindex="0"
              :aria-label="t('owners.import.preview.tableLabel')"
              data-testid="owner-import-table"
            >
              <Table>
                <TableCaption class="sr-only">{{
                  t('owners.import.preview.tableLabel')
                }}</TableCaption>
                <TableHeader>
                  <TableRow class="bg-muted/40 hover:bg-muted/40">
                    <TableHead scope="col" class="w-12 text-muted-foreground">
                      {{ t('owners.import.preview.row') }}
                    </TableHead>
                    <TableHead
                      v-for="(column, c) in preview.columns"
                      :key="c"
                      scope="col"
                      class="whitespace-nowrap"
                      :class="column.unread && 'font-normal text-muted-foreground'"
                      :title="column.unread ? t('owners.import.preview.unreadMark') : undefined"
                      :data-testid="column.unread ? 'owner-import-col-unread' : 'owner-import-col'"
                    >
                      {{ column.label }}
                      <template v-if="column.unread">
                        <span class="sr-only">({{ t('owners.import.preview.unreadMark') }})</span>
                        <span aria-hidden="true">*</span>
                      </template>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow
                    v-for="(row, r) in preview.sample"
                    :key="r"
                    class="hover:bg-transparent"
                    data-testid="owner-import-sample-row"
                  >
                    <TableCell class="text-muted-foreground tabular-nums">
                      {{ formatNumber(r + 1, locale) }}
                    </TableCell>
                    <TableCell
                      v-for="(cell, c) in row"
                      :key="c"
                      class="max-w-56 truncate"
                      :class="preview.columns[c]?.unread && 'text-muted-foreground'"
                      :title="cell || undefined"
                    >
                      <span
                        v-if="cell === '' && preview.columns[c]?.isEmail"
                        class="font-medium text-destructive"
                        data-testid="owner-import-missing-email"
                      >
                        {{ t('owners.import.preview.missing') }}
                      </span>
                      <template v-else>{{ cell }}</template>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
            <p class="text-xs text-muted-foreground" data-testid="owner-import-showing">
              {{
                t('owners.import.preview.showing', {
                  shown: formatNumber(preview.sample.length, locale),
                  total: formatNumber(preview.rows, locale),
                })
              }}
              <template v-if="preview.hiddenColumns > 0">
                {{
                  t(
                    'owners.import.preview.moreColumns',
                    { n: formatNumber(preview.hiddenColumns, locale) },
                    preview.hiddenColumns,
                  )
                }}
              </template>
            </p>
          </div>
        </section>
      </div>

      <DialogFooter class="items-center sm:justify-between">
        <template v-if="result">
          <span aria-hidden="true" />
          <div class="flex flex-wrap justify-end gap-2">
            <Button
              variant="outline"
              shape="pill"
              data-testid="owner-import-another"
              @click="importAnother"
            >
              {{ t('owners.import.another') }}
            </Button>
            <Button shape="pill" data-testid="owner-import-done" @click="open = false">
              {{ t('owners.import.done') }}
            </Button>
          </div>
        </template>
        <template v-else>
          <p
            class="flex items-center gap-1.5 text-sm"
            :class="file && preview ? 'text-foreground' : 'text-muted-foreground'"
            role="status"
            data-testid="owner-import-ready"
          >
            <CircleCheck
              v-if="file && preview && !blockedKey"
              class="size-4 text-success"
              aria-hidden="true"
            />
            {{
              file && preview && !blockedKey
                ? t('owners.import.ready', { n: formatNumber(preview.rows, locale) }, preview.rows)
                : t('owners.import.notReady')
            }}
          </p>
          <div class="flex flex-wrap justify-end gap-2">
            <Button variant="outline" shape="pill" :disabled="pending" @click="open = false">
              {{ t('common.cancel') }}
            </Button>
            <Button
              shape="pill"
              :disabled="!canSubmit"
              data-testid="owner-import-submit"
              @click="submit"
            >
              <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
              {{
                pending
                  ? t('owners.import.importing')
                  : preview && file
                    ? t(
                        'owners.import.submitN',
                        { n: formatNumber(preview.rows, locale) },
                        preview.rows,
                      )
                    : t('owners.import.submit')
              }}
            </Button>
          </div>
        </template>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
