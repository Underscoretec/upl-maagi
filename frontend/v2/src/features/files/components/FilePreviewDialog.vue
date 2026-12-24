<script setup lang="ts">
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
import { fileName, type ApiFile } from '../api'
import { useFilePreview } from '../composables/useFilePreview'

/** Shows one document on screen. Mounted only while open. */
const props = defineProps<{ file: ApiFile; downloading: boolean; downloadFailed: boolean }>()
const emit = defineEmits<{ download: []; close: [] }>()

const { t } = useI18n()
const { status, kind, url, retry, fail } = useFilePreview(() => props.file)
</script>

<template>
  <Dialog :open="true" @update:open="emit('close')">
    <DialogContent class="sm:max-w-3xl" data-testid="file-preview">
      <DialogHeader class="min-w-0 pr-8">
        <DialogTitle class="truncate">{{ fileName(file) }}</DialogTitle>
        <DialogDescription>{{ t('files.previewDialog.description') }}</DialogDescription>
      </DialogHeader>

      <div class="grid h-[65vh] min-w-0 place-items-center overflow-hidden rounded-lg border">
        <div v-if="status === 'loading'" class="flex items-center gap-2 text-muted-foreground">
          <Spinner />
          {{ t('files.previewDialog.loading') }}
        </div>
        <template v-else-if="status === 'ready' && url">
          <iframe v-if="kind === 'pdf'" :src="url" :title="fileName(file)" class="size-full" />
          <img
            v-else
            :src="url"
            :alt="fileName(file)"
            class="max-h-[65vh] max-w-full object-contain"
            @error="fail"
          />
        </template>
        <Alert v-else role="alert" class="m-4 w-auto">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center gap-3">
            {{ t(`files.previewDialog.${status}`) }}
            <Button v-if="status === 'error'" variant="outline" size="sm" @click="retry">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
      </div>

      <p v-if="downloadFailed" class="text-sm text-destructive" role="alert">
        {{ t('files.downloadError') }}
      </p>
      <DialogFooter v-if="status !== 'gone' && status !== 'forbidden'">
        <Button :disabled="downloading" @click="emit('download')">
          <Spinner v-if="downloading" />
          <Download v-else />
          {{ t('files.previewDialog.download') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
