<template>
  <div class="text-sm" data-testid="account-history">
    <p v-if="loading" class="py-3 text-gray-500">{{ t('paymentAccounts.history.loading') }}</p>
    <p v-else-if="failed" class="py-3 text-red-700" role="alert" data-testid="account-history-error">{{ t('paymentAccounts.history.loadFailed') }}</p>
    <p v-else-if="entries.length === 0" class="py-3 text-gray-500" data-testid="account-history-empty">{{ t('paymentAccounts.history.empty') }}</p>
    <ol v-else class="space-y-3">
      <li
        v-for="entry in entries"
        :key="entry.id"
        class="border-l-2 pl-3"
        :class="ACTION_BORDER[entry.action] ?? 'border-gray-300'"
        :data-testid="`account-history-entry-${entry.id}`"
      >
        <p class="font-medium text-gray-900" data-testid="account-history-action">{{ actionLabel(entry.action) }}</p>
        <p class="text-xs text-gray-500" data-testid="account-history-by">
          {{ t('paymentAccounts.history.by', { name: entry.changedByName || t('paymentAccounts.history.someone'), date: formatDateTime(entry.changedAt, locale) }) }}
        </p>
        <dl v-if="visibleChanges(entry).length" class="mt-1 grid grid-cols-[auto,1fr] gap-x-3 gap-y-0.5 text-xs">
          <template v-for="[field, change] in visibleChanges(entry)" :key="field">
            <dt class="text-gray-500">{{ fieldLabel(t, te, field) }}</dt>
            <dd class="break-words tabular-nums text-gray-800" :data-testid="`account-history-change-${field}`">
              <template v-if="entry.action === 'created' || change.from === null || change.from === undefined">{{ fieldValue(t, te, field, change.to) }}</template>
              <template v-else>
                <span class="text-gray-500 line-through decoration-gray-300">{{ fieldValue(t, te, field, change.from) }}</span>
                <span class="px-1 text-gray-400" aria-hidden="true">→</span>
                <span>{{ fieldValue(t, te, field, change.to) }}</span>
              </template>
            </dd>
          </template>
        </dl>
      </li>
    </ol>
  </div>
</template>

<script setup lang="ts">
/**
 * An account's history, newest first: who added, edited, verified or removed
 * it, who was shown its full number, and when; with each changed field's old
 * and new value. Numbers appear masked, as the server stores them.
 */
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { paymentDestinationApi, type AccountChange, type AccountChangeAction } from '@/services/paymentDestinationApi'
import { formatDateTime } from '@/utils/date'
import { fieldLabel, fieldValue, visibleChanges } from './accountHistory'

const props = defineProps<{ accountId: string }>()
const { t, te, locale } = useI18n()

const entries = ref<AccountChange[]>([])
const loading = ref(false)
const failed = ref(false)

const ACTION_BORDER: Partial<Record<AccountChangeAction, string>> = {
  created: 'border-emerald-400',
  updated: 'border-amber-400',
  verified: 'border-blue-400',
  removed: 'border-red-400',
  viewed: 'border-gray-300',
}

function actionLabel(action: string): string {
  const key = `paymentAccounts.history.actions.${action}`
  return te(key) ? t(key) : t('paymentAccounts.history.actions.updated')
}

async function load(): Promise<void> {
  if (!props.accountId) return
  loading.value = true
  failed.value = false
  try {
    const list = await paymentDestinationApi.history(props.accountId)
    entries.value = [...(list ?? [])].sort((a, b) => b.changedAt.localeCompare(a.changedAt))
  } catch {
    failed.value = true
    entries.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.accountId, () => { void load() })
onMounted(load)

defineExpose({ reload: load })
</script>
