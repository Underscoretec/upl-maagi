<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import {
  CircleAlert,
  Eye,
  EyeOff,
  History,
  Landmark,
  LoaderCircle,
  Plus,
  Smartphone,
  Trash2,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { BankHistoryDialog, getBankAccountDetails, getBankAccountHistory } from '@/features/owners'
import {
  DestinationDialog,
  listDestinations,
  numberTail,
  payoutKeys,
  type PaymentDestination,
} from '@/features/payouts'
import { makePrimaryAccount, removeAccount, vendorKeys } from '../api'
import { accountErrorKey } from '../errors'

/**
 * The accounts a vendor can be paid into (payment destinations, shared with
 * Payouts). Numbers arrive masked. A number shown in full is kept here only,
 * never in the query cache, and is gone when the tab is left.
 */
const props = defineProps<{ vendorId: string; vendorName: string }>()

const { t, te } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

const key = computed(() => payoutKeys.destinations('vendor', props.vendorId))
const list = useQuery({
  queryKey: key,
  queryFn: ({ signal }) => listDestinations('vendor', props.vendorId, signal),
  refetchOnMount: 'always',
})
const accounts = computed(() =>
  [...(list.data.value ?? [])].sort((a, b) => Number(b.is_primary) - Number(a.is_primary)),
)
const reload = () => queryClient.invalidateQueries({ queryKey: key.value })

const adding = ref(false)

const primary = useMutation({
  mutationFn: (account: PaymentDestination) => makePrimaryAccount(account.id),
  onSuccess: () => toast.success(t('vendors.accounts.primarySet')),
  onError: (error) => toast.error(t(accountErrorKey(error, 'primary'))),
  // Also after a refusal: the list may have changed elsewhere.
  onSettled: reload,
})

const removing = shallowRef<PaymentDestination | null>(null)
const remove = useMutation({
  mutationFn: (account: PaymentDestination) => removeAccount(account.id),
  onSuccess: async () => {
    await reload()
    removing.value = null
    toast.success(t('vendors.accounts.removed'))
  },
  onError: () => void reload(),
})
function askRemove(account: PaymentDestination) {
  remove.reset()
  removing.value = account
}

/** account id -> the full number, while shown. */
const shown = ref<Record<string, string>>({})
const revealing = ref<string | null>(null)
async function toggleNumber(id: string) {
  if (shown.value[id]) {
    delete shown.value[id]
    return
  }
  if (revealing.value) return
  revealing.value = id
  try {
    const details = await getBankAccountDetails(id)
    const number = details.account_number || details.iban || details.phone
    if (number) shown.value[id] = number
  } catch (error) {
    toast.error(t(accountErrorKey(error, 'number')))
  } finally {
    revealing.value = null
  }
}

const historyOf = shallowRef<PaymentDestination | null>(null)
const history = useQuery({
  queryKey: computed(() => [...vendorKeys.all, 'account-history', historyOf.value?.id ?? '']),
  queryFn: ({ signal }) => getBankAccountHistory(historyOf.value!.id, signal),
  enabled: () => !!historyOf.value,
  refetchOnMount: 'always',
})

const kind = (value: string) =>
  te(`payouts.destination.kinds.${value}`) ? t(`payouts.destination.kinds.${value}`) : value
</script>

<template>
  <section class="grid gap-3" data-testid="vendor-accounts">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <p class="text-table text-muted-foreground">{{ t('vendors.accounts.hint') }}</p>
      <Button size="sm" shape="pill" data-testid="vendor-account-add" @click="adding = true">
        <Plus aria-hidden="true" />{{ t('vendors.accounts.add') }}
      </Button>
    </div>

    <Alert
      v-if="list.isError.value"
      variant="destructive"
      role="alert"
      data-testid="vendor-accounts-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(accountErrorKey(list.error.value, 'load')) }}
        <Button variant="outline" size="sm" @click="list.refetch()">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>
    <Skeleton v-else-if="list.isPending.value" class="h-20 rounded-xl" />
    <Empty
      v-else-if="!accounts.length"
      class="rounded-xl border bg-card py-10"
      data-testid="vendor-accounts-empty"
    >
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <Landmark class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t('vendors.accounts.empty') }}</EmptyTitle>
        <EmptyDescription>{{ t('vendors.accounts.emptyHint') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>
    <ul v-else class="divide-y overflow-hidden rounded-xl border bg-card">
      <li
        v-for="account in accounts"
        :key="account.id"
        class="flex flex-wrap items-center gap-3 p-4"
        data-testid="vendor-account-row"
      >
        <span
          class="grid size-10 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary-accent"
        >
          <component
            :is="account.kind === 'mobile_money' ? Smartphone : Landmark"
            class="size-5"
            aria-hidden="true"
          />
        </span>
        <div class="grid min-w-0 flex-1 basis-48 gap-0.5">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium wrap-anywhere">{{ account.label }}</span>
            <Badge v-if="account.is_primary" variant="success">
              {{ t('payouts.destination.primary') }}
            </Badge>
            <Badge v-if="account.verified" variant="info">
              {{ t('payouts.destination.verified') }}
            </Badge>
          </div>
          <p class="text-xs text-muted-foreground wrap-anywhere">
            {{ kind(account.kind) }}
            <template v-if="numberTail(account)">
              ·
              <span class="tabular-nums" translate="no">
                {{ shown[account.id] ?? numberTail(account) }}
              </span>
            </template>
          </p>
        </div>
        <div class="ml-auto flex flex-wrap items-center gap-1.5">
          <Button
            v-if="!account.is_primary"
            variant="outline"
            size="sm"
            :disabled="primary.isPending.value"
            data-testid="vendor-account-primary"
            @click="primary.mutate(account)"
          >
            {{ t('vendors.accounts.makePrimary') }}
          </Button>
          <Button
            v-if="numberTail(account) && auth.can('financial:update')"
            variant="outline"
            size="icon-sm"
            :disabled="!!revealing"
            :aria-pressed="!!shown[account.id]"
            :aria-label="
              t(shown[account.id] ? 'vendors.accounts.hide' : 'vendors.accounts.show', {
                name: account.label,
              })
            "
            data-testid="vendor-account-reveal"
            @click="toggleNumber(account.id)"
          >
            <LoaderCircle
              v-if="revealing === account.id"
              class="animate-spin motion-reduce:animate-none"
              aria-hidden="true"
            />
            <component :is="shown[account.id] ? EyeOff : Eye" v-else aria-hidden="true" />
          </Button>
          <Button
            v-if="auth.can('financial:read')"
            variant="outline"
            size="icon-sm"
            :aria-label="t('vendors.accounts.history', { name: account.label })"
            data-testid="vendor-account-history"
            @click="historyOf = account"
          >
            <History aria-hidden="true" />
          </Button>
          <Button
            variant="outline-destructive"
            size="icon-sm"
            :aria-label="t('vendors.accounts.remove', { name: account.label })"
            data-testid="vendor-account-remove"
            @click="askRemove(account)"
          >
            <Trash2 aria-hidden="true" />
          </Button>
        </div>
      </li>
    </ul>

    <DestinationDialog
      v-if="adding"
      v-model:open="adding"
      payee-type="vendor"
      :payee-id="vendorId"
      :payee-name="vendorName"
      initial-kind="bank_transfer"
      :initial-primary="!accounts.length"
      :description="t('vendors.accounts.addFor', { name: vendorName })"
      @created="reload"
    />
    <BankHistoryDialog
      :open="!!historyOf"
      :name="historyOf?.label ?? ''"
      :entries="history.data.value ?? []"
      :loading="history.isLoading.value"
      :error-key="history.isError.value ? 'vendors.accounts.errors.history' : null"
      @update:open="(open) => !open && (historyOf = null)"
      @retry="history.refetch()"
    />
    <ConfirmActionDialog
      :open="!!removing"
      :title="t('vendors.accounts.removeTitle')"
      :description="
        t(removing?.is_primary ? 'vendors.accounts.removePrimary' : 'vendors.accounts.removeText', {
          name: removing?.label ?? '',
        })
      "
      :confirm-label="t('vendors.accounts.confirmRemove')"
      :pending="remove.isPending.value"
      destructive
      @cancel="removing = null"
      @confirm="removing && remove.mutate(removing)"
    >
      <Alert v-if="remove.error.value" variant="destructive" role="alert">
        <AlertDescription>{{ t(accountErrorKey(remove.error.value, 'remove')) }}</AlertDescription>
      </Alert>
    </ConfirmActionDialog>
  </section>
</template>
