<template>
  <DsDrawer :model-value="open" :title="t('ownerDirectory.filters.title')" :close-label="t('common.close')" @close="emit('close')">
    <template #headerExtra><p class="mt-1 text-small text-secondary-500">{{ subtitle }}</p></template>
    <div data-testid="owner-filters-drawer">
    <div class="space-y-5" data-testid="owner-filters-form">
      <fieldset>
        <legend class="mb-2 text-sm font-semibold text-gray-900">{{ t('ownerDirectory.filters.category') }}</legend>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="c in categories"
            :key="c.value"
            type="button"
            class="min-h-[44px] rounded-lg border px-3 text-sm font-medium focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
            :class="draft.categories.includes(c.value) ? 'border-primary-300 bg-surface-selected text-primary-700' : 'border-line bg-white text-secondary-700 hover:bg-secondary-50'"
            :aria-pressed="draft.categories.includes(c.value)"
            :data-testid="`filter-category-${c.value}`"
            @click="toggleCategory(c.value)"
          >
            {{ c.label }}
          </button>
        </div>
      </fieldset>

      <div>
        <label id="flt-contact" class="mb-2 block text-sm font-semibold text-gray-900">{{ t('ownerDirectory.filters.contact') }}</label>
        <SelectMenu v-model="draft.contact" :options="contactOptions" aria-labelledby="flt-contact" data-testid="filter-contact" />
        <input
          v-if="draft.contact === 'person'"
          v-model="draft.contactName"
          type="text"
          class="input mt-2 min-h-[44px]"
          :aria-label="t('ownerDirectory.filters.contactName')"
          :placeholder="t('ownerDirectory.filters.contactName')"
          data-testid="filter-contact-name"
        />
      </div>

      <div v-for="g in selectGroups" :key="g.key">
        <label :id="`flt-${g.key}`" class="mb-2 block text-sm font-semibold text-gray-900">{{ g.label }}</label>
        <SelectMenu v-model="draft[g.key]" :options="g.options" :aria-labelledby="`flt-${g.key}`" :data-testid="`filter-${g.key}`" />
        <p v-if="g.key === 'documents'" class="mt-1 text-xs text-gray-500">{{ t('ownerDirectory.filters.documentsNote') }}</p>
      </div>
    </div>

    </div>
    <template #footer>
      <DsButton variant="secondary" class="flex-1" data-testid="filters-reset" @click="reset">{{ t('ownerDirectory.filters.reset') }}</DsButton>
      <DsButton class="flex-1" data-testid="filters-apply" @click="apply">{{ t('ownerDirectory.filters.apply') }}</DsButton>
    </template>
  </DsDrawer>
</template>

<script setup lang="ts">
/**
 * Filters drawer. Works on a draft: Reset clears the draft, Apply commits it (page 1), Escape or the
 * close button throw it away.
 */
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import { countFilterGroups, emptyFilters, sameFilters, type OwnerFilters } from '../../utils/ownerDirectory'
import { DsButton, DsDrawer } from '@/shared/components/ds'

const props = defineProps<{ open: boolean; filters: OwnerFilters; categories: PartyCategoryOption[] }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'apply', filters: OwnerFilters): void }>()

const { t } = useI18n()
const draft = reactive<OwnerFilters>(emptyFilters())

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) Object.assign(draft, { ...props.filters, categories: [...props.filters.categories] })
  },
  { immediate: true },
)

const pending = computed(() => !sameFilters(draft, props.filters))
const subtitle = computed(() => {
  const n = countFilterGroups(draft)
  const criteria = t('ownerDirectory.filters.criteria', { count: n }, n)
  return pending.value ? `${criteria} · ${t('ownerDirectory.filters.pending')}` : criteria
})

const opt = (value: string, key: string): SelectMenuOption => ({ value, label: t(`ownerDirectory.filters.options.${key}`) })

const contactOptions = computed<SelectMenuOption[]>(() => [
  opt('', 'contactAll'), opt('assigned', 'contactAssigned'), opt('missing', 'contactMissing'), opt('person', 'contactPerson'),
])

const selectGroups = computed(() => [
  { key: 'properties' as const, label: t('ownerDirectory.filters.properties'), options: [opt('', 'propertiesAny'), opt('with', 'propertiesWith'), opt('without', 'propertiesWithout')] },
  { key: 'engagement' as const, label: t('ownerDirectory.filters.engagement'), options: [opt('', 'engagementAny'), opt('rental', 'engagementRental'), opt('tax', 'engagementTax'), opt('sales', 'engagementSales'), opt('none', 'engagementNone')] },
  { key: 'taxProfile' as const, label: t('ownerDirectory.filters.taxProfile'), options: [opt('', 'taxAny'), opt('complete', 'taxComplete'), opt('incomplete', 'taxIncomplete'), opt('missing', 'taxMissing')] },
  { key: 'payoutAccount' as const, label: t('ownerDirectory.filters.payoutAccount'), options: [opt('', 'payoutAny'), opt('configured', 'payoutConfigured'), opt('missing', 'payoutMissing')] },
  { key: 'documents' as const, label: t('ownerDirectory.filters.documents'), options: [opt('', 'documentsAny'), opt('complete', 'documentsComplete'), opt('incomplete', 'documentsIncomplete')] },
])

function toggleCategory(code: string) {
  const i = draft.categories.indexOf(code)
  if (i >= 0) draft.categories.splice(i, 1)
  else draft.categories.push(code)
}

function reset() {
  Object.assign(draft, emptyFilters())
}

function apply() {
  emit('apply', { ...draft, categories: [...draft.categories] })
}
</script>
