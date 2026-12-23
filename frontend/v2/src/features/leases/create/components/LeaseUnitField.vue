<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Building2, CircleAlert, Search } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import {
  engagementKeys,
  listEngagements,
  listEngagementsOfProperty,
} from '@/features/engagements/api'
import { engagementLocation, engagementReference } from '@/features/engagements/display'
import type { ApiEngagement } from '@/features/engagements/types'
import { listPropertyUnits, propertyKeys } from '@/features/properties/api'
import type { ApiUnit } from '@/features/properties/types'
import { suggestedLeaseType } from '../schema'

/**
 * Where the lease is: a property the agency rents out (an active rental
 * engagement, which POST /leases requires) and one of its units. Fields
 * `engagement_id`, `property_id` and `unit_id` of the parent's form; choosing
 * a unit also suggests the lease type from its space. Given `options` (a
 * prospect's properties), the choice is limited to them and not searched.
 */
const props = defineProps<{ options?: ApiEngagement[]; presetPropertyId?: string }>()
const { t, te } = useI18n()
const engagementId = useFieldValue<string>('engagement_id')
const propertyId = useFieldValue<string>('property_id')
const setEngagementId = useSetFieldValue<string>('engagement_id')
const setPropertyId = useSetFieldValue<string>('property_id')
const setUnitId = useSetFieldValue<string>('unit_id')
const setLeaseType = useSetFieldValue<string>('lease_type')

const picked = ref<ApiEngagement | null>(null)
/** The engagement chosen: picked here, or already in the form and among the options. */
const chosen = computed(
  () => picked.value ?? props.options?.find((item) => item.id === engagementId.value) ?? null,
)
const changing = ref(false)
const picking = computed(() => changing.value || !engagementId.value)

const search = ref('')
const debounced = refDebounced(search, 300)
const filters = computed(() => ({
  page: 1,
  type: 'rental' as const,
  status: 'active' as const,
  search: debounced.value.trim() || undefined,
}))
const list = useQuery({
  queryKey: computed(() => engagementKeys.list(filters.value)),
  queryFn: ({ signal }) => listEngagements(filters.value, signal),
  placeholderData: keepPreviousData,
  enabled: computed(() => picking.value && !props.options),
})
const engagements = computed(() => props.options ?? list.data.value?.items ?? [])
const more = computed(() =>
  props.options ? 0 : Math.max(0, (list.data.value?.total ?? 0) - engagements.value.length),
)
const listError = computed(() => !props.options && list.isError.value)
const listPending = computed(() => !props.options && list.isPending.value)

function choose(id: string) {
  const item = engagements.value.find((e) => e.id === id)
  if (!item) return
  picked.value = item
  setEngagementId(id)
  if (item.property_id !== propertyId.value) {
    setPropertyId(item.property_id)
    setUnitId('')
  }
  changing.value = false
}

// --- a property named in the address ("New lease" on its page) --------------------
const preset = useQuery({
  queryKey: computed(() => engagementKeys.ofProperty(props.presetPropertyId ?? '')),
  queryFn: ({ signal }) => listEngagementsOfProperty(props.presetPropertyId!, signal),
  enabled: computed(() => !!props.presetPropertyId && !engagementId.value),
})
watch(
  preset.data,
  (all) => {
    if (engagementId.value) return
    // Chosen only when there is no doubt; otherwise the user picks.
    const rentals = (all ?? []).filter(
      (e) => e.engagement_type === 'rental' && e.status === 'active',
    )
    const only = rentals.length === 1 ? rentals[0] : undefined
    if (!only) return
    picked.value = only
    setEngagementId(only.id)
    setPropertyId(only.property_id)
  },
  { immediate: true },
)

// --- units of the chosen property -------------------------------------------------
const units = useQuery({
  queryKey: computed(() => propertyKeys.units(propertyId.value)),
  queryFn: ({ signal }) => listPropertyUnits(propertyId.value, signal),
  enabled: computed(() => !!propertyId.value),
})
const unitOptions = computed<ApiUnit[]>(() => units.data.value ?? [])

// A property with one unit (a house) needs no choice.
watch(unitOptions, (options) => {
  if (options.length === 1 && options[0]) pickUnit(options[0].id)
})

function pickUnit(id: string) {
  setUnitId(id)
  const unit = unitOptions.value.find((u) => u.id === id)
  if (unit) setLeaseType(suggestedLeaseType(unit.unit_type))
}

/** A Portfolio enum's label (properties.*), else the raw value. */
const propertyLabel = (group: string, value: string) => {
  const key = `properties.${group}.${value}`
  return te(key) ? t(key) : value
}
const unitLabel = (unit: ApiUnit) =>
  [unit.unit_number, propertyLabel('unitTypes', unit.unit_type)].filter(Boolean).join(' · ')
</script>

<template>
  <div
    v-if="!picking && chosen"
    class="flex flex-wrap items-center gap-3 rounded-lg border p-3"
    data-testid="lease-form-property"
  >
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <Building2 class="size-4" />
    </span>
    <div class="grid min-w-0 flex-1 gap-0.5">
      <span class="truncate font-medium">
        {{ chosen.property_title || t('leases.table.untitledProperty') }}
      </span>
      <span class="truncate text-xs text-muted-foreground">
        {{
          [engagementReference(chosen), engagementLocation(chosen), chosen.owner_name]
            .filter(Boolean)
            .join(' · ')
        }}
      </span>
    </div>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="rounded-full"
      data-testid="lease-form-change-property"
      @click="changing = true"
    >
      {{ t('leases.form.changeProperty') }}
    </Button>
  </div>

  <FormField v-else v-slot="{ componentField }" name="engagement_id">
    <FormItem>
      <template v-if="!options">
        <Label for="lease-property-search">
          {{ t('leases.form.propertySearch') }}<span class="text-destructive">*</span>
        </Label>
        <FormLabel class="sr-only">{{ t('leases.form.propertyList') }}</FormLabel>
        <InputGroup>
          <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
          <InputGroupInput
            id="lease-property-search"
            v-model="search"
            type="search"
            autocomplete="off"
            :placeholder="t('leases.form.propertySearchPlaceholder')"
            data-testid="lease-form-property-search"
          />
        </InputGroup>
      </template>
      <FormLabel v-else>
        {{ t('leases.form.propertyList') }}<span class="text-destructive">*</span>
      </FormLabel>

      <Alert v-if="listError" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.form.propertiesLoadError') }}
          <Button
            type="button"
            variant="outline"
            size="sm"
            :disabled="list.isFetching.value"
            @click="list.refetch()"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <div v-else-if="listPending" class="grid gap-2 rounded-lg border p-2">
        <Skeleton v-for="n in 3" :key="n" class="h-11" />
      </div>

      <Empty
        v-else-if="engagements.length === 0"
        class="rounded-lg border border-solid"
        data-testid="lease-form-no-properties"
      >
        <EmptyDescription>
          {{
            t(
              options
                ? 'leases.form.noProspectProperties'
                : debounced.trim()
                  ? 'leases.form.noPropertiesFound'
                  : 'leases.form.noProperties',
            )
          }}
          <RouterLink
            v-if="!options && !debounced.trim()"
            :to="{ name: 'agency.engagements' }"
            class="underline underline-offset-4"
          >
            {{ t('leases.form.openEngagements') }}
          </RouterLink>
        </EmptyDescription>
      </Empty>

      <FormControl v-else>
        <RadioGroup
          v-bind="componentField"
          class="max-h-72 gap-0 overflow-y-auto rounded-lg border"
          data-testid="lease-form-property-list"
          @update:model-value="(id) => choose(String(id))"
        >
          <Label
            v-for="item in engagements"
            :key="item.id"
            class="flex cursor-pointer items-center gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50 has-data-checked:bg-primary/5"
          >
            <RadioGroupItem :value="item.id" :data-testid="`lease-form-property-${item.id}`" />
            <span class="grid min-w-0 flex-1 gap-0.5">
              <span class="truncate text-sm font-medium">
                {{ item.property_title || t('leases.table.untitledProperty') }}
              </span>
              <span class="truncate text-xs text-muted-foreground">
                {{ [engagementLocation(item), item.owner_name].filter(Boolean).join(' · ') }}
              </span>
            </span>
          </Label>
        </RadioGroup>
      </FormControl>
      <p v-if="more > 0" class="text-xs text-muted-foreground">
        {{ t('leases.form.moreProperties', more) }}
      </p>
      <FormMessage />
      <Button
        v-if="changing && chosen"
        type="button"
        variant="ghost"
        size="sm"
        class="w-fit"
        @click="changing = false"
      >
        {{ t('leases.form.keepProperty') }}
      </Button>
    </FormItem>
  </FormField>

  <FormField v-if="propertyId" v-slot="{ componentField }" name="unit_id">
    <FormItem>
      <FormLabel>{{ t('leases.form.unit') }}<span class="text-destructive">*</span></FormLabel>
      <Alert v-if="units.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.form.unitsLoadError') }}
          <Button type="button" variant="outline" size="sm" @click="units.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Skeleton v-else-if="units.isPending.value" class="h-9" />
      <p
        v-else-if="unitOptions.length === 0"
        class="text-sm text-muted-foreground"
        data-testid="lease-form-no-units"
      >
        {{ t('leases.form.noUnits') }}
      </p>
      <Select
        v-else
        :model-value="componentField.modelValue"
        :name="componentField.name"
        @update:model-value="(id) => pickUnit(String(id))"
      >
        <FormControl>
          <SelectTrigger class="w-full sm:max-w-sm" data-testid="lease-form-unit">
            <SelectValue :placeholder="t('leases.form.unitPlaceholder')" />
          </SelectTrigger>
        </FormControl>
        <SelectContent>
          <SelectItem
            v-for="unit in unitOptions"
            :key="unit.id"
            :value="unit.id"
            :data-testid="`lease-form-unit-${unit.id}`"
          >
            <span class="truncate">{{ unitLabel(unit) }}</span>
            <Badge v-if="unit.status !== 'available'" variant="muted" class="ml-1">
              {{ propertyLabel('unitStatuses', unit.status) }}
            </Badge>
          </SelectItem>
        </SelectContent>
      </Select>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
