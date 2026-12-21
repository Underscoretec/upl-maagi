<template>
  <div
    v-if="recent"
    class="inline-flex flex-wrap items-center gap-x-2 gap-y-1 rounded-md bg-amber-50 px-2 py-1 text-xs text-amber-900 ring-1 ring-inset ring-amber-200"
    role="status"
    data-testid="account-number-changed"
  >
    <ExclamationTriangleIcon class="h-4 w-4 flex-none text-amber-500" aria-hidden="true" />
    <span>{{ t('paymentAccounts.numberChanged.message', { date: changedOn }) }}</span>
    <button
      type="button"
      class="font-medium text-amber-900 underline hover:no-underline"
      data-testid="account-number-changed-history"
      @click.stop="historyOpen = true"
    >
      {{ t('paymentAccounts.numberChanged.seeHistory') }}
    </button>
    <AccountHistoryDialog v-model="historyOpen" :account-id="accountId" :title="title" />
  </div>
</template>

<script setup lang="ts">
/**
 * "Account number changed on …": shown wherever money is about to go to an
 * account whose number changed recently. It never blocks the payment; it
 * points to the account's history so someone can check who changed it.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { formatTimestamp } from '@/utils/date'
import AccountHistoryDialog from './AccountHistoryDialog.vue'
import { numberChangedRecently } from './accountHistory'

const props = defineProps<{ accountId: string; numberChangedAt: string | null | undefined; title?: string }>()
const { t, locale } = useI18n()
const historyOpen = ref(false)

const recent = computed(() => numberChangedRecently(props.numberChangedAt))
const changedOn = computed(() =>
  formatTimestamp(props.numberChangedAt, { locale: locale.value, format: { hour: undefined, minute: undefined } }))
</script>
