<script setup lang="ts">
import { computed } from 'vue'
import { ArrowUpRight } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { engagementKeys, listEngagementsOfProperty } from '../api'
import {
  commissionSummary,
  engagementPeriod,
  engagementReference,
  enumLabel,
  statusVariant,
} from '../display'
import { Card } from '@/components/ui/card'

/**
 * The property's engagements beside the form (GET /properties/{id}/engagements),
 * so the user sees what is already active, scheduled or drafted, current ones
 * first. The engagement being edited is marked.
 */
const props = defineProps<{ propertyId: string; currentId?: string }>()

const { t, te, locale } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()

const { data, isPending, isError } = useQuery({
  queryKey: computed(() => engagementKeys.ofProperty(props.propertyId)),
  queryFn: ({ signal }) => listEngagementsOfProperty(props.propertyId, signal),
  enabled: computed(() => !!props.propertyId),
})

const ORDER = ['active', 'scheduled', 'paused', 'draft', 'closed']
const engagements = computed(() =>
  [...(data.value ?? [])].sort((a, b) => ORDER.indexOf(a.status) - ORDER.indexOf(b.status)),
)
</script>

<template>
  <Card
    class="grid content-start gap-3 p-4 sm:p-6"
    aria-labelledby="property-engagements-heading"
    data-testid="property-engagements"
  >
    <h2 id="property-engagements-heading" class="text-base font-medium">
      {{ t('engagements.form.existing.title') }}
    </h2>
    <p v-if="!propertyId" class="text-sm text-muted-foreground">
      {{ t('engagements.form.existing.pickFirst') }}
    </p>
    <div v-else-if="isPending" class="grid gap-2">
      <Skeleton v-for="n in 2" :key="n" class="h-16 rounded-lg" />
    </div>
    <p v-else-if="isError" class="text-sm text-destructive">
      {{ t('engagements.form.existing.loadError') }}
    </p>
    <p v-else-if="engagements.length === 0" class="text-sm text-muted-foreground">
      {{ t('engagements.form.existing.none') }}
    </p>
    <ul v-else class="grid gap-2">
      <li
        v-for="e in engagements"
        :key="e.id"
        class="grid gap-1 rounded-lg border p-3 text-sm"
        :class="e.id === currentId && 'border-primary bg-primary/5'"
        data-testid="property-engagement"
      >
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-medium">{{ enumLabel(t, te, 'types', e.engagement_type) }}</span>
          <span v-if="e.id === currentId" class="font-mono text-xs text-muted-foreground">{{
            engagementReference(e)
          }}</span>
          <RouterLink
            v-else
            :to="{ name: 'agency.engagements.view', params: { id: e.id } }"
            class="rounded-sm font-mono text-xs text-muted-foreground hover:text-foreground hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            >{{ engagementReference(e) }}</RouterLink
          >
          <Badge :variant="statusVariant(e.status)" class="ml-auto">
            {{ enumLabel(t, te, 'statuses', e.status) }}
          </Badge>
        </div>
        <span class="text-xs text-muted-foreground tabular-nums">
          {{ engagementPeriod(e, t, locale) }}
        </span>
        <span class="text-xs text-muted-foreground">
          {{ commissionSummary(e, t, locale, agencyCurrency) }}
        </span>
        <span v-if="e.id === currentId" class="text-xs font-medium text-primary">
          {{ t('engagements.form.existing.thisOne') }}
        </span>
      </li>
    </ul>
    <RouterLink
      v-if="propertyId"
      :to="{ name: 'agency.properties.view', params: { id: propertyId } }"
      class="inline-flex w-fit items-center gap-1 rounded-sm text-sm font-medium text-primary hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    >
      {{ t('engagements.form.existing.openProperty') }}
      <ArrowUpRight class="size-3.5" aria-hidden="true" />
    </RouterLink>
  </Card>
</template>
