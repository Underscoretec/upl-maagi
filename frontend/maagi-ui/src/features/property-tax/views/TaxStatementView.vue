<script setup lang="ts">
/**
 * One DGI account statement: new, draft being typed, or recorded (with each row's outcome).
 * The statement is typed by hand from the paper statement; recording is done once.
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsField, DsInput } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import propertyTaxApi, { type TaxAuthorityPost } from '@/services/propertyTaxApi'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import { uploadFile } from '@/services/fileUploadService'
import taxStatementApi, { debounced, keepChosen, listTaxpayers, taxpayerAliases, type TaxpayerOption } from '@/services/taxStatementApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { getDefaultCurrency } from '@/utils/currency'
import { formatDateTime } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import TaxStatementGrid from '../components/TaxStatementGrid.vue'
import TaxStatementOutcome from '../components/TaxStatementOutcome.vue'
import ResolveDifferenceDialog from '../components/ResolveDifferenceDialog.vue'
import TaxStatementParts from '../components/TaxStatementParts.vue'
import { statementErrorMessage } from '../utils/taxStatementErrors'
import {
  gridRowsValid,
  isoToLocalInput,
  localInputToIso,
  rowsBody,
  toGridRow,
  totalGaps,
  zeroAmounts,
  emptyGridRow,
  type GridRow,
  type Statement,
  type StatementAmounts,
  type StatementRow
} from '../utils/taxStatements'

const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const id = computed(() => (typeof route.params.id === 'string' ? route.params.id : ''))
const statement = ref<Statement | null>(null)
const loading = ref(false)
const loadError = ref(false)
const saving = ref(false)
const taxpayers = ref<TaxpayerOption[]>([])
const posts = ref<TaxAuthorityPost[]>([])

const profileId = ref('')
const accountNumber = ref('')
const statementAt = ref('')
const taxLabel = ref(t('tax.statements.defaultTaxLabel'))
const currency = ref(getDefaultCurrency())
const fileId = ref('')
const pickedFile = ref<File | null>(null)
const rows = ref<GridRow[]>([emptyGridRow()])
const total = ref<StatementAmounts>(zeroAmounts())

const recorded = computed(() => statement.value?.status === 'recorded')
const attaching = ref(false)
// A recorded statement keeps its typed content; only its file can still be attached or replaced.
const canAttach = computed(() => canManageTax.value && recorded.value)
const editable = computed(() => canManageTax.value && !recorded.value)
const taxpayerOptions = computed(() =>
  taxpayers.value.map((p) => ({
    value: p.profile_id,
    label: titledName(p.name, p.salutation, t),
    description: p.last4 ? `•••• ${p.last4}` : undefined,
    aliases: taxpayerAliases(p)
  }))
)
// The server searches the taxpayers by the owner's name or code; the chosen one stays in the list.
const onTaxpayerSearch = debounced((q: string) => {
  listTaxpayers(q)
    .then((list) => (taxpayers.value = keepChosen(list, taxpayers.value, profileId.value)))
    .catch(() => undefined)
})
const ownerName = computed(() => {
  const s = statement.value
  return s?.owner_name || taxpayerOptions.value.find((o) => o.value === profileId.value)?.label || ''
})
const canSave = computed(() => editable.value && !saving.value && !!profileId.value && !!localInputToIso(statementAt.value))
const canRecord = computed(() => canSave.value && gridRowsValid(rows.value) && totalGaps(rowsBody(rows.value), total.value).length === 0)

function fill(s: Statement): void {
  statement.value = s
  profileId.value = s.taxpayer_profile_id
  accountNumber.value = s.account_number
  statementAt.value = isoToLocalInput(s.statement_at)
  taxLabel.value = s.tax_label
  currency.value = s.currency || currency.value
  fileId.value = s.file_id ?? ''
  rows.value = s.rows.length ? s.rows.map(toGridRow) : [emptyGridRow()]
  total.value = { ...zeroAmounts(), ...s.total }
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const [, auth] = await Promise.all([
      listTaxpayers().then((p) => (taxpayers.value = p)).catch(() => undefined),
      propertyTaxApi.getTaxAuthority().catch(() => null)
    ])
    posts.value = auth?.accounting_posts ?? []
    if (id.value) fill(await taxStatementApi.get(id.value))
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

/** Uploads the picked file first, then saves the draft (created on the first save). */
async function save(): Promise<Statement | null> {
  if (!canSave.value) return null
  saving.value = true
  try {
    if (pickedFile.value) {
      fileId.value = (await uploadFile(pickedFile.value, UPLOAD)).id
      pickedFile.value = null
    }
    const common = {
      account_number: accountNumber.value.trim(),
      statement_at: localInputToIso(statementAt.value),
      tax_label: taxLabel.value.trim(),
      file_id: fileId.value || undefined,
      total: total.value,
      rows: rowsBody(rows.value)
    }
    const saved = id.value
      ? await taxStatementApi.update(id.value, common)
      : await taxStatementApi.create({ ...common, taxpayer_profile_id: profileId.value, currency: currency.value })
    fill(saved)
    if (!id.value) await router.replace({ name: 'property-tax-statement', params: { id: saved.id } })
    return saved
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
    return null
  } finally {
    saving.value = false
  }
}

async function saveDraft(): Promise<void> {
  if (await save()) toast.success(t('tax.statements.draftSaved'))
}

async function record(): Promise<void> {
  if (!canRecord.value) return
  const ok = await confirmDialog({
    title: t('tax.statements.recordTitle'),
    message: [t('tax.statements.recordConfirm', { count: rowsBody(rows.value).length }), fileId.value || pickedFile.value ? '' : t('tax.statements.recordWithoutFile')]
      .filter(Boolean)
      .join(' '),
    confirmLabel: t('tax.statements.record')
  })
  if (!ok) return
  const saved = await save()
  if (!saved) return
  saving.value = true
  try {
    fill(await taxStatementApi.record(saved.id))
    toast.success(t('tax.statements.recordedToast', { differences: statement.value?.difference_count ?? 0 }, statement.value?.difference_count ?? 0))
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
  } finally {
    saving.value = false
  }
}

const UPLOAD = { entityType: 'tax_account_statement', category: 'financial_document' }

function onFiles(files: File[]): void {
  pickedFile.value = files[0] ?? null
}

/** Uploads the picked file and attaches it to the recorded statement. */
async function attachFile(): Promise<void> {
  if (!pickedFile.value || !statement.value) return
  attaching.value = true
  try {
    const uploaded = (await uploadFile(pickedFile.value, UPLOAD)).id
    fill(await taxStatementApi.attachFile(statement.value.id, uploaded))
    pickedFile.value = null
    toast.success(t('tax.statements.fileAttached'))
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
  } finally {
    attaching.value = false
  }
}

const reading = ref(false)
const readIssues = ref<string[]>([])
// Reading needs a taxpayer and a file (picked now or attached); the server tells a scan from a downloaded PDF.
const canRead = computed(() => editable.value && !!profileId.value && (!!pickedFile.value || !!fileId.value))

/** Saves the draft with its file, then reads the file into it: rows, payments and withholdings. */
async function readFromFile(): Promise<void> {
  if (!localInputToIso(statementAt.value)) statementAt.value = isoToLocalInput(new Date().toISOString())
  const saved = await save()
  if (!saved) return
  reading.value = true
  try {
    const s = await taxStatementApi.readFile(saved.id)
    fill(s)
    readIssues.value = s.read_issues ?? []
    toast.success(t('tax.statements.read.done', { rows: s.rows.length, payments: s.payments?.length ?? 0 }))
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
  } finally {
    reading.value = false
  }
}

const resolveOpen = ref(false)
const resolveRow = ref<StatementRow | null>(null)
const resolving = ref(false)

function openResolve(row: StatementRow): void {
  resolveRow.value = row
  resolveOpen.value = true
}

/** Resolves the differences of one row; its task closes. */
async function resolveDifference(p: { row: StatementRow; outcome: string; note: string }): Promise<void> {
  if (!statement.value || !p.row.id) return
  resolving.value = true
  try {
    fill(await taxStatementApi.resolveDifference(statement.value.id, p.row.id, p.outcome, p.note))
    resolveOpen.value = false
    toast.success(t('tax.statements.resolve.done'))
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
  } finally {
    resolving.value = false
  }
}

async function openFile(): Promise<void> {
  try {
    const url = await taxStatementApi.fileUrl(fileId.value)
    if (url) window.open(url, '_blank', 'noopener')
  } catch {
    toast.error(t('tax.files.errors.generic'))
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-6 p-6" data-testid="tax-statement">
    <router-link :to="{ name: 'property-tax-statements' }" class="inline-flex items-center gap-1 text-sm text-secondary-600 hover:text-ink">
      <ArrowLeftIcon class="h-4 w-4" aria-hidden="true" />{{ t('tax.statements.backToList') }}
    </router-link>

    <div v-if="loading" class="flex h-40 items-center justify-center"><div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div></div>
    <p v-else-if="loadError" class="rounded-md bg-danger-50 p-4 text-sm text-danger-700" role="alert">{{ t('tax.statements.loadError') }}</p>

    <template v-else>
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-2xl font-bold text-ink">{{ id ? t('tax.statements.statementOf', { name: ownerName }) : t('tax.statements.newTitle') }}</h1>
          <p class="mt-1 text-sm text-secondary-600">{{ recorded ? t('tax.statements.recordedHelp') : t('tax.statements.entryHelp') }}</p>
        </div>
        <div v-if="statement" class="flex flex-wrap gap-2">
          <DsBadge :tone="recorded ? 'success' : 'neutral'" data-testid="statement-status">{{ t(`tax.statements.status.${statement.status}`) }}</DsBadge>
          <DsBadge v-if="recorded && statement.file_missing" tone="warning" data-testid="statement-file-missing">{{ t('tax.statements.fileMissing') }}</DsBadge>
        </div>
      </div>

      <p v-if="recorded && statement?.file_missing" class="rounded-md bg-warning-50 p-4 text-sm text-warning-700" role="status" data-testid="statement-file-missing-help">
        {{ t('tax.statements.fileMissingHelp') }}
      </p>

      <div v-if="statement?.read_from_file && !recorded" class="rounded-md bg-info-50 p-4 text-sm text-info-700" role="status" data-testid="statement-read-notice">
        <p>{{ t('tax.statements.read.readNotice', { name: statement.taxpayer_name || ownerName }) }}</p>
        <ul v-if="readIssues.length" class="mt-2 list-disc pl-5" data-testid="statement-read-issues">
          <li v-for="issue in readIssues" :key="issue">{{ t(`tax.statements.read.issues.${issue}`) }}</li>
        </ul>
      </div>

      <section class="rounded-lg bg-white p-4 shadow sm:p-6">
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          <DsField :label="t('tax.statements.taxpayer')" required>
            <template #default="{ id: fieldId }">
              <SelectMenu
                :id="fieldId"
                v-model="profileId"
                :options="taxpayerOptions"
                searchable
                :disabled="!!id"
                :placeholder="t('tax.statements.pickTaxpayer')"
                :search-placeholder="t('tax.statements.searchTaxpayer')"
                :aria-label="t('tax.statements.taxpayer')"
                data-testid="statement-taxpayer"
                @search="onTaxpayerSearch"
              />
            </template>
          </DsField>
          <DsField :label="t('tax.statements.accountNumber')" :hint="t('tax.statements.accountNumberHelp')">
            <DsInput v-model="accountNumber" :disabled="!editable" autocomplete="off" data-testid="statement-account-number" />
          </DsField>
          <DsField :label="t('tax.statements.statementAt')" required>
            <DsInput v-model="statementAt" type="datetime-local" :disabled="!editable" data-testid="statement-at" />
          </DsField>
          <DsField :label="t('tax.statements.taxLabel')">
            <DsInput v-model="taxLabel" :disabled="!editable" data-testid="statement-tax-label" />
          </DsField>
          <DsField :label="t('tax.statements.file')" :hint="t('tax.statements.fileHelp')">
            <div class="flex flex-wrap items-center gap-3">
              <FileDropZone v-if="editable || canAttach" compact accept=".pdf,image/*" :max-size-mb="20" :aria-label="t('tax.statements.file')" :file-name="pickedFile?.name" input-test-id="statement-file" @files="onFiles" />
              <DsButton v-if="canAttach && pickedFile" size="sm" :loading="attaching" data-testid="statement-file-attach" @click="attachFile">
                {{ fileId ? t('tax.statements.replaceFile') : t('tax.statements.attachFile') }}
              </DsButton>
              <DsButton v-if="fileId" variant="secondary" size="sm" data-testid="statement-file-open" @click="openFile">{{ t('tax.statements.viewFile') }}</DsButton>
              <DsButton v-if="canRead" size="sm" :loading="reading" data-testid="statement-read-file" @click="readFromFile">{{ t('tax.statements.read.action') }}</DsButton>
              <span v-else-if="!editable && !canAttach" class="text-sm text-secondary-500">{{ t('tax.statements.noFile') }}</span>
            </div>
          </DsField>
          <p v-if="statement?.recorded_at" class="self-end text-sm text-secondary-600">{{ t('tax.statements.recordedOn', { date: formatDateTime(statement.recorded_at, locale) }) }}</p>
        </div>
      </section>

      <section class="rounded-lg bg-white p-4 shadow sm:p-6">
        <template v-if="recorded && statement">
          <h2 class="mb-1 text-lg font-medium text-ink">{{ t('tax.statements.outcome.title') }}</h2>
          <p class="mb-4 text-sm text-secondary-600" data-testid="statement-summary">{{ t('tax.statements.outcome.summary', { rows: statement.row_count, differences: statement.difference_count }) }}</p>
          <TaxStatementOutcome
            :rows="statement.rows"
            :currency="currency"
            :can-resolve="canAttach"
            :file-missing="!!statement.file_missing"
            @resolve="openResolve"
          />
          <ResolveDifferenceDialog v-model:open="resolveOpen" :row="resolveRow" :saving="resolving" @resolve="resolveDifference" />
        </template>
        <template v-else>
          <h2 class="mb-1 text-lg font-medium text-ink">{{ t('tax.statements.rowsTitle') }}</h2>
          <p class="mb-4 text-sm text-secondary-600">{{ t('tax.statements.rowsHelp') }}</p>
          <TaxStatementGrid v-model:rows="rows" v-model:total="total" :currency="currency" :posts="posts" :readonly="!editable" />
        </template>
      </section>

      <section v-if="statement && ((statement.payments?.length ?? 0) > 0 || (statement.withholdings?.length ?? 0) > 0)" class="rounded-lg bg-white p-4 shadow sm:p-6">
        <TaxStatementParts :payments="statement.payments ?? []" :withholdings="statement.withholdings ?? []" :currency="currency" :recorded="recorded" />
      </section>

      <div v-if="editable" class="flex flex-wrap justify-end gap-2">
        <DsButton variant="secondary" :loading="saving" :disabled="!canSave" data-testid="statement-save-draft" @click="saveDraft">{{ t('tax.statements.saveDraft') }}</DsButton>
        <DsButton :loading="saving" :disabled="!canRecord" data-testid="statement-record" @click="record">{{ t('tax.statements.record') }}</DsButton>
      </div>
    </template>
  </div>
</template>
