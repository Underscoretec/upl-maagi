<script setup lang="ts">
import { computed } from 'vue'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { useAuthStore } from '@/features/auth/store'
import { listLeases } from '@/features/leases/api'
import type { ApiLeaseListItem } from '@/features/leases/types'
import { financeKeys } from '../api'
import { useExpenseNames } from '../composables/useExpenseNames'
import { useServerSearch } from '@/composables/useServerSearch'
import SearchPicker from '@/components/SearchPicker.vue'

/**
 * The lease a renter's expense is booked on. It names the renter (the bearer),
 * the property and the unit, so those are not asked again.
 */
const { t } = useI18n()
const auth = useAuthStore()
const canRead = computed(() => auth.can('leases:read'))

const leaseId = useFieldValue<string>('lease_id')
const setLease = useSetFieldValue<string>('lease_id')
const setRenter = useSetFieldValue<string>('renter_id')
const setProperty = useSetFieldValue<string>('property_id')
const setUnit = useSetFieldValue<string>('unit_id')

const { term, open, query, items } = useServerSearch(
  financeKeys.leaseOptions,
  async (search, signal) => (await listLeases({ page: 1, search }, signal)).items,
)

const describe = (lease: ApiLeaseListItem) =>
  [lease.property_name, lease.unit_number].filter(Boolean).join(' · ')
const name = (lease: ApiLeaseListItem) =>
  [lease.lease_number, lease.renter_name || t('finance.create.picker.noRenter')].join(' — ')

const options = computed(() =>
  items.value.map((lease) => ({
    id: lease.id,
    label: name(lease),
    hint: describe(lease),
    disabled: !lease.renter_id,
  })),
)

const names = useExpenseNames()
const selected = computed(() => names[leaseId.value ?? ''] ?? '')

function set(lease: ApiLeaseListItem | null) {
  if (lease) names[lease.id] = [name(lease), describe(lease)].filter(Boolean).join(' · ')
  setRenter(lease?.renter_id ?? '', false)
  setProperty(lease?.property_id ?? '', false)
  setUnit(lease?.unit_id ?? '', false)
  setLease(lease?.id ?? '')
}
</script>

<template>
  <FormField name="lease_id">
    <FormItem class="@lg:col-span-2">
      <FormLabel
        >{{ t('finance.create.fields.lease') }}<span class="text-destructive">*</span></FormLabel
      >
      <FormControl v-if="canRead">
        <SearchPicker
          v-model:term="term"
          v-model:open="open"
          :selected="selected"
          :label="t('finance.create.fields.lease')"
          :placeholder="t('finance.create.picker.leasePlaceholder')"
          :options="options"
          :loading="query.isPending.value"
          :failed="query.isError.value"
          data-testid="expense-lease"
          @choose="set(items.find((l) => l.id === $event) ?? null)"
          @clear="set(null)"
          @retry="query.refetch()"
        />
      </FormControl>
      <p v-else class="text-table text-destructive" role="alert" data-testid="expense-lease-error">
        {{ t('finance.create.leasesForbidden') }}
      </p>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
