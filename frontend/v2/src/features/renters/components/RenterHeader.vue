<script setup lang="ts">
import { computed } from 'vue'
import { BadgeCheck, Ellipsis, LoaderCircle, Pencil, Plus, ReceiptText, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import CopyChip from '@/components/CopyChip.vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import { initialsOf } from '@/lib/initials'
import {
  renterDisplayName,
  renterEnumLabel,
  renterStatusVariant,
  renterVerificationVariant,
} from '../display'
import type { ApiRenter } from '../types'

const props = defineProps<{ renter: ApiRenter; verifying?: boolean }>()
const emit = defineEmits<{ verify: []; delete: [] }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()

const name = computed(() => renterDisplayName(props.renter))
const verification = computed(() => props.renter.verification_status || 'pending')
const canVerify = computed(
  () =>
    auth.can('renters:write') &&
    verification.value !== 'verified' &&
    props.renter.status === 'active',
)
// New Lease offers active renters only.
const canLease = computed(() => auth.can('leases:create') && props.renter.status === 'active')
</script>

<template>
  <header class="flex flex-wrap items-center justify-between gap-4">
    <div class="flex min-w-0 items-center gap-3">
      <Avatar class="size-12 rounded-lg after:rounded-lg" aria-hidden="true">
        <AvatarFallback class="rounded-lg bg-muted font-semibold">{{
          initialsOf(name)
        }}</AvatarFallback>
      </Avatar>
      <div class="grid min-w-0 gap-1">
        <h1 class="truncate text-xl font-semibold" data-testid="renter-name">{{ name }}</h1>
        <div class="flex flex-wrap items-center gap-1.5">
          <CopyChip v-if="renter.renter_code" :value="renter.renter_code" />
          <Badge variant="muted">{{ renterEnumLabel(t, te, 'types', renter.renter_type) }}</Badge>
          <Badge :variant="renterStatusVariant(renter.status)">
            {{ renterEnumLabel(t, te, 'statuses', renter.status) }}
          </Badge>
          <Badge :variant="renterVerificationVariant(verification)">
            {{ renterEnumLabel(t, te, 'verification', verification) }}
          </Badge>
        </div>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button
        v-if="canVerify"
        variant="outline"
        shape="pill"
        :disabled="verifying"
        data-testid="verify-renter"
        @click="emit('verify')"
      >
        <LoaderCircle v-if="verifying" class="animate-spin" aria-hidden="true" />
        <BadgeCheck v-else aria-hidden="true" />
        {{ t('renters.detail.verify') }}
      </Button>
      <Button v-if="auth.can('agency_financials:view')" as-child variant="outline" shape="pill">
        <RouterLink
          :to="{ name: 'agency.renters.statement', params: { locale, id: renter.id } }"
          data-testid="renter-statement"
        >
          <ReceiptText aria-hidden="true" />{{ t('renters.statement.title') }}
        </RouterLink>
      </Button>
      <Button v-if="auth.can('renters:write')" as-child variant="outline" shape="pill">
        <RouterLink
          :to="{ name: 'agency.renters.edit', params: { locale, id: renter.id } }"
          data-testid="edit-renter"
        >
          <Pencil aria-hidden="true" />{{ t('renters.detail.edit') }}
        </RouterLink>
      </Button>
      <Button v-if="canLease" as-child shape="pill">
        <RouterLink
          :to="{ name: 'agency.leases.new', params: { locale }, query: { renterId: renter.id } }"
          data-testid="renter-new-lease"
        >
          <Plus aria-hidden="true" />
          {{ t('renters.actions.newLease') }}
        </RouterLink>
      </Button>
      <DropdownMenu v-if="auth.can('renters:delete')">
        <DropdownMenuTrigger as-child>
          <Button
            variant="outline"
            shape="pill"
            size="icon"
            :aria-label="t('renters.detail.more')"
            data-testid="renter-more"
          >
            <Ellipsis aria-hidden="true" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem
            variant="destructive"
            data-testid="delete-renter"
            @select="emit('delete')"
          >
            <Trash2 aria-hidden="true" />
            {{ t('renters.detail.delete') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </header>
</template>
