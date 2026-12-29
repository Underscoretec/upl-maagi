<template>
  <div class="space-y-6">
    <!-- Banner: preview-run notice -->
    <div class="flex items-start gap-3 rounded-lg border border-yellow-300 bg-yellow-50 px-4 py-3">
      <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 text-yellow-500 mt-0.5" aria-hidden="true" />
      <p class="text-sm font-medium text-yellow-800">
        {{ $t('import.wizard.preview.banner') }}
      </p>
    </div>

    <!-- Summary -->
    <section aria-labelledby="preview-summary-heading">
      <h4 id="preview-summary-heading" class="text-sm font-semibold text-gray-900 mb-3">
        {{ $t('import.wizard.preview.summary') }}
      </h4>
      <dl class="rounded-lg border border-gray-200 bg-gray-50 divide-y divide-gray-200">
        <div class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.totalRows') }}</dt>
          <dd class="text-sm font-medium text-gray-900">{{ preview.total_rows.toLocaleString() }}</dd>
        </div>
        <div class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.validRows') }}</dt>
          <dd class="text-sm font-medium text-green-700">{{ preview.valid_rows.toLocaleString() }}</dd>
        </div>
        <div class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.rejectedRows') }}</dt>
          <dd class="text-sm font-medium" :class="preview.rejected_rows > 0 ? 'text-red-700' : 'text-gray-900'">
            {{ preview.rejected_rows.toLocaleString() }}
          </dd>
        </div>
      </dl>
    </section>

    <!-- Would create -->
    <section aria-labelledby="preview-would-create-heading">
      <h4 id="preview-would-create-heading" class="text-sm font-semibold text-gray-900 mb-3">
        {{ $t('import.wizard.preview.wouldCreate') }}
      </h4>
      <dl class="rounded-lg border border-gray-200 bg-gray-50 divide-y divide-gray-200">
        <div
          v-for="(count, entityType) in preview.would_create"
          :key="entityType"
          class="flex justify-between px-4 py-2"
        >
          <dt class="text-sm text-gray-600">{{ entityLabel(String(entityType)) }}</dt>
          <dd class="text-sm font-medium text-gray-900">{{ count.toLocaleString() }}</dd>
        </div>
      </dl>
    </section>

    <!-- Would use existing (only when non-empty) -->
    <section
      v-if="hasWouldUseExisting"
      aria-labelledby="preview-would-use-existing-heading"
    >
      <h4 id="preview-would-use-existing-heading" class="text-sm font-semibold text-gray-900 mb-3">
        {{ $t('import.wizard.preview.wouldUseExisting') }}
      </h4>
      <dl class="rounded-lg border border-gray-200 bg-gray-50 divide-y divide-gray-200">
        <div
          v-for="(count, entityType) in preview.would_use_existing"
          :key="entityType"
          class="flex justify-between px-4 py-2"
        >
          <dt class="text-sm text-gray-600">{{ entityLabel(String(entityType)) }}</dt>
          <dd class="text-sm font-medium text-gray-900">{{ count.toLocaleString() }}</dd>
        </div>
      </dl>
    </section>

    <!-- Payment schedule (only when present) -->
    <section
      v-if="preview.payment_schedule"
      aria-labelledby="preview-payment-schedule-heading"
    >
      <h4 id="preview-payment-schedule-heading" class="text-sm font-semibold text-gray-900 mb-3">
        {{ $t('import.wizard.preview.paymentSchedule') }}
      </h4>
      <dl class="rounded-lg border border-gray-200 bg-gray-50 divide-y divide-gray-200">
        <div class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.totalPayments') }}</dt>
          <dd class="text-sm font-medium text-gray-900">
            {{ preview.payment_schedule.total_payments.toLocaleString() }}
          </dd>
        </div>
        <div class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.totalAmount') }}</dt>
          <dd class="text-sm font-medium text-gray-900">
            {{ formatMoney(preview.payment_schedule.total_amount) }}
          </dd>
        </div>
        <div v-if="preview.payment_schedule.earliest_due_date" class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.earliestDueDate') }}</dt>
          <dd class="text-sm font-medium text-gray-900">
            {{ preview.payment_schedule.earliest_due_date }}
          </dd>
        </div>
        <div v-if="preview.payment_schedule.latest_due_date" class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.latestDueDate') }}</dt>
          <dd class="text-sm font-medium text-gray-900">
            {{ preview.payment_schedule.latest_due_date }}
          </dd>
        </div>
        <div v-if="preview.payment_schedule.suppressed_leases > 0" class="flex justify-between px-4 py-2">
          <dt class="text-sm text-gray-600">{{ $t('import.wizard.preview.suppressedLeases') }}</dt>
          <dd class="text-sm font-medium text-gray-900">
            {{ preview.payment_schedule.suppressed_leases.toLocaleString() }}
          </dd>
        </div>
      </dl>
    </section>

    <!-- Rejection reasons (only when non-empty) -->
    <section
      v-if="hasRejectionReasons"
      aria-labelledby="preview-rejection-reasons-heading"
    >
      <h4 id="preview-rejection-reasons-heading" class="text-sm font-semibold text-gray-900 mb-3">
        {{ $t('import.wizard.preview.rejectionReasons') }}
      </h4>
      <ul class="rounded-lg border border-red-200 bg-red-50 divide-y divide-red-200">
        <li
          v-for="(count, reason) in preview.rejection_reasons"
          :key="reason"
          class="flex justify-between px-4 py-2"
        >
          <span class="text-sm text-red-800">{{ reason }}</span>
          <span class="text-sm font-medium text-red-900">x {{ count }}</span>
        </li>
      </ul>
    </section>

    <!-- Warnings (only when non-empty) -->
    <section
      v-if="hasWarnings"
      aria-labelledby="preview-warnings-heading"
    >
      <h4 id="preview-warnings-heading" class="text-sm font-semibold text-gray-900 mb-3">
        {{ $t('import.wizard.preview.warnings') }}
        <span class="ml-1 text-xs font-normal text-gray-500">({{ preview.warnings!.length }})</span>
      </h4>
      <ul class="rounded-lg border border-yellow-200 bg-yellow-50 divide-y divide-yellow-200">
        <li
          v-for="(warning, index) in preview.warnings"
          :key="index"
          class="px-4 py-2"
        >
          <span class="text-xs font-medium text-yellow-700 mr-2">{{ $t('import.wizard.preview.row', { row: warning.row }) }}</span>
          <span class="text-sm text-yellow-800" :data-testid="`preview-warning-${warning.type}`">{{ warningText(warning) }}</span>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { useI18n } from 'vue-i18n'
import type { ImportPreviewReport, ImportPreviewWarning } from '@/types/import'

const props = defineProps<{
  preview: ImportPreviewReport
}>()

const { t } = useI18n()

// Computed helpers for conditional section rendering
const hasWouldUseExisting = computed(() =>
  props.preview.would_use_existing &&
  Object.values(props.preview.would_use_existing).some(v => v > 0)
)

const hasRejectionReasons = computed(() =>
  props.preview.rejection_reasons &&
  Object.keys(props.preview.rejection_reasons).length > 0
)

const hasWarnings = computed(() =>
  props.preview.warnings && props.preview.warnings.length > 0
)

// Warning types with a translated sentence; others show the backend's text.
const TRANSLATED_WARNINGS = new Set([
  'warning_property_title_missing',
  'warning_owner_salutation_unknown',
  'warning_owner_salutation_ignored',
  'warning_owner_manager_salutation_unknown',
  'warning_owner_manager_salutation_ignored',
  'warning_renter_salutation_unknown',
  'warning_legal_form_unknown',
])

function warningText(w: ImportPreviewWarning): string {
  return TRANSLATED_WARNINGS.has(w.type) ? t(`import.wizard.preview.warningTypes.${w.type}`, w.params ?? {}) : w.message
}

/**
 * Map backend entity type keys (e.g. "owner", "property") to translated labels.
 * Falls back to the raw key if no mapping is found.
 */
function entityLabel(entityType: string): string {
  const labelMap: Record<string, string> = {
    owner: t('import.wizard.preview.owners'),
    property: t('import.wizard.preview.properties'),
    unit: t('import.wizard.preview.units'),
    renter: t('import.wizard.preview.renters'),
    lease: t('import.wizard.preview.leases')
  }
  return labelMap[entityType] ?? entityType
}

/**
 * Format a money object as "{amount} {currency}".
 * Amount is already in the currency's major unit (no ×100 conversion).
 */
function formatMoney(money: { amount: number; currency: string }): string {
  return `${money.amount.toLocaleString()} ${money.currency}`
}
</script>
