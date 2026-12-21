<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, CircleCheck, Download, FileText, Upload } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatFileSize } from '@/lib/format'
import { fetchPropertyImage } from '../../api'
import type { ApiProperty, ApiPropertyDocument } from '../../types'
import DocumentUploadDialog from './DocumentUploadDialog.vue'
import { Spinner } from '@/components/ui/spinner'
import { Empty, EmptyDescription, EmptyMedia } from '@/components/ui/empty'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

/**
 * The property's documents (from GET /properties/{id}) with a download each,
 * and "Upload document". The API has no way to delete a document yet.
 */
const props = defineProps<{ property: ApiProperty }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
// The backend allows agency managers and property managers (a role check); offered with properties:update.
const canUpload = computed(() => auth.can('properties:update'))

const documents = computed(() =>
  [...(props.property.documents ?? [])].sort((a, b) =>
    (b.uploaded_at ?? b.created_at ?? '').localeCompare(a.uploaded_at ?? a.created_at ?? ''),
  ),
)

const typeLabel = (type: string) =>
  te(`properties.detail.documents.types.${type}`)
    ? t(`properties.detail.documents.types.${type}`)
    : type

const uploading = ref(false)
const uploaded = ref<string | null>(null)
const downloading = ref<string | null>(null)
const downloadFailed = ref(false)

/** The file needs the session's token: fetch it, then save it under its own name. */
async function download(document: ApiPropertyDocument) {
  downloadFailed.value = false
  downloading.value = document.id
  try {
    const blob = await fetchPropertyImage(document.file_url)
    if (!blob) throw new Error('not an API file')
    const url = URL.createObjectURL(blob)
    const link = window.document.createElement('a')
    link.href = url
    link.download = document.file_name || document.title
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch {
    downloadFailed.value = true
  } finally {
    downloading.value = null
  }
}
</script>

<template>
  <section
    class="grid gap-4"
    aria-labelledby="property-documents-title"
    data-testid="property-documents"
  >
    <header class="flex flex-wrap items-center justify-between gap-3">
      <h2 id="property-documents-title" class="text-base font-semibold">
        {{ t('properties.detail.documents.title') }}
      </h2>
      <Button
        v-if="canUpload"
        class="rounded-full"
        data-testid="document-upload"
        @click="uploading = true"
      >
        <Upload />
        {{ t('properties.detail.documents.upload') }}
      </Button>
    </header>

    <Alert v-if="uploaded" role="status" data-testid="document-uploaded">
      <CircleCheck class="text-success" />
      <AlertDescription>{{
        t('properties.detail.documents.uploaded', { title: uploaded })
      }}</AlertDescription>
    </Alert>
    <Alert v-if="downloadFailed" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t('properties.detail.documents.errors.download') }}</AlertDescription>
    </Alert>

    <ul v-if="documents.length > 0" class="divide-y rounded-xl border dark:border-input">
      <li
        v-for="document in documents"
        :key="document.id"
        class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3"
        data-testid="property-document"
      >
        <span
          class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary"
          aria-hidden="true"
        >
          <FileText class="size-4" />
        </span>
        <div class="grid min-w-0 flex-1 gap-0.5">
          <p class="truncate text-sm font-medium">{{ document.title }}</p>
          <p class="truncate text-xs text-muted-foreground">
            {{
              [
                typeLabel(document.document_type),
                document.file_size ? formatFileSize(document.file_size, locale) : null,
                document.uploaded_at || document.created_at
                  ? formatDate((document.uploaded_at || document.created_at)!, locale)
                  : null,
              ]
                .filter(Boolean)
                .join(' · ')
            }}
          </p>
        </div>
        <Badge :variant="document.is_verified ? 'success' : 'muted'">
          {{
            document.is_verified
              ? t('properties.detail.documents.verified')
              : t('properties.detail.documents.unverified')
          }}
        </Badge>
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="outline"
              size="icon-sm"
              :disabled="downloading === document.id"
              :aria-label="t('properties.detail.documents.download', { title: document.title })"
              @click="download(document)"
            >
              <Spinner v-if="downloading === document.id" />
              <Download v-else />
            </Button>
          </TooltipTrigger>
          <TooltipContent>{{
            t('properties.detail.documents.download', { title: document.title })
          }}</TooltipContent>
        </Tooltip>
      </li>
    </ul>
    <Empty v-else data-testid="documents-empty" class="border py-10"
      ><EmptyMedia><FileText class="size-6" aria-hidden="true" /></EmptyMedia
      ><EmptyDescription>{{ t('properties.detail.documents.empty') }}</EmptyDescription></Empty
    >

    <DocumentUploadDialog
      v-if="canUpload"
      v-model:open="uploading"
      :property-id="property.id"
      @uploaded="(title) => (uploaded = title)"
    />
  </section>
</template>
