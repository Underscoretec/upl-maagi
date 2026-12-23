<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, CircleCheck, Download, FileSpreadsheet } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Progress } from '@/components/ui/progress'
import { Spinner } from '@/components/ui/spinner'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  createImportJob,
  downloadImportTemplate,
  getImportJob,
  importErrorKey,
  importKeys,
  isImportFinished,
} from '../api'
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

const { t } = useI18n()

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
const { handleSubmit, resetForm, isSubmitting } = useForm({ validationSchema: schema })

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
  resetForm()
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

const pickedFile = (event: Event) => (event.target as HTMLInputElement).files?.[0] ?? undefined

function onOpenChange(value: boolean) {
  if (!value && isSubmitting.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="import-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`imports.title.${type}`) }}</DialogTitle>
        <DialogDescription>{{ t(descriptionKey ?? 'imports.description') }}</DialogDescription>
      </DialogHeader>

      <template v-if="!jobId">
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border p-3">
          <div class="flex items-start gap-3">
            <FileSpreadsheet class="mt-0.5 size-5 text-muted-foreground" aria-hidden="true" />
            <p class="text-sm text-muted-foreground">{{ t(columnsKey) }}</p>
          </div>
          <Button
            variant="outline"
            size="sm"
            class="rounded-full"
            :disabled="downloading"
            data-testid="import-template"
            @click="downloadTemplate"
          >
            <Spinner v-if="downloading" />
            <Download v-else />
            {{ t('imports.template') }}
          </Button>
        </div>
        <p v-if="templateFailed" class="text-sm text-destructive" role="alert">
          {{ t('imports.errors.template') }}
        </p>

        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="import-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <form id="import-form" class="grid gap-4" novalidate @submit="submit">
          <FormField v-slot="{ handleChange, handleBlur }" name="file">
            <FormItem>
              <FormLabel>
                {{ t('imports.file') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input
                  type="file"
                  accept=".csv,text/csv"
                  aria-required="true"
                  class="cursor-pointer"
                  data-testid="import-file"
                  @change="handleChange(pickedFile($event))"
                  @blur="handleBlur"
                />
              </FormControl>
              <FormDescription>{{ t('imports.fileHint') }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>
        </form>
      </template>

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
        <Alert v-else role="status" data-testid="import-done">
          <CircleCheck />
          <AlertTitle>{{ t('imports.done') }}</AlertTitle>
          <AlertDescription>
            {{
              t('imports.summary', {
                added: job.data.value?.successful_records ?? 0,
                skipped: job.data.value?.skipped_records ?? 0,
                failed: job.data.value?.failed_records ?? 0,
              })
            }}
          </AlertDescription>
        </Alert>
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

      <DialogFooter>
        <template v-if="!jobId">
          <Button
            variant="outline"
            class="rounded-full"
            :disabled="isSubmitting"
            @click="onOpenChange(false)"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            form="import-form"
            class="rounded-full"
            :disabled="isSubmitting"
            data-testid="import-submit"
          >
            <Spinner v-if="isSubmitting" />
            {{ t('imports.submit') }}
          </Button>
        </template>
        <Button
          v-else
          class="rounded-full"
          :variant="running ? 'outline' : 'default'"
          data-testid="import-close"
          @click="open = false"
        >
          {{ t(running ? 'imports.closeRunning' : 'imports.close') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
