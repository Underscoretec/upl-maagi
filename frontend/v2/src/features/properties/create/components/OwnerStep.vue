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
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { listOwners, ownerKeys } from '@/features/owners/api'
import OwnerQuickCreateDialog from '@/features/owners/components/OwnerQuickCreateDialog.vue'
import OwnerSummaryCard from '@/features/owners/components/OwnerSummaryCard.vue'
import PropertyManagerField from './PropertyManagerField.vue'
import { ownerDisplayName, statusVariant } from '@/features/owners/display'
import { invitationOutcome, type ApiOwner, type CreatedOwner } from '@/features/owners/types'
import { Card } from '@/components/ui/card'
import { Empty, EmptyDescription, EmptyMedia } from '@/components/ui/empty'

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
const props = defineProps<{
  lockedOwner?: ApiOwner | null
  /** The manager saved on the property, when editing. */
  savedManagerId?: string | null
}>()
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
/** The owner just created here, when its portal invitation could not be sent. */
const invitationFailed = ref<ApiOwner | null>(null)
function onCreated(created: CreatedOwner) {
  owner.value = created
  setOwnerId(created.id)
  invitationFailed.value = invitationOutcome(created) === 'failed' ? created : null
}

const label = (group: string, value: string) =>
  te(`owners.${group}.${value}`) ? t(`owners.${group}.${value}`) : value
</script>

<template>
  <div v-if="locked" class="grid items-start gap-5 lg:grid-cols-2" data-testid="owner-locked">
    <Card class="grid gap-2 p-4 sm:p-6">
      <h2 class="text-base font-medium">{{ t('properties.create.owner.title') }}</h2>
      <p class="text-sm text-muted-foreground">{{ t('properties.edit.ownerLocked') }}</p>
      <PropertyManagerField :saved-manager-id="savedManagerId" />
    </Card>
    <OwnerSummaryCard v-if="props.lockedOwner" :owner="props.lockedOwner" />
    <div v-else class="grid gap-4">
      <Skeleton class="h-20 rounded-xl" />
      <Skeleton class="h-32 rounded-xl" />
    </div>
  </div>

  <div v-else class="grid items-start gap-5 lg:grid-cols-2">
    <Card class="grid gap-4 p-4 sm:p-6">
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
          <InputGroup>
            <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
            <InputGroupInput
              id="owner-search"
              v-model="search"
              type="search"
              autocomplete="off"
              :placeholder="t('properties.create.owner.searchPlaceholder')"
              data-testid="owner-search"
            />
          </InputGroup>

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

          <Empty v-else-if="owners.length === 0" class="rounded-lg border"
            ><EmptyMedia><UserRound class="size-5" aria-hidden="true" /></EmptyMedia
            ><EmptyDescription>{{ t('properties.create.owner.none') }}</EmptyDescription></Empty
          >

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

      <PropertyManagerField :saved-manager-id="savedManagerId" />
    </Card>

    <Alert
      v-if="invitationFailed && owner?.id === invitationFailed.id"
      role="status"
      class="lg:col-span-2"
      data-testid="owner-invitation-failed"
    >
      <CircleAlert class="text-warning" />
      <AlertDescription>
        {{ t('owners.created.invitationFailed') }}
        {{ t('owners.created.inviteLater') }}
      </AlertDescription>
    </Alert>
    <OwnerSummaryCard v-if="owner" :owner="owner" />
    <Empty v-else class="hidden border lg:flex"
      ><EmptyDescription>{{ t('properties.create.owner.pick') }}</EmptyDescription></Empty
    >

    <OwnerQuickCreateDialog v-model:open="creating" @created="onCreated" />
  </div>
</template>
