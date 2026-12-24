<script setup lang="ts">
import { computed } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldArray, useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { leaseKeys, listActiveRenters } from '../../api'
import { renterName } from '../../renterName'
import { PARTY_ROLES } from '../options'

/** Other people on the lease (field `parties`), added once the lease exists. */
const { t } = useI18n()
const { fields, push, remove } = useFieldArray<{ renter_id: string; role: string }>('parties')
const mode = useFieldValue<string>('renter_mode')
const primary = useFieldValue<string>('renter_id')
const list = useQuery({
  queryKey: leaseKeys.renterOptions(''),
  queryFn: ({ signal }) => listActiveRenters('', signal),
  enabled: computed(() => fields.value.length > 0),
})

/** Not the primary renter, nor someone already on another row. */
function choices(index: number) {
  const taken = new Set(fields.value.filter((_, i) => i !== index).map((f) => f.value.renter_id))
  if (mode.value === 'existing') taken.add(primary.value ?? '')
  return (list.data.value?.items ?? []).filter((r) => !taken.has(r.id))
}
</script>

<template>
  <div class="grid gap-3 border-t pt-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h3 class="text-sm font-medium">{{ t('leases.form.parties.title') }}</h3>
      <Button
        type="button"
        variant="outline"
        size="sm"
        data-testid="lease-form-add-party"
        @click="push({ renter_id: '', role: 'co_renter' })"
      >
        <Plus />
        {{ t('leases.form.parties.add') }}
      </Button>
    </div>
    <p v-if="!fields.length" class="text-sm text-muted-foreground">
      {{ t('leases.form.parties.none') }}
    </p>
    <div
      v-for="(field, index) in fields"
      :key="field.key"
      class="grid items-start gap-3 sm:grid-cols-[1fr_1fr_auto]"
    >
      <FormField v-slot="{ componentField }" :name="`parties[${index}].renter_id`">
        <FormItem>
          <FormLabel>{{ t('leases.form.parties.person') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full">
                <SelectValue :placeholder="t('leases.form.parties.choose')" />
              </SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="r in choices(index)" :key="r.id" :value="r.id">
                {{ renterName(r) }}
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
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="role in PARTY_ROLES" :key="role" :value="role">
                {{ t(`leases.form.parties.roles.${role}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </FormItem>
      </FormField>
      <Button
        type="button"
        variant="ghost"
        class="self-end"
        :aria-label="t('leases.form.parties.remove')"
        @click="remove(index)"
      >
        <Trash2 />
      </Button>
    </div>
  </div>
</template>
