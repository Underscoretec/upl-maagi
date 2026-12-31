<script setup lang="ts">
import { ArrowUpRight, Mail, Phone } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import CopyButton from '@/components/CopyButton.vue'
import { Card } from '@/components/ui/card'
import { useAuthStore } from '@/features/auth/store'
import { formatDate } from '@/lib/format'
import type { ApiLease } from '../types'

/**
 * Who and what the lease is about: the renter with their contact, the
 * property and unit, the engagement it runs under; then when it was recorded.
 * The renter's name opens their page.
 */
defineProps<{ lease: ApiLease }>()

const { t, locale } = useI18n()
const auth = useAuthStore()
const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '—')
const linkClass =
  'inline-flex max-w-full items-center gap-1 rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none'
</script>

<template>
  <Card class="gap-3 p-4 sm:p-6" data-testid="lease-renter">
    <h2 class="text-base font-medium">{{ t('leases.detail.sections.renter') }}</h2>
    <dl v-if="lease.renter_name || lease.renter_code" class="grid grid-cols-1 gap-3 text-sm">
      <div class="grid gap-0.5">
        <dt class="sr-only">{{ t('leases.detail.parties.name') }}</dt>
        <dd class="font-medium" data-testid="lease-renter-name">
          <RouterLink
            v-if="lease.renter_id && lease.renter_name && auth.can('renters:read')"
            :to="{ name: 'agency.renters.detail', params: { locale, id: lease.renter_id } }"
            :class="linkClass"
          >
            <span class="truncate">{{ lease.renter_name }}</span>
            <ArrowUpRight class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
          </RouterLink>
          <template v-else>{{ lease.renter_name || '—' }}</template>
        </dd>
        <dd v-if="lease.renter_code" class="font-mono text-xs text-muted-foreground">
          {{ lease.renter_code }}
        </dd>
      </div>
      <div v-if="lease.renter_email" class="flex items-center gap-2">
        <dt>
          <Mail class="size-4 text-muted-foreground" aria-hidden="true" />
          <span class="sr-only">{{ t('leases.detail.parties.email') }}</span>
        </dt>
        <dd class="flex min-w-0 items-center gap-2">
          <a :href="`mailto:${lease.renter_email}`" class="truncate hover:underline">{{
            lease.renter_email
          }}</a>
          <CopyButton :value="lease.renter_email" />
        </dd>
      </div>
      <div v-if="lease.renter_phone" class="flex items-center gap-2">
        <dt>
          <Phone class="size-4 text-muted-foreground" aria-hidden="true" />
          <span class="sr-only">{{ t('leases.detail.parties.phone') }}</span>
        </dt>
        <dd class="flex min-w-0 items-center gap-2 tabular-nums">
          <a :href="`tel:${lease.renter_phone}`" class="truncate hover:underline">{{
            lease.renter_phone
          }}</a>
          <CopyButton :value="lease.renter_phone" />
        </dd>
      </div>
    </dl>
    <p v-else class="text-sm text-muted-foreground" data-testid="lease-no-renter">
      {{ t('leases.detail.parties.noRenter') }}
    </p>
  </Card>

  <Card class="gap-3 p-4 sm:p-6" data-testid="lease-property">
    <h2 class="text-base font-medium">{{ t('leases.detail.sections.property') }}</h2>
    <dl class="grid grid-cols-1 gap-3 text-sm">
      <div class="grid gap-0.5">
        <dt class="text-muted-foreground">{{ t('leases.columns.property') }}</dt>
        <dd class="grid grid-cols-1 justify-items-start gap-0.5">
          <RouterLink
            :to="{ name: 'agency.properties.view', params: { id: lease.property_id } }"
            :class="linkClass"
            data-testid="lease-detail-property-link"
          >
            <span class="truncate">{{
              lease.property_name || t('leases.table.untitledProperty')
            }}</span>
            <ArrowUpRight class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
          </RouterLink>
          <span v-if="lease.property_code" class="font-mono text-xs text-muted-foreground">
            {{ lease.property_code }}
          </span>
        </dd>
      </div>
      <div v-if="lease.unit_number" class="grid gap-0.5">
        <dt class="text-muted-foreground">{{ t('leases.detail.parties.unit') }}</dt>
        <dd class="font-medium" data-testid="lease-unit">{{ lease.unit_number }}</dd>
      </div>
      <div v-if="lease.engagement_id" class="grid gap-0.5">
        <dt class="text-muted-foreground">{{ t('leases.detail.parties.engagement') }}</dt>
        <dd>
          <RouterLink
            :to="{ name: 'agency.engagements.view', params: { id: lease.engagement_id } }"
            :class="linkClass"
            data-testid="lease-engagement-link"
          >
            {{ t('leases.detail.parties.openEngagement') }}
            <ArrowUpRight class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
          </RouterLink>
        </dd>
      </div>
    </dl>
  </Card>

  <Card class="gap-3 p-4 sm:p-6" data-testid="lease-record">
    <h2 class="text-base font-medium">{{ t('leases.detail.sections.record') }}</h2>
    <dl class="grid grid-cols-1 gap-3 text-sm">
      <div class="flex justify-between gap-3">
        <dt class="text-muted-foreground">{{ t('leases.detail.created') }}</dt>
        <dd class="tabular-nums">{{ day(lease.created_at) }}</dd>
      </div>
      <div class="flex justify-between gap-3">
        <dt class="text-muted-foreground">{{ t('leases.detail.updated') }}</dt>
        <dd class="tabular-nums">{{ day(lease.updated_at) }}</dd>
      </div>
    </dl>
  </Card>
</template>
