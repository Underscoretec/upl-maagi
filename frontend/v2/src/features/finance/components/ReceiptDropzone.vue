<script setup lang="ts">
import { shallowRef, useTemplateRef } from 'vue'
import { CircleAlert, CloudUpload } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { checkReceipt, RECEIPT_ACCEPT, type ReceiptProblem } from '../receipts'

/** Drop or browse for receipts. Files of the wrong kind or size are named, not passed on. */
/** `compact`: a slim strip, once there are files already. */
defineProps<{ disabled?: boolean; compact?: boolean }>()
const emit = defineEmits<{ files: [files: File[]] }>()

const { t } = useI18n()
const root = useTemplateRef<HTMLElement>('root')
const over = shallowRef(false)
const refused = shallowRef<{ name: string; problem: ReceiptProblem }[]>([])

function take(list: FileList | null | undefined) {
  const files = Array.from(list ?? [])
  refused.value = files.flatMap((file) => {
    const problem = checkReceipt(file)
    return problem ? [{ name: file.name, problem }] : []
  })
  const good = files.filter((file) => !checkReceipt(file))
  if (good.length) emit('files', good)
}

function onDrop(event: DragEvent, disabled?: boolean) {
  over.value = false
  if (!disabled) take(event.dataTransfer?.files)
}

function onPick(event: Event) {
  const input = event.target as HTMLInputElement
  take(input.files)
  input.value = '' // the same file can be picked again
}
</script>

<template>
  <div ref="root" class="grid gap-2">
    <Button
      type="button"
      variant="outline"
      class="h-auto w-full flex-col gap-1.5 rounded-xl border-2 border-dashed px-4 whitespace-normal"
      :class="[compact ? 'py-4' : 'py-8', over && 'border-primary bg-primary/5']"
      :disabled="disabled"
      data-testid="receipt-dropzone"
      @click="root?.querySelector('input')?.click()"
      @dragover.prevent="over = !disabled"
      @dragleave="over = false"
      @drop.prevent="onDrop($event, disabled)"
    >
      <CloudUpload
        :class="compact ? 'size-5' : 'size-7'"
        class="text-muted-foreground"
        aria-hidden="true"
      />
      <span class="text-table font-medium">{{ t('finance.receipts.drop') }}</span>
      <span class="text-xs font-normal text-muted-foreground">{{
        t('finance.receipts.hint')
      }}</span>
    </Button>
    <!-- Hidden by the wrapper: the input's own width would stretch the page. -->
    <div class="sr-only">
      <Input
        type="file"
        multiple
        tabindex="-1"
        aria-hidden="true"
        :accept="RECEIPT_ACCEPT"
        data-testid="receipt-input"
        @change="onPick"
      />
    </div>
    <Alert v-if="refused.length" variant="destructive" role="alert" data-testid="receipt-refused">
      <CircleAlert />
      <AlertDescription>
        <p v-for="item in refused" :key="item.name" class="wrap-anywhere">
          {{ t(`finance.receipts.refused.${item.problem}`, { name: item.name }) }}
        </p>
      </AlertDescription>
    </Alert>
  </div>
</template>
