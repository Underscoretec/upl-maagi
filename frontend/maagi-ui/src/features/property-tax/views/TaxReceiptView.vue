<script setup lang="ts">
/**
 * One DGI receipt (quittance): new, typed or read from the DGI, received or verified. The receipt names the
 * payments it proves; it is verified against its file.
 */
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsField, DsInput } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import propertyTaxApi, { type TaxAuthorityPost } from '@/services/propertyTaxApi'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import { uploadFile } from '@/services/fileUploadService'
import taxReceiptApi from '@/services/taxReceiptApi'
import { debounced, keepChosen, listTaxpayers, taxpayerAliases, type TaxpayerOption } from '@/services/taxStatementApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { formatMoney, fromMinorUnits, getDefaultCurrency, toMinorUnits } from '@/utils/currency'
import { formatDateTime } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { useTaxReceiptLive } from '../composables/useTaxReceiptLive'
import { useReadingPoll } from '../composables/useReadingPoll'
import TaxReceiptPaymentPicker from '../components/TaxReceiptPaymentPicker.vue'
import { receiptErrorMessage } from '../utils/taxReceiptErrors'
import { parseMinor } from '../utils/taxStatements'
import {
  candidateKey,
  emptyReceiptForm,
  isEditable,
  lineKey,
  lookupIssue,
  orderCandidates,
  paidWindow,
  paymentsBody,
  prefillKeys,
  readPrefill,
  receiptFields,
  receiptFormFrom,
  statusBadge,
  sumAmounts,
  type Receipt,
  type ReceiptCandidate
} from '../utils/taxReceipts'

const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const id = computed(() => (typeof route.params.id === 'string' ? route.params.id : ''))
const receipt = ref<Receipt | null>(null)
const loading = ref(false)
const loadError = ref(false)
const saving = ref(false)
const acting = ref(false)
const posts = ref<TaxAuthorityPost[]>([])
const taxpayers = ref<TaxpayerOption[]>([])

const form = reactive(emptyReceiptForm(getDefaultCurrency()))
const pickedFile = ref<File | null>(null)
const fileId = ref('')
const photoFileId = ref('')
const amountTouched = ref(false)

// The payments: what is ticked, the amounts typed and the candidates offered.
const prefill = readPrefill(route.query as Record<string, unknown>)
const ticked = ref<Set<string>>(new Set())
const amountTexts = ref<Record<string, string>>({})
const days = ref(30)
const fetched = ref<ReceiptCandidate[]>([])
// Every candidate seen, so a ticked payment stays when the dates or the post move on. Reactive: the amount follows it.
const known = reactive(new Map<string, ReceiptCandidate>())
const candidatesLoading = ref(false)

const editable = computed(() => isEditable(receipt.value))
const canEdit = computed(() => canManageTax.value && editable.value)
const reading = computed(() => receipt.value?.status === 'reading')
const dossierId = prefill.dossier ?? ''
const datalistId = `receipt-posts-${Math.random().toString(36).slice(2, 8)}`

const taxpayerOptions = computed(() => [
  { value: '', label: t('tax.receipts.noTaxpayer') },
  ...taxpayers.value.map((p) => ({ value: p.profile_id, label: titledName(p.name, p.salutation, t), description: p.last4 ? `•••• ${p.last4}` : undefined, aliases: taxpayerAliases(p) }))
])
const onTaxpayerSearch = debounced((q: string) => {
  listTaxpayers(q)
    .then((list) => (taxpayers.value = keepChosen(list, taxpayers.value, form.taxpayer_profile_id)))
    .catch(() => undefined)
})

/** The candidates shown: the ones fetched, and the ticked ones the window leaves out. */
const shown = computed(() => {
  const byKey = new Map(fetched.value.map((c) => [candidateKey(c), c]))
  for (const k of ticked.value) {
    const c = known.get(k)
    if (c && !byKey.has(k)) byKey.set(k, c)
  }
  return orderCandidates([...byKey.values()], dossierId)
})

function amountMinor(text: string): number {
  return parseMinor(text, (n) => toMinorUnits(n, form.currency))
}
const typedAmount = computed(() => amountMinor(form.amountText))
const amountsMinor = computed(() => {
  const out: Record<string, number> = {}
  for (const [k, v] of Object.entries(amountTexts.value)) if (v.trim() !== '') out[k] = amountMinor(v)
  return out
})
const payments = computed(() => paymentsBody(ticked.value, [...known.values()], receipt.value?.lines ?? [], amountsMinor.value))
const linesTotal = computed(() => sumAmounts(payments.value))
const gap = computed(() => (editable.value ? typedAmount.value - linesTotal.value : (receipt.value?.gap ?? 0)))
// What stops the receipt from being verified now, from what is on the screen (verifying saves first).
const block = computed<'file' | 'payments' | 'reading' | ''>(() => {
  if (reading.value) return 'reading'
  if (!fileId.value && !pickedFile.value) return 'file'
  if (payments.value.length === 0) return 'payments'
  return ''
})
const canSave = computed(() => canEdit.value && !saving.value && !acting.value && (!!fileId.value || !!pickedFile.value || payments.value.length > 0))

function fmt(minor: number, currency: string = form.currency): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}

// Suggest the amount from the payments until the agent types one.
watch(linesTotal, (v) => {
  if (!amountTouched.value && editable.value && v > 0) form.amountText = String(fromMinorUnits(v, form.currency))
})
watch(ticked, () => {
  const first = payments.value.length ? known.get([...ticked.value][0]) : undefined
  if (!receipt.value && first?.currency && !amountTouched.value) form.currency = first.currency
})

function fill(r: Receipt): void {
  receipt.value = r
  Object.assign(form, receiptFormFrom(r), { amountText: r.amount > 0 ? String(fromMinorUnits(r.amount, r.currency)) : '' })
  fileId.value = r.file_id ?? ''
  photoFileId.value = r.photo_file_id ?? ''
  amountTouched.value = r.amount > 0
  ticked.value = new Set(r.lines.map(lineKey))
  amountTexts.value = Object.fromEntries(r.lines.map((l) => [lineKey(l), String(fromMinorUnits(l.amount, r.currency))]))
  void nextTick(() => (dirty.value = false))
}

async function loadCandidates(): Promise<void> {
  candidatesLoading.value = true
  try {
    const win = days.value > 0 ? paidWindow(form.receipt_date, days.value) : null
    const list = await taxReceiptApi.candidates({
      accounting_post: form.accounting_post.trim() || undefined,
      from: win?.from,
      to: win?.to,
      dossier_id: undefined
    })
    fetched.value = list
    for (const c of list) known.set(candidateKey(c), c)
  } catch {
    fetched.value = []
  } finally {
    candidatesLoading.value = false
  }
}
const reloadCandidates = debounced(() => void loadCandidates(), 300)
watch(() => [form.accounting_post, form.receipt_date, days.value], reloadCandidates)

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const [, auth] = await Promise.all([
      listTaxpayers().then((p) => (taxpayers.value = p)).catch(() => undefined),
      propertyTaxApi.getTaxAuthority().catch(() => null)
    ])
    posts.value = auth?.accounting_posts ?? []
    if (id.value) {
      fill(await taxReceiptApi.get(id.value))
    } else {
      form.accounting_post = prefill.post ?? ''
      ticked.value = prefillKeys(prefill)
    }
    await loadCandidates()
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}
// True once the agent changed something since the receipt was last loaded or saved.
const dirty = ref(false)
watch([form, ticked, amountTexts], () => (dirty.value = true), { deep: true, flush: 'post' })

// ── live: the DGI lookup of this receipt ends ──
const live = useTaxReceiptLive((c) => {
  if (id.value && c.receiptId === id.value && !saving.value) void refreshSettled()
})
useReadingPoll(reading, live.isConnected, () => refreshSettled())

/** The lookup filled the receipt in: take the new content (the agent has not been typing on it while it was read). */
async function refreshSettled(): Promise<void> {
  if (!id.value) return
  try {
    const r = await taxReceiptApi.get(id.value)
    if (receipt.value?.status === 'reading' && r.status !== 'reading' && !dirty.value) {
      fill(r)
      void loadCandidates()
    } else {
      receipt.value = r
    }
  } catch {
    /* the next refresh tries again */
  }
}

// ── save / actions ──
async function uploadPicked(): Promise<void> {
  if (!pickedFile.value) return
  fileId.value = (await uploadFile(pickedFile.value, UPLOAD)).id
  pickedFile.value = null
}

async function save(): Promise<Receipt | null> {
  if (!canSave.value) return null
  saving.value = true
  try {
    await uploadPicked()
    const body = {
      ...receiptFields(form, typedAmount.value),
      taxpayer_profile_id: form.taxpayer_profile_id || undefined,
      file_id: fileId.value || undefined,
      payments: payments.value
    }
    const saved = id.value ? await taxReceiptApi.update(id.value, body) : await taxReceiptApi.create(body)
    fill(saved)
    if (!id.value) await router.replace({ name: 'property-tax-receipt', params: { id: saved.id } })
    return saved
  } catch (err) {
    toast.error(receiptErrorMessage(err, t, te))
    return null
  } finally {
    saving.value = false
  }
}

async function saveClicked(): Promise<void> {
  if (await save()) {
    toast.success(t('tax.receipts.saved'))
    void loadCandidates()
  }
}

async function verify(): Promise<void> {
  if (!canEdit.value || reading.value) return
  const ok = await confirmDialog({ title: t('tax.receipts.verifyTitle'), message: t('tax.receipts.verifyConfirm'), confirmLabel: t('tax.receipts.verify') })
  if (!ok) return
  const saved = await save()
  if (!saved) return
  acting.value = true
  try {
    fill(await taxReceiptApi.verify(saved.id))
    toast.success(t('tax.receipts.verified'))
  } catch (err) {
    toast.error(receiptErrorMessage(err, t, te))
  } finally {
    acting.value = false
  }
}

async function reopen(): Promise<void> {
  if (!receipt.value) return
  const ok = await confirmDialog({ title: t('tax.receipts.reopenTitle'), message: t('tax.receipts.reopenConfirm'), confirmLabel: t('tax.receipts.reopen') })
  if (!ok) return
  acting.value = true
  try {
    fill(await taxReceiptApi.unverify(receipt.value.id))
    void loadCandidates()
    toast.success(t('tax.receipts.reopened'))
  } catch (err) {
    toast.error(receiptErrorMessage(err, t, te))
  } finally {
    acting.value = false
  }
}

async function remove(): Promise<void> {
  if (!receipt.value) return
  const ok = await confirmDialog({ title: t('tax.receipts.deleteTitle'), message: t('tax.receipts.deleteConfirm'), confirmLabel: t('tax.receipts.delete'), tone: 'danger' })
  if (!ok) return
  acting.value = true
  try {
    await taxReceiptApi.remove(receipt.value.id)
    toast.success(t('tax.receipts.deleted'))
    await router.replace({ name: 'property-tax-receipts' })
  } catch (err) {
    toast.error(receiptErrorMessage(err, t, te))
  } finally {
    acting.value = false
  }
}

const UPLOAD = { entityType: 'tax_receipt', category: 'financial_document' }

function onFiles(files: File[]): void {
  pickedFile.value = files[0] ?? null
}

/** Uploads the picked file and attaches it to the saved receipt at once; nothing else changes. */
async function attachNow(): Promise<void> {
  if (!pickedFile.value || !receipt.value) return
  acting.value = true
  try {
    const uploaded = (await uploadFile(pickedFile.value, UPLOAD)).id
    const r = await taxReceiptApi.attachFile(receipt.value.id, uploaded)
    receipt.value = r
    fileId.value = r.file_id ?? uploaded
    photoFileId.value = r.photo_file_id ?? ''
    pickedFile.value = null
    toast.success(t('tax.receipts.fileAttached'))
  } catch (err) {
    toast.error(receiptErrorMessage(err, t, te))
  } finally {
    acting.value = false
  }
}

async function openFile(fid: string): Promise<void> {
  try {
    const url = await taxReceiptApi.fileUrl(fid)
    if (url) window.open(url, '_blank', 'noopener')
  } catch {
    toast.error(t('tax.files.errors.generic'))
  }
}

const issues = computed(() => (receipt.value?.lookup_issues ?? []).map((code) => {
  const { key, params } = lookupIssue(code)
  return t(`tax.receipts.issues.${key}`, params)
}))
const heading = computed(() => (receipt.value?.number ? t('tax.receipts.receiptNo', { number: receipt.value.number }) : id.value ? t('tax.receipts.title') : t('tax.receipts.newTitle')))
const verifyReason = computed(() => (block.value ? t(`tax.receipts.verifyBlocked.${block.value}`) : ''))

onMounted(load)
</script>

<template>
  <div class="space-y-6 p-6" data-testid="tax-receipt">
    <router-link :to="{ name: 'property-tax-receipts' }" class="inline-flex items-center gap-1 text-sm text-secondary-600 hover:text-ink">
      <ArrowLeftIcon class="h-4 w-4" aria-hidden="true" />{{ t('tax.receipts.backToList') }}
    </router-link>

    <div v-if="loading" class="flex h-40 items-center justify-center"><div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div></div>
    <p v-else-if="loadError" class="rounded-md bg-danger-50 p-4 text-sm text-danger-700" role="alert">{{ t('tax.receipts.loadError') }}</p>

    <template v-else>
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-2xl font-bold text-ink">{{ heading }}</h1>
          <p class="mt-1 text-sm text-secondary-600">{{ editable ? t('tax.receipts.entryHelp') : t('tax.receipts.verifiedHelp') }}</p>
        </div>
        <div v-if="receipt" class="flex flex-wrap gap-2">
          <DsBadge :tone="statusBadge(receipt).tone" data-testid="receipt-status">{{ t(`tax.receipts.status.${statusBadge(receipt).key}`) }}</DsBadge>
          <DsBadge v-if="receipt.file_missing" tone="warning" data-testid="receipt-file-missing">{{ t('tax.receipts.fileMissing') }}</DsBadge>
        </div>
      </div>

      <p v-if="reading" class="rounded-md bg-info-50 p-4 text-sm text-info-700" role="status" aria-live="polite" data-testid="receipt-reading">{{ t('tax.receipts.reading') }}</p>

      <section v-if="issues.length" class="rounded-md bg-warning-50 p-4 text-sm text-warning-800" data-testid="receipt-issues">
        <p class="font-medium">{{ t('tax.receipts.issuesTitle') }}</p>
        <ul class="mt-1 list-disc space-y-0.5 pl-5">
          <li v-for="(text, i) in issues" :key="i">{{ text }}</li>
        </ul>
      </section>

      <section class="rounded-lg bg-white p-4 shadow sm:p-6">
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          <DsField :label="t('tax.receipts.number')" required>
            <DsInput v-model="form.number" :disabled="!canEdit" autocomplete="off" data-testid="receipt-number" />
          </DsField>
          <DsField :label="t('tax.receipts.date')" required>
            <DsInput v-model="form.receipt_date" type="date" :disabled="!canEdit" data-testid="receipt-date" />
          </DsField>
          <DsField :label="t('tax.receipts.post')" :hint="t('tax.receipts.postHelp')">
            <DsInput v-model="form.accounting_post" :list="datalistId" :disabled="!canEdit" autocomplete="off" data-testid="receipt-post" />
          </DsField>
          <DsField :label="t('tax.receipts.amountIn', { currency: form.currency })" :hint="t('tax.receipts.amountHelp')">
            <DsInput v-model="form.amountText" :disabled="!canEdit" inputmode="decimal" autocomplete="off" data-testid="receipt-amount" @update:model-value="amountTouched = true" />
          </DsField>
          <DsField :label="t('tax.receipts.paymentMode')">
            <DsInput v-model="form.payment_mode" :disabled="!canEdit" autocomplete="off" data-testid="receipt-mode" />
          </DsField>
          <DsField :label="t('tax.receipts.reference')">
            <DsInput v-model="form.payment_reference" :disabled="!canEdit" autocomplete="off" data-testid="receipt-reference" />
          </DsField>
          <DsField :label="t('tax.receipts.payerName')">
            <DsInput v-model="form.payer_name" :disabled="!canEdit" autocomplete="off" data-testid="receipt-payer" />
          </DsField>
          <DsField :label="t('tax.receipts.taxpayer')" :hint="t('tax.receipts.taxpayerHelp')">
            <template #default="{ id: fieldId }">
              <SelectMenu :id="fieldId" v-model="form.taxpayer_profile_id" :options="taxpayerOptions" searchable :disabled="!canEdit" :aria-label="t('tax.receipts.taxpayer')" :search-placeholder="t('tax.receipts.searchTaxpayer')" data-testid="receipt-taxpayer" @search="onTaxpayerSearch" />
            </template>
          </DsField>
          <DsField :label="t('tax.receipts.notes')">
            <DsInput v-model="form.notes" :disabled="!canEdit" autocomplete="off" data-testid="receipt-notes" />
          </DsField>
        </div>
        <datalist :id="datalistId"><option v-for="p in posts" :key="p.code" :value="p.code">{{ p.name }}</option></datalist>
      </section>

      <section class="rounded-lg bg-white p-4 shadow sm:p-6">
        <h2 class="text-lg font-medium text-ink">{{ t('tax.receipts.fileTitle') }}</h2>
        <p class="mb-3 text-sm text-secondary-600">{{ t('tax.receipts.fileHelp') }}</p>
        <div class="flex flex-wrap items-center gap-3">
          <FileDropZone v-if="canEdit" compact accept=".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png" :max-size-mb="20" :aria-label="t('tax.receipts.fileTitle')" :file-name="pickedFile?.name" input-test-id="receipt-file" @files="onFiles" />
          <DsButton v-if="canEdit && receipt && pickedFile" size="sm" :loading="acting" data-testid="receipt-file-attach" @click="attachNow">{{ fileId ? t('tax.receipts.replaceFile') : t('tax.receipts.attachFile') }}</DsButton>
          <DsButton v-if="fileId" variant="secondary" size="sm" data-testid="receipt-file-open" @click="openFile(fileId)">{{ t('tax.receipts.viewFile') }}</DsButton>
          <DsButton v-if="photoFileId" variant="secondary" size="sm" data-testid="receipt-photo-open" @click="openFile(photoFileId)">{{ t('tax.receipts.viewPhoto') }}</DsButton>
          <a v-if="receipt?.dgi_link" :href="receipt.dgi_link" target="_blank" rel="noopener noreferrer" class="text-sm font-medium text-primary-700 hover:underline" data-testid="receipt-dgi-link">{{ t('tax.receipts.checkOnDgi') }}</a>
          <span v-if="!fileId && !canEdit" class="text-sm text-secondary-500">{{ t('tax.receipts.noFile') }}</span>
        </div>
      </section>

      <section class="rounded-lg bg-white p-4 shadow sm:p-6">
        <h2 class="text-lg font-medium text-ink">{{ t('tax.receipts.paymentsTitle') }}</h2>
        <p class="mb-3 text-sm text-secondary-600">{{ t('tax.receipts.paymentsHelp') }}</p>
        <TaxReceiptPaymentPicker
          v-model:ticked="ticked"
          v-model:amounts="amountTexts"
          v-model:days="days"
          :candidates="shown"
          :kept="receipt?.lines ?? []"
          :currency="form.currency"
          :loading="candidatesLoading"
          :readonly="!canEdit"
        />
        <dl class="mt-4 flex flex-wrap justify-end gap-x-8 gap-y-1 text-sm" data-testid="receipt-totals">
          <div class="flex gap-2"><dt class="text-secondary-600">{{ t('tax.receipts.linesTotal') }}</dt><dd class="font-medium tabular-nums" data-testid="receipt-lines-total">{{ fmt(editable ? linesTotal : (receipt?.lines_total ?? 0)) }}</dd></div>
          <div v-if="gap !== 0 && (payments.length > 0 || (receipt?.line_count ?? 0) > 0)" class="flex gap-2 text-warning-700" data-testid="receipt-gap">
            <dt>{{ gap > 0 ? t('tax.receipts.gapMore') : t('tax.receipts.gapLess') }}</dt><dd class="font-medium tabular-nums">{{ fmt(Math.abs(gap)) }}</dd>
          </div>
        </dl>
        <p v-if="gap !== 0 && payments.length > 0" class="mt-1 text-right text-xs text-secondary-600">{{ t('tax.receipts.gapHelp') }}</p>
      </section>

      <p v-if="receipt?.verified_at" class="text-sm text-secondary-600" data-testid="receipt-verified-on">
        {{ receipt.verified_source === 'dgi' ? t('tax.receipts.verifiedByDgiOn', { date: formatDateTime(receipt.verified_at, locale) }) : t('tax.receipts.verifiedOn', { date: formatDateTime(receipt.verified_at, locale) }) }}
      </p>

      <div v-if="canManageTax" class="flex flex-wrap items-center justify-end gap-2">
        <p v-if="editable && receipt && verifyReason" class="mr-auto text-sm text-secondary-600" data-testid="receipt-verify-reason">{{ verifyReason }}</p>
        <DsButton v-if="receipt && editable" variant="danger" :disabled="acting || saving" data-testid="receipt-delete" @click="remove">{{ t('tax.receipts.delete') }}</DsButton>
        <DsButton v-if="receipt && !editable" variant="secondary" :loading="acting" data-testid="receipt-reopen" @click="reopen">{{ t('tax.receipts.reopen') }}</DsButton>
        <template v-if="editable">
          <DsButton variant="secondary" :loading="saving" :disabled="!canSave" data-testid="receipt-save" @click="saveClicked">{{ t('tax.receipts.save') }}</DsButton>
          <DsButton v-if="receipt" :loading="acting" :disabled="!!block || acting || saving || !canSave" data-testid="receipt-verify" @click="verify">{{ t('tax.receipts.verify') }}</DsButton>
        </template>
      </div>
    </template>
  </div>
</template>
