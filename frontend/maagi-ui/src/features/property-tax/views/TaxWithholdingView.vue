<template>
  <div class="space-y-6 p-6" data-testid="tax-withholding">
    <div>
      <h1 class="text-2xl font-semibold text-gray-900">{{ t('tax.withholding.title') }}</h1>
      <p class="mt-1 max-w-3xl text-sm text-gray-600">{{ t('tax.withholding.subtitle') }}</p>
    </div>

    <div class="rounded-lg bg-white shadow" :class="{ 'opacity-60': loading }" :aria-busy="loading">
      <div class="flex flex-wrap items-center gap-3 border-b border-gray-200 px-6 py-3">
        <select
          id="withholding-status"
          v-model="status"
          :aria-label="t('tax.withholding.statusFilter')"
          class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
          data-testid="withholding-status-filter"
        >
          <option value="">{{ t('tax.withholding.allStatuses') }}</option>
          <option v-for="s in statuses" :key="s" :value="s">{{ t(`tax.withholding.status.${s}`) }}</option>
        </select>
        <label class="flex items-center gap-2 text-sm text-gray-700">
          <input id="withholding-overdue" v-model="overdueOnly" type="checkbox" class="rounded border-gray-300 text-blue-600" data-testid="withholding-overdue-only" />
          {{ t('tax.withholding.overdueOnly') }}
        </label>
        <span class="ml-auto text-sm text-gray-600" data-testid="withholding-total">{{ t('tax.withholding.count', { count: total }) }}</span>
      </div>

      <p v-if="unresolved > 0" class="border-b border-amber-200 bg-amber-50 px-6 py-2 text-sm text-amber-800" role="status">
        {{ t('tax.withholding.unresolved', { count: unresolved }) }}
      </p>
      <p v-if="loadError" class="p-6 text-sm text-red-700" role="alert">{{ t('tax.withholding.loadError') }}</p>
      <p v-else-if="!loading && shown.length === 0" class="p-8 text-center text-sm text-gray-500" data-testid="withholding-empty">
        {{ status || overdueOnly ? t('tax.withholding.noMatch') : t('tax.withholding.empty') }}
      </p>

      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead>
            <tr class="text-xs font-medium uppercase tracking-wider text-gray-500">
              <th class="px-4 py-3 text-left">{{ t('tax.withholding.dueDate') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.withholding.renter') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.withholding.owner') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.withholding.months') }}</th>
              <th class="px-4 py-3 text-right">{{ t('tax.withholding.amount') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.withholding.statusLabel') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr
              v-for="p in shown"
              :key="p.id"
              class="cursor-pointer hover:bg-gray-50"
              :class="{ 'bg-blue-50': selected?.id === p.id }"
              :data-testid="`withholding-row-${p.id}`"
              @click="select(p.id)"
            >
              <td class="px-4 py-3 text-sm tabular-nums">
                {{ formatCalendarDate(p.due_date) }}
                <span v-if="p.overdue" class="ml-1 inline-flex rounded-full bg-red-100 px-2 py-0.5 text-xs font-medium text-red-700">{{ t('tax.withholding.overdue') }}</span>
              </td>
              <td class="px-4 py-3 text-sm">
                <span class="block font-medium text-gray-900">{{ p.renter_name || '-' }}</span>
                <span class="block text-xs text-gray-500" data-testid="withholding-renter-tax-number">{{ taxNumberField.label.value }} : {{ p.renter_tax_number || '—' }}</span>
                <span class="block text-xs text-gray-500">{{ p.property_name }}<template v-if="p.lease_number"> · {{ p.lease_number }}</template></span>
              </td>
              <td class="px-4 py-3 text-sm text-gray-700">{{ p.owner_name || '-' }}</td>
              <td class="px-4 py-3 text-sm text-gray-700">{{ monthRange(p.period_from, p.period_to) }}</td>
              <td class="px-4 py-3 text-right text-sm font-semibold tabular-nums">{{ money(p.amount, p.currency) }}</td>
              <td class="px-4 py-3 text-sm">
                <span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium" :class="statusClass(p.status)">{{ t(`tax.withholding.status.${p.status}`) }}</span>
                <span class="ml-2 text-xs text-gray-500">{{ t('tax.withholding.documentsCount', { have: haveCount(p), need: p.required_proofs.length }) }}</span>
                <span
                  v-if="p.dgi_statement"
                  class="mt-1 block w-fit rounded-full bg-teal-50 px-2 py-0.5 text-xs font-medium text-teal-800"
                  :data-testid="`withholding-dgi-${p.id}`"
                >{{ t('tax.withholding.dgi.badge') }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <ListPagination v-model:page="page" :total="total" :limit="pageSize" />
    </div>

    <!-- Detail of the selected proof request -->
    <section v-if="selected" class="rounded-lg bg-white p-6 shadow" data-testid="withholding-detail" :aria-busy="detailLoading">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-medium text-gray-900">
            {{ t('tax.withholding.detailTitle', { renter: selected.renter_name || '-', date: formatCalendarDate(selected.due_date) }) }}
          </h2>
          <p class="mt-1 text-sm text-gray-600" data-testid="withholding-detail-tax-number">
            {{ taxNumberField.label.value }} : {{ selected.renter_tax_number || '—' }}
          </p>
          <p class="mt-1 text-sm text-gray-600">
            {{ t('tax.withholding.detailSummary', { amount: money(selected.amount, selected.currency), months: monthRange(selected.period_from, selected.period_to), owner: selected.owner_name || '-' }) }}
          </p>
          <div v-if="selected.dgi_statement" class="mt-3 rounded-md border border-teal-200 bg-teal-50 p-3 text-sm text-teal-900" data-testid="withholding-dgi-detail">
            <p class="font-medium">{{ t('tax.withholding.dgi.title') }}</p>
            <p>
              {{ t('tax.withholding.dgi.summary', { year: selected.dgi_statement.fiscal_year, amount: money(selected.dgi_statement.applied_amount, selected.currency), date: formatCalendarDate(selected.dgi_statement.statement_at) }) }}
              <template v-if="selected.dgi_statement.receipt_numbers.length"> {{ t('tax.withholding.dgi.receipts', { numbers: selected.dgi_statement.receipt_numbers.join(', ') }) }}</template>
            </p>
            <p class="mt-1 text-xs text-teal-800">{{ t('tax.withholding.dgi.help') }}</p>
            <router-link :to="{ name: 'property-tax-statement', params: { id: selected.dgi_statement.statement_id } }" class="mt-1 inline-block text-xs font-medium text-teal-900 underline">
              {{ t('tax.withholding.dgi.open') }}
            </router-link>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-if="canManageTax && ['expected', 'partial', 'requested'].includes(selected.status)"
            type="button"
            class="btn-outline text-sm"
            :disabled="working"
            data-testid="withholding-send-request"
            @click="sendRequest"
          >
            {{ t('tax.withholding.sendRequest') }}
          </button>
          <button
            v-if="canManageTax && selected.status === 'received'"
            type="button"
            class="btn-primary text-sm"
            :disabled="working"
            data-testid="withholding-verify"
            @click="verify"
          >
            {{ t('tax.withholding.verify') }}
          </button>
          <span
            v-else-if="selected.status === 'verified' || selected.status === 'credited'"
            class="inline-flex rounded-full bg-green-100 px-3 py-1 text-sm font-medium text-green-800"
            data-testid="withholding-verified"
          >
            {{ t('tax.withholding.verifiedOn', { date: formatCalendarDate(selected.verified_at) }) }}
          </span>
        </div>
      </div>

      <div v-if="selected.credits?.length" class="mt-4 rounded-md bg-green-50 px-4 py-3 text-sm text-green-900" data-testid="withholding-credits">
        <span class="font-medium">{{ t('tax.withholding.credits') }}</span>
        <span v-for="c in selected.credits" :key="c.fiscal_year" class="ml-3 tabular-nums">
          {{ t('tax.withholding.creditYear', { year: c.fiscal_year, amount: money(c.amount, c.currency) }) }}
        </span>
      </div>

      <div v-if="selected.requests?.length" class="mt-4" data-testid="withholding-requests">
        <h3 class="text-sm font-medium text-gray-900">{{ t('tax.withholding.requests') }}</h3>
        <ul class="mt-2 space-y-1 text-sm text-gray-700">
          <li v-for="(r, i) in selected.requests" :key="i">
            {{ formatCalendarDate(r.created_at) }} · {{ t(`tax.withholding.channel.${r.channel}`) }} · {{ r.sent_to }}
            · {{ r.manual ? t('tax.withholding.requestManual') : t('tax.withholding.requestAuto') }}
            <span v-if="r.status === 'failed'" class="ml-1 text-red-700">({{ t('tax.withholding.requestFailed') }})</span>
          </li>
        </ul>
      </div>

      <div v-if="selected.invoices?.length" class="mt-4">
        <h3 class="text-sm font-medium text-gray-900">{{ t('tax.withholding.invoices') }}</h3>
        <ul class="mt-2 divide-y divide-gray-100 rounded-md border border-gray-200 text-sm">
          <li v-for="inv in selected.invoices" :key="inv.invoice_id" class="flex justify-between gap-3 px-3 py-2">
            <span>{{ monthRange(inv.period_start, inv.period_end) }} <span class="text-xs text-gray-500">{{ inv.invoice_number }}</span></span>
            <span class="tabular-nums">{{ money(inv.amount, selected.currency) }}</span>
          </li>
        </ul>
      </div>

      <div class="mt-6 grid gap-4 md:grid-cols-2">
        <div v-for="code in selected.required_proofs" :key="code" class="rounded-md border border-gray-200 p-4" :data-testid="`proof-${code}`">
          <h3 class="text-sm font-medium text-gray-900">{{ proofLabel(code) }}</h3>
          <ul v-if="docsFor(code).length" class="mt-2 space-y-2">
            <li v-for="d in docsFor(code)" :key="d.id" class="flex items-start justify-between gap-2 text-sm" :data-testid="`proof-document-${d.id}`">
              <div class="min-w-0">
                <button type="button" class="text-blue-700 hover:underline" @click="openFile(d.file_id)">{{ t('tax.withholding.viewDocument') }}</button>
                <span v-if="d.reference" class="ml-2 text-gray-700">{{ d.reference }}</span>
                <span v-if="d.amount != null" class="ml-2 tabular-nums text-gray-700">{{ money(d.amount, selected.currency) }}</span>
                <span v-if="d.document_date" class="ml-2 text-gray-500">{{ formatCalendarDate(d.document_date) }}</span>
              </div>
              <button
                v-if="canManageTax && selected.status !== 'verified' && selected.status !== 'credited'"
                type="button"
                class="text-xs text-red-600 hover:underline"
                :disabled="working"
                :data-testid="`proof-remove-${d.id}`"
                @click="remove(d.id)"
              >
                {{ t('tax.withholding.remove') }}
              </button>
            </li>
          </ul>
          <p v-else class="mt-2 text-sm text-gray-500">{{ t('tax.withholding.missing') }}</p>

          <form
            v-if="canManageTax && selected.status !== 'verified' && selected.status !== 'credited'"
            class="mt-3 space-y-2"
            @submit.prevent="upload(code)"
          >
            <FileDropZone
              compact
              accept="application/pdf,image/*"
              :max-size-mb="20"
              :aria-label="t('tax.withholding.file')"
              :file-name="forms[code].file?.name"
              :input-test-id="`proof-file-${code}`"
              @files="(f) => onFiles(code, f)"
            />
            <div class="grid grid-cols-2 gap-2">
              <input
                :id="`proof-reference-${code}`"
                v-model="forms[code].reference"
                type="text"
                :placeholder="t('tax.withholding.reference')"
                :aria-label="t('tax.withholding.reference')"
                class="rounded-md border-gray-300 text-sm"
                :data-testid="`proof-reference-${code}`"
              />
              <input
                :id="`proof-amount-${code}`"
                v-model.number="forms[code].amount"
                type="number"
                min="0"
                :placeholder="t('tax.withholding.documentAmount')"
                :aria-label="t('tax.withholding.documentAmount')"
                class="rounded-md border-gray-300 text-sm"
                :data-testid="`proof-amount-${code}`"
              />
            </div>
            <button type="submit" class="btn-outline text-sm" :disabled="!forms[code].file || working" :data-testid="`proof-upload-${code}`">
              {{ t('tax.withholding.attach') }}
            </button>
          </form>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import propertyTaxApi, { type WithholdingProof, type WithholdingProofStatus } from '@/services/propertyTaxApi'
import { leaseApi } from '@/services/leaseApi'
import ListPagination from '@/components/common/ListPagination.vue'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { useTaxNumberField } from '@/composables/useTaxNumberField'
import { useTaxPermissions } from '../composables/useTaxPermissions'

const { t, locale } = useI18n()
const taxNumberField = useTaxNumberField()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const statuses: WithholdingProofStatus[] = ['expected', 'partial', 'received', 'verified', 'requested', 'credited']
const proofs = ref<WithholdingProof[]>([])
const total = ref(0)
const unresolved = ref(0)
const page = ref(1)
const pageSize = 50
const status = ref('')
const overdueOnly = ref(false)
const loading = ref(false)
const loadError = ref(false)
const selected = ref<WithholdingProof | null>(null)
const detailLoading = ref(false)
const working = ref(false)
const proofLabels = ref<Record<string, Record<string, string>>>({})
const forms = reactive<Record<string, { file: File | null; reference: string; amount: number | null }>>({})

const shown = computed(() => (overdueOnly.value ? proofs.value.filter((p) => p.overdue) : proofs.value))

function money(amount: number, currency: string) {
  return formatMoney(fromMinorUnits(amount, currency), currency)
}
function monthRange(from: string, to: string) {
  const fmt = new Intl.DateTimeFormat(locale.value, { month: 'short', year: 'numeric', timeZone: 'UTC' })
  const a = fmt.format(new Date(from))
  const b = fmt.format(new Date(to))
  return a === b ? a : `${a} – ${b}`
}
function statusClass(s: WithholdingProofStatus) {
  switch (s) {
    case 'verified':
    case 'credited':
      return 'bg-green-100 text-green-800'
    case 'received':
      return 'bg-blue-100 text-blue-800'
    case 'partial':
      return 'bg-amber-100 text-amber-800'
    case 'requested':
      return 'bg-red-100 text-red-700'
    default:
      return 'bg-gray-100 text-gray-700'
  }
}
function haveCount(p: WithholdingProof) {
  return p.required_proofs.filter((c) => p.documents.some((d) => d.proof_code === c)).length
}
function proofLabel(code: string) {
  const labels = proofLabels.value[code]
  return labels?.[locale.value.slice(0, 2)] || labels?.en || t('tax.withholding.document')
}
function docsFor(code: string) {
  return selected.value?.documents.filter((d) => d.proof_code === code) ?? []
}
function resetForms(p: WithholdingProof) {
  for (const code of p.required_proofs) forms[code] = { file: null, reference: '', amount: null }
}

async function load() {
  loading.value = true
  loadError.value = false
  try {
    const res = await propertyTaxApi.listWithholdingProofs({ status: status.value, page: page.value, pageSize })
    proofs.value = res.items
    total.value = res.total
    unresolved.value = res.unresolved
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

async function select(id: string) {
  detailLoading.value = true
  try {
    const p = await propertyTaxApi.getWithholdingProof(id)
    resetForms(p)
    selected.value = p
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'tax.withholding.loadError'))
  } finally {
    detailLoading.value = false
  }
}

function onFiles(code: string, files: File[]) {
  forms[code].file = files[0] ?? null
}

async function afterChange(p: WithholdingProof, message: string) {
  resetForms(p)
  selected.value = p
  toast.success(message)
  await load()
}

async function upload(code: string) {
  const p = selected.value
  const form = forms[code]
  if (!p || !form?.file) return
  working.value = true
  try {
    const amount = typeof form.amount === 'number' && form.amount >= 0 ? form.amount : undefined
    const updated = await propertyTaxApi.addWithholdingProofDocument(p.id, form.file, {
      proofCode: code,
      reference: form.reference,
      amount
    })
    await afterChange(updated, t('tax.withholding.attached'))
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'tax.withholding.actionError'))
  } finally {
    working.value = false
  }
}

async function remove(documentId: string) {
  const p = selected.value
  if (!p) return
  working.value = true
  try {
    await afterChange(await propertyTaxApi.removeWithholdingProofDocument(p.id, documentId), t('tax.withholding.removed'))
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'tax.withholding.actionError'))
  } finally {
    working.value = false
  }
}

async function sendRequest() {
  const p = selected.value
  if (!p) return
  working.value = true
  try {
    await afterChange(await propertyTaxApi.requestWithholdingProof(p.id), t('tax.withholding.requestSent'))
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'tax.withholding.actionError'))
  } finally {
    working.value = false
  }
}

async function verify() {
  const p = selected.value
  if (!p) return
  working.value = true
  try {
    await afterChange(await propertyTaxApi.verifyWithholdingProof(p.id), t('tax.withholding.verifiedToast'))
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'tax.withholding.actionError'))
  } finally {
    working.value = false
  }
}

async function openFile(fileId: string) {
  try {
    const url = await propertyTaxApi.fileUrl(fileId)
    if (url) window.open(url, '_blank', 'noopener')
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'tax.withholding.actionError'))
  }
}

async function loadProofLabels() {
  try {
    const rule = await leaseApi.getRentWithholdingRule()
    proofLabels.value = Object.fromEntries((rule?.proofs ?? []).map((p) => [p.code, p.labels]))
  } catch {
    proofLabels.value = {}
  }
}

watch([status, page], () => void load())
onMounted(() => {
  void load()
  void loadProofLabels()
})
</script>
