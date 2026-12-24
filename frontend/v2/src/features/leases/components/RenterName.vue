<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { getRenter } from '../api'
import { renterName } from '../renterName'

/** A renter's name from their id. */
const props = defineProps<{ id: string }>()
const { t } = useI18n()
const renter = useQuery({
  queryKey: computed(() => ['renters', 'one', props.id] as const),
  queryFn: ({ signal }) => getRenter(props.id, signal),
  staleTime: 5 * 60_000,
})
const name = computed(() => (renter.data.value ? renterName(renter.data.value) : ''))
</script>

<template>
  <span>{{
    name || (renter.isPending.value ? '…' : t('leases.detail.transfers.unknownRenter'))
  }}</span>
</template>
