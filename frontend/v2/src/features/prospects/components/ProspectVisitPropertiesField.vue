<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Building2, CircleAlert, Search, X } from '@lucide/vue'
import { keepPreviousData, useQueries, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import { FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { engagementKeys, listEngagements } from '@/features/engagements/api'
import { engagementLocation } from '@/features/engagements/display'
import { getProperty, propertyKeys } from '@/features/properties/api'
import { propertyAddress } from '@/features/properties/display'

/**
 * The properties to visit (field `property_ids`): up to three, among those
 * the agency has an active engagement on, of the prospect's kind (rental by
 * default). The chosen ones are listed first and can be removed.
 */
const props = defineProps<{ engagementType?: 'rental' | 'sales' | 'tax' }>()
/** The first chosen property's name ('' while unknown or when none is chosen). */
const firstTitle = defineModel<string>('firstTitle', { default: '' })

const MAX = 3
const { t } = useI18n()
const ids = useFieldValue<string[]>('property_ids')
const setIds = useSetFieldValue<string[]>('property_ids')
const chosenIds = computed(() => ids.value ?? [])

/** Titles and places we already know, from the list rows picked. */
const known = ref<Record<string, { title: string; place: string }>>({})
const saved = useQueries({
  queries: computed(() =>
    chosenIds.value
      .filter((id) => !known.value[id])
      .map((id) => ({
        queryKey: propertyKeys.detail(id),
        queryFn: ({ signal }: { signal: AbortSignal }) => getProperty(id, signal),
      })),
  ),
})
const chosen = computed(() =>
  chosenIds.value.map((id) => {
    if (known.value[id]) return { id, ...known.value[id] }
    const p = saved.value.find((q) => q.data?.id === id)?.data
    return { id, title: p?.title ?? '', place: p ? propertyAddress(p) : '' }
  }),
)

watch(
  () => chosen.value[0]?.title ?? '',
  (title) => (firstTitle.value = title),
  { immediate: true },
)

const search = ref('')
const debounced = refDebounced(search, 300)
const filters = computed(() => ({
  page: 1,
  type: props.engagementType ?? 'rental',
  status: 'active' as const,
  search: debounced.value.trim() || undefined,
}))
const list = useQuery({
  queryKey: computed(() => engagementKeys.list(filters.value)),
  queryFn: ({ signal }) => listEngagements(filters.value, signal),
  placeholderData: keepPreviousData,
})
/** One row per property (a property may have several engagements). */
const rows = computed(() => {
  const seen = new Set<string>()
  return (list.data.value?.items ?? []).filter((e) => {
    if (seen.has(e.property_id)) return false
    seen.add(e.property_id)
    return true
  })
})

function toggle(row: (typeof rows.value)[number], on: boolean) {
  if (on) {
    if (chosenIds.value.length >= MAX || chosenIds.value.includes(row.property_id)) return
    known.value[row.property_id] = {
      title: row.property_title || t('prospects.form.untitledProperty'),
      place: engagementLocation(row),
    }
    setIds([...chosenIds.value, row.property_id])
  } else {
    setIds(chosenIds.value.filter((id) => id !== row.property_id))
  }
}
const remove = (id: string) => setIds(chosenIds.value.filter((x) => x !== id))
</script>

<template>
  <FormField name="property_ids">
    <FormItem>
      <FormLabel>
        {{ t('prospects.visit.properties', { max: MAX }) }}<span class="text-destructive">*</span>
      </FormLabel>

      <ul v-if="chosen.length" class="grid gap-2" data-testid="visit-chosen">
        <li
          v-for="p in chosen"
          :key="p.id"
          class="flex items-center gap-3 rounded-lg border px-3 py-2"
        >
          <Building2 class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <span class="grid min-w-0 flex-1">
            <span v-if="p.title" class="truncate text-sm font-medium">{{ p.title }}</span>
            <Skeleton v-else class="h-4 w-40" />
            <span class="truncate text-xs text-muted-foreground">{{ p.place }}</span>
          </span>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            :aria-label="t('prospects.visit.removeProperty', { name: p.title })"
            @click="remove(p.id)"
          >
            <X />
          </Button>
        </li>
      </ul>

      <Label for="visit-property-search" class="sr-only">{{
        t('prospects.form.propertySearch')
      }}</Label>
      <InputGroup>
        <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
        <InputGroupInput
          id="visit-property-search"
          v-model="search"
          type="search"
          autocomplete="off"
          :placeholder="t('prospects.form.propertySearchPlaceholder')"
          data-testid="visit-property-search"
        />
      </InputGroup>

      <Alert v-if="list.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('prospects.form.propertiesLoadError') }}
          <Button type="button" variant="outline" size="sm" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div v-else-if="list.isPending.value" class="grid gap-2 rounded-lg border p-2">
        <Skeleton v-for="n in 3" :key="n" class="h-11" />
      </div>
      <Empty v-else-if="rows.length === 0" class="rounded-lg border border-solid">
        <EmptyDescription>{{
          t(debounced.trim() ? 'prospects.form.noPropertiesFound' : 'prospects.form.noProperties')
        }}</EmptyDescription>
      </Empty>
      <div
        v-else
        class="max-h-52 overflow-y-auto rounded-lg border"
        role="group"
        :aria-label="t('prospects.form.propertyList')"
        data-testid="visit-property-list"
      >
        <Label
          v-for="row in rows"
          :key="row.property_id"
          class="flex cursor-pointer items-center gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50"
        >
          <Checkbox
            :model-value="chosenIds.includes(row.property_id)"
            :disabled="!chosenIds.includes(row.property_id) && chosenIds.length >= MAX"
            :data-testid="`visit-property-${row.property_id}`"
            @update:model-value="(on) => toggle(row, on === true)"
          />
          <span class="grid min-w-0 flex-1 gap-0.5">
            <span class="truncate text-sm font-medium">
              {{ row.property_title || t('prospects.form.untitledProperty') }}
            </span>
            <span class="truncate text-xs text-muted-foreground">{{
              engagementLocation(row)
            }}</span>
          </span>
        </Label>
      </div>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
