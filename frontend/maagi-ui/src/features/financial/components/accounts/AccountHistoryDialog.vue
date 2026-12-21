<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-[60] flex items-center justify-center bg-black/40 p-4"
      role="dialog"
      aria-modal="true"
      :aria-label="title || t('paymentAccounts.history.dialogTitle')"
      data-testid="account-history-dialog"
      @click.self="close"
      @keydown.esc="close"
    >
      <div class="max-h-full w-full max-w-md overflow-y-auto rounded-lg bg-white shadow-xl">
        <div class="flex items-center justify-between border-b border-gray-100 px-4 py-3">
          <h3 class="text-base font-semibold text-gray-900">{{ title || t('paymentAccounts.history.dialogTitle') }}</h3>
          <button type="button" class="rounded-md p-1 text-gray-500 hover:bg-gray-100" :aria-label="t('common.close')" data-testid="account-history-close" @click="close">
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
        <div class="p-4">
          <AccountHistoryList :account-id="accountId" />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
/** An account's history in a dialog, for screens that show the account without managing it. */
import { useI18n } from 'vue-i18n'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import AccountHistoryList from './AccountHistoryList.vue'

defineProps<{ modelValue: boolean; accountId: string; title?: string }>()
const emit = defineEmits<{ 'update:modelValue': [boolean] }>()
const { t } = useI18n()

function close(): void {
  emit('update:modelValue', false)
}
</script>
