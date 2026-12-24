<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert, FileText, Pencil } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import CopyButton from '@/components/CopyButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import EntityFilesList from '@/features/files/components/EntityFilesList.vue'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import { getProspect, prospectKeys } from '../api'
import ProspectActionsCard from '../components/ProspectActionsCard.vue'
import ProspectApplicationCard from '../components/ProspectApplicationCard.vue'
import ProspectFormDialog from '../components/ProspectFormDialog.vue'
import ProspectHistoryCard from '../components/ProspectHistoryCard.vue'
import ProspectVettingCard from '../components/ProspectVettingCard.vue'
import ProspectPropertyLink from '../components/ProspectPropertyLink.vue'
import ProspectLeaseRow from '../components/ProspectLeaseRow.vue'
import {
  prospectBudget,
  prospectEnumLabel,
  prospectInitials,
  prospectName,
  prospectStatusTone,
} from '../display'
import { takeProspectSavedNotice } from '../notice'
import type { ApiProspect } from '../types'
import { useToast } from '@/composables/useToast'

/**
 * Leasing → Prospects → one prospect: who they are, what they want, their
 * application and vetting, where they stand in the agency's prospect workflow
 * and what can happen next, their documents and history. Edited in a dialog.
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const { currency: agencyCurrency, loaded: agencyLoaded } = useAgencyCurrency()
/** The agency's own currency, once loaded (never the fallback: amounts are saved in it). */
const currency = computed(() => (agencyLoaded.value ? agencyCurrency.value : null))
const editing = ref(false)

/** Just added or saved by the form: confirmed once. */
const saved = ref(takeProspectSavedNotice(props.id))
function onSaved(updated: ApiProspect) {
  saved.value = { id: updated.id, action: 'updated' }
}

const {
  data: prospect,
  isPending,
  isError,
  error,
  isFetching,
  refetch,
} = useQuery({
  queryKey: computed(() => prospectKeys.detail(props.id)),
  queryFn: ({ signal }) => getProspect(props.id, signal),
})

/** 404 for an unknown prospect, 400 for an id that is not one. */
const errorKey = computed(() => {
  if (!isError.value || prospect.value) return null
  const err = error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400))
    return 'prospects.errors.notFound'
  if (isApiError(err) && err.status === 403) return 'prospects.errors.forbidden'
  return 'prospects.errors.loadOne'
})
const canRetry = computed(() => errorKey.value === 'prospects.errors.loadOne')

const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '')

const contact = computed(() => {
  const p = prospect.value
  if (!p) return []
  return [
    { id: 'email', value: p.email, copy: true, href: p.email ? `mailto:${p.email}` : '' },
    {
      id: 'phone',
      value: formatPhone(p.phone_number),
      copy: true,
      href: p.phone_number ? `tel:${p.phone_number}` : '',
    },
    { id: 'source', value: prospectEnumLabel(t, te, 'sources', p.source), copy: false, href: '' },
    { id: 'added', value: day(p.created_at), copy: false, href: '' },
  ]
})
const notes = computed(() => prospect.value?.notes?.trim() ?? '')
const hasApplication = computed(() => !!prospect.value?.application_submitted_at)
const hasVetting = computed(
  () => !!prospect.value?.vetting_started_at || prospect.value?.status === 'in_vetting',
)

// Once the prospect (and so their name) has loaded.
useToast().follow(
  () => (prospect.value ? saved.value : null),
  ({ action }) => ({
    message: t(`prospects.detail.notice.${action}`, {
      name: prospectName(t, te, prospect.value!),
    }),
    testId: 'prospect-saved',
  }),
  () => (saved.value = null),
)
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.prospects' }">
        <ArrowLeft />
        {{ t('agency.nav.pages.prospects') }}
      </RouterLink>
    </Button>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="prospect-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button
          v-if="canRetry"
          variant="outline"
          size="sm"
          :disabled="isFetching"
          @click="refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="isPending">
      <div class="flex items-center gap-3" data-testid="prospect-detail-loading">
        <Skeleton class="size-12 rounded-full" />
        <div class="grid gap-2">
          <Skeleton class="h-7 w-56" />
          <Skeleton class="h-4 w-40" />
        </div>
      </div>
      <div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid content-start gap-5">
          <Skeleton v-for="n in 2" :key="n" class="h-40 rounded-xl" />
        </div>
        <Skeleton class="h-56 rounded-xl" />
      </div>
    </template>

    <template v-else-if="prospect">
      <header
        class="flex flex-wrap items-center justify-between gap-4"
        data-testid="prospect-detail-header"
      >
        <div class="flex min-w-0 items-center gap-3">
          <Avatar class="size-12">
            <AvatarFallback class="text-base">{{ prospectInitials(prospect) }}</AvatarFallback>
          </Avatar>
          <div class="grid min-w-0 gap-1">
            <div class="flex flex-wrap items-center gap-2">
              <h1 class="truncate text-2xl font-semibold tracking-tight">
                {{ prospectName(t, te, prospect, true) }}
              </h1>
              <Badge
                variant="muted"
              :class="prospectStatusTone(prospect.status).badge"
                data-testid="prospect-status"
              >
                {{ prospectEnumLabel(t, te, 'statuses', prospect.status) }}
              </Badge>
            </div>
            <p class="truncate text-sm text-muted-foreground">
              {{ t('prospects.detail.addedOn', { date: day(prospect.created_at) }) }}
            </p>
          </div>
        </div>
        <Button
          variant="outline"
          class="rounded-full"
          data-testid="prospect-edit"
          @click="editing = true"
        >
          <Pencil />
          {{ t('prospects.detail.edit') }}
        </Button>
      </header>

      <!--
        Two columns from lg. Narrower, one column in reading order: the next
        step first, then who they are, and the history last.
      -->
      <div class="grid grid-cols-1 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="contents lg:grid lg:min-w-0 lg:content-start lg:gap-5">
          <Card class="order-2 py-4 sm:py-6 lg:order-none" data-testid="prospect-contact">
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('prospects.detail.sections.contact') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="px-4 sm:px-6">
              <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2">
                <div
                  v-for="item in contact"
                  :key="item.id"
                  class="grid min-w-0 content-start gap-1"
                >
                  <dt class="text-muted-foreground">
                    {{ t(`prospects.detail.contact.${item.id}`) }}
                  </dt>
                  <dd class="flex min-w-0 items-center gap-1 font-medium">
                    <component
                      :is="item.href ? 'a' : 'span'"
                      :href="item.href || undefined"
                      class="truncate rounded-sm focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                      :class="item.href && 'hover:underline'"
                      :data-testid="`prospect-${item.id}`"
                      >{{ item.value || '—' }}</component
                    >
                    <CopyButton v-if="item.copy && item.value" :value="item.value" />
                  </dd>
                </div>
              </dl>
            </CardContent>
          </Card>

          <Card class="order-2 py-4 sm:py-6 lg:order-none" data-testid="prospect-interest">
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('prospects.detail.sections.interest') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="grid gap-5 px-4 sm:px-6">
              <div class="grid gap-3">
                <ProspectPropertyLink
                  v-for="propertyId in prospect.interested_properties ?? []"
                  :key="propertyId"
                  :id="propertyId"
                />
                <p
                  v-if="!prospect.interested_properties?.length"
                  class="text-sm text-muted-foreground"
                  data-testid="prospect-no-property"
                >
                  {{ t('prospects.detail.noProperty') }}
                </p>
                <ProspectLeaseRow
                  v-if="prospect.lease_id"
                  :key="prospect.lease_id"
                  :id="prospect.lease_id"
                />
              </div>
              <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2">
                <div class="grid content-start gap-1">
                  <dt class="text-muted-foreground">{{ t('prospects.detail.moveIn') }}</dt>
                  <dd class="font-medium tabular-nums" data-testid="prospect-move-in">
                    {{ day(prospect.desired_move_date) || '—' }}
                  </dd>
                </div>
                <div class="grid content-start gap-1">
                  <dt class="text-muted-foreground">{{ t('prospects.detail.budget') }}</dt>
                  <dd class="font-medium tabular-nums" data-testid="prospect-budget">
                    {{ prospectBudget(t, locale, prospect) }}
                  </dd>
                </div>
              </dl>
            </CardContent>
          </Card>

          <ProspectApplicationCard
            v-if="hasApplication"
            class="order-2 lg:order-none"
            :prospect="prospect"
          />

          <Card class="order-2 py-4 sm:py-6 lg:order-none" data-testid="prospect-documents">
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('prospects.detail.sections.documents') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="grid gap-5 px-4 sm:px-6">
              <EntityFilesList
                v-if="prospect.lease_id"
                :title="t('prospects.documents.contract')"
                :empty="t('prospects.documents.noContract')"
                :query="{ entityType: 'lease', entityId: prospect.lease_id }"
              />
              <EntityFilesList
                :title="t('prospects.documents.invoices')"
                :empty="t('prospects.documents.noInvoices')"
                :query="{
                  entityType: 'prospect',
                  entityId: prospect.id,
                  excludeTypes: ['receipts'],
                }"
              />
              <EntityFilesList
                :title="t('prospects.documents.receipts')"
                :empty="t('prospects.documents.noReceipts')"
                :query="{ entityType: 'prospect', entityId: prospect.id, types: ['receipts'] }"
              />
            </CardContent>
          </Card>

          <Card
            v-if="notes"
            class="order-2 py-4 sm:py-6 lg:order-none"
            data-testid="prospect-notes"
          >
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('prospects.detail.sections.notes') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="px-4 text-sm whitespace-pre-line sm:px-6">{{ notes }}</CardContent>
          </Card>
        </div>

        <div class="contents lg:grid lg:min-w-0 lg:content-start lg:gap-5">
          <div class="order-1 grid min-w-0 gap-5 lg:order-none">
            <ProspectActionsCard :prospect="prospect" />
            <ProspectVettingCard v-if="hasVetting" :prospect-id="prospect.id" />

            <Button
              v-if="prospect.lease_id"
              variant="outline"
              class="w-full justify-start rounded-full"
              as-child
            >
              <RouterLink
                :to="{ name: 'agency.leases.view', params: { id: prospect.lease_id } }"
                data-testid="prospect-lease"
              >
                <FileText />
                {{ t('prospects.detail.openLease') }}
              </RouterLink>
            </Button>
          </div>

          <ProspectHistoryCard class="order-3 lg:order-none" :prospect="prospect" />
        </div>
      </div>

      <ProspectFormDialog
        v-model:open="editing"
        :currency="currency"
        :prospect="prospect"
        @saved="onSaved"
      />
    </template>
  </div>
</template>
