<template>
  <div class="field-mapper">
    <!-- Header Section -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('import.fieldMapper.title') }}
          </h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ t('import.fieldMapper.subtitle') }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <span
            v-if="autoMappedCount > 0"
            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800"
          >
            {{ autoMappedCount }} {{ t('import.fieldMapper.autoDetected') }}
          </span>
          <span
            v-if="unmappedRequiredCount > 0"
            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800"
          >
            {{ unmappedRequiredCount }} {{ t('import.fieldMapper.required') }}
          </span>
        </div>
      </div>
    </div>

    <!-- File Info -->
    <div class="mb-4 p-3 bg-gray-50 rounded-lg">
      <div class="flex items-center gap-2 text-sm text-gray-600">
        <svg class="h-5 w-5 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
          <path
            fill-rule="evenodd"
            d="M4 4a2 2 0 012-2h4.586A2 2 0 0112 2.586L15.414 6A2 2 0 0116 7.414V16a2 2 0 01-2 2H6a2 2 0 01-2-2V4z"
            clip-rule="evenodd"
          />
        </svg>
        <span>{{ sourceHeaders.length }} {{ t('import.fieldMapper.columnsDetected') }}</span>
        <span class="text-gray-400">|</span>
        <span>{{ sampleRows.length }} {{ t('import.fieldMapper.previewRows') }}</span>
      </div>
    </div>

    <!-- Mapping Table -->
    <div class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('import.fieldMapper.sourceColumn') }}
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('import.fieldMapper.targetField') }}
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('import.fieldMapper.preview') }}
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr
            v-for="header in sourceHeaders"
            :key="header"
            :class="{ 'bg-yellow-50': isRequiredUnmapped(header) }"
          >
            <!-- Source Column -->
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="flex items-center">
                <span class="text-sm font-medium text-gray-900">{{ header }}</span>
                <span
                  v-if="getMappingConfidence(header) === 'high'"
                  class="ml-2 inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-green-100 text-green-700"
                >
                  <svg class="h-3 w-3 mr-0.5" fill="currentColor" viewBox="0 0 20 20">
                    <path
                      fill-rule="evenodd"
                      d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
                      clip-rule="evenodd"
                    />
                  </svg>
                  {{ t('import.fieldMapper.autoDetected') }}
                </span>
              </div>
            </td>

            <!-- Target Field Dropdown -->
            <td class="px-4 py-3 whitespace-nowrap">
              <select
                v-model="mapping[header]"
                @change="emitMappingChange"
                class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
                :class="{
                  'border-red-300 ring-1 ring-red-500': isRequiredUnmapped(header)
                }"
              >
                <option value="">{{ t('import.fieldMapper.skip') }}</option>
                <optgroup
                  v-for="group in fieldGroups"
                  :key="group.label"
                  :label="group.label"
                >
                  <option
                    v-for="field in group.fields"
                    :key="field.name"
                    :value="field.name"
                    :disabled="isFieldUsed(field.name) && mapping[header] !== field.name"
                  >
                    {{ field.label }}
                    {{ field.required ? '*' : '' }}
                    {{
                      isFieldUsed(field.name) && mapping[header] !== field.name
                        ? '(' + t('import.fieldMapper.alreadyMapped') + ')'
                        : ''
                    }}
                  </option>
                </optgroup>
              </select>
            </td>

            <!-- Preview Values -->
            <td class="px-4 py-3 max-w-[200px]">
              <div class="flex flex-col gap-1 overflow-hidden">
                <span
                  v-for="(row, idx) in sampleRows.slice(0, 3)"
                  :key="idx"
                  class="text-sm text-gray-600 block truncate"
                  :title="row[header] || ''"
                >
                  {{ row[header] || '—' }}
                </span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Tax Options Section (only for tax imports) -->
    <div v-if="showTaxOptions" class="mt-6 border-t pt-6">
      <h4 class="text-sm font-medium text-gray-900 mb-4">
        {{ t('import.taxOptions.title') }}
      </h4>

      <div class="space-y-4">
        <!-- Default Tax Year -->
        <div>
          <label for="taxYear" class="block text-sm font-medium text-gray-700">
            {{ t('import.taxOptions.taxYear') }}
          </label>
          <select
            id="taxYear"
            v-model.number="taxOptions.defaultTaxYear"
            @change="emitOptionsChange"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
          >
            <option v-for="year in availableTaxYears" :key="year" :value="year">
              {{ year }}
            </option>
          </select>
          <p class="mt-1 text-xs text-gray-500">
            {{ t('import.taxOptions.taxYearHelp') }}
          </p>
        </div>

        <!-- Default Jurisdiction -->
        <div>
          <label for="jurisdiction" class="block text-sm font-medium text-gray-700">
            {{ t('import.taxOptions.jurisdiction') }}
          </label>
          <select
            id="jurisdiction"
            v-model="taxOptions.defaultJurisdiction"
            @change="emitOptionsChange"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
          >
            <option value="">{{ t('import.taxOptions.selectJurisdiction') }}</option>
            <option v-for="j in jurisdictions" :key="j.code" :value="j.code">
              {{ j.name }} ({{ j.code }})
            </option>
          </select>
          <p class="mt-1 text-xs text-gray-500">
            {{ t('import.taxOptions.jurisdictionHelp') }}
          </p>
        </div>

        <!-- Update Existing Option -->
        <div class="flex items-start">
          <div class="flex items-center h-5">
            <input
              id="updateExisting"
              v-model="taxOptions.updateExisting"
              @change="emitOptionsChange"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
          </div>
          <div class="ml-3 text-sm">
            <label for="updateExisting" class="font-medium text-gray-700">
              {{ t('import.taxOptions.updateExisting') }}
            </label>
            <p class="text-gray-500">
              {{ t('import.taxOptions.updateExistingHelp') }}
            </p>
          </div>
        </div>

        <!-- Skip Not Found Option -->
        <div class="flex items-start">
          <div class="flex items-center h-5">
            <input
              id="skipNotFound"
              v-model="taxOptions.skipNotFound"
              @change="emitOptionsChange"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
          </div>
          <div class="ml-3 text-sm">
            <label for="skipNotFound" class="font-medium text-gray-700">
              {{ t('import.taxOptions.skipNotFound') }}
            </label>
            <p class="text-gray-500">
              {{ t('import.taxOptions.skipNotFoundHelp') }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Validation Messages -->
    <div v-if="validationResult && !validationResult.valid" class="mt-4">
      <div class="rounded-md bg-red-50 p-4">
        <div class="flex">
          <div class="flex-shrink-0">
            <svg
              class="h-5 w-5 text-red-400"
              viewBox="0 0 20 20"
              fill="currentColor"
            >
              <path
                fill-rule="evenodd"
                d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z"
                clip-rule="evenodd"
              />
            </svg>
          </div>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">
              {{ t('import.fieldMapper.missingRequired') }}
            </h3>
            <div class="mt-2 text-sm text-red-700">
              <ul class="list-disc pl-5 space-y-1">
                <li v-for="field in validationResult.missingFields" :key="field">
                  {{ field }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  suggestMapping,
  getAvailableFields,
  validateRequiredMappings,
  type FieldDefinition,
  type FieldMapping
} from '@/utils/fieldMapping'
import { TAX_JURISDICTIONS } from '@/types/propertyTaxAccount'

const { t } = useI18n()

interface Props {
  sourceHeaders: string[]
  sampleRows: Record<string, string>[]
  entityType: string
  initialMapping?: Record<string, string>
}

const props = withDefaults(defineProps<Props>(), {
  initialMapping: () => ({})
})

const emit = defineEmits<{
  'update:mapping': [mapping: Record<string, string>]
  'update:options': [options: TaxImportOptions]
  'validation-change': [valid: boolean]
}>()

interface TaxImportOptions {
  defaultJurisdiction: string
  defaultTaxYear: number | null
  updateExisting: boolean
  skipNotFound: boolean
}

// State
const mapping = ref<Record<string, string>>({})
const suggestedMappings = ref<FieldMapping[]>([])
const taxOptions = ref<TaxImportOptions>({
  defaultJurisdiction: '',
  defaultTaxYear: new Date().getFullYear(),
  updateExisting: false,
  skipNotFound: true
})

// Available tax years (current year and 10 years back)
const availableTaxYears = computed(() => {
  const currentYear = new Date().getFullYear()
  const years: number[] = []
  for (let i = currentYear; i >= currentYear - 10; i--) {
    years.push(i)
  }
  return years
})

// Computed
const availableFields = computed(() => getAvailableFields(props.entityType))

const fieldGroups = computed(() => {
  const fields = availableFields.value
  const groups: { label: string; fields: FieldDefinition[] }[] = []

  // Group fields by category
  const identification = fields.filter((f) =>
    ['owner_code', 'owner_name', 'property_code', 'property_ref'].includes(f.name)
  )
  const location = fields.filter((f) =>
    ['municipality', 'neighborhood'].includes(f.name)
  )
  const taxAccount = fields.filter((f) =>
    ['tax_account_number', 'tax_center', 'accounting_post'].includes(f.name)
  )
  const financial = fields.filter((f) =>
    [
      'previous_arrears',
      'penalties',
      'annual_tax',
      'total_due',
      'total_paid',
      'balance',
      'tax_year'
    ].includes(f.name)
  )
  const monthly = fields.filter((f) => f.name.startsWith('month_'))
  const additional = fields.filter((f) =>
    ['notes', 'action_items'].includes(f.name)
  )

  if (identification.length)
    groups.push({ label: t('import.fieldMapper.groups.identification'), fields: identification })
  if (location.length)
    groups.push({ label: t('import.fieldMapper.groups.location'), fields: location })
  if (taxAccount.length)
    groups.push({ label: t('import.fieldMapper.groups.taxAccount'), fields: taxAccount })
  if (financial.length)
    groups.push({ label: t('import.fieldMapper.groups.financial'), fields: financial })
  if (monthly.length)
    groups.push({ label: t('import.fieldMapper.groups.monthly'), fields: monthly })
  if (additional.length)
    groups.push({ label: t('import.fieldMapper.groups.additional'), fields: additional })

  return groups
})

const showTaxOptions = computed(() => props.entityType === 'tax_records')

const jurisdictions = computed(() => TAX_JURISDICTIONS)

const autoMappedCount = computed(() =>
  suggestedMappings.value.filter((m) => m.autoDetected && m.targetField).length
)

const unmappedRequiredCount = computed(() => {
  const required = availableFields.value.filter((f) => f.required)
  const mappedTargets = new Set(Object.values(mapping.value).filter(Boolean))
  return required.filter((f) => !mappedTargets.has(f.name)).length
})

const validationResult = computed(() =>
  validateRequiredMappings(mapping.value, props.entityType)
)

// Methods
const isFieldUsed = (fieldName: string): boolean => {
  return Object.values(mapping.value).includes(fieldName)
}

const isRequiredUnmapped = (header: string): boolean => {
  const targetField = mapping.value[header]
  if (!targetField) {
    // Check if this header could map to a required field
    const suggestion = suggestedMappings.value.find((s) => s.sourceHeader === header)
    if (suggestion?.targetField) {
      const field = availableFields.value.find((f) => f.name === suggestion.targetField)
      return field?.required || false
    }
  }
  return false
}

const getMappingConfidence = (header: string): string | null => {
  const suggestion = suggestedMappings.value.find((s) => s.sourceHeader === header)
  return suggestion?.autoDetected ? suggestion.confidence : null
}

const emitMappingChange = () => {
  emit('update:mapping', { ...mapping.value })
  emit('validation-change', validationResult.value.valid)
}

const emitOptionsChange = () => {
  emit('update:options', { ...taxOptions.value })
}

// Initialize mappings
const initializeMappings = () => {
  // Get auto-suggested mappings
  suggestedMappings.value = suggestMapping(props.sourceHeaders, props.entityType)

  // Build initial mapping from suggestions or props
  const initialMapping: Record<string, string> = {}

  props.sourceHeaders.forEach((header) => {
    if (props.initialMapping[header]) {
      initialMapping[header] = props.initialMapping[header]
    } else {
      const suggestion = suggestedMappings.value.find((s) => s.sourceHeader === header)
      initialMapping[header] = suggestion?.targetField || ''
    }
  })

  mapping.value = initialMapping
  emitMappingChange()
}

// Lifecycle
onMounted(() => {
  initializeMappings()
})

// Watch for header changes
watch(
  () => props.sourceHeaders,
  () => {
    initializeMappings()
  }
)
</script>

<style scoped>
.field-mapper select {
  min-width: 200px;
}

.field-mapper td {
  vertical-align: top;
}
</style>
