<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { listRenterLeases, renterKeys } from '../api'
import type { StatementFilters } from '../types'

/** Lease and period. Nothing is read again until "Apply". */
const props = defineProps<{ id: string; filters: StatementFilters }>()
const emit = defineEmits<{ apply: [filters: StatementFilters] }>()

const { t } = useI18n()
const leases = useQuery({
  queryKey: computed(() => renterKeys.leases(props.id, 1)),
  queryFn: ({ signal }) => listRenterLeases(props.id, 1, signal),
  retry: false,
})

/** A select item cannot have an empty value. */
const CURRENT = '__current__'
const leaseId = ref('')
const from = ref('')
const to = ref('')
watch(
  () => props.filters,
  (filters) => {
    leaseId.value = filters.leaseId ?? ''
    from.value = filters.from ?? ''
    to.value = filters.to ?? ''
  },
  { immediate: true },
)
const badRange = computed(() => !!from.value && !!to.value && from.value > to.value)
const filtered = computed(() => !!(leaseId.value || from.value || to.value))

function apply() {
  if (badRange.value) return
  emit('apply', {
    leaseId: leaseId.value || undefined,
    from: from.value || undefined,
    to: to.value || undefined,
  })
}
</script>

<template>
  <form class="grid gap-2" data-testid="statement-filters" @submit.prevent="apply">
    <div class="flex flex-wrap items-end gap-3">
      <div class="grid gap-1.5">
        <Label for="statement-lease">{{ t('renters.statement.lease') }}</Label>
        <Select
          :model-value="leaseId || CURRENT"
          @update:model-value="leaseId = $event === CURRENT ? '' : String($event)"
        >
          <SelectTrigger id="statement-lease" class="min-w-56">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="CURRENT">{{ t('renters.statement.currentLease') }}</SelectItem>
            <SelectItem
              v-for="lease in leases.data.value?.items ?? []"
              :key="lease.id"
              :value="lease.id"
            >
              {{ [lease.lease_number, lease.property_name].filter(Boolean).join(' · ') }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="grid gap-1.5">
        <Label for="statement-from">{{ t('renters.statement.from') }}</Label>
        <DatePicker id="statement-from" v-model="from" />
      </div>
      <div class="grid gap-1.5">
        <Label for="statement-to">{{ t('renters.statement.to') }}</Label>
        <DatePicker id="statement-to" v-model="to" />
      </div>
      <Button type="submit" variant="outline" :disabled="badRange">
        {{ t('renters.statement.apply') }}
      </Button>
      <Button v-if="filtered" type="button" variant="ghost" @click="emit('apply', {})">
        {{ t('renters.statement.reset') }}
      </Button>
    </div>
    <p v-if="badRange" class="text-sm text-destructive" role="alert">
      {{ t('renters.statement.badRange') }}
    </p>
  </form>
</template>
