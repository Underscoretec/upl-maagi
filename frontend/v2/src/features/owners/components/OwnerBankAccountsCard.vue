<script setup lang="ts">
import {
  BadgeCheck,
  Eye,
  EyeOff,
  History,
  Landmark,
  LoaderCircle,
  MoreHorizontal,
  Pencil,
  Plus,
  ShieldCheck,
  Trash2,
  TriangleAlert,
} from '@lucide/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate } from '@/lib/format'
import { REVEAL_SECONDS, numberChangedRecently } from '../composables/useOwnerBankTools'
import type { OwnerBankAccountMasked, OwnerPaymentDestination } from '../types'
import OwnerDetailSection from './OwnerDetailSection.vue'

/**
 * The owner's bank accounts, masked (last digits only), with what the user may
 * do on each: show the numbers in clear for a minute, see the change history,
 * edit, mark verified, delete. Each action is offered only with its
 * permission; the API checks every call again. Inactive (deleted) accounts
 * are not listed.
 */
const props = defineProps<{
  accounts: OwnerBankAccountMasked[]
  loading: boolean
  errorKey: string | null
  /** owners:write: add, edit, delete. */
  canEdit: boolean
  /** financial:update: numbers in clear. */
  canReveal?: boolean
  /** financial:update: mark verified. */
  canVerify?: boolean
  /** financial:read: history and the verified badges. */
  canViewHistory?: boolean
  /** Verified status and number changes, by account id. */
  status?: ReadonlyMap<string, OwnerPaymentDestination>
  /** The account whose numbers are shown, and those numbers (text only). */
  revealedId?: string | null
  revealed?: Readonly<Record<string, string>> | null
  revealing?: boolean
  revealErrorKey?: string | null
  /** A write is running: the actions wait. */
  busy?: boolean
}>()
const emit = defineEmits<{
  add: []
  retry: []
  edit: [account: OwnerBankAccountMasked]
  remove: [account: OwnerBankAccountMasked]
  verify: [account: OwnerBankAccountMasked]
  history: [account: OwnerBankAccountMasked]
  reveal: [accountId: string]
  hide: []
}>()

const { t, locale } = useI18n()

const active = computed(() => props.accounts.filter((account) => account.is_active))

/** "Holder · XOF": only what the masked response holds. The number follows, with its eye. */
const detail = (account: OwnerBankAccountMasked) =>
  [account.account_name, account.currency].filter(Boolean).join(' · ')

/** The full number once revealed for this account, else the masked one. */
const numberOf = (account: OwnerBankAccountMasked) => {
  if (props.revealedId === account.id && props.revealed?.account_number) {
    return props.revealed.account_number
  }
  return account.account_number_last4 ? `•••• ${account.account_number_last4}` : ''
}
const isRevealed = (account: OwnerBankAccountMasked) => props.revealedId === account.id
/** The eye: show this account's numbers, or hide them again. */
const toggle = (account: OwnerBankAccountMasked) =>
  isRevealed(account) ? emit('hide') : emit('reveal', account.id)

/**
 * The other fields of a revealed account, in this order (the account number
 * shows in place of the masked one); anything else is not shown.
 */
const REVEALED_FIELDS = [
  'iban',
  'swift_code',
  'bank_code',
  'routing_number',
  'branch_code',
  'rib_key',
  'phone',
] as const
const revealedRows = computed(() =>
  REVEALED_FIELDS.filter((key) => props.revealed?.[key]).map((key) => ({
    key,
    value: props.revealed![key]!,
  })),
)

const statusOf = (account: OwnerBankAccountMasked) => props.status?.get(account.id)
/** The "…" menu; showing the numbers is the eye next to the number. */
const hasActions = computed(() => props.canEdit || props.canVerify || props.canViewHistory)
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
      <Alert
        v-if="revealErrorKey"
        variant="destructive"
        role="alert"
        data-testid="owner-bank-reveal-error"
      >
        <AlertDescription>{{ t(revealErrorKey) }}</AlertDescription>
      </Alert>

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
          class="grid gap-2 rounded-lg border p-2.5 text-sm"
          data-testid="owner-bank-row"
        >
          <div class="flex flex-wrap items-center gap-3">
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
                <Badge
                  v-if="statusOf(account)?.verified"
                  variant="success"
                  data-testid="owner-bank-verified"
                >
                  <BadgeCheck aria-hidden="true" />{{ t('owners.bank.verified') }}
                </Badge>
                <!-- A number changed lately is worth a second look before paying into it. -->
                <Badge
                  v-if="numberChangedRecently(statusOf(account)?.number_changed_at)"
                  variant="warning"
                  :title="
                    t('owners.bank.numberChangedOn', {
                      date: formatDate(statusOf(account)!.number_changed_at!, locale),
                    })
                  "
                  data-testid="owner-bank-number-changed"
                >
                  <TriangleAlert aria-hidden="true" />{{ t('owners.bank.numberChanged') }}
                </Badge>
              </div>
              <div
                class="flex min-w-0 flex-wrap items-center gap-x-1 text-xs text-muted-foreground"
              >
                <span class="truncate">{{ detail(account) }}</span>
                <template v-if="numberOf(account)">
                  <span v-if="detail(account)" aria-hidden="true">·</span>
                  <span
                    class="tabular-nums"
                    :class="
                      isRevealed(account) && !revealing && 'font-mono text-foreground select-all'
                    "
                    data-testid="owner-bank-shown-number"
                    >{{ numberOf(account) }}</span
                  >
                  <!-- The eye: numbers in clear for this account, on request (financial:update). -->
                  <Button
                    v-if="canReveal"
                    variant="ghost"
                    size="icon-xs"
                    class="text-muted-foreground"
                    :disabled="busy || (isRevealed(account) && revealing)"
                    :aria-pressed="isRevealed(account)"
                    :aria-label="
                      isRevealed(account)
                        ? t('owners.bank.actions.hide')
                        : t('owners.bank.actions.reveal')
                    "
                    :title="
                      isRevealed(account)
                        ? t('owners.bank.actions.hide')
                        : t('owners.bank.actions.reveal')
                    "
                    data-testid="owner-bank-eye"
                    @click="toggle(account)"
                  >
                    <LoaderCircle
                      v-if="isRevealed(account) && revealing"
                      class="animate-spin"
                      aria-hidden="true"
                    />
                    <EyeOff v-else-if="isRevealed(account)" aria-hidden="true" />
                    <Eye v-else aria-hidden="true" />
                  </Button>
                </template>
              </div>
            </div>

            <DropdownMenu v-if="hasActions">
              <DropdownMenuTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :disabled="busy"
                  :aria-label="
                    t('owners.bank.actions.menu', {
                      name: account.bank_name || account.account_name,
                    })
                  "
                  data-testid="owner-bank-menu"
                >
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="min-w-52">
                <DropdownMenuItem
                  v-if="canViewHistory"
                  data-testid="owner-bank-history"
                  @select="emit('history', account)"
                >
                  <History />{{ t('owners.bank.actions.history') }}
                </DropdownMenuItem>
                <DropdownMenuItem
                  v-if="canEdit"
                  data-testid="owner-bank-edit"
                  @select="emit('edit', account)"
                >
                  <Pencil />{{ t('owners.bank.actions.edit') }}
                </DropdownMenuItem>
                <DropdownMenuItem
                  v-if="canVerify && !statusOf(account)?.verified"
                  data-testid="owner-bank-verify"
                  @select="emit('verify', account)"
                >
                  <ShieldCheck />{{ t('owners.bank.actions.verify') }}
                </DropdownMenuItem>
                <template v-if="canEdit">
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    variant="destructive"
                    data-testid="owner-bank-delete"
                    @select="emit('remove', account)"
                  >
                    <Trash2 />{{ t('owners.bank.actions.delete') }}
                  </DropdownMenuItem>
                </template>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <!-- The other numbers in clear (IBAN, SWIFT…), for this account only, until hidden. -->
          <div
            v-if="revealedId === account.id && !revealing && revealed"
            class="grid gap-2 rounded-md bg-muted/50 p-2.5"
            aria-live="polite"
            data-testid="owner-bank-revealed"
          >
            <dl v-if="revealedRows.length > 0" class="grid gap-1 sm:grid-cols-2">
              <div v-for="row in revealedRows" :key="row.key" class="grid min-w-0">
                <dt class="text-xs text-muted-foreground">
                  {{ t(`owners.bank.revealed.${row.key}`) }}
                </dt>
                <dd class="font-mono text-sm break-all select-all">{{ row.value }}</dd>
              </div>
            </dl>
            <p v-else-if="!revealed.account_number" class="text-xs text-muted-foreground">
              {{ t('owners.bank.revealedEmpty') }}
            </p>
            <p class="text-xs text-muted-foreground">
              {{ t('owners.bank.revealedHint', { seconds: REVEAL_SECONDS }) }}
            </p>
          </div>
        </li>
      </ul>

      <Button
        v-if="canEdit"
        variant="outline"
        class="w-full text-muted-foreground"
        :disabled="busy"
        data-testid="owner-bank-add"
        @click="emit('add')"
      >
        <Plus aria-hidden="true" />
        {{ t('owners.detail.bank.add') }}
      </Button>
    </template>
  </OwnerDetailSection>
</template>
