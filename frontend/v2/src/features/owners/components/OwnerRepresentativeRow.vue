<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatDate } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import { useOwnerCountryLists } from '../create/composables/useOwnerCountryLists'
import type { OwnerRepresentative } from '../types'

/** One person in the owner's representatives card, with what the user may do to them. */
defineProps<{
  rep: OwnerRepresentative
  /** The display name, title included. */
  name: string
  canEdit: boolean
  canApprove: boolean
  pending: boolean
}>()
defineEmits<{
  edit: []
  change: [kind: 'primary' | 'verify' | 'reject']
  remove: []
}>()

const { t, te, locale } = useI18n()
const { capacityLabel } = useOwnerCountryLists()

const label = (group: 'roles' | 'status', value: string) =>
  te(`owners.representatives.${group}.${value}`)
    ? t(`owners.representatives.${group}.${value}`)
    : value
const statusVariant = (status: string) =>
  status === 'verified' ? 'success' : status === 'rejected' ? 'destructive' : 'muted'
const lineOf = (rep: OwnerRepresentative) =>
  [
    rep.capacity ? capacityLabel(rep.capacity) : '',
    rep.phone ? formatPhone(rep.phone) : '',
    rep.email,
    rep.effective_from &&
      t('owners.representatives.since', { date: formatDate(rep.effective_from, locale.value) }),
    rep.effective_to &&
      t('owners.representatives.until', { date: formatDate(rep.effective_to, locale.value) }),
  ]
    .filter(Boolean)
    .join(' · ')
const r = (key: string) => t(`owners.representatives.${key}`)
</script>

<template>
  <li
    class="flex flex-wrap items-center justify-between gap-3 px-3 py-2.5"
    data-testid="representative"
  >
    <div class="grid min-w-0 gap-0.5">
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="text-sm font-medium" data-testid="representative-name">{{ name }}</span>
        <Badge variant="muted">{{ label('roles', rep.role) }}</Badge>
        <Badge v-if="rep.is_primary" variant="info">{{ r('primary') }}</Badge>
        <Badge
          :variant="statusVariant(rep.verification_status ?? '')"
          data-testid="representative-status"
        >
          {{ label('status', rep.verification_status || 'unverified') }}
        </Badge>
      </div>
      <span class="text-xs break-words text-muted-foreground">{{ lineOf(rep) }}</span>
    </div>
    <div v-if="canEdit || canApprove" class="flex flex-wrap gap-1">
      <template v-if="canEdit">
        <Button type="button" variant="ghost" size="sm" @click="$emit('edit')">
          {{ r('edit') }}
        </Button>
        <Button
          v-if="!rep.is_primary"
          type="button"
          variant="ghost"
          size="sm"
          :disabled="pending"
          @click="$emit('change', 'primary')"
        >
          {{ r('makePrimary') }}
        </Button>
      </template>
      <template v-if="canApprove">
        <Button
          v-if="rep.verification_status !== 'verified'"
          type="button"
          variant="ghost"
          size="sm"
          :disabled="pending"
          data-testid="representative-verify"
          @click="$emit('change', 'verify')"
        >
          {{ r('verify') }}
        </Button>
        <Button
          v-if="rep.verification_status !== 'rejected'"
          type="button"
          variant="ghost"
          size="sm"
          :disabled="pending"
          @click="$emit('change', 'reject')"
        >
          {{ r('reject') }}
        </Button>
      </template>
      <Button
        v-if="canEdit"
        type="button"
        variant="ghost"
        size="sm"
        class="text-destructive"
        @click="$emit('remove')"
      >
        {{ r('remove') }}
      </Button>
    </div>
  </li>
</template>
