<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Plus, Search, UserRound } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { listOwners, ownerKeys } from '@/features/owners/api'
import OwnerQuickCreateDialog from '@/features/owners/components/OwnerQuickCreateDialog.vue'
import OwnerSummaryCard from '@/features/owners/components/OwnerSummaryCard.vue'
import { ownerDisplayName, statusVariant } from '@/features/owners/display'
import type { ApiOwner } from '@/features/owners/types'

/**
 * Step 2: pick the owner (searched with GET /owners), or create one on the
 * spot. The chosen owner is kept here as a whole for the summary and review,
 * even when a new search no longer lists it.
 */
const owner = defineModel<ApiOwner | null>('owner', { required: true })
/**
 * Editing a saved property: its owner, shown but not changeable (PUT cannot
 * change it; a transfer is its own flow). null while it loads.
 */
const props = defineProps<{ lockedOwner?: ApiOwner | null }>()
const locked = computed(() => props.lockedOwner !== undefined)

const { t, te } = useI18n()
const auth = useAuthStore()
const setOwnerId = useSetFieldValue<string>('owner_id')

const search = ref('')
const debouncedSearch = refDebounced(search, 300)
const filters = computed(() => ({ page: 1, search: debouncedSearch.value.trim() || undefined }))

const { data, isPending, isError, refetch, isFetching } = useQuery({
  queryKey: computed(() => ownerKeys.list(filters.value)),
  queryFn: ({ signal }) => listOwners(filters.value, signal),
  placeholderData: keepPreviousData,
  enabled: computed(() => !locked.value),
})

const owners = computed(() => data.value?.items ?? [])
const more = computed(() => Math.max(0, (data.value?.total ?? 0) - owners.value.length))

function choose(id: string) {
  const picked = owners.value.find((item) => item.id === id)
  if (picked) owner.value = picked
}

const creating = ref(false)
function onCreated(created: ApiOwner) {
  owner.value = created
  setOwnerId(created.id)
}

const label = (group: string, value: string) =>
  te(`owners.${group}.${value}`) ? t(`owners.${group}.${value}`) : value
</script>

<template>
  <div v-if="locked" class="grid items-start gap-5 lg:grid-cols-2" data-testid="owner-locked">
    <section class="grid gap-2 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
      <h2 class="text-base font-medium">{{ t('properties.create.owner.title') }}</h2>
      <p class="text-sm text-muted-foreground">{{ t('properties.edit.ownerLocked') }}</p>
    </section>
    <OwnerSummaryCard v-if="props.lockedOwner" :owner="props.lockedOwner" />
    <div v-else class="grid gap-4">
      <Skeleton class="h-20 rounded-xl" />
      <Skeleton class="h-32 rounded-xl" />
    </div>
  </div>

  <div v-else class="grid items-start gap-5 lg:grid-cols-2">
    <section class="grid gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid gap-1">
          <h2 class="text-base font-medium">{{ t('properties.create.owner.title') }}</h2>
          <p class="text-sm text-muted-foreground">
            {{ t('properties.create.owner.description') }}
          </p>
        </div>
        <Button
          v-if="auth.can('owners:create')"
          type="button"
          variant="outline"
          size="sm"
          class="rounded-full"
          data-testid="new-owner"
          @click="creating = true"
        >
          <Plus />
          {{ t('properties.create.owner.create') }}
        </Button>
      </header>

      <FormField v-slot="{ componentField }" name="owner_id">
        <FormItem>
          <Label for="owner-search">
            {{ t('properties.create.owner.search') }}<span class="text-destructive">*</span>
          </Label>
          <FormLabel class="sr-only">{{ t('properties.create.owner.listLabel') }}</FormLabel>
          <div class="relative">
            <Search
              class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              id="owner-search"
              v-model="search"
              type="search"
              autocomplete="off"
              class="pl-8"
              :placeholder="t('properties.create.owner.searchPlaceholder')"
              data-testid="owner-search"
            />
          </div>

          <Alert v-if="isError" variant="destructive" role="alert">
            <CircleAlert />
            <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
              {{ t('properties.create.owner.loadError') }}
              <Button variant="outline" size="sm" :disabled="isFetching" @click="refetch()">
                {{ t('properties.create.owner.retry') }}
              </Button>
            </AlertDescription>
          </Alert>

          <div v-else-if="isPending" class="grid gap-2 rounded-lg border p-2">
            <Skeleton v-for="n in 5" :key="n" class="h-11" />
          </div>

          <p
            v-else-if="owners.length === 0"
            class="grid justify-items-center gap-2 rounded-lg border p-6 text-center text-sm text-muted-foreground"
          >
            <UserRound class="size-5" aria-hidden="true" />
            {{ t('properties.create.owner.none') }}
          </p>

          <FormControl v-else>
            <RadioGroup
              v-bind="componentField"
              class="max-h-[28rem] gap-0 overflow-y-auto rounded-lg border"
              data-testid="owner-list"
              @update:model-value="(id) => choose(String(id))"
            >
              <Label
                v-for="item in owners"
                :key="item.id"
                class="flex cursor-pointer items-center gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50 has-data-checked:bg-primary/5"
              >
                <RadioGroupItem :value="item.id" :data-testid="`owner-option-${item.id}`" />
                <span class="grid min-w-0 flex-1 gap-0.5">
                  <span class="truncate text-sm font-medium">{{ ownerDisplayName(item) }}</span>
                  <span class="truncate text-xs text-muted-foreground">
                    {{ item.owner_code ? `${item.owner_code} · ` : ''
                    }}{{ t('properties.create.owner.propertyCount', item.properties_count ?? 0) }}
                  </span>
                </span>
                <Badge :variant="statusVariant(item.status)">
                  {{ label('statuses', item.status) }}
                </Badge>
              </Label>
            </RadioGroup>
          </FormControl>
          <p v-if="more > 0" class="text-xs text-muted-foreground">
            {{ t('properties.create.owner.more', { count: more }) }}
          </p>
          <FormMessage />
        </FormItem>
      </FormField>
    </section>

    <OwnerSummaryCard v-if="owner" :owner="owner" />
    <p
      v-else
      class="hidden rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground lg:block"
    >
      {{ t('properties.create.owner.pick') }}
    </p>

    <OwnerQuickCreateDialog v-model:open="creating" @created="onCreated" />
  </div>
</template>
