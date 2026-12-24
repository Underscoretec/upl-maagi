<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Download, Eye, FileText, Trash2 } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { useAuthStore } from '@/features/auth/store'
import { formatDate } from '@/lib/format'
import {
  downloadFile,
  fileKeys,
  fileName,
  listEntityFiles,
  type ApiFile,
  type EntityFilesQuery,
} from '../api'
import { useDeleteFile } from '../composables/useDeleteFile'
import FilePreviewDialog from './FilePreviewDialog.vue'

/**
 * One group of an entity's documents (its invoices, its receipts, its lease
 * contract…): name, size and date, each previewable and downloadable, and
 * deletable by those the API allows. Newest first.
 */
const props = defineProps<{ title: string; empty: string; query: EntityFilesQuery }>()

const { t, locale } = useI18n()
const files = useQuery({
  queryKey: computed(() => fileKeys.entity(props.query)),
  queryFn: ({ signal }) => listEntityFiles(props.query, signal),
})

const downloading = ref<string | null>(null)
const failed = ref(false)
async function download(file: ApiFile) {
  failed.value = false
  downloading.value = file.id
  try {
    await downloadFile(file)
  } catch {
    failed.value = true
  } finally {
    downloading.value = null
  }
}

const previewing = ref<ApiFile | null>(null)

const auth = useAuthStore()
/** The API's rule (files DeleteFile): the uploader or an `admin`. It has the last word. */
const canDelete = (file: ApiFile) =>
  auth.user?.role?.slug === 'admin' || (!!file.uploaded_by && file.uploaded_by === auth.user?.id)

const deleting = ref<ApiFile | null>(null)
const removal = useDeleteFile()
async function confirmDelete() {
  if (!deleting.value) return
  await removal.remove(deleting.value)
  deleting.value = null
}

const size = (bytes: number) =>
  bytes >= 1024 * 1024
    ? `${(bytes / 1024 / 1024).toFixed(1)} MB`
    : `${Math.max(1, Math.round(bytes / 1024))} KB`
</script>

<template>
  <section class="grid gap-2" :aria-label="title">
    <h3 class="text-sm font-medium">{{ title }}</h3>
    <div v-if="files.isPending.value" class="grid gap-2">
      <Skeleton class="h-10" />
    </div>
    <Alert v-else-if="files.isError.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t('files.loadError') }}
        <Button variant="outline" size="sm" @click="files.refetch()">{{
          t('common.retry')
        }}</Button>
      </AlertDescription>
    </Alert>
    <p v-else-if="!files.data.value?.length" class="text-sm text-muted-foreground">{{ empty }}</p>
    <ul v-else class="divide-y rounded-lg border">
      <li
        v-for="file in files.data.value"
        :key="file.id"
        class="flex items-center gap-3 px-3 py-2"
        data-testid="entity-file"
      >
        <FileText class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        <span class="grid min-w-0 flex-1">
          <span class="truncate text-sm font-medium">{{ fileName(file) }}</span>
          <span class="text-xs text-muted-foreground tabular-nums">
            {{ size(file.file_size) }} ·
            {{ formatDate(file.uploaded_at, locale) || formatDate(file.created_at ?? '', locale) }}
          </span>
        </span>
        <Button
          variant="ghost"
          size="icon-sm"
          :aria-label="t('files.preview', { name: fileName(file) })"
          @click="previewing = file"
        >
          <Eye />
        </Button>
        <Button
          variant="ghost"
          size="icon-sm"
          :disabled="downloading === file.id"
          :aria-label="t('files.download', { name: fileName(file) })"
          @click="download(file)"
        >
          <Spinner v-if="downloading === file.id" />
          <Download v-else />
        </Button>
        <Button
          v-if="canDelete(file)"
          variant="ghost"
          size="icon-sm"
          class="text-destructive hover:text-destructive"
          :aria-label="t('files.delete', { name: fileName(file) })"
          @click="deleting = file"
        >
          <Trash2 />
        </Button>
      </li>
    </ul>
    <p v-if="failed" class="text-sm text-destructive" role="alert">
      {{ t('files.downloadError') }}
    </p>

    <FilePreviewDialog
      v-if="previewing"
      :file="previewing"
      :downloading="downloading === previewing.id"
      :download-failed="failed"
      @download="download(previewing)"
      @close="previewing = null"
    />
    <ConfirmActionDialog
      :open="!!deleting"
      :title="t('files.deleteDialog.title')"
      :description="
        t('files.deleteDialog.description', { name: deleting ? fileName(deleting) : '' })
      "
      :confirm-label="t('files.deleteDialog.confirm')"
      :pending="removal.pending.value"
      destructive
      @confirm="confirmDelete"
      @cancel="deleting = null"
    />
  </section>
</template>
