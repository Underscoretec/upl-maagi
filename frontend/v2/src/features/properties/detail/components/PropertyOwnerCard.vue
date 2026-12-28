<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Separator } from '@/components/ui/separator'
import { Skeleton } from '@/components/ui/skeleton'
import { initials, ownerDisplayName } from '@/features/owners/display'
import type { ApiOwner } from '@/features/owners/types'
import { formatDate } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import { Card } from '@/components/ui/card'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

/**
 * Who owns the property (GET /owners/{id}) and who manages it at the agency
 * (the property's manager_id, GET /users/{id}). Owners have no photo in the
 * API: their initials stand in for it.
 */
const props = defineProps<{
  owner: ApiOwner | null
  loading: boolean
  /** The agency employee managing the property; null when none is set or known. */
  managerName: string | null
}>()

const { t, locale } = useI18n()

const name = computed(() => (props.owner ? ownerDisplayName(props.owner) : ''))
/** Only digits and "+" go into a tel: link. */
const phoneHref = computed(() =>
  props.owner?.phone ? `tel:${props.owner.phone.replace(/[^\d+]/g, '')}` : null,
)
</script>

<template>
  <Card
    class="flex flex-row flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3"
    :aria-label="t('properties.detail.owner.label')"
    data-testid="property-owner-card"
  >
    <template v-if="owner">
      <div class="flex min-w-0 items-center gap-3">
        <Avatar class="size-10 after:border-0" aria-hidden="true"
          ><AvatarFallback class="bg-primary/10 text-sm font-semibold text-primary">{{
            initials(name)
          }}</AvatarFallback></Avatar
        >
        <div class="grid min-w-0">
          <p class="truncate text-sm font-semibold" data-testid="property-owner-name">{{ name }}</p>
          <p class="text-[0.6875rem] text-muted-foreground">
            {{ t('properties.detail.owner.role') }}
          </p>
        </div>
      </div>

      <Separator orientation="vertical" class="hidden h-8! sm:block" />

      <div class="grid gap-0.5 text-xs">
        <span class="text-[0.6875rem] text-muted-foreground">{{
          t('properties.detail.owner.since')
        }}</span>
        <span class="font-medium">{{ formatDate(owner.created_at, locale) }}</span>
      </div>

      <Separator orientation="vertical" class="hidden h-8! sm:block" />

      <div class="grid min-w-0 gap-0.5 text-xs">
        <a
          v-if="owner.email"
          :href="`mailto:${owner.email}`"
          class="truncate rounded-sm hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >{{ owner.email }}</a
        >
        <a
          v-if="phoneHref"
          :href="phoneHref"
          class="w-fit rounded-sm text-muted-foreground hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >{{ formatPhone(owner.phone ?? '') }}</a
        >
      </div>
    </template>

    <div v-else-if="loading" class="flex items-center gap-3">
      <Skeleton class="size-10 rounded-full" />
      <div class="grid gap-1.5">
        <Skeleton class="h-4 w-32" />
        <Skeleton class="h-3 w-16" />
      </div>
    </div>
    <p v-else class="text-sm text-muted-foreground">{{ t('properties.card.ownerUnknown') }}</p>

    <p
      v-if="managerName"
      class="flex items-center gap-2 text-xs sm:ml-auto"
      data-testid="property-manager"
    >
      <Avatar class="size-6 after:border-0" aria-hidden="true"
        ><AvatarFallback class="text-[0.625rem] font-semibold text-foreground">{{
          initials(managerName)
        }}</AvatarFallback></Avatar
      >
      <span class="text-muted-foreground">{{ t('properties.detail.owner.manager') }}</span>
      <span class="font-medium text-primary">{{ managerName }}</span>
    </p>
  </Card>
</template>
