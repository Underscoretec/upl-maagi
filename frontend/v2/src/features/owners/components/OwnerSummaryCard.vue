<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import CopyButton from '@/components/CopyButton.vue'
import CopyChip from '@/components/CopyChip.vue'
import { Badge } from '@/components/ui/badge'
import { formatDate } from '@/lib/format'
import {
  detailTypeVariant,
  detailVerificationVariant,
  initials,
  ownerDisplayName,
  statusVariant,
  typeVariant,
  verificationVariant,
} from '../display'
import type { ApiOwner } from '../types'

/**
 * One owner at a glance: name, code, type and verification, then the summary
 * and contact details. The `actions` slot sits next to the name (e.g. Edit),
 * `manager-actions` next to the manager's name.
 */
const props = defineProps<{
  owner: ApiOwner
  /** The details page's tag colours (Badge tag-* variants, blue code chip). */ tagged?: boolean
}>()

const { t, te, locale } = useI18n()

const name = computed(() => ownerDisplayName(props.owner))
const label = (group: string, value: string) =>
  te(`owners.${group}.${value}`) ? t(`owners.${group}.${value}`) : value
</script>

<template>
  <div class="grid gap-4" data-testid="owner-summary">
    <section
      class="flex flex-wrap items-start gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
    >
      <span
        class="grid size-12 shrink-0 place-items-center rounded-lg border text-sm font-medium"
        aria-hidden="true"
      >
        {{ initials(name) }}
      </span>
      <div class="grid min-w-0 flex-1 basis-40 gap-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="min-w-0 text-base font-medium wrap-break-word sm:truncate">{{ name }}</h3>
          <CopyChip
            v-if="owner.owner_code"
            :value="owner.owner_code"
            :tone="tagged ? 'info' : 'default'"
          />
        </div>
        <div class="flex flex-wrap gap-1.5">
          <Badge
            :variant="tagged ? detailTypeVariant(owner.owner_type) : typeVariant(owner.owner_type)"
          >
            {{ label('types', owner.owner_type) }}
          </Badge>
          <Badge
            v-if="owner.verification_status"
            :variant="
              tagged
                ? detailVerificationVariant(owner.verification_status)
                : verificationVariant(owner.verification_status)
            "
          >
            {{ label('verification', owner.verification_status) }}
          </Badge>
        </div>
      </div>
      <slot name="actions" />
    </section>

    <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
      <h4 class="text-sm font-medium">{{ t('owners.summary.title') }}</h4>
      <dl class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
        <div class="grid gap-1">
          <dt class="text-xs text-muted-foreground uppercase">{{ t('owners.summary.type') }}</dt>
          <dd>{{ label('types', owner.owner_type) }}</dd>
        </div>
        <div class="grid gap-1">
          <dt class="text-xs text-muted-foreground uppercase">{{ t('owners.summary.status') }}</dt>
          <dd>
            <Badge :variant="statusVariant(owner.status)">
              {{ label('statuses', owner.status) }}
            </Badge>
          </dd>
        </div>
        <div class="grid gap-1">
          <dt class="text-xs text-muted-foreground uppercase">{{ t('owners.summary.code') }}</dt>
          <dd>{{ owner.owner_code || '—' }}</dd>
        </div>
        <div class="grid gap-1">
          <dt class="text-xs text-muted-foreground uppercase">
            {{ t('owners.summary.updated') }}
          </dt>
          <dd>{{ formatDate(owner.updated_at ?? owner.created_at, locale) || '—' }}</dd>
        </div>
      </dl>
    </section>

    <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
      <h4 class="text-sm font-medium">{{ t('owners.summary.contact') }}</h4>
      <dl class="grid gap-3 text-sm sm:grid-cols-2">
        <div class="grid min-w-0 gap-1">
          <dt class="text-xs text-muted-foreground uppercase">{{ t('owners.summary.email') }}</dt>
          <dd class="flex min-w-0 items-center gap-2">
            <span class="truncate">{{ owner.email }}</span>
            <CopyButton v-if="owner.email" :value="owner.email" />
          </dd>
        </div>
        <div class="grid gap-1">
          <dt class="text-xs text-muted-foreground uppercase">{{ t('owners.summary.phone') }}</dt>
          <dd class="flex items-center gap-2">
            <span>{{ owner.phone || '—' }}</span>
            <CopyButton v-if="owner.phone" :value="owner.phone" />
          </dd>
        </div>
      </dl>
      <div v-if="owner.manager_name" class="grid gap-2">
        <span class="text-xs text-muted-foreground uppercase">
          {{ t('owners.summary.manager') }}
        </span>
        <div class="flex flex-wrap items-center gap-3 rounded-lg border p-2.5 text-sm">
          <span
            class="grid size-8 place-items-center rounded-md border text-xs font-medium"
            aria-hidden="true"
          >
            {{ initials(owner.manager_name) }}
          </span>
          <span class="min-w-0 font-medium wrap-break-word">{{ owner.manager_name }}</span>
          <span class="text-xs text-muted-foreground uppercase">
            {{ t('owners.summary.managerHint') }}
          </span>
          <span class="ml-auto"><slot name="manager-actions" /></span>
        </div>
      </div>
    </section>
  </div>
</template>
