<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { getUser } from '../../detail/api'
import { listPropertyManagers, staffKeys } from '../../staff'

/**
 * The property's manager: one of the agency's active staff (GET /users,
 * filtered to the agency and property workspaces). Optional. Once a property
 * has a manager the API can change it but not remove it, so "No manager" is
 * offered only while there is none. A saved manager missing from the list
 * (left the agency, beyond the first page) stays, by name.
 */
const props = defineProps<{
  /** The manager saved on the property, when editing. */
  savedManagerId?: string | null
}>()

const { t } = useI18n()

/** reka's Select cannot hold '': this stands for "no manager" in the menu. */
const NONE = '__none__'

const staff = useQuery({
  queryKey: staffKeys.managers(),
  queryFn: ({ signal }) => listPropertyManagers(signal),
  staleTime: 5 * 60_000,
})

const savedId = computed(() => props.savedManagerId ?? '')
const savedListed = computed(
  () => !savedId.value || !!staff.data.value?.managers.some((m) => m.id === savedId.value),
)
// The saved manager's name when the list does not have them.
const saved = useQuery({
  queryKey: computed(() => ['users', 'one', savedId.value] as const),
  queryFn: ({ signal }) => getUser(savedId.value, signal),
  enabled: computed(() => !!savedId.value && staff.isSuccess.value && !savedListed.value),
  retry: false,
})

const options = computed(() => {
  const list = staff.data.value?.managers ?? []
  if (savedListed.value || !savedId.value) return list
  const user = saved.data.value
  const name = [user?.first_name, user?.last_name].filter(Boolean).join(' ').trim()
  return [{ id: savedId.value, name: name || t('properties.create.manager.current') }, ...list]
})

const toSelect = (value: string) => value || NONE
const fromSelect = (value: unknown) => (value === NONE ? '' : String(value ?? ''))
</script>

<template>
  <FormField v-slot="{ value, handleChange }" name="manager_id">
    <FormItem>
      <FormLabel>{{ t('properties.create.manager.label') }}</FormLabel>
      <Select
        :model-value="toSelect(value)"
        :disabled="staff.isPending.value"
        @update:model-value="handleChange(fromSelect($event))"
      >
        <FormControl>
          <SelectTrigger class="w-full" data-testid="property-manager-select">
            <SelectValue :placeholder="t('properties.create.manager.none')" />
          </SelectTrigger>
        </FormControl>
        <SelectContent>
          <SelectItem v-if="!savedId" :value="NONE">
            {{ t('properties.create.manager.none') }}
          </SelectItem>
          <SelectItem
            v-for="manager in options"
            :key="`${manager.id}:${manager.name}`"
            :value="manager.id"
            :data-testid="`manager-option-${manager.id}`"
          >
            {{ manager.name }}
          </SelectItem>
        </SelectContent>
      </Select>
      <FormDescription v-if="staff.isError.value" data-testid="property-manager-error">
        {{ t('properties.create.manager.loadError') }}
      </FormDescription>
      <FormDescription v-else-if="savedId">
        {{ t('properties.create.manager.cannotRemove') }}
      </FormDescription>
      <FormDescription v-else-if="staff.data.value?.incomplete">
        {{ t('properties.create.manager.incomplete') }}
      </FormDescription>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
