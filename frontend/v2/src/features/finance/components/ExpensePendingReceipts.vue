<script setup lang="ts">
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ExpenseSection from './ExpenseSection.vue'
import { Button } from '@/components/ui/button'
import ReceiptDropzone from './ReceiptDropzone.vue'
import ReceiptItem from './ReceiptItem.vue'

/** Receipts picked in the new-expense form; they are uploaded once it is created. */
const files = defineModel<File[]>({ required: true })
const { t } = useI18n()
</script>

<template>
  <ExpenseSection
    :title="t('finance.receipts.title')"
    :description="t('finance.receipts.pendingHint')"
  >
    <ReceiptDropzone @files="files = [...files, ...$event]" />
    <ul v-if="files.length" class="grid gap-2">
      <ReceiptItem
        v-for="(file, index) in files"
        :key="`${index}-${file.name}`"
        :name="file.name"
        :size="file.size"
        :type="file.type"
      >
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          :aria-label="t('finance.receipts.remove', { name: file.name })"
          data-testid="receipt-pending-remove"
          @click="files = files.filter((_, i) => i !== index)"
        >
          <X />
        </Button>
      </ReceiptItem>
    </ul>
  </ExpenseSection>
</template>
