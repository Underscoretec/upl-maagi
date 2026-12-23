<script setup lang="ts">
import { computed } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldArray, useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { leaseKeys, listActiveRenters } from '../../../api'
import { leaseRelease } from '../../../release'
import { PARTY_ROLES, type ApiRenterOption } from '../../../types'
import { PAYING_ROLES, type PartyRow } from '../../direct'
import LeaseRenterField from '../LeaseRenterField.vue'
import LeaseUnitField from '../LeaseUnitField.vue'
import type { ApiEngagement } from '@/features/engagements/types'

/**
 * Parties & property (the old New Lease's first block): the renter, or none
 * yet (a draft), the other renters on the lease with their role, and the
 * property and unit.
 */
const renter = defineModel<ApiRenterOption | null>('renter', { default: null })
const engagement = defineModel<ApiEngagement | null>('engagement', { default: null })

const { t } = useI18n()
const asDraft = useFieldValue<boolean>('as_draft')
const renterId = useFieldValue<string>('renter_id')
const parties = useFieldArray<PartyRow>('parties')

// The renters another party can be (the primary renter is left out).
const renters = useQuery({
  queryKey: leaseKeys.renterOptions(''),
  queryFn: ({ signal }) => listActiveRenters('', signal),
  enabled: computed(() => parties.fields.value.length > 0),
})
const partyOptions = computed(() =>
  (renters.data.value?.items ?? []).filter((r) => asDraft.value || r.id !== renterId.value),
)

function renterName(r: ApiRenterOption): string {
  const person = [r.first_name, r.last_name].filter(Boolean).join(' ')
  return r.company_name || r.full_name || person || r.email || r.id
}
</script>

<template>
  <FormSection :title="t('leases.form.sections.parties')">
    <FormField v-slot="{ value, handleChange }" type="checkbox" name="as_draft">
      <FormItem
        class="flex flex-row items-start gap-3 rounded-lg border border-warning/40 bg-warning/5 p-3"
      >
        <FormControl>
          <Checkbox
            id="lease-as-draft"
            :model-value="value"
            data-testid="lease-form-as-draft"
            @update:model-value="handleChange"
          />
        </FormControl>
        <div class="grid gap-1">
          <Label for="lease-as-draft">{{ t('leases.form.asDraft') }}</Label>
          <FormDescription>{{ t('leases.form.asDraftHint') }}</FormDescription>
        </div>
      </FormItem>
    </FormField>

    <LeaseRenterField
      v-if="!asDraft"
      v-model:renter="renter"
      :allow-new="leaseRelease.newRenterInline"
      :allow-prospect="leaseRelease.prospectInline"
    />

    <div class="grid gap-3 border-t pt-4">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="grid gap-0.5">
          <h3 class="text-sm font-medium">{{ t('leases.form.parties.title') }}</h3>
          <p
            v-if="parties.fields.value.length === 0"
            class="text-xs text-muted-foreground"
            data-testid="lease-form-no-parties"
          >
            {{ t('leases.form.parties.none') }}
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="rounded-full"
          data-testid="lease-form-add-party"
          @click="parties.push({ renter_id: '', role: 'co_renter' })"
        >
          <Plus />
          {{ t('leases.form.parties.add') }}
        </Button>
      </div>

      <div
        v-for="(field, index) in parties.fields.value"
        :key="field.key"
        class="grid items-start gap-2 rounded-lg border p-3 sm:grid-cols-[minmax(0,1fr)_12rem_auto]"
        data-testid="lease-form-party"
      >
        <FormField v-slot="{ componentField }" :name="`parties[${index}].renter_id`">
          <FormItem>
            <FormLabel>{{ t('leases.form.parties.renter', { n: index + 1 }) }}</FormLabel>
            <Select v-bind="componentField" :disabled="renters.isPending.value">
              <FormControl>
                <SelectTrigger class="w-full" :data-testid="`lease-form-party-renter-${index}`">
                  <SelectValue :placeholder="t('leases.form.parties.renterPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent position="popper">
                <SelectItem v-for="r in partyOptions" :key="r.id" :value="r.id">
                  {{ renterName(r) }}<template v-if="r.email"> · {{ r.email }}</template>
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`parties[${index}].role`">
          <FormItem>
            <FormLabel>{{ t('leases.form.parties.role') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" :data-testid="`lease-form-party-role-${index}`">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent position="popper">
                <SelectItem v-for="role in PARTY_ROLES" :key="role" :value="role">
                  {{ t(`leases.partyRoles.${role}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <div class="flex flex-wrap gap-1">
              <Badge v-if="PAYING_ROLES.includes(field.value.role)" variant="muted">
                {{ t('leases.form.parties.pays') }}
              </Badge>
              <Badge v-if="['co_renter', 'occupant'].includes(field.value.role)" variant="muted">
                {{ t('leases.form.parties.occupies') }}
              </Badge>
            </div>
          </FormItem>
        </FormField>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          class="sm:mt-6"
          :aria-label="t('leases.form.parties.remove', { n: index + 1 })"
          @click="parties.remove(index)"
        >
          <Trash2 />
        </Button>
      </div>
    </div>

    <div class="grid gap-4 border-t pt-4">
      <LeaseUnitField v-model:engagement="engagement" only-available />
    </div>
  </FormSection>
</template>
