<script setup lang="ts">
import { computed, ref } from 'vue'
import { useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import SearchPicker from '@/components/SearchPicker.vue'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { useServerSearch } from '@/composables/useServerSearch'
import { useAuthStore } from '@/features/auth/store'
import { listLeases } from '@/features/leases/api'
import type { ApiLeaseListItem } from '@/features/leases/types'
import { moveKeys } from '../api'

/** The lease being handed over, searched by renter or property on the server. */
const { t } = useI18n()
const auth = useAuthStore()
const canRead = computed(() => auth.can('leases:read'))
const setLease = useSetFieldValue<string>('lease_id')

const { term, open, query, items } = useServerSearch(
  moveKeys.leaseOptions,
  async (search, signal) => (await listLeases({ page: 1, search }, signal)).items,
)

const place = (lease: ApiLeaseListItem) =>
  [lease.property_name, lease.unit_number].filter(Boolean).join(' · ')
const name = (lease: ApiLeaseListItem) =>
  [lease.renter_name || t('moves.unknownRenter'), place(lease) || lease.lease_number].join(' — ')

const options = computed(() =>
  items.value.map((lease) => ({ id: lease.id, label: name(lease), hint: lease.lease_number })),
)

const selected = ref('')
function set(lease?: ApiLeaseListItem) {
  selected.value = lease ? name(lease) : ''
  setLease(lease?.id ?? '')
}
</script>

<template>
  <FormField name="lease_id">
    <FormItem>
      <FormLabel>{{ t('moves.schedule.lease') }}</FormLabel>
      <FormControl v-if="canRead">
        <SearchPicker
          v-model:term="term"
          v-model:open="open"
          :selected="selected"
          :label="t('moves.schedule.lease')"
          :placeholder="t('moves.schedule.leasePlaceholder')"
          :options="options"
          :loading="query.isPending.value"
          :failed="query.isError.value"
          data-testid="move-lease"
          @choose="set(items.find((lease) => lease.id === $event))"
          @clear="set()"
          @retry="query.refetch()"
        />
      </FormControl>
      <p v-else class="text-table text-destructive" role="alert" data-testid="move-lease-forbidden">
        {{ t('moves.schedule.leasesForbidden') }}
      </p>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
