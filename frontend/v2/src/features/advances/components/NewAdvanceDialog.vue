<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Search } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import {
  listOwnerFunds,
  matchesSearch,
  ownerLabel,
  payoutKeys,
  type OwnerFundsRow,
} from '@/features/payouts'
import { formatMoney } from '@/lib/format'

/**
 * New advance, step 1: whose advance it is, with what each owner has available
 * now (GET /accounts/owners/funds, which returns every owner with an account).
 * An owner who owes the agency cannot be chosen. Paying an owner now is the
 * Payment center's job, so it is one click away for those who may use it.
 */
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{
  chosen: [ownerId: string]
  /** Gone from the page, with the focus about to go back to what opened it. */
  closed: []
}>()

const { t, locale } = useI18n()
const auth = useAuthStore()

/** Rows drawn at once; the search finds the others. */
const SHOWN = 50

const funds = useQuery({
  queryKey: payoutKeys.funds(''),
  queryFn: ({ signal }) => listOwnerFunds('', signal),
  enabled: open,
  // What is available decides the advance: read it each time the dialog opens.
  staleTime: 0,
})

const search = ref('')
const chosenId = ref('')
watch(open, (isOpen) => {
  if (!isOpen) return
  search.value = ''
  chosenId.value = ''
})

const owes = (row: OwnerFundsRow) => row.status === 'owes_agency'
const owners = computed(() =>
  [...(funds.data.value?.owners ?? [])].sort(
    (a, b) =>
      Number(owes(a)) - Number(owes(b)) || a.owner_name.localeCompare(b.owner_name, locale.value),
  ),
)
const matches = computed(() =>
  owners.value.filter((o) => matchesSearch(`${ownerLabel(t, o)} ${o.owner_code}`, search.value)),
)
const shown = computed(() => matches.value.slice(0, SHOWN))
/** Only a row that is on screen: a search must not leave a hidden choice. */
const chosen = computed(() => shown.value.find((o) => o.owner_id === chosenId.value && !owes(o)))
const amount = (row: OwnerFundsRow) =>
  formatMoney(
    {
      amount: owes(row) ? Math.abs(row.balance + row.deferred) : row.available,
      currency: row.currency,
    },
    locale.value,
  )

/** Start in the search, not on the link that leaves the page. */
function focusSearch(event: Event) {
  const field = (event.target as HTMLElement | null)?.querySelector<HTMLElement>(
    'input[type="search"]',
  )
  if (!field) return
  event.preventDefault()
  field.focus()
}

function confirm() {
  if (!chosen.value) return
  emit('chosen', chosen.value.owner_id)
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent
      class="flex max-h-[90vh] flex-col overflow-y-auto sm:max-w-md"
      data-testid="new-advance-dialog"
      @open-auto-focus="focusSearch"
      @close-auto-focus="emit('closed')"
    >
      <DialogHeader>
        <DialogTitle>{{ t('advances.picker.title') }}</DialogTitle>
        <DialogDescription class="sr-only">{{
          t('advances.picker.description')
        }}</DialogDescription>
      </DialogHeader>

      <div
        v-if="auth.can('disbursements:prepare')"
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-warning/30 bg-warning/10 p-3 text-sm"
        data-testid="new-advance-pay-now"
      >
        <p class="min-w-0 flex-1 basis-48 text-foreground/75">
          <span class="font-medium text-foreground">{{ t('advances.picker.payNow') }}</span>
          {{ t('advances.picker.payNowHint') }}
        </p>
        <Button
          size="sm"
          class="ml-auto bg-foreground text-background [a]:hover:bg-foreground/85"
          as-child
        >
          <RouterLink :to="{ name: 'agency.payouts' }">
            {{ t('advances.picker.paymentCenter') }}
          </RouterLink>
        </Button>
      </div>

      <InputGroup class="shrink-0">
        <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
        <InputGroupInput
          v-model="search"
          type="search"
          autocomplete="off"
          :aria-label="t('advances.picker.search')"
          :placeholder="t('advances.picker.search')"
          data-testid="new-advance-search"
        />
      </InputGroup>

      <div v-if="funds.isPending.value" class="grid gap-2" data-testid="new-advance-loading">
        <Skeleton v-for="n in 5" :key="n" class="h-11" />
      </div>
      <Alert
        v-else-if="funds.isError.value"
        variant="destructive"
        role="alert"
        data-testid="new-advance-error"
      >
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('advances.picker.error') }}
          <Button variant="outline" size="sm" @click="funds.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <p
        v-else-if="shown.length === 0"
        class="py-6 text-center text-sm text-muted-foreground"
        data-testid="new-advance-empty"
      >
        {{ t(owners.length === 0 ? 'advances.picker.none' : 'advances.picker.noMatch') }}
      </p>
      <template v-else>
        <RadioGroup
          v-model="chosenId"
          class="gap-0 divide-y overflow-y-auto rounded-lg border"
          :class="shown.length > 3 ? 'min-h-44 flex-1' : 'shrink-0'"
          :aria-label="t('advances.picker.description')"
        >
          <label
            v-for="owner in shown"
            :key="owner.owner_id"
            class="relative flex cursor-pointer items-center gap-3 px-3 py-2 hover:bg-muted/50 has-data-checked:bg-primary/5 has-disabled:cursor-not-allowed has-disabled:opacity-60"
            :data-testid="`new-advance-owner-${owner.owner_id}`"
          >
            <RadioGroupItem :value="owner.owner_id" :disabled="owes(owner)" />
            <span class="grid min-w-0 flex-1">
              <span class="truncate text-sm font-medium">{{ ownerLabel(t, owner) || '—' }}</span>
              <span class="truncate text-xs text-muted-foreground">
                {{
                  [owner.owner_code, t('advances.picker.properties', owner.property_count)]
                    .filter(Boolean)
                    .join(' · ')
                }}
              </span>
            </span>
            <span class="grid shrink-0 text-right">
              <span
                class="text-sm font-medium tabular-nums"
                :class="owes(owner) && 'text-destructive'"
                >{{ amount(owner) }}</span
              >
              <span class="text-xs text-muted-foreground">
                {{ t(owes(owner) ? 'advances.picker.owes' : 'advances.picker.available') }}
              </span>
            </span>
          </label>
        </RadioGroup>
        <p v-if="matches.length > SHOWN" class="text-xs text-muted-foreground">
          {{ t('advances.picker.more', { count: SHOWN }) }}
        </p>
      </template>

      <DialogFooter>
        <Button variant="outline" shape="pill" @click="open = false">
          {{ t('common.cancel') }}
        </Button>
        <Button shape="pill" :disabled="!chosen" data-testid="new-advance-confirm" @click="confirm">
          {{ t('advances.picker.confirm') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
