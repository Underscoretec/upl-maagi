<template>
  <div>
    <label :for="id" class="block text-sm font-medium text-gray-700 mb-1">
      {{ t('expenses.category.label') }}
      <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
    </label>
    <select
      :id="id"
      :value="modelValue"
      class="block w-full rounded-md border border-gray-300 bg-white py-2 pl-3 pr-10 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
      @change="handleChange"
    >
      <option value="" disabled selected>{{ t('expenses.category.placeholder') }}</option>
      <optgroup
        v-for="group in categoryGroups"
        :key="group.label"
        :label="t(group.label)"
      >
        <option
          v-for="cat in group.categories"
          :key="cat"
          :value="cat"
        >
          {{ t(`expenses.category.${cat}`) }}
        </option>
      </optgroup>
    </select>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ExpenseCategory, ExpenseBearerType } from '../types/expense'

defineProps<{
  modelValue: ExpenseCategory | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: ExpenseCategory): void
  (e: 'update:defaultBearer', value: ExpenseBearerType): void
}>()

const { t } = useI18n()

const id = 'expense-category-picker'

const categoryGroups: Array<{
  label: string
  categories: ExpenseCategory[]
}> = [
  {
    label: 'expenses.categoryGroup.propertyOps',
    categories: [
      'maintenance',
      'repair',
      'cleaning',
      'gardening',
      'utilities',
      'insurance',
      'property_tax',
      'land_tax',
      'security',
      'hoa_fees',
    ],
  },
  {
    label: 'expenses.categoryGroup.agencyOps',
    categories: [
      'marketing',
      'professional_legal',
      'professional_accounting',
      'office_rent',
      'office_supplies',
      'software_subscription',
      'bank_fees',
      'travel',
    ],
  },
  {
    label: 'expenses.categoryGroup.renterAttributable',
    categories: ['damage', 'late_penalty', 'other'],
  },
]

/** Default bearer suggestion per category — proposal §9.3. */
const defaultBearerMap: Partial<Record<ExpenseCategory, ExpenseBearerType>> = {
  maintenance: 'owner',
  repair: 'owner',
  utilities: 'owner',
  insurance: 'owner',
  property_tax: 'owner',
  land_tax: 'owner',
  hoa_fees: 'owner',
  gardening: 'owner',
  cleaning: 'owner',
  security: 'owner',
  marketing: 'agency',
  professional_legal: 'agency',
  professional_accounting: 'agency',
  office_rent: 'agency',
  office_supplies: 'agency',
  software_subscription: 'agency',
  bank_fees: 'agency',
  travel: 'agency',
  damage: 'renter',
  late_penalty: 'renter',
}

function handleChange(event: Event) {
  const value = (event.target as HTMLSelectElement).value as ExpenseCategory
  emit('update:modelValue', value)
  const suggested = defaultBearerMap[value]
  if (suggested) {
    emit('update:defaultBearer', suggested)
  }
}
</script>
