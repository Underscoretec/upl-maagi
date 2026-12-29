<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useAuthStore } from '@/features/auth/store'
import { listProperties, listPropertyUnits } from '@/features/properties/api'
import { financeKeys } from '../api'
import { useExpenseNames } from '../composables/useExpenseNames'
import { useServerSearch } from '@/composables/useServerSearch'
import { isOwnerShare } from '../types'
import SearchPicker from '@/components/SearchPicker.vue'

/**
 * The property and unit an expense is about, both optional. For an owner's
 * expense only that owner's properties; for the agency's, any property.
 */
const { t } = useI18n()
const auth = useAuthStore()

const bearer = useFieldValue<string>('bearer_type')
const ownerId = useFieldValue<string>('owner_id')
const propertyId = useFieldValue<string>('property_id')
const setProperty = useSetFieldValue<string>('property_id')
const setUnit = useSetFieldValue<string>('unit_id')

const share = computed(() => isOwnerShare(bearer.value ?? 'owner'))
const scope = computed(() => (share.value ? (ownerId.value ?? '') : ''))
const shown = computed(() => auth.can('properties:read') && (!share.value || !!ownerId.value))

const { term, open, query, items } = useServerSearch(
  (search) => financeKeys.propertyOptions(scope.value, search),
  async (search, signal) =>
    (await listProperties({ page: 1, ownerId: scope.value || undefined, search }, signal)).items,
)
const options = computed(() => items.value.map((p) => ({ id: p.id, label: p.title })))

const names = useExpenseNames()
const selected = computed(() => names[propertyId.value ?? ''] ?? '')

function choose(id: string) {
  const title = items.value.find((p) => p.id === id)?.title
  if (title) names[id] = title
  setUnit('', false)
  setProperty(id)
}

const units = useQuery({
  queryKey: computed(() => financeKeys.units(propertyId.value ?? '')),
  queryFn: ({ signal }) => listPropertyUnits(propertyId.value!, signal),
  enabled: computed(() => shown.value && !!propertyId.value),
})
</script>

<template>
  <template v-if="shown">
    <FormField name="property_id">
      <FormItem class="@lg:col-span-2">
        <FormLabel>{{ t('finance.create.fields.property') }}</FormLabel>
        <FormControl>
          <SearchPicker
            v-model:term="term"
            v-model:open="open"
            :selected="selected"
            :label="t('finance.create.fields.property')"
            :placeholder="t('finance.create.picker.propertyPlaceholder')"
            :options="options"
            :loading="query.isPending.value"
            :failed="query.isError.value"
            data-testid="expense-property"
            @choose="choose"
            @clear="choose('')"
            @retry="query.refetch()"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <p v-if="propertyId && units.isError.value" class="text-table text-destructive" role="alert">
      {{ t('finance.create.unitsError') }}
    </p>
    <!-- A property without units has nothing to choose. -->
    <FormField
      v-else-if="propertyId && units.data.value?.length"
      v-slot="{ value, handleChange }"
      name="unit_id"
    >
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.unit') }}</FormLabel>
        <Select
          :model-value="value || 'none'"
          @update:model-value="handleChange($event === 'none' ? '' : $event)"
        >
          <FormControl>
            <SelectTrigger class="w-full" data-testid="expense-unit">
              <SelectValue />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem value="none">{{ t('finance.create.noUnit') }}</SelectItem>
            <SelectItem v-for="unit in units.data.value" :key="unit.id" :value="unit.id">
              {{ unit.unit_number }}
            </SelectItem>
          </SelectContent>
        </Select>
        <FormMessage />
      </FormItem>
    </FormField>
  </template>
</template>
