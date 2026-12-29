<!--
  TaxOpeningColumns — the columns of the tax opening position template (property tax redesign P0.4e), with what goes
  in each, shown next to the template download: one row per taxable asset of an owner and fiscal year.
-->
<template>
  <div class="rounded-lg border border-gray-200" data-testid="tax-opening-columns">
    <p class="border-b border-gray-200 px-4 py-2 text-sm text-gray-600">{{ t('import.taxOpening.help') }}</p>
    <div class="max-h-72 overflow-y-auto">
      <table class="min-w-full text-sm">
        <tbody class="divide-y divide-gray-100">
          <tr v-for="f in TAX_OPENING_FIELDS" :key="f.name" :data-testid="`tax-opening-column-${f.name}`">
            <td class="whitespace-nowrap px-4 py-1.5 font-mono text-xs text-gray-900">
              {{ f.name }}<span v-if="f.required" class="ml-1 text-red-600" :title="t('import.taxOpening.required')">*</span>
            </td>
            <td class="px-4 py-1.5 text-gray-600">{{ te(`import.taxOpening.columns.${f.name}`) ? t(`import.taxOpening.columns.${f.name}`) : f.description }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { TAX_OPENING_FIELDS } from '@/utils/fieldMapping'

const { t, te } = useI18n()
</script>
