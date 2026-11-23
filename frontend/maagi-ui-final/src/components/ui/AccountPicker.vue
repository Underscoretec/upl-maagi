<script setup lang="ts">
/**
 * AccountPicker — searchable picker across the four account kinds the
 * backend understands for ledger adjustments, recurring schedules and
 * expenses:
 *
 *   owner   → /api/v1/accounts/owners        (client-side name filter)
 *   renter  → /api/v1/accounts/renters       (client-side name filter)
 *   vendor  → /api/v1/vendors?search=…       (server-side search)
 *   agency  → singleton                      (auto-resolved via /accounts/agency)
 *
 * The component emits the **account UUID** (owner_account.id, renter_account.id,
 * vendor.id, or agency_account.id). Both the target and counterparty account
 * pickers in `LedgerAdjustmentCreatePage` use it.
 *
 * Why a unified picker?
 *   Before: the form asked you to paste a raw UUID and remember the account
 *   type. That's unusable in the real world.
 *   After: you pick an account type, then search by human name / code.
 */
import { computed, ref, watch, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Loader2 } from 'lucide-vue-next'

import { accountApi } from '@/services/accountApi'
import { vendorApi } from '@/services/vendorApi'
import { ownerApi } from '@/services/ownerApi'
import { renterApi } from '@/services/renterApi'
import type { OwnerAccount, RenterAccount, AgencyAccount } from '@/types/account'
import type { Owner } from '@/types/owner'
import type { Renter } from '@/types/renter'
import type { Vendor } from '@/types/vendor'

type AccountType = 'agency' | 'owner' | 'renter' | 'vendor'

interface AccountOption {
  id: string
  label: string
  subLabel?: string
  /** Hidden searchable haystack: label + subLabel + all identifying fields. */
  searchable: string
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    accountType: AccountType | ''
    placeholder?: string
    disabled?: boolean
    /** Short inline preview / summary under the picker */
    label?: string
  }>(),
  { placeholder: '', disabled: false, label: '' },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useTranslation()

const isOpen = ref(false)
const searchQuery = ref('')
const options = ref<AccountOption[]>([])
const isLoading = ref(false)
const selected = ref<AccountOption | null>(null)
const agencyResolved = ref<AgencyAccount | null>(null)

const displayLabel = computed(() => selected.value?.label ?? '')

async function fetchAgency() {
  if (agencyResolved.value) return
  try {
    agencyResolved.value = await accountApi.getAgencyAccount()
  } catch {
    agencyResolved.value = null
  }
}

function ownerDisplayName(o: Owner | undefined, a: OwnerAccount): string {
  if (o) {
    if (o.owner_type === 'individual') {
      const full = `${o.first_name ?? ''} ${o.last_name ?? ''}`.trim()
      if (full) return full
    } else {
      // company / trust / partnership — prefer the entity name, fall back to manager then to the owners' personal names
      if (o.company_name) return o.company_name
      if (o.manager_name) return o.manager_name
      const full = `${o.first_name ?? ''} ${o.last_name ?? ''}`.trim()
      if (full) return full
    }
    if (o.email) return o.email
    if (o.owner_code) return o.owner_code
  }
  if (a.owner_name) return a.owner_name
  if (a.owner_email) return a.owner_email
  return t('accountPicker.unnamedOwner', 'Owner {{id}}', { id: a.owner_id.slice(0, 8) }) as string
}

function ownerSubLabel(o: Owner | undefined, a: OwnerAccount): string {
  const parts: string[] = []
  const kind = o?.owner_type
  if (kind) {
    parts.push(t(`accountPicker.ownerKind.${kind}`, kind) as string)
  }
  // For companies/trusts/partnerships the manager is the contact — show them next to the kind.
  if (o && o.owner_type !== 'individual' && o.manager_name) {
    parts.push(o.manager_name)
  }
  const email = o?.email || a.owner_email
  if (email) parts.push(email)
  if (!email && a.currency) parts.push(a.currency)
  return parts.join(' · ')
}

function ownerSearchable(o: Owner | undefined, a: OwnerAccount): string {
  const bits: (string | undefined)[] = [
    o?.first_name,
    o?.last_name,
    o?.company_name,
    o?.manager_name,
    o?.email,
    o?.phone,
    o?.owner_code,
    a.owner_name,
    a.owner_email,
    a.owner_phone,
    a.id,
    a.owner_id,
  ]
  return bits.filter(Boolean).join(' ').toLowerCase()
}

function renterDisplayName(r: Renter | undefined, a: RenterAccount): string {
  if (r) {
    if (r.renter_type === 'corporate') {
      if (r.company_name) return r.company_name
    }
    if (r.full_name) return r.full_name
    const full = `${r.first_name ?? ''} ${r.last_name ?? ''}`.trim()
    if (full) return full
    if (r.email) return r.email
    if (r.renter_code) return r.renter_code
  }
  if (a.renter_name) return a.renter_name
  if (a.renter_email) return a.renter_email
  return t('accountPicker.unnamedRenter', 'Renter {{id}}', { id: a.renter_id.slice(0, 8) }) as string
}

function renterSubLabel(r: Renter | undefined, a: RenterAccount): string {
  const parts: string[] = []
  const kind = r?.renter_type
  if (kind) {
    parts.push(t(`accountPicker.renterKind.${kind}`, kind) as string)
  }
  // For corporate renters, if we showed the company as label, put the contact name next.
  if (r && r.renter_type === 'corporate') {
    const contact =
      r.full_name || `${r.first_name ?? ''} ${r.last_name ?? ''}`.trim() || undefined
    if (contact && r.company_name) parts.push(contact)
  }
  const email = r?.email || a.renter_email
  if (email) parts.push(email)
  if (!email && a.currency) parts.push(a.currency)
  return parts.join(' · ')
}

function renterSearchable(r: Renter | undefined, a: RenterAccount): string {
  const bits: (string | undefined)[] = [
    r?.first_name,
    r?.last_name,
    r?.full_name,
    r?.company_name,
    r?.email,
    r?.phone,
    r?.renter_code,
    a.renter_name,
    a.renter_email,
    a.renter_phone,
    a.id,
    a.renter_id,
  ]
  return bits.filter(Boolean).join(' ').toLowerCase()
}

async function load() {
  if (props.accountType === 'agency') {
    await fetchAgency()
    if (agencyResolved.value) {
      const opt: AccountOption = {
        id: agencyResolved.value.id,
        label: t('accountPicker.agencyLabel', 'Agency account (operating)') as string,
        subLabel: agencyResolved.value.currency ?? '',
        searchable: `${t('accountPicker.agencyLabel', 'Agency account (operating)') as string} ${agencyResolved.value.currency ?? ''}`.toLowerCase(),
      }
      options.value = [opt]
      if (!props.modelValue) {
        selected.value = opt
        emit('update:modelValue', opt.id)
      }
    }
    return
  }
  if (!props.accountType) {
    options.value = []
    return
  }

  isLoading.value = true
  try {
    if (props.accountType === 'owner') {
      const [accountsRes, ownersRes] = await Promise.all([
        accountApi.listOwnerAccounts({ page: 1, page_size: 200 }),
        ownerApi
          .getOwners({ page: 1, page_size: 200 })
          .catch(() => ({ owners: [] as Owner[], total: 0 })),
      ])
      const ownerById = new Map<string, Owner>(
        (ownersRes.owners ?? []).map((o) => [o.id, o]),
      )
      options.value = (accountsRes.accounts ?? []).map((a: OwnerAccount) => {
        const o = ownerById.get(a.owner_id)
        return {
          id: a.id,
          label: ownerDisplayName(o, a),
          subLabel: ownerSubLabel(o, a),
          searchable: ownerSearchable(o, a),
        }
      })
    } else if (props.accountType === 'renter') {
      const [accountsRes, rentersRes] = await Promise.all([
        accountApi.listRenterAccounts({ page: 1, page_size: 200 }),
        renterApi
          .getRenters({ page: 1, page_size: 200 })
          .then((r) => r.data?.renters ?? [])
          .catch(() => [] as Renter[]),
      ])
      const renterById = new Map<string, Renter>(rentersRes.map((r) => [r.id, r]))
      options.value = (accountsRes.accounts ?? []).map((a: RenterAccount) => {
        const r = renterById.get(a.renter_id)
        return {
          id: a.id,
          label: renterDisplayName(r, a),
          subLabel: renterSubLabel(r, a),
          searchable: renterSearchable(r, a),
        }
      })
    } else if (props.accountType === 'vendor') {
      const res = await vendorApi.listVendors({ search: searchQuery.value || undefined }, 1, 50)
      options.value = (res.vendors ?? []).map((v: Vendor) => {
        const label =
          v.display_name ||
          (t('accountPicker.unnamedVendor', 'Vendor {{id}}', { id: v.id.slice(0, 8) }) as string)
        const subLabel = v.vendor_kind ?? ''
        return {
          id: v.id,
          label,
          subLabel,
          searchable: [
            v.display_name,
            v.legal_name,
            v.vendor_kind,
            v.tax_id,
            v.email,
            v.phone,
            v.id,
          ]
            .filter(Boolean)
            .join(' ')
            .toLowerCase(),
        }
      })
    }
  } catch {
    options.value = []
  } finally {
    isLoading.value = false
  }
}

const filteredOptions = computed(() => {
  // Server-side search is used for vendors. Client-side filter for owner/renter/agency.
  if (props.accountType === 'vendor') return options.value
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return options.value
  return options.value.filter((o) => o.searchable.includes(q))
})

watch(
  () => props.accountType,
  () => {
    selected.value = null
    emit('update:modelValue', '')
    searchQuery.value = ''
    load()
  },
)

// Vendor: debounce server-side search
let searchTimer: ReturnType<typeof setTimeout> | null = null
watch(searchQuery, (q) => {
  if (props.accountType !== 'vendor') return
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    if (q.length >= 2 || q.length === 0) load()
  }, 250)
})

watch(
  () => props.modelValue,
  (id) => {
    if (!id) {
      selected.value = null
      return
    }
    const found = options.value.find((o) => o.id === id)
    if (found) selected.value = found
  },
  { immediate: true },
)

onMounted(() => {
  if (props.accountType) load()
})

function pick(opt: AccountOption) {
  selected.value = opt
  emit('update:modelValue', opt.id)
  searchQuery.value = ''
  isOpen.value = false
}
function clear() {
  selected.value = null
  emit('update:modelValue', '')
  searchQuery.value = ''
  isOpen.value = false
}

const inputBase =
  'w-full rounded-lg border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20 disabled:cursor-not-allowed disabled:opacity-60'
</script>

<template>
  <div class="space-y-1.5">
    <!-- Agency: auto-resolved, just show read-only pill -->
    <div
      v-if="accountType === 'agency'"
      class="flex items-center gap-2 rounded-lg border border-border bg-muted/40 px-3 py-2 text-sm text-foreground"
    >
      <span class="font-medium">
        {{ t('accountPicker.agencyLabel', 'Agency account (operating)') }}
      </span>
      <span v-if="selected?.subLabel" class="ml-auto text-xs text-muted-foreground">
        {{ selected.subLabel }}
      </span>
    </div>

    <!-- No type chosen yet -->
    <div
      v-else-if="!accountType"
      class="rounded-lg border border-dashed border-border bg-muted/30 px-3 py-2 text-sm text-muted-foreground"
    >
      {{ t('accountPicker.pickTypeFirst', 'Choose an account type first') }}
    </div>

    <!-- Selected -->
    <div
      v-else-if="!isOpen && modelValue && displayLabel"
      class="flex items-center justify-between rounded-lg border border-border bg-card px-3 py-2 text-sm"
    >
      <span class="flex items-center gap-2 min-w-0">
        <span class="font-medium text-foreground truncate">{{ displayLabel }}</span>
        <span v-if="selected?.subLabel" class="text-xs text-muted-foreground truncate">
          · {{ selected.subLabel }}
        </span>
      </span>
      <button
        v-if="!disabled"
        type="button"
        class="ml-2 rounded p-1 text-muted-foreground transition hover:bg-muted hover:text-foreground"
        :aria-label="t('accountPicker.clear', 'Clear selection')"
        @click="clear"
      >
        <X class="h-4 w-4" />
      </button>
    </div>

    <!-- Search UI -->
    <template v-else>
      <input
        v-model="searchQuery"
        type="text"
        :placeholder="
          placeholder ||
          (accountType === 'vendor'
            ? t('accountPicker.searchVendor', 'Search vendors by name...')
            : accountType === 'owner'
            ? t('accountPicker.searchOwner', 'Search owners by name or email...')
            : accountType === 'renter'
            ? t('accountPicker.searchRenter', 'Search renters by name or email...')
            : t('accountPicker.search', 'Search...'))
        "
        :class="inputBase"
        :disabled="disabled"
        @focus="isOpen = true"
      />
      <div
        v-if="isOpen"
        class="relative"
      >
        <div class="absolute left-0 right-0 top-1 z-20 max-h-60 overflow-auto rounded-lg border border-border bg-popover shadow-lg">
          <div v-if="isLoading" class="flex items-center gap-2 p-3 text-sm text-muted-foreground">
            <Loader2 class="h-3.5 w-3.5 animate-spin" />
            {{ t('common.labels.searching', 'Searching...') }}
          </div>
          <div
            v-else-if="!filteredOptions.length"
            class="p-3 text-sm text-muted-foreground"
          >
            <template v-if="!options.length">
              {{ t('accountPicker.emptyList', 'No accounts of this type exist yet.') }}
            </template>
            <template v-else>
              {{ t('accountPicker.empty', 'No matching accounts.') }}
              <span class="ml-1 text-xs opacity-60">
                ({{ options.length }} {{ t('accountPicker.loaded', 'loaded') }})
              </span>
            </template>
          </div>
          <button
            v-for="opt in filteredOptions"
            :key="opt.id"
            type="button"
            class="flex w-full items-start gap-3 border-b border-border/40 px-3 py-2 text-left text-sm last:border-b-0 hover:bg-muted"
            @click="pick(opt)"
          >
            <div class="min-w-0 flex-1">
              <div class="truncate font-medium text-foreground">{{ opt.label }}</div>
              <div v-if="opt.subLabel" class="truncate text-xs text-muted-foreground">
                {{ opt.subLabel }}
              </div>
            </div>
            <code class="shrink-0 text-[10px] text-muted-foreground">{{ opt.id.slice(0, 8) }}…</code>
          </button>
        </div>
      </div>
    </template>

    <p v-if="label" class="text-xs text-muted-foreground">{{ label }}</p>
  </div>
</template>
