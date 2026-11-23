<template>
  <section
    :data-testid="`commission-rate-card-${scope}`"
    class="bg-white border border-gray-200 rounded-2xl shadow-sm"
  >
    <div class="px-4 py-5 sm:p-6 space-y-4">
      <div>
        <h3 class="text-lg font-medium text-gray-900">
          {{ title || t(`commissions.card.title.${scope}`) }}
        </h3>
        <p class="mt-1 text-sm text-gray-500">{{ t(`commissions.card.subtitle.${scope}`) }}</p>
      </div>

      <!-- Rate that applies now + where it comes from -->
      <div
        data-testid="commission-effective"
        class="rounded-lg bg-gray-50 border border-gray-200 px-4 py-3"
      >
        <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
          {{ t('commissions.card.appliesNow') }}
        </p>
        <div v-if="effectiveLoading" class="mt-1 text-sm text-gray-500">
          {{ t('commissions.loading') }}
        </div>
        <template v-else-if="effective">
          <p class="mt-1 text-2xl font-semibold text-gray-900" data-testid="commission-effective-value">
            {{ formatRuleValue(effective) }}
          </p>
          <p class="text-sm text-gray-600" data-testid="commission-effective-source">
            {{ sourceLabel }}
          </p>
        </template>
        <template v-else>
          <p class="mt-1 text-base font-medium text-gray-900" data-testid="commission-effective-source">
            {{ t('commissions.card.source.none') }}
          </p>
          <p class="text-xs text-gray-500">{{ t('commissions.card.noneHint') }}</p>
        </template>
      </div>

      <!-- This target's own rates -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-2">
          {{ t(`commissions.card.ownRates.${scope}`) }}
        </h4>
        <div v-if="loading" class="text-sm text-gray-500">{{ t('commissions.loading') }}</div>
        <p v-else-if="rules.length === 0" data-testid="commission-own-empty" class="text-sm text-gray-500">
          {{ t(`commissions.card.noOwnRate.${scope}`) }}
        </p>
        <ul v-else class="divide-y divide-gray-200 border border-gray-200 rounded-lg">
          <li
            v-for="rule in rules"
            :key="rule.id"
            :data-testid="`commission-row-${rule.id}`"
            class="px-3 py-2 flex items-center justify-between gap-3"
          >
            <div class="min-w-0">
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
            </div>
            <div v-if="canEdit" class="shrink-0 text-right">
              <template v-if="confirmingId === rule.id">
                <span class="text-xs text-gray-700 mr-2">{{ t('commissions.card.confirmRemove') }}</span>
                <button
                  type="button"
                  :data-testid="`commission-remove-confirm-${rule.id}`"
                  class="text-xs font-medium text-red-600 hover:text-red-800 px-2 py-1"
                  @click="confirmRemove(rule.id)"
                >
                  {{ t('commissions.card.confirmYes') }}
                </button>
                <button
                  type="button"
                  :data-testid="`commission-remove-cancel-${rule.id}`"
                  class="text-xs text-gray-600 hover:text-gray-800 px-2 py-1"
                  @click="confirmingId = null"
                >
                  {{ t('commissions.form.cancel') }}
                </button>
              </template>
              <button
                v-else
                type="button"
                :data-testid="`commission-remove-${rule.id}`"
                class="text-xs text-red-600 hover:text-red-800 px-2 py-1"
                @click="confirmingId = rule.id"
              >
                {{ t('commissions.card.remove') }}
              </button>
            </div>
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

      <!-- Set / change -->
      <template v-if="canEdit">
        <button
          v-if="!showForm"
          type="button"
          data-testid="commission-set-button"
          class="inline-flex items-center px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
          @click="openForm"
        >
          {{ rules.length ? t(`commissions.card.change.${scope}`) : t(`commissions.card.set.${scope}`) }}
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
        <p v-if="showForm && rules.length" class="text-xs text-gray-500">
          {{ t('commissions.card.historyKept') }}
        </p>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  commissionRuleApi,
  type CommissionRule,
  type CommissionRuleInput,
  type EffectiveChain,
} from '@/services/commissionRuleApi'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { formatCalendarDate } from '@/utils/date'
import { formatRuleValue, isRuleInEffect } from '../commissionDisplay'
import { useCommissionRules } from '../composables/useCommissionRules'
import CommissionRateForm from './CommissionRateForm.vue'

type CardScope = 'lease' | 'unit' | 'property' | 'engagement'

const props = defineProps<{
  scope: CardScope
  scopeId: string
  /** Ids used to resolve the rate that applies (lease > unit > property > engagement > agency default). */
  chain?: Pick<EffectiveChain, 'leaseId' | 'unitId' | 'propertyId' | 'engagementId'>
  /** Optional heading override (e.g. a unit picker row). */
  title?: string
  /** Human label of the unit (e.g. "A-12"), used in "From unit A-12". */
  unitLabel?: string
}>()

const emit = defineEmits<{ (e: 'changed'): void }>()

const { t } = useI18n()
const { hasPermission } = useRolePermissions()

const canEdit = computed(
  () => hasPermission('leases', 'write') || hasPermission('commissions', 'write'),
)

const { rules, loading, saving, error, load, save, remove } = useCommissionRules(() => ({
  scope: props.scope,
  scopeId: props.scopeId,
}))

const effective = ref<CommissionRule | null>(null)
const effectiveLoading = ref(false)
const showForm = ref(false)
const formKey = ref(0)
const confirmingId = ref<string | null>(null)

const chainForPreview = computed<EffectiveChain>(() => {
  const c: EffectiveChain = { ...(props.chain ?? {}), kind: 'management' }
  // The card's own target is always part of the chain.
  const own = { lease: 'leaseId', unit: 'unitId', property: 'propertyId', engagement: 'engagementId' } as const
  c[own[props.scope]] = props.scopeId
  return c
})

async function loadEffective() {
  effectiveLoading.value = true
  try {
    effective.value = await commissionRuleApi.effective(chainForPreview.value)
  } catch {
    effective.value = null
  } finally {
    effectiveLoading.value = false
  }
}

const sourceLabel = computed(() => {
  const rule = effective.value
  if (!rule) return t('commissions.card.source.none')
  if (rule.scope === 'tenant') return t('commissions.card.source.agency')
  if (rule.scope === props.scope) return t(`commissions.card.source.own.${props.scope}`)
  if (rule.scope === 'unit' && props.unitLabel) {
    return t('commissions.card.source.unitNamed', { unit: props.unitLabel })
  }
  return t(`commissions.card.source.from.${rule.scope}`)
})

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
  if (await save(input)) {
    showForm.value = false
    await loadEffective()
    emit('changed')
  }
}

async function confirmRemove(id: string) {
  confirmingId.value = null
  if (await remove(id)) {
    await loadEffective()
    emit('changed')
  }
}

async function reload() {
  await Promise.all([load(), loadEffective()])
}

onMounted(reload)
watch(() => [props.scope, props.scopeId], () => {
  showForm.value = false
  void reload()
})
</script>
