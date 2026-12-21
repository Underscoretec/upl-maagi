<script setup lang="ts">
import { Landmark, Plus } from '@lucide/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import ComingSoonButton from '@/components/ComingSoonButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { OwnerBankAccountMasked } from '../types'
import OwnerDetailSection from './OwnerDetailSection.vue'

/**
 * The owner's bank accounts, masked (last digits only). Approve and reject per
 * account are in the design but have no API yet, so they are disabled.
 * Inactive (deleted) accounts are not listed.
 */
const props = defineProps<{
  accounts: OwnerBankAccountMasked[]
  loading: boolean
  errorKey: string | null
  canEdit: boolean
}>()
const emit = defineEmits<{ add: []; retry: [] }>()

const { t } = useI18n()

const active = computed(() => props.accounts.filter((account) => account.is_active))

/** "XOF · •••• 4821": only what the masked response holds. */
const detail = (account: OwnerBankAccountMasked) =>
  [
    account.account_name,
    account.currency,
    account.account_number_last4 ? `•••• ${account.account_number_last4}` : '',
  ]
    .filter(Boolean)
    .join(' · ')
</script>

<template>
  <OwnerDetailSection :title="t('owners.detail.bank.title')" sensitive>
    <div v-if="loading" class="grid gap-2" data-testid="owner-bank-loading">
      <Skeleton class="h-14 rounded-lg" />
      <Skeleton class="h-14 rounded-lg" />
    </div>

    <Alert v-else-if="errorKey" variant="destructive" role="alert" data-testid="owner-bank-error">
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <p
        v-if="active.length === 0"
        class="text-sm text-muted-foreground"
        data-testid="owner-bank-empty"
      >
        {{ t('owners.detail.bank.empty') }}
      </p>
      <ul v-else class="grid gap-2">
        <li
          v-for="account in active"
          :key="account.id"
          class="flex flex-wrap items-center gap-3 rounded-lg border p-2.5 text-sm"
          data-testid="owner-bank-row"
        >
          <span
            class="grid size-8 shrink-0 place-items-center rounded-md border text-muted-foreground"
            aria-hidden="true"
          >
            <Landmark class="size-4" />
          </span>
          <div class="grid min-w-0 flex-1 gap-0.5">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="truncate font-medium">{{
                account.bank_name || account.account_name
              }}</span>
              <Badge v-if="account.is_primary" variant="info">{{
                t('owners.detail.bank.primary')
              }}</Badge>
              <Badge v-if="account.account_type === 'mobile_money'" variant="muted">
                {{ t('owners.bank.types.mobile_money') }}
              </Badge>
            </div>
            <span class="truncate text-xs text-muted-foreground">{{ detail(account) }}</span>
          </div>
          <div v-if="canEdit" class="flex items-center gap-1.5">
            <ComingSoonButton variant="solid-primary">{{
              t('owners.detail.approve')
            }}</ComingSoonButton>
            <ComingSoonButton variant="outline-destructive">{{
              t('owners.detail.reject')
            }}</ComingSoonButton>
          </div>
        </li>
      </ul>

      <Button
        v-if="canEdit"
        variant="outline"
        class="w-full text-muted-foreground"
        data-testid="owner-bank-add"
        @click="emit('add')"
      >
        <Plus aria-hidden="true" />
        {{ t('owners.detail.bank.add') }}
      </Button>
    </template>
  </OwnerDetailSection>
</template>
