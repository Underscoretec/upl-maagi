<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import CopyChip from '@/components/CopyChip.vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { formatDate, formatNumber } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import { engagementKindsOf, ownerContactLine, type OwnerColumn } from '../columns'
import { initials, statusVariant, typeVariant } from '../display'
import type { ApiOwner } from '../types'

/** One cell of the owners table. */
const props = defineProps<{ owner: ApiOwner; name: string; column: OwnerColumn }>()
const { t, te, locale } = useI18n()

const contact = computed(() => ownerContactLine(props.owner))
/** A label for a known value, or the raw value for one the app does not know yet. */
const label = (key: string, value: string) => (te(`${key}.${value}`) ? t(`${key}.${value}`) : value)
</script>

<template>
  <div v-if="column === 'name'" class="flex min-w-48 items-center gap-3">
    <Avatar class="size-9 rounded-md after:rounded-md" aria-hidden="true">
      <AvatarFallback class="rounded-md bg-background text-xs font-semibold text-foreground">
        {{ initials(name) }}
      </AvatarFallback>
    </Avatar>
    <div class="grid min-w-0">
      <!-- The name opens the owner, like the reference of an engagement. -->
      <RouterLink
        :to="{ name: 'agency.owners.detail', params: { id: owner.id } }"
        class="max-w-52 truncate rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        :title="name"
        data-testid="owner-name-link"
        >{{ name }}</RouterLink
      >
      <span class="max-w-52 truncate text-xs text-muted-foreground" :title="owner.email">
        {{ owner.email }}
      </span>
    </div>
  </div>
  <template v-else-if="column === 'code'">
    <CopyChip v-if="owner.owner_code" :value="owner.owner_code" />
    <span v-else class="text-muted-foreground">—</span>
  </template>
  <Badge v-else-if="column === 'type'" :variant="typeVariant(owner.owner_type)">
    {{ label('owners.types', owner.owner_type) }}
  </Badge>
  <div v-else-if="column === 'contact'" class="grid min-w-36" data-testid="owner-contact-cell">
    <template v-if="contact.kind !== 'none'">
      <span class="max-w-48 truncate" :title="contact.name">
        {{ contact.salutation ? `${label('owners.salutations', contact.salutation)} ` : '' }}{{ contact.name }}
      </span>
      <span v-if="contact.kind === 'self'" class="text-xs text-muted-foreground">
        {{ t('owners.table.ownContact') }}
      </span>
      <span v-else-if="contact.phone" class="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
        {{ formatPhone(contact.phone) }}
      </span>
    </template>
    <span v-else class="text-sm text-warning">{{ t('owners.table.noContact') }}</span>
  </div>
  <span v-else-if="column === 'phone'" class="whitespace-nowrap tabular-nums">
    {{ owner.phone ? formatPhone(owner.phone) : '—' }}
  </span>
  <span v-else-if="column === 'properties'" class="tabular-nums">
    {{ formatNumber(owner.properties_count ?? 0, locale) }}
  </span>
  <div v-else-if="column === 'engagements'" class="flex flex-wrap gap-1">
    <Badge v-for="kind in engagementKindsOf(owner)" :key="kind" variant="outline">
      {{ t(`owners.engagementKinds.${kind}`) }}
    </Badge>
    <span v-if="!engagementKindsOf(owner).length" class="text-muted-foreground">—</span>
  </div>
  <template v-else-if="column === 'payout'">
    <Badge v-if="owner.has_payout_account" variant="success">{{ t('owners.table.payoutSet') }}</Badge>
    <Badge v-else-if="owner.has_payout_account === false" variant="warning">
      {{ t('owners.table.payoutMissing') }}
    </Badge>
    <span v-else class="text-muted-foreground">—</span>
  </template>
  <Badge v-else-if="column === 'status'" :variant="statusVariant(owner.status)">
    {{ label('owners.statuses', owner.status) }}
  </Badge>
  <span v-else-if="column === 'created'" class="whitespace-nowrap tabular-nums">
    {{ owner.created_at ? formatDate(owner.created_at, locale) : '—' }}
  </span>
</template>
