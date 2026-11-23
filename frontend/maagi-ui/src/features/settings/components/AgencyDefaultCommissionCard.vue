<template>
  <section
    data-testid="agency-default-commission"
    class="bg-white border border-gray-200 rounded-2xl shadow-sm"
  >
    <div class="px-4 py-5 sm:p-6 space-y-4">
      <div>
        <h3 class="text-lg font-medium text-gray-900">{{ t('commissions.agency.title') }}</h3>
        <p class="mt-1 text-sm text-gray-500 max-w-2xl">{{ t('commissions.agency.subtitle') }}</p>
      </div>

      <div v-if="loading" class="text-sm text-gray-500">{{ t('commissions.loading') }}</div>

      <template v-else>
        <div class="rounded-lg bg-gray-50 border border-gray-200 px-4 py-3">
          <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
            {{ t('commissions.agency.current') }}
          </p>
          <p
            v-if="current"
            data-testid="agency-default-current"
            class="mt-1 text-2xl font-semibold text-gray-900"
          >
            {{ formatRuleValue(current) }}
          </p>
          <p v-else data-testid="agency-default-none" class="mt-1 text-sm text-gray-700">
            {{ t('commissions.agency.none') }}
          </p>
        </div>

        <div v-if="rules.length">
          <h4 class="text-sm font-medium text-gray-700 mb-2">{{ t('commissions.agency.history') }}</h4>
          <ul class="divide-y divide-gray-200 border border-gray-200 rounded-lg">
            <li
              v-for="rule in rules"
              :key="rule.id"
              :data-testid="`commission-row-${rule.id}`"
              class="px-3 py-2"
            >
              <p class="text-sm font-medium text-gray-900 flex items-center gap-2 flex-wrap">
                <span>{{ formatRuleValue(rule) }}</span>
                <span
                  v-if="isRuleInEffect(rule)"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800"
                >
                  {{ t('commissions.card.inEffect') }}
                </span>
              </p>
              <p class="text-xs text-gray-500" data-testid="commission-row-period">
                {{ periodLabel(rule) }}
              </p>
            </li>
          </ul>
        </div>

        <div
          v-if="error && !showForm"
          role="alert"
          data-testid="commission-list-error"
          class="rounded-md bg-red-50 p-3 text-sm text-red-700"
        >
          {{ error }}
        </div>

        <button
          v-if="!showForm"
          type="button"
          data-testid="agency-default-change"
          class="inline-flex items-center px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
          @click="openForm"
        >
          {{ t('commissions.agency.changeButton') }}
        </button>
        <CommissionRateForm
          v-else
          :key="formKey"
          :allow-all-periods="rules.length === 0"
          :submit-label="t('commissions.form.save')"
          :saving="saving"
          :error="error"
          cancellable
          @submit="onSubmit"
          @cancel="showForm = false"
        />

        <p class="text-xs text-gray-500">{{ t('commissions.agency.helper') }}</p>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CommissionRule, CommissionRuleInput } from '@/services/commissionRuleApi'
import { formatCalendarDate } from '@/utils/date'
import { formatRuleValue, isRuleInEffect } from '@/features/commissions/commissionDisplay'
import { useCommissionRules } from '@/features/commissions/composables/useCommissionRules'
import CommissionRateForm from '@/features/commissions/components/CommissionRateForm.vue'

const { t } = useI18n()
// The Configuration page is limited to agency administration (route guard), and the
// API enforces the same roles, so this card needs no role check of its own.

const { rules, loading, saving, error, load, save } = useCommissionRules(() => ({
  scope: 'tenant',
}))

const showForm = ref(false)
const formKey = ref(0)

const current = computed<CommissionRule | null>(() => rules.value.find((r) => isRuleInEffect(r)) ?? null)

function periodLabel(rule: CommissionRule): string {
  const from = rule.effectiveFrom ? formatCalendarDate(rule.effectiveFrom) : ''
  const to = rule.effectiveTo ? formatCalendarDate(rule.effectiveTo) : ''
  if (from && to) return t('commissions.card.period.range', { from, to })
  if (from) return t('commissions.card.period.since', { from })
  if (to) return t('commissions.card.period.until', { to })
  return t('commissions.card.period.all')
}

function openForm() {
  formKey.value++
  error.value = ''
  showForm.value = true
}

async function onSubmit(input: CommissionRuleInput) {
  if (await save(input)) showForm.value = false
}

onMounted(load)
</script>
