<script setup lang="ts">
import { computed, watch } from 'vue'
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
import { listOwnerDirectory, ownerKeys } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { AUTO } from '../schemas'
import { isOwnerShare } from '../types'
import ExpenseBearerChoice from './ExpenseBearerChoice.vue'
import ExpenseLeaseField from './ExpenseLeaseField.vue'
import ExpensePlaceFields from './ExpensePlaceFields.vue'

/**
 * Who bears the expense and what it is about: an owner (and one of their
 * properties), a renter (through their lease, which gives the property), or the
 * agency. A change of bearer drops the choices that no longer apply.
 */
const { t } = useI18n()
const auth = useAuthStore()
// Without owners:read the request would only fail: not sent, and the field says why.
const canPickOwner = computed(() => auth.can('owners:read'))

const bearer = useFieldValue<string>('bearer_type')
const ownerId = useFieldValue<string>('owner_id')
const share = computed(() => isOwnerShare(bearer.value ?? 'owner'))
const set = {
  owner: useSetFieldValue<string>('owner_id'),
  property: useSetFieldValue<string>('property_id'),
  unit: useSetFieldValue<string>('unit_id'),
  lease: useSetFieldValue<string>('lease_id'),
  renter: useSetFieldValue<string>('renter_id'),
  purpose: useSetFieldValue<string>('purpose'),
  funding: useSetFieldValue<string>('funded_by'),
}

const owners = useQuery({
  queryKey: ownerKeys.directory(),
  queryFn: ({ signal }) => listOwnerDirectory(signal),
  staleTime: 5 * 60_000,
  enabled: canPickOwner,
})
const ownerOptions = computed(() =>
  (owners.data.value?.items ?? [])
    .map((o) => ({ value: o.id, label: ownerDisplayName(o) }))
    .sort((a, b) => a.label.localeCompare(b.label)),
)

watch(bearer, () => {
  set.purpose(AUTO, false)
  set.funding(AUTO, false)
  set.property('', false)
  set.unit('', false)
  set.lease('', false)
  set.renter('', false)
  if (!share.value) set.owner('', false)
})
// Another owner: their properties, not the last one's.
watch(ownerId, () => {
  if (!share.value) return
  set.property('', false)
  set.unit('', false)
})
</script>

<template>
  <div class="grid items-start gap-4 @lg:grid-cols-2">
    <ExpenseBearerChoice />

    <FormField v-if="share" v-slot="{ componentField }" name="owner_id">
      <FormItem>
        <FormLabel
          >{{ t('finance.create.fields.owner') }}<span class="text-destructive">*</span></FormLabel
        >
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full" data-testid="expense-owner">
              <SelectValue
                :placeholder="
                  owners.isPending.value
                    ? t('finance.create.loading')
                    : t('finance.create.fields.ownerPlaceholder')
                "
              />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem v-for="o in ownerOptions" :key="o.value" :value="o.value">
              {{ o.label }}
            </SelectItem>
          </SelectContent>
        </Select>
        <p
          v-if="!canPickOwner || owners.isError.value"
          class="text-table text-destructive"
          role="alert"
          data-testid="expense-owner-error"
        >
          {{ t(canPickOwner ? 'finance.create.ownersError' : 'finance.create.ownersForbidden') }}
        </p>
        <FormMessage />
      </FormItem>
    </FormField>

    <ExpenseLeaseField v-if="bearer === 'renter'" />
    <ExpensePlaceFields v-else />
  </div>
</template>
