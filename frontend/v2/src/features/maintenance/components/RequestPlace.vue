<script setup lang="ts">
import { computed, toRef } from 'vue'
import { Building2, FileText, User } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { useRequestPlace } from '../composables/useRequestPlace'
import type { RequestDetail } from '../requests/types'

/** "Property & Renter": the property, its unit, the lease and who reported it. */
const props = defineProps<{ request: RequestDetail }>()

const { t } = useI18n()
const { property, lease } = useRequestPlace(toRef(props, 'request'))

const address = computed(() =>
  [property.value?.address?.street, property.value?.neighborhood, property.value?.city]
    .filter(Boolean)
    .join(', '),
)
const unit = computed(() => props.request.unit || lease.value?.unit_number || '')
const renter = computed(() => props.request.requester || lease.value?.renter_name || '')
const link = 'font-medium text-primary hover:underline focus-visible:underline'
</script>

<template>
  <section class="grid gap-3 rounded-xl border bg-card p-3" data-testid="request-place">
    <h2 class="text-sm font-semibold">{{ t('maintenance.requests.detail.place') }}</h2>
    <div class="flex gap-3 text-table">
      <Building2 class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <div class="grid min-w-0 gap-0.5 wrap-anywhere">
        <RouterLink
          v-if="property"
          :to="{ name: 'agency.properties.view', params: { id: property.id } }"
          :class="link"
        >
          {{ property.title }}
        </RouterLink>
        <span v-else class="font-medium">{{ request.property || '—' }}</span>
        <span v-if="address" class="text-muted-foreground">{{ address }}</span>
        <span v-if="unit">{{ t('maintenance.requests.unit', { unit }) }}</span>
      </div>
    </div>
    <div class="flex gap-3 text-table">
      <FileText class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <RouterLink
        v-if="lease"
        :to="{ name: 'agency.leases.view', params: { id: lease.id } }"
        :class="[link, 'wrap-anywhere']"
      >
        {{ lease.lease_number }}
      </RouterLink>
      <span v-else class="text-muted-foreground">
        {{ t('maintenance.requests.detail.noLease') }}
      </span>
    </div>
    <div class="flex gap-3 text-table">
      <User class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <div v-if="renter" class="grid min-w-0 gap-0.5 wrap-anywhere">
        <RouterLink
          v-if="lease?.renter_id"
          :to="{ name: 'agency.renters.detail', params: { id: lease.renter_id } }"
          :class="link"
        >
          {{ renter }}
        </RouterLink>
        <span v-else class="font-medium">{{ renter }}</span>
        <span v-if="request.email" class="text-muted-foreground">{{ request.email }}</span>
        <span v-if="request.phone" class="text-muted-foreground">{{ request.phone }}</span>
      </div>
      <span v-else class="text-muted-foreground">
        {{ t('maintenance.requests.detail.noRenter') }}
      </span>
    </div>
  </section>
</template>
