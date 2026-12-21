<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import PropertyUnitsTable from '../../components/PropertyUnitsTable.vue'
import type { ApiUnit } from '../../types'
import TabDataState from './TabDataState.vue'

/**
 * A multi-unit property's units (GET /properties/{id}/units, loaded by the
 * page), in the same table as on the list when a property is expanded.
 */
defineProps<{
  propertyId: string
  units?: ApiUnit[]
  pending: boolean
  error: boolean
  retrying: boolean
}>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
</script>

<template>
  <section
    class="grid gap-4"
    aria-labelledby="property-units-title"
    data-testid="property-units-tab"
  >
    <h2 id="property-units-title" class="text-base font-semibold">
      {{ t('properties.detail.units.title') }}
    </h2>

    <PropertyUnitsTable v-if="units && units.length > 0" :property-id="propertyId" :units="units" />
    <TabDataState
      v-else
      :state="error ? 'error' : pending ? 'pending' : 'empty'"
      empty-key="properties.detail.units.empty"
      error-key="properties.detail.units.error"
      :retrying="retrying"
      @retry="emit('retry')"
    />
  </section>
</template>
