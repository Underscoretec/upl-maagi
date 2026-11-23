<template>
  <div class="flex flex-wrap gap-2" role="group" :aria-label="t('expenses.actions.ariaLabel')">
    <!-- Submit for approval (draft only) -->
    <button
      v-if="permissions.canSubmit.value"
      type="button"
      :disabled="busy"
      class="btn-secondary inline-flex items-center gap-1.5 text-sm"
      @click="emit('submit')"
    >
      <PaperAirplaneIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.submit') }}
    </button>

    <!-- Edit (draft only) -->
    <button
      v-if="permissions.canEdit.value"
      type="button"
      :disabled="busy"
      class="btn-secondary inline-flex items-center gap-1.5 text-sm"
      @click="emit('edit')"
    >
      <PencilSquareIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.edit') }}
    </button>

    <!-- Approve (pending_approval) -->
    <button
      v-if="permissions.canApprove.value"
      type="button"
      :disabled="busy"
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-green-600 text-white text-sm font-medium hover:bg-green-700 disabled:opacity-50 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-green-500"
      @click="emit('approve')"
    >
      <CheckCircleIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.approve') }}
    </button>

    <!-- Reject (pending_approval) -->
    <button
      v-if="permissions.canReject.value"
      type="button"
      :disabled="busy"
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-red-50 text-red-700 border border-red-300 text-sm font-medium hover:bg-red-100 disabled:opacity-50 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-red-400"
      @click="emit('reject')"
    >
      <XCircleIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.reject') }}
    </button>

    <!-- Mark Paid (approved) -->
    <button
      v-if="permissions.canMarkPaid.value"
      type="button"
      :disabled="busy"
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-blue-600 text-white text-sm font-medium hover:bg-blue-700 disabled:opacity-50 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
      @click="emit('markPaid')"
    >
      <CurrencyDollarIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.markPaid') }}
    </button>

    <!-- Void -->
    <button
      v-if="permissions.canVoid.value"
      type="button"
      :disabled="busy"
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-gray-100 text-gray-700 border border-gray-300 text-sm font-medium hover:bg-gray-200 disabled:opacity-50 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-gray-400"
      @click="emit('void')"
    >
      <NoSymbolIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.void') }}
    </button>

    <!-- Delete (draft only) -->
    <button
      v-if="permissions.canDelete.value"
      type="button"
      :disabled="busy"
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-red-600 text-sm font-medium hover:text-red-800 disabled:opacity-50 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-red-400"
      @click="emit('delete')"
    >
      <TrashIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('expenses.actions.delete') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { toRef, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PaperAirplaneIcon,
  PencilSquareIcon,
  CheckCircleIcon,
  XCircleIcon,
  CurrencyDollarIcon,
  NoSymbolIcon,
  TrashIcon,
} from '@heroicons/vue/24/outline'
import { useExpensePermissions } from '../composables/useExpensePermissions'
import type { Expense } from '../types/expense'

const props = defineProps<{
  expense: Expense
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'submit'): void
  (e: 'edit'): void
  (e: 'approve'): void
  (e: 'reject'): void
  (e: 'markPaid'): void
  (e: 'void'): void
  (e: 'delete'): void
}>()

const { t } = useI18n()

// toRef creates a REACTIVE ref that tracks the prop — when the parent re-fetches
// the expense after a status change (submit/approve/markPaid), the permissions
// recompute and the correct buttons appear. The previous plain-object approach
// ({ value: props.expense }) was NOT reactive and caused stale buttons.
const expenseRef = toRef(props, 'expense') as Ref<Expense | null>
const permissions = useExpensePermissions(expenseRef)
</script>
