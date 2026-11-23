<template>
  <section data-testid="unit-commission-rates" class="bg-white border border-gray-200 rounded-2xl shadow-sm">
    <div class="px-4 py-5 sm:p-6 space-y-4">
      <div>
        <h3 class="text-lg font-medium text-gray-900">{{ t('commissions.units.title') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('commissions.units.subtitle') }}</p>
      </div>

      <div v-if="loading" class="text-sm text-gray-500">{{ t('commissions.loading') }}</div>
      <p v-else-if="rows.length === 0" data-testid="unit-rates-empty" class="text-sm text-gray-500">
        {{ t('commissions.units.empty') }}
      </p>
      <ul v-else class="divide-y divide-gray-200 border border-gray-200 rounded-lg">
        <li
          v-for="row in rows"
          :key="row.unit.id"
          :data-testid="`unit-rate-row-${row.unit.id}`"
          class="px-3 py-2 flex items-center justify-between gap-3"
        >
          <div class="min-w-0">
            <p class="text-sm font-medium text-gray-900">
              {{ t('commissions.units.unitLabel', { unit: row.unit.unitNumber }) }}
              <span class="ml-2">{{ formatRuleValue(row.rule) }}</span>
            </p>
            <p class="text-xs text-gray-500">
              {{ row.rule.effectiveFrom
                ? t('commissions.card.period.since', { from: formatCalendarDate(row.rule.effectiveFrom) })
                : t('commissions.card.period.all') }}
            </p>
          </div>
          <button
            type="button"
            :data-testid="`unit-rate-edit-${row.unit.id}`"
            class="text-xs text-primary-600 hover:text-primary-800 px-2 py-1 shrink-0"
            @click="selectedUnitId = row.unit.id"
          >
            {{ canEdit ? t('commissions.units.manage') : t('commissions.units.view') }}
          </button>
        </li>
      </ul>

      <div v-if="canEdit" class="flex flex-wrap items-center gap-2">
        <label class="sr-only" for="unit-rate-picker">{{ t('commissions.units.pickUnit') }}</label>
        <select
          id="unit-rate-picker"
          v-model="pickerValue"
          data-testid="unit-rate-picker"
          class="rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
        >
          <option value="" disabled>{{ t('commissions.units.pickUnit') }}</option>
          <option v-for="u in units" :key="u.id" :value="u.id">
            {{ t('commissions.units.unitLabel', { unit: u.unitNumber }) }}
          </option>
        </select>
        <button
          type="button"
          data-testid="unit-rate-set"
          :disabled="!pickerValue"
          class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
          @click="selectedUnitId = pickerValue"
        >
          {{ t('commissions.units.setButton') }}
        </button>
      </div>

      <!-- Editor for the chosen unit: effective rate, history, set / change / remove -->
      <CommissionRateCard
        v-if="selectedUnit"
        :key="selectedUnit.id"
        scope="unit"
        :scope-id="selectedUnit.id"
        :unit-label="selectedUnit.unitNumber"
        :title="t('commissions.units.unitLabel', { unit: selectedUnit.unitNumber })"
        :chain="{ unitId: selectedUnit.id, propertyId, engagementId }"
        @changed="load"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { commissionRuleApi, type CommissionRule } from '@/services/commissionRuleApi'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { formatCalendarDate } from '@/utils/date'
import { formatRuleValue, isRuleInEffect } from '../commissionDisplay'
import CommissionRateCard from './CommissionRateCard.vue'

interface UnitRef {
  id: string
  unitNumber: string
}

const props = defineProps<{
  propertyId: string
  units: UnitRef[]
  engagementId?: string
}>()

const { t } = useI18n()
const { hasPermission } = useRolePermissions()
const canEdit = computed(
  () => hasPermission('leases', 'write') || hasPermission('commissions', 'write'),
)

const unitRules = ref<CommissionRule[]>([])
const loading = ref(false)
const selectedUnitId = ref('')
const pickerValue = ref('')

const unitById = computed(() => new Map(props.units.map((u) => [u.id, u])))
const selectedUnit = computed(() => unitById.value.get(selectedUnitId.value) ?? null)

/** One row per unit of this property that has a unit-level rule (current rate shown). */
const rows = computed(() => {
  const out: { unit: UnitRef; rule: CommissionRule }[] = []
  const seen = new Set<string>()
  for (const rule of unitRules.value) {
    const unit = rule.scopeId ? unitById.value.get(rule.scopeId) : undefined
    if (!unit || seen.has(unit.id)) continue
    // unitRules are newest first: the first in-effect rule is the current one; fall back to the newest.
    const current = unitRules.value.find((r) => r.scopeId === unit.id && isRuleInEffect(r)) ?? rule
    seen.add(unit.id)
    out.push({ unit, rule: current })
  }
  return out
})

async function load() {
  loading.value = true
  try {
    const list = (await commissionRuleApi.list({ scope: 'unit', kind: 'management', includeExpired: true })) ?? []
    unitRules.value = [...list].sort((a, b) =>
      (b.effectiveFrom ?? '').localeCompare(a.effectiveFrom ?? ''),
    )
  } catch {
    unitRules.value = []
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.propertyId, load)
</script>
