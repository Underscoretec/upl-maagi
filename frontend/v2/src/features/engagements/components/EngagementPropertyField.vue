<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Building2, CircleAlert, Lock, Search } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { getOwner, ownerKeys } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { getProperty, listProperties, propertyKeys } from '@/features/properties/api'
import { propertyAddress } from '@/features/properties/display'
import type { ApiProperty } from '@/features/properties/types'
import { Empty, EmptyDescription } from '@/components/ui/empty'

/**
 * The property an engagement covers (field `property_id` of the parent's
 * form). New engagement: searched with GET /properties, then shown with its
 * owner (the API takes the owner from the property). Editing: the property
 * can't change, so it is shown locked.
 */
const props = defineProps<{
  /** Editing: the engagement's property and owner, as the engagement carries them. */
  locked?: { title: string; location: string; ownerName: string }
  /** Offer this owner's properties only; their only one is chosen for them. */
  ownerId?: string
}>()

const { t } = useI18n()
const propertyId = useFieldValue<string>('property_id')
const setPropertyId = useSetFieldValue<string>('property_id')

// --- the chosen property (also when it came in the URL) -----------------------
const chosen = ref<ApiProperty | null>(null)
const preset = useQuery({
  queryKey: computed(() => propertyKeys.detail(propertyId.value)),
  queryFn: ({ signal }) => getProperty(propertyId.value, signal),
  enabled: computed(
    () => !props.locked && !!propertyId.value && chosen.value?.id !== propertyId.value,
  ),
})
const property = computed(() =>
  chosen.value?.id === propertyId.value ? chosen.value : (preset.data.value ?? null),
)

const ownerQuery = useQuery({
  queryKey: computed(() => ownerKeys.detail(property.value?.owner_id ?? '')),
  queryFn: ({ signal }) => getOwner(property.value!.owner_id, signal),
  enabled: computed(() => !!property.value?.owner_id),
})
const ownerName = computed(() =>
  ownerQuery.data.value ? ownerDisplayName(ownerQuery.data.value) : null,
)

// --- searching ------------------------------------------------------------------
/** Searching shows the list even when a property is chosen ("Change"). */
const changing = ref(false)
const picking = computed(() => !props.locked && (changing.value || !propertyId.value))

const search = ref('')
const debounced = refDebounced(search, 300)
const filters = computed(() => ({
  page: 1,
  search: debounced.value.trim() || undefined,
  ownerId: props.ownerId,
}))
const list = useQuery({
  queryKey: computed(() => propertyKeys.list(filters.value)),
  queryFn: ({ signal }) => listProperties(filters.value, signal),
  placeholderData: keepPreviousData,
  enabled: picking,
})
const properties = computed(() => list.data.value?.items ?? [])
const more = computed(() => Math.max(0, (list.data.value?.total ?? 0) - properties.value.length))

watch(
  () => list.data.value,
  (page) => {
    if (!props.ownerId || propertyId.value || filters.value.search) return
    const only = page?.total === 1 ? page.items[0] : undefined
    if (!only) return
    chosen.value = only
    setPropertyId(only.id)
  },
  { immediate: true },
)

function choose(id: string) {
  const picked = properties.value.find((item) => item.id === id)
  if (!picked) return
  chosen.value = picked
  setPropertyId(id)
  changing.value = false
}
</script>

<template>
  <div
    v-if="locked"
    class="flex items-start gap-3 rounded-lg border bg-muted/40 p-3"
    data-testid="engagement-property"
  >
    <Lock class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
    <div class="grid min-w-0 gap-0.5">
      <span class="truncate font-medium">{{ locked.title }}</span>
      <span class="truncate text-xs text-muted-foreground">
        {{ [locked.location, locked.ownerName].filter(Boolean).join(' · ') }}
      </span>
      <span class="text-xs text-muted-foreground">{{ t('engagements.form.propertyLocked') }}</span>
    </div>
  </div>

  <div
    v-else-if="!picking"
    class="flex flex-wrap items-center gap-3 rounded-lg border p-3"
    data-testid="engagement-property"
  >
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <Building2 class="size-4" />
    </span>
    <div class="grid min-w-0 flex-1 gap-0.5">
      <template v-if="property">
        <span class="truncate font-medium">{{ property.title }}</span>
        <span class="truncate text-xs text-muted-foreground">
          {{ propertyAddress(property) }}
        </span>
        <span class="text-xs text-muted-foreground" data-testid="engagement-property-owner">
          {{ t('engagements.form.owner') }}:
          <template v-if="ownerName">{{ ownerName }}</template>
          <Skeleton
            v-else-if="ownerQuery.isPending.value"
            class="inline-block h-3 w-24 align-middle"
          />
          <template v-else>—</template>
        </span>
      </template>
      <template v-else-if="preset.isError.value">
        <span class="text-sm text-destructive">{{ t('engagements.form.propertyLoadError') }}</span>
      </template>
      <template v-else> <Skeleton class="h-4 w-48" /><Skeleton class="h-3 w-32" /> </template>
    </div>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="rounded-full"
      data-testid="change-property"
      @click="changing = true"
    >
      {{ t('engagements.form.changeProperty') }}
    </Button>
  </div>

  <FormField v-else v-slot="{ componentField }" name="property_id">
    <FormItem>
      <Label for="engagement-property-search">
        {{ t('engagements.form.propertySearch') }}<span class="text-destructive">*</span>
      </Label>
      <FormLabel class="sr-only">{{ t('engagements.form.propertyList') }}</FormLabel>
      <InputGroup>
        <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
        <InputGroupInput
          id="engagement-property-search"
          v-model="search"
          type="search"
          autocomplete="off"
          :placeholder="t('engagements.form.propertySearchPlaceholder')"
          data-testid="property-search"
        />
      </InputGroup>

      <Alert v-if="list.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('engagements.form.propertiesLoadError') }}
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

      <div v-else-if="list.isPending.value" class="grid gap-2 rounded-lg border p-2">
        <Skeleton v-for="n in 4" :key="n" class="h-11" />
      </div>

      <Empty v-else-if="properties.length === 0" class="rounded-lg border border-solid"
        ><EmptyDescription>{{ t('engagements.form.noProperties') }}</EmptyDescription></Empty
      >

      <FormControl v-else>
        <RadioGroup
          v-bind="componentField"
          class="max-h-72 gap-0 overflow-y-auto rounded-lg border"
          data-testid="property-list"
          @update:model-value="(id) => choose(String(id))"
        >
          <Label
            v-for="item in properties"
            :key="item.id"
            class="flex cursor-pointer items-center gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50 has-data-checked:bg-primary/5"
          >
            <RadioGroupItem :value="item.id" :data-testid="`property-option-${item.id}`" />
            <span class="grid min-w-0 flex-1 gap-0.5">
              <span class="truncate text-sm font-medium">{{ item.title }}</span>
              <span class="truncate text-xs text-muted-foreground">
                {{ [item.property_code, propertyAddress(item)].filter(Boolean).join(' · ') }}
              </span>
            </span>
          </Label>
        </RadioGroup>
      </FormControl>
      <p v-if="more > 0" class="text-xs text-muted-foreground">
        {{ t('engagements.form.moreProperties', { count: more }) }}
      </p>
      <FormMessage />
      <Button
        v-if="changing && propertyId"
        type="button"
        variant="ghost"
        size="sm"
        class="w-fit"
        @click="changing = false"
      >
        {{ t('engagements.form.keepProperty') }}
      </Button>
    </FormItem>
  </FormField>
</template>
