<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { ownerKeys } from '../api'
import {
  useBankAccountHistory,
  useBankAccountReveal,
  useBankCatalog,
  useOwnerBankStatus,
  useVerifyBankAccount,
} from '../composables/useOwnerBankTools'
import type { useOwnerAccess, useOwnerBankAccounts } from '../composables/useOwnerDetails'
import type {
  CreateOwnerBankAccountPayload,
  OwnerBankAccountMasked,
  UpdateOwnerBankAccountPayload,
} from '../types'
import OwnerBankAccountDialog from './OwnerBankAccountDialog.vue'
import OwnerBankAccountsCard from './OwnerBankAccountsCard.vue'
import OwnerBankHistoryDialog from './OwnerBankHistoryDialog.vue'

/**
 * The owner's bank accounts and everything done on them: add, edit, delete,
 * mark verified, show the numbers in clear, the change history.
 *
 * Security: an action only ever targets an account listed for THIS owner (the
 * backend's PATCH checks the owner too, but the /payment-destinations calls
 * only check the agency). Numbers in clear are hidden after a minute and after
 * any change. Every action is offered with its permission only.
 */
const props = defineProps<{
  ownerId: string
  bank: ReturnType<typeof useOwnerBankAccounts>
  access: ReturnType<typeof useOwnerAccess>
}>()
const emit = defineEmits<{ done: [key: string] }>()

const { t } = useI18n()
const queryClient = useQueryClient()

const listed = computed(() => props.bank.accounts.value.filter((account) => account.is_active))
const listedIds = computed(() => listed.value.map((account) => account.id))
/** The account as listed now, or null if it is gone (deleted meanwhile). */
const find = (account: OwnerBankAccountMasked | null) =>
  account ? (listed.value.find((a) => a.id === account.id) ?? null) : null

const status = useOwnerBankStatus(() => props.ownerId, props.access.canViewBankStatus)
const reveal = useBankAccountReveal(() => props.ownerId, listedIds)
const verify = useVerifyBankAccount(() => props.ownerId)

const accountName = (account: OwnerBankAccountMasked | null) =>
  account ? account.bank_name || account.account_name : ''

/** After a change the verified status and the history may be different. */
async function afterChange() {
  await queryClient.invalidateQueries({ queryKey: ownerKeys.bankDestinations(props.ownerId) })
}

/* Add / edit --------------------------------------------------------- */
const showForm = ref(false)
const edited = ref<OwnerBankAccountMasked | null>(null)
const catalog = useBankCatalog(showForm)

function resetWrites() {
  props.bank.create.reset()
  props.bank.update.reset()
  props.bank.remove.reset()
}
function openAdd() {
  resetWrites()
  edited.value = null
  showForm.value = true
}
function openEdit(account: OwnerBankAccountMasked) {
  if (!find(account)) return
  resetWrites()
  edited.value = account
  showForm.value = true
}

async function add(payload: CreateOwnerBankAccountPayload) {
  try {
    reveal.hide()
    await props.bank.create.mutateAsync(payload)
    showForm.value = false
    await afterChange()
    emit('done', 'owners.detail.done.bankAdded')
  } catch {
    // Shown in the dialog through writeErrorKey.
  }
}
async function save(patch: UpdateOwnerBankAccountPayload) {
  const account = find(edited.value)
  if (!account) {
    showForm.value = false
    return
  }
  try {
    reveal.hide()
    await props.bank.update.mutateAsync({ accountId: account.id, patch })
    showForm.value = false
    await afterChange()
    emit('done', 'owners.detail.done.bankUpdated')
  } catch {
    // Shown in the dialog through writeErrorKey.
  }
}

/* Delete ------------------------------------------------------------- */
const deleted = ref<OwnerBankAccountMasked | null>(null)
function askDelete(account: OwnerBankAccountMasked) {
  if (!find(account)) return
  resetWrites()
  deleted.value = account
}
/** Deleting the primary account of several leaves the owner without one. */
const deletingPrimary = computed(() => !!deleted.value?.is_primary && listed.value.length > 1)
async function confirmDelete() {
  const account = find(deleted.value)
  if (!account) {
    deleted.value = null
    return
  }
  try {
    reveal.hide()
    await props.bank.remove.mutateAsync(account.id)
    deleted.value = null
    await afterChange()
    emit('done', 'owners.detail.done.bankDeleted')
  } catch {
    // Shown in the dialog.
  }
}

/* Mark verified ------------------------------------------------------ */
const verified = ref<OwnerBankAccountMasked | null>(null)
function askVerify(account: OwnerBankAccountMasked) {
  if (!find(account)) return
  verify.mutation.reset()
  verified.value = account
}
async function confirmVerify() {
  const account = find(verified.value)
  if (!account) {
    verified.value = null
    return
  }
  try {
    await verify.mutation.mutateAsync(account.id)
    verified.value = null
    emit('done', 'owners.detail.done.bankVerified')
  } catch {
    // Shown in the dialog.
  }
}

/* History ------------------------------------------------------------ */
const historyOf = ref<OwnerBankAccountMasked | null>(null)
const history = useBankAccountHistory(() => historyOf.value?.id ?? null)
const historyOpen = computed({
  get: () => historyOf.value !== null,
  set: (value: boolean) => {
    if (!value) historyOf.value = null
  },
})
function openHistory(account: OwnerBankAccountMasked) {
  if (find(account)) historyOf.value = account
}
</script>

<template>
  <OwnerBankAccountsCard
    :accounts="bank.accounts.value"
    :loading="bank.list.isPending.value"
    :error-key="bank.listErrorKey.value"
    :can-edit="access.canEdit.value"
    :can-reveal="access.canRevealBankNumbers.value"
    :can-verify="access.canVerifyBank.value"
    :can-view-history="access.canViewBankStatus.value"
    :status="status.byId.value"
    :revealed-id="reveal.accountId.value"
    :revealed="reveal.details.value"
    :revealing="reveal.loading.value"
    :reveal-error-key="reveal.errorKey.value"
    :busy="bank.isBusy.value || verify.mutation.isPending.value"
    @add="openAdd"
    @retry="bank.list.refetch()"
    @edit="openEdit"
    @remove="askDelete"
    @verify="askVerify"
    @history="openHistory"
    @reveal="reveal.reveal"
    @hide="reveal.hide"
  />

  <OwnerBankAccountDialog
    v-model:open="showForm"
    :account="edited"
    :banks="catalog.banks.value"
    :pending="bank.create.isPending.value || bank.update.isPending.value"
    :error-key="bank.writeErrorKey.value"
    @submit="add"
    @update="save"
  />

  <ConfirmActionDialog
    :open="deleted !== null"
    :title="t('owners.bank.delete.title')"
    :description="t('owners.bank.delete.description', { name: accountName(deleted) })"
    :confirm-label="t('owners.bank.actions.delete')"
    destructive
    :pending="bank.remove.isPending.value"
    @confirm="confirmDelete"
    @cancel="deleted = null"
  >
    <Alert v-if="deletingPrimary" role="status" data-testid="owner-bank-delete-primary">
      <AlertDescription>{{ t('owners.bank.delete.primary') }}</AlertDescription>
    </Alert>
    <Alert v-if="bank.writeErrorKey.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t(bank.writeErrorKey.value) }}</AlertDescription>
    </Alert>
  </ConfirmActionDialog>

  <ConfirmActionDialog
    :open="verified !== null"
    :title="t('owners.bank.verify.title')"
    :description="t('owners.bank.verify.description', { name: accountName(verified) })"
    :confirm-label="t('owners.bank.actions.verify')"
    :pending="verify.mutation.isPending.value"
    @confirm="confirmVerify"
    @cancel="verified = null"
  >
    <Alert v-if="verify.errorKey.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t(verify.errorKey.value) }}</AlertDescription>
    </Alert>
  </ConfirmActionDialog>

  <OwnerBankHistoryDialog
    v-model:open="historyOpen"
    :name="accountName(historyOf)"
    :entries="history.entries.value"
    :loading="history.query.isPending.value"
    :error-key="history.errorKey.value"
    @retry="history.query.refetch()"
  />
</template>
