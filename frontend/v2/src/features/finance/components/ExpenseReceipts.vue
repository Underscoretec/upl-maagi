<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { CircleAlert, Download, Eye, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { downloadFile, fileName, type ApiFile } from '@/features/files/api'
import FilePreviewDialog from '@/features/files/components/FilePreviewDialog.vue'
import { useExpenseReceipts } from '../composables/useExpenseReceipts'
import ReceiptDropzone from './ReceiptDropzone.vue'
import ReceiptItem from './ReceiptItem.vue'

/**
 * The receipts of an expense: view and download always; add and remove while
 * it is a draft, for those who may change it.
 */
const props = defineProps<{ expenseId: string; fileIds: string[]; editable: boolean }>()
const emit = defineEmits<{ changed: [] }>()

const { t } = useI18n()
const { receipts, add, uploading, failed, removal, removeErrorKey } = useExpenseReceipts(
  () => props.expenseId,
  () => props.fileIds,
  () => emit('changed'),
)

const nameOf = (file: ApiFile | null, index: number) =>
  file ? fileName(file) : t('finance.receipts.unnamed', { number: index + 1 })

const previewing = shallowRef<ApiFile | null>(null)
const downloading = shallowRef('')
const downloadFailed = shallowRef(false)
async function download(file: ApiFile) {
  downloadFailed.value = false
  downloading.value = file.id
  try {
    await downloadFile(file)
  } catch {
    downloadFailed.value = true
  } finally {
    downloading.value = ''
  }
}

const removing = shallowRef<{ id: string; name: string } | null>(null)
function askRemove(id: string, name: string) {
  removal.reset()
  removing.value = { id, name }
}
async function confirmRemove() {
  if (!removing.value || removal.isPending.value) return
  try {
    await removal.mutateAsync(removing.value.id)
    removing.value = null
  } catch {
    // Shown in the dialog.
  }
}

const empty = computed(() => props.fileIds.length === 0)
</script>

<template>
  <section
    class="@container grid gap-3 rounded-xl border bg-card p-3"
    data-testid="expense-receipts"
  >
    <h2 class="text-table font-medium">{{ t('finance.receipts.title') }}</h2>

    <p v-if="empty" class="text-table text-muted-foreground" data-testid="receipts-empty">
      {{ t('finance.receipts.empty') }}
    </p>
    <ul v-else class="grid gap-2 @lg:grid-cols-2">
      <ReceiptItem
        v-for="(receipt, index) in receipts"
        :key="receipt.id"
        :name="nameOf(receipt.file, index)"
        :size="receipt.file?.file_size"
        :type="receipt.file?.mime_type || receipt.file?.content_type"
      >
        <template v-if="receipt.file">
          <Button
            variant="ghost"
            size="icon-sm"
            :aria-label="t('finance.receipts.view', { name: nameOf(receipt.file, index) })"
            data-testid="receipt-view"
            @click="previewing = receipt.file"
          >
            <Eye />
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            :disabled="downloading === receipt.id"
            :aria-label="t('finance.receipts.download', { name: nameOf(receipt.file, index) })"
            @click="download(receipt.file)"
          >
            <Spinner v-if="downloading === receipt.id" />
            <Download v-else />
          </Button>
        </template>
        <Button
          v-if="editable"
          variant="ghost"
          size="icon-sm"
          class="text-destructive"
          :aria-label="t('finance.receipts.remove', { name: nameOf(receipt.file, index) })"
          data-testid="receipt-remove"
          @click="askRemove(receipt.id, nameOf(receipt.file, index))"
        >
          <Trash2 />
        </Button>
      </ReceiptItem>
    </ul>

    <Alert v-if="downloadFailed" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t('finance.receipts.downloadFailed') }}</AlertDescription>
    </Alert>

    <template v-if="editable">
      <ReceiptDropzone :disabled="!!uploading" :compact="!empty" @files="add" />
      <p
        v-if="uploading"
        class="flex items-center gap-2 text-table text-muted-foreground"
        role="status"
      >
        <Spinner />{{ t('finance.receipts.uploading', { name: uploading }) }}
      </p>
      <Alert v-if="failed.length" variant="destructive" role="alert" data-testid="receipt-failed">
        <CircleAlert />
        <AlertDescription>
          <p v-for="item in failed" :key="item.name" class="wrap-anywhere">
            {{ item.name }}: {{ t(item.errorKey) }}
          </p>
        </AlertDescription>
      </Alert>
    </template>
    <p v-else class="text-xs text-muted-foreground">{{ t('finance.receipts.locked') }}</p>

    <FilePreviewDialog
      v-if="previewing"
      :file="previewing"
      :downloading="downloading === previewing.id"
      :download-failed="downloadFailed"
      @download="download(previewing)"
      @close="previewing = null"
    />
    <ConfirmActionDialog
      :open="!!removing"
      :title="t('finance.receipts.removeTitle')"
      :description="t('finance.receipts.removeDescription', { name: removing?.name ?? '' })"
      :confirm-label="t('finance.receipts.removeConfirm')"
      :pending="removal.isPending.value"
      destructive
      @cancel="removing = null"
      @confirm="confirmRemove"
    >
      <Alert v-if="removeErrorKey" variant="destructive" role="alert">
        <AlertDescription>{{ t(removeErrorKey) }}</AlertDescription>
      </Alert>
    </ConfirmActionDialog>
  </section>
</template>
