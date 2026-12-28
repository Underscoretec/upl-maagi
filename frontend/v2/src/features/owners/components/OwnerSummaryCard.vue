<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import CopyButton from '@/components/CopyButton.vue'
import CopyChip from '@/components/CopyChip.vue'
import { Badge } from '@/components/ui/badge'
import { formatDate } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import {
  detailTypeVariant,
  salutationCode,
  detailVerificationVariant,
  initials,
  ownerDisplayName,
  statusVariant,
  typeVariant,
  verificationVariant,
} from '../display'
import type { ApiOwner } from '../types'
import { Card } from '@/components/ui/card'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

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
const title = computed(() => salutationCode(props.owner.salutation))
const managerTitle = computed(() => salutationCode(props.owner.manager_salutation))
/** "Mrs Yao Kouadio": the title, when there is one, then the name. */
const managerLabel = computed(() =>
  [
    managerTitle.value ? t(`owners.salutations.${managerTitle.value}`) : '',
    props.owner.manager_name,
  ]
    .filter(Boolean)
    .join(' '),
)
const label = (group: string, value: string) =>
  te(`owners.${group}.${value}`) ? t(`owners.${group}.${value}`) : value
</script>

<template>
  <div class="grid gap-4" data-testid="owner-summary">
    <Card class="flex flex-row flex-wrap items-start gap-3 p-4">
      <Avatar class="size-12 rounded-lg after:rounded-lg" aria-hidden="true"
        ><AvatarFallback class="rounded-lg bg-transparent text-sm font-medium text-foreground">{{
          initials(name)
        }}</AvatarFallback></Avatar
      >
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
    </Card>

    <Card class="grid gap-3 p-4">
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
        <div v-if="title" class="grid gap-1">
          <dt class="text-xs text-muted-foreground uppercase">
            {{ t('owners.summary.salutation') }}
          </dt>
          <dd data-testid="owner-salutation">{{ t(`owners.salutations.${title}`) }}</dd>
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
    </Card>

    <Card class="grid gap-3 p-4">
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
            <span>{{ owner.phone ? formatPhone(owner.phone) : '—' }}</span>
            <CopyButton v-if="owner.phone" :value="owner.phone" />
          </dd>
        </div>
      </dl>
      <div v-if="owner.manager_name" class="grid gap-2">
        <span class="text-xs text-muted-foreground uppercase">
          {{ t('owners.summary.manager') }}
        </span>
        <div class="flex flex-wrap items-center gap-3 rounded-lg border p-2.5 text-sm">
          <Avatar class="size-8 rounded-md after:rounded-md" aria-hidden="true"
            ><AvatarFallback
              class="rounded-md bg-transparent text-xs font-medium text-foreground"
              >{{ initials(owner.manager_name) }}</AvatarFallback
            ></Avatar
          >
          <span class="min-w-0 font-medium wrap-break-word" data-testid="owner-manager-name">{{
            managerLabel
          }}</span>
          <span class="text-xs text-muted-foreground uppercase">
            {{ t('owners.summary.managerHint') }}
          </span>
          <span class="ml-auto"><slot name="manager-actions" /></span>
        </div>
      </div>
    </Card>
  </div>
</template>
