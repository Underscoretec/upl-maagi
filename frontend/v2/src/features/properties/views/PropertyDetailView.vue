<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert, Send, SquarePen } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useRoute, useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { getOwner, ownerKeys } from '@/features/owners/api'
import { isApiError } from '@/lib/api'
import { getProperty, isDraft, listPropertyUnits, propertyKeys, publishProperty } from '../api'
import {
  getUser,
  listPropertyEngagements,
  listPropertyExpenses,
  propertyDetailKeys,
} from '../detail/api'
import PropertyDetailHeader from '../detail/components/PropertyDetailHeader.vue'
import PropertyDocumentsTab from '../detail/components/PropertyDocumentsTab.vue'
import PropertyExpensesTab from '../detail/components/PropertyExpensesTab.vue'
import PropertyOverviewTab from '../detail/components/PropertyOverviewTab.vue'
import PropertyPhotosDialog from '../detail/components/PropertyPhotosDialog.vue'
import PropertyRentalTab from '../detail/components/PropertyRentalTab.vue'
import PropertyUnitsTab from '../detail/components/PropertyUnitsTab.vue'
import { maintenanceTotal } from '../detail/maintenance'
import { usePropertyOccupancy } from '../detail/usePropertyOccupancy'
import { usePropertyPhotos } from '../detail/usePropertyPhotos'
import { Spinner } from '@/components/ui/spinner'

/**
 * Portfolio → Properties → a property: GET /properties/{id}, its owner, its
 * manager, its engagements and (multi-unit) its units; each tab loads the rest
 * when opened. The open tab is in the URL (?tab=), so it can be shared.
 */
const props = defineProps<{ id: string }>()

const { t } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const {
  data: property,
  isPending,
  isError,
  error,
  refetch,
  isFetching,
} = useQuery({
  queryKey: computed(() => propertyKeys.detail(props.id)),
  queryFn: ({ signal }) => getProperty(props.id, signal),
})

const multiUnit = computed(() => !!property.value?.is_multi_unit)
const unitsQuery = useQuery({
  queryKey: computed(() => propertyKeys.units(props.id)),
  queryFn: ({ signal }) => listPropertyUnits(props.id, signal),
  enabled: multiUnit,
})

const engagementsQuery = useQuery({
  queryKey: computed(() => propertyDetailKeys.engagements(props.id)),
  queryFn: ({ signal }) => listPropertyEngagements(props.id, signal),
  enabled: computed(() => !!property.value),
})

const ownerId = computed(() => property.value?.owner_id ?? '')
const ownerQuery = useQuery({
  queryKey: computed(() => ownerKeys.detail(ownerId.value)),
  queryFn: ({ signal }) => getOwner(ownerId.value, signal),
  enabled: computed(() => !!ownerId.value),
})

const managerId = computed(() => property.value?.manager_id ?? '')
const managerQuery = useQuery({
  queryKey: computed(() => propertyDetailKeys.user(managerId.value)),
  queryFn: ({ signal }) => getUser(managerId.value, signal),
  enabled: computed(() => !!managerId.value),
  // Reference data: a name rarely changes.
  staleTime: 5 * 60_000,
})
const managerName = computed(() => {
  const user = managerQuery.data.value
  if (!user) return null
  return [user.first_name, user.last_name].filter(Boolean).join(' ') || user.email || null
})

const { occupancy } = usePropertyOccupancy(
  () => props.id,
  () => property.value,
  () => unitsQuery.data.value,
)
const { photos } = usePropertyPhotos(property)
const photosOpen = ref(false)

// Maintenance figure: the same query (and cache) as the Expenses tab; GET
// /expenses needs financial:read, without it the figure is not shown.
const canSeeExpenses = computed(() => auth.can('financial:read'))
const expensesQuery = useQuery({
  queryKey: computed(() => propertyDetailKeys.expenses(props.id)),
  queryFn: ({ signal }) => listPropertyExpenses(props.id, signal),
  enabled: computed(() => !!property.value && canSeeExpenses.value),
})
const maintenance = computed(() => {
  if (!canSeeExpenses.value || expensesQuery.isError.value) return null
  const page = expensesQuery.data.value
  return page ? maintenanceTotal(page.items, agencyCurrency.value) : undefined
})

// --- Publishing a draft ------------------------------------------------------
const queryClient = useQueryClient()
const canPublish = computed(
  () => !!property.value && isDraft(property.value) && auth.can('properties:approve'),
)
const publish = useMutation({
  mutationFn: () => publishProperty(props.id),
  onSettled: () => queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
})
const publishErrorKey = computed(() => {
  const err = publish.error.value
  if (!err) return null
  return isApiError(err) && err.status === 403
    ? 'properties.detail.publish.forbidden'
    : 'properties.detail.publish.failed'
})

// --- Tabs ----------------------------------------------------------------------
const canEdit = computed(() => auth.can('properties:update'))
const tabs = computed(() =>
  [
    'overview',
    multiUnit.value && 'units',
    'rental',
    canSeeExpenses.value && 'expenses',
    'documents',
  ].filter((tab): tab is string => !!tab),
)
const tab = computed({
  get: () => {
    const requested = route.query.tab
    return typeof requested === 'string' && tabs.value.includes(requested) ? requested : 'overview'
  },
  set: (value: string | number) => {
    void router.replace({
      query: { ...route.query, tab: value === 'overview' ? undefined : String(value) },
    })
  },
})

/** 404 for an unknown property, 400 for an id that is not one. */
const errorKey = computed(() => {
  if (!isError.value) return null
  const err = error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400)) {
    return 'properties.detail.errors.notFound'
  }
  if (isApiError(err) && err.status === 403) return 'properties.detail.errors.forbidden'
  return 'properties.detail.errors.load'
})
</script>

<template>
  <div v-if="errorKey" class="grid gap-4 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.properties' }">
        <ArrowLeft />
        {{ t('properties.detail.back') }}
      </RouterLink>
    </Button>
    <Alert variant="destructive" role="alert" data-testid="property-detail-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center gap-3">
        {{ t(errorKey) }}
        <Button
          v-if="errorKey === 'properties.detail.errors.load'"
          variant="outline"
          size="sm"
          :disabled="isFetching"
          @click="refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
  </div>

  <div v-else-if="isPending" class="grid gap-5 py-2" data-testid="property-detail-loading">
    <div class="flex items-center gap-3">
      <Skeleton class="size-12 rounded-lg" />
      <div class="grid gap-2">
        <Skeleton class="h-5 w-64" />
        <Skeleton class="h-4 w-48" />
      </div>
    </div>
    <Skeleton class="h-9 w-96 max-w-full rounded-full" />
    <div class="grid gap-6 lg:grid-cols-[minmax(0,1.9fr)_minmax(0,1fr)]">
      <div class="grid gap-4">
        <div class="grid grid-cols-2 gap-3 xl:grid-cols-4">
          <Skeleton v-for="n in 4" :key="n" class="h-24" />
        </div>
        <Skeleton class="h-16" />
        <Skeleton class="h-40" />
      </div>
      <Skeleton class="aspect-[4/3]" />
    </div>
  </div>

  <div v-else-if="property" class="grid grid-cols-1 gap-4 py-2" data-testid="property-detail">
    <PropertyDetailHeader :property="property" :cover-url="photos[0]?.url ?? ''" />

    <Tabs v-model="tab" class="gap-4">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b pb-3">
        <TabsList
          class="h-auto! max-w-full justify-start overflow-x-auto overflow-y-hidden rounded-full p-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          :aria-label="t('properties.detail.tabs.label')"
        >
          <TabsTrigger
            v-for="id in tabs"
            :key="id"
            :value="id"
            class="flex-none rounded-full px-4 py-1.5 text-[0.8125rem] data-active:bg-background"
            :data-testid="`tab-${id}`"
          >
            {{ t(`properties.detail.tabs.${id}`) }}
          </TabsTrigger>
        </TabsList>
        <div class="flex flex-wrap items-center gap-2">
          <Button
            v-if="canPublish"
            variant="outline"
            class="rounded-full"
            :disabled="publish.isPending.value"
            data-testid="property-detail-publish"
            @click="publish.mutate()"
          >
            <Spinner v-if="publish.isPending.value" />
            <Send v-else />
            {{ t('properties.detail.publish.action') }}
          </Button>
          <Button v-if="canEdit" class="rounded-full" as-child>
            <RouterLink
              :to="{ name: 'agency.properties.edit', params: { id: property.id } }"
              data-testid="property-detail-edit"
            >
              <SquarePen />
              {{ t('properties.detail.edit') }}
            </RouterLink>
          </Button>
        </div>
      </div>
      <Alert
        v-if="publishErrorKey"
        variant="destructive"
        role="alert"
        data-testid="property-publish-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(publishErrorKey) }}</AlertDescription>
      </Alert>

      <TabsContent value="overview">
        <PropertyOverviewTab
          :property="property"
          :occupancy="occupancy"
          :engagements="engagementsQuery.data.value"
          :owner="ownerQuery.data.value ?? null"
          :owner-loading="ownerQuery.isPending.value && !!ownerId"
          :manager-name="managerName"
          :photos="photos"
          :maintenance="maintenance"
          @view-all-photos="photosOpen = true"
        />
      </TabsContent>
      <TabsContent v-if="multiUnit" value="units">
        <PropertyUnitsTab
          :property-id="property.id"
          :units="unitsQuery.data.value"
          :pending="unitsQuery.isPending.value"
          :error="unitsQuery.isError.value"
          :retrying="unitsQuery.isFetching.value"
          @retry="unitsQuery.refetch()"
        />
      </TabsContent>
      <TabsContent value="rental">
        <PropertyRentalTab
          :property-id="property.id"
          :engagements="engagementsQuery.data.value"
          :engagements-pending="engagementsQuery.isPending.value"
          :engagements-error="engagementsQuery.isError.value"
          :engagements-retrying="engagementsQuery.isFetching.value"
          @retry-engagements="engagementsQuery.refetch()"
        />
      </TabsContent>
      <TabsContent v-if="tabs.includes('expenses')" value="expenses">
        <PropertyExpensesTab :property-id="property.id" />
      </TabsContent>
      <TabsContent value="documents">
        <PropertyDocumentsTab :property="property" />
      </TabsContent>
    </Tabs>

    <PropertyPhotosDialog
      v-model:open="photosOpen"
      :photos="photos"
      :property-id="property.id"
      :title="property.title"
      :can-edit="canEdit"
    />
  </div>
</template>
