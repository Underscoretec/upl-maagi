<script setup lang="ts">
import { computed, ref } from 'vue'
import { Building2, FileText, Info, Landmark, Pencil, Plus, Trash2, User } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { formatDate } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import OwnerBankAccountDialog from '../../components/OwnerBankAccountDialog.vue'
import { useBankCatalog } from '../../composables/useOwnerBankTools'
import type { CreateOwnerBankAccountPayload } from '../../types'
import { useOwnerCountryLists } from '../composables/useOwnerCountryLists'
import { useWizardValues } from '../composables/useWizardValues'
import { ownerKind, withSalutation, wizardOwnerName, type WizardStep } from '../wizard'

/**
 * Review (maagi-ui's OwnerReviewStep): what will be created, each part with a
 * way back to its step, and the payout accounts to add with the owner. The
 * accounts are sent once the owner exists, through the owner page's own
 * "Add bank account" form.
 */
const accounts = defineModel<CreateOwnerBankAccountPayload[]>('accounts', { required: true })
const emit = defineEmits<{ edit: [step: WizardStep] }>()

const { t, locale } = useI18n()
const values = useWizardValues()
const kind = computed(() => ownerKind(values.value.owner_type))
const { legalFormLabel, capacityLabel, asksPostalAddress } = useOwnerCountryLists()

const dialogOpen = ref(false)
const { banks } = useBankCatalog(dialogOpen)

const dash = '—'
/** Only the last four characters of a number are shown. */
const masked = (value: string) => {
  const v = value.trim()
  return v.length > 4 ? `•••• ${v.slice(-4)}` : v
}
const ownerName = computed(() => wizardOwnerName(values.value, t) || t('owners.wizard.preview.unnamed'))
const subtitle = computed(() =>
  [
    t(`owners.types.${values.value.owner_type}`),
    kind.value === 'organization' && values.value.legal_form
      ? legalFormLabel(values.value.legal_form)
      : '',
  ]
    .filter(Boolean)
    .join(' · '),
)

interface Row {
  key: string
  label: string
  value: string
  pending?: boolean
}
const rows = computed<Row[]>(() => {
  const v = values.value
  const list: Row[] = []
  const r = (key: string) => t(`owners.wizard.review.${key}`)
  if (kind.value === 'organization' && v.display_name?.trim()) {
    list.push({ key: 'display-name', label: t('owners.wizard.company.displayName'), value: v.display_name.trim() })
  }
  const representative = withSalutation(v.manager_salutation, v.manager_name, t)
  if (kind.value === 'organization') {
    const capacity = v.manager_capacity ? ` (${capacityLabel(v.manager_capacity)})` : ''
    list.push({ key: 'representative', label: t('owners.wizard.representative.title'), value: representative ? representative + capacity : dash })
  } else if (kind.value === 'estate') {
    list.push({ key: 'representative', label: t('owners.wizard.estate.representative'), value: representative || dash })
  } else if (representative) {
    list.push({ key: 'designated', label: t('owners.wizard.designated.title'), value: representative })
  }
  list.push({ key: 'email', label: r('email'), value: v.email.trim() || dash })
  list.push({ key: 'phone', label: r('phone'), value: v.phone ? formatPhone(v.phone) : dash })
  if (v.secondary_phone) {
    list.push({ key: 'secondary-phone', label: t('owners.form.fields.secondaryPhone'), value: formatPhone(v.secondary_phone) })
  }
  if (asksPostalAddress.value) {
    const lines = [
      // The number carries its own prefix ("01 BP 4521"): no address type in front.
      v.address_line1.trim(),
      v.address_line2.trim(),
      [v.address_postal_code.trim(), v.address_locality.trim()].filter(Boolean).join(' '),
      v.address_region.trim(),
    ].filter(Boolean)
    list.push(
      v.postal_later || !v.address_line1.trim()
        ? { key: 'postal-address', label: t('owners.wizard.address.title'), value: r('addressPending'), pending: true }
        : { key: 'postal-address', label: t('owners.wizard.address.title'), value: lines.join('\n') },
    )
  }
  if (kind.value === 'estate') {
    const deceased = withSalutation(v.deceased_salutation, v.deceased_name, t)
    if (deceased) list.push({ key: 'deceased', label: t('owners.wizard.estate.deceasedTitle'), value: deceased })
    if (v.death_date) list.push({ key: 'death-date', label: t('owners.wizard.estate.deathDate'), value: formatDate(v.death_date, locale.value) })
    if (v.heir_count) list.push({ key: 'heirs', label: t('owners.wizard.estate.heirCount'), value: v.heir_count })
  }
  return list
})

const documentRows = computed(() => {
  const v = values.value
  const forRep = (label: string) =>
    kind.value === 'person' ? label : t('owners.wizard.review.ofRepresentative', { document: label })
  return [
    { key: 'tax-number', label: t('owners.form.fields.taxId'), value: v.tax_id.trim() ? masked(v.tax_id) : t('owners.wizard.review.pending'), pending: !v.tax_id.trim() },
    ...(v.national_id.trim() ? [{ key: 'national-id', label: forRep(t('owners.form.fields.nationalId')), value: masked(v.national_id), pending: false }] : []),
    ...(v.passport_number.trim() ? [{ key: 'passport', label: forRep(t('owners.form.fields.passport')), value: masked(v.passport_number), pending: false }] : []),
  ]
})

function addAccount(payload: CreateOwnerBankAccountPayload) {
  // One preferred account: a new preferred one takes over.
  const list = payload.is_primary ? accounts.value.map((a) => ({ ...a, is_primary: false })) : [...accounts.value]
  accounts.value = [...list, payload]
  dialogOpen.value = false
}
function removeAccount(index: number) {
  accounts.value = accounts.value.filter((_, i) => i !== index)
}
const accountLine = (a: CreateOwnerBankAccountPayload) =>
  [t(`owners.bank.types.${a.account_type ?? 'bank'}`), a.bank_name, masked(a.account_number)].filter(Boolean).join(' · ')
</script>

<template>
  <FormSection :title="t('owners.wizard.review.title')" :description="t('owners.wizard.review.subtitle')">
    <section class="grid gap-3" data-testid="owner-review-owner">
      <div class="flex items-start justify-between gap-3">
        <div class="flex min-w-0 items-center gap-3">
          <span class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
            <component :is="kind === 'person' ? User : Building2" class="size-5" aria-hidden="true" />
          </span>
          <div class="min-w-0">
            <p class="truncate font-medium" data-testid="owner-review-name">{{ ownerName }}</p>
            <p class="truncate text-xs text-muted-foreground">{{ subtitle }}</p>
          </div>
        </div>
        <Button type="button" variant="ghost" size="sm" data-testid="owner-review-edit-details" @click="emit('edit', 'details')">
          <Pencil aria-hidden="true" />
          {{ t('owners.wizard.review.edit') }}
        </Button>
      </div>
      <dl class="divide-y text-sm">
        <div v-for="row in rows" :key="row.key" class="grid grid-cols-[10rem_1fr] gap-3 py-2">
          <dt class="text-muted-foreground">{{ row.label }}</dt>
          <dd
            class="min-w-0 font-medium break-words whitespace-pre-line"
            :class="row.pending && 'text-warning'"
            :data-testid="`owner-review-${row.key}`"
          >
            {{ row.value }}
          </dd>
        </div>
      </dl>
      <Alert v-if="kind === 'estate'" data-testid="owner-review-estate-hold">
        <Info />
        <AlertDescription>{{ t('owners.wizard.review.estateHold') }}</AlertDescription>
      </Alert>
    </section>

    <section class="grid gap-2 border-t pt-5">
      <div class="flex items-center justify-between gap-3">
        <h3 class="flex items-center gap-2 text-sm font-semibold">
          <FileText class="size-4 text-muted-foreground" aria-hidden="true" />
          {{ t('owners.wizard.steps.documents') }}
        </h3>
        <Button type="button" variant="ghost" size="sm" data-testid="owner-review-edit-documents" @click="emit('edit', 'documents')">
          <Pencil aria-hidden="true" />
          {{ t('owners.wizard.review.edit') }}
        </Button>
      </div>
      <dl class="divide-y text-sm">
        <div v-for="row in documentRows" :key="row.key" class="grid grid-cols-[10rem_1fr] gap-3 py-2">
          <dt class="text-muted-foreground">{{ row.label }}</dt>
          <dd class="font-medium" :class="row.pending && 'text-warning'" :data-testid="`owner-review-${row.key}`">
            {{ row.value }}
          </dd>
        </div>
      </dl>
    </section>

    <section class="grid gap-3 border-t pt-5" data-testid="owner-review-bank">
      <div class="flex items-center justify-between gap-3">
        <h3 class="flex items-center gap-2 text-sm font-semibold">
          <Landmark class="size-4 text-muted-foreground" aria-hidden="true" />
          {{ t('owners.wizard.review.bankTitle') }}
          <span class="font-normal text-muted-foreground">({{ t('owners.wizard.optional') }})</span>
        </h3>
        <Button type="button" variant="outline" size="sm" data-testid="owner-review-add-account" @click="dialogOpen = true">
          <Plus aria-hidden="true" />
          {{ t('owners.bank.add.title') }}
        </Button>
      </div>
      <p v-if="!accounts.length" class="text-sm text-muted-foreground">{{ t('owners.wizard.review.bankHint') }}</p>
      <ul v-else class="divide-y rounded-lg border">
        <li
          v-for="(account, index) in accounts"
          :key="index"
          class="flex items-center justify-between gap-3 px-3 py-2.5 text-sm"
          :data-testid="`owner-review-account-${index}`"
        >
          <div class="min-w-0">
            <p class="truncate font-medium">
              {{ accountLine(account) }}
              <span v-if="account.is_primary" class="ml-1 text-xs font-normal text-muted-foreground">
                · {{ t('owners.wizard.review.preferred') }}
              </span>
            </p>
            <p class="truncate text-xs text-muted-foreground">{{ account.account_holder_name }}</p>
          </div>
          <Button type="button"
            variant="ghost"
            size="icon"
            :aria-label="t('owners.wizard.review.removeAccount', { account: accountLine(account) })"
            :data-testid="`owner-review-remove-account-${index}`"
            @click="removeAccount(index)"
          >
            <Trash2 aria-hidden="true" />
          </Button>
        </li>
      </ul>
    </section>
  </FormSection>

  <OwnerBankAccountDialog
    v-model:open="dialogOpen"
    :pending="false"
    :error-key="null"
    :banks="banks"
    @submit="addAccount"
  />
</template>
