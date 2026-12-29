<!--
  TaxpayerDocumentsView — a taxpayer's documents (property tax redesign P0.5b): every notice, account statement,
  receipt and certificate the tax calls for, and whether the agency holds it. Missing documents are asked for at the
  tax office (the tax office task of their accounting post lists them) or marked not available with the reason; the
  certificates the country's authority issues are asked for and recorded here. P0.5b2: the owner's tax authorization
  (the tax office needs one covering the documents), requests to the owner, their answers and sending a copy back.
-->
<template>
  <div class="space-y-6 p-6" data-testid="taxpayer-documents">
    <router-link :to="{ name: 'property-tax-accounts' }" class="inline-flex items-center gap-1 text-sm text-secondary-600 hover:text-ink">
      <ArrowLeftIcon class="h-4 w-4" aria-hidden="true" />{{ t('tax.documents.back') }}
    </router-link>

    <div v-if="loading && !docs" class="flex h-40 items-center justify-center"><div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div></div>
    <p v-else-if="loadError" class="rounded-md bg-danger-50 p-4 text-sm text-danger-700" role="alert">{{ t('tax.documents.loadError') }}</p>

    <template v-else-if="docs">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-bold text-ink">{{ t('tax.documents.title', { name: titledName(docs.owner_name, docs.owner_salutation, t) }) }}</h1>
          <p class="mt-1 text-sm text-secondary-600">{{ t('tax.documents.subtitle') }}</p>
        </div>
        <div class="flex items-center gap-2">
          <label for="documents-from-year" class="text-sm text-secondary-600">{{ t('tax.documents.fromYear') }}</label>
          <select id="documents-from-year" v-model.number="fromYear" class="rounded-md border-gray-300 text-sm" data-testid="documents-from-year">
            <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
          </select>
        </div>
      </div>

      <!-- The owner's tax authorization -->
      <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="documents-authorization">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-lg font-medium text-ink">{{ t('tax.documents.authorization.title') }}</h2>
            <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.documents.authorization.help') }}</p>
          </div>
          <div v-if="canManageTax" class="flex flex-wrap gap-2">
            <DsButton v-if="!docs.authorization" size="sm" data-testid="authorization-record" @click="openAuthorization('contract')">
              {{ t('tax.documents.authorization.fromContract') }}
            </DsButton>
            <DsButton v-if="!docs.authorization" size="sm" variant="secondary" data-testid="authorization-propose" @click="openAuthorization('owner_portal')">
              {{ t('tax.documents.authorization.propose') }}
            </DsButton>
            <DsButton v-if="docs.authorization" size="sm" variant="secondary" data-testid="authorization-revoke" @click="revokeOpen = true">
              {{ t('tax.documents.authorization.revoke') }}
            </DsButton>
          </div>
        </div>
        <p v-if="!docs.authorization" class="mt-3 rounded bg-warning-50 p-2 text-sm text-warning-800" data-testid="authorization-none">
          {{ t('tax.documents.authorization.none') }}
        </p>
        <div v-else class="mt-3 text-sm text-secondary-700" data-testid="authorization-current" :data-status="docs.authorization.status">
          <DsBadge :tone="docs.authorization.status === 'approved' ? 'success' : 'warning'">{{ t(`tax.documents.authorization.status.${docs.authorization.status}`) }}</DsBadge>
          <span class="ml-2">{{ authorizationSummary(docs.authorization) }}</span>
          <span class="block text-xs text-secondary-500">{{ t('tax.documents.authorization.covers', { kinds: docs.authorization.kinds.map((k) => t(`tax.documents.kind.${k}`)).join(', ') }) }}</span>
        </div>
      </section>

      <div class="flex flex-wrap gap-2" data-testid="documents-counts">
        <span v-for="s in STATUSES" :key="s" class="inline-flex items-center gap-1 rounded-full px-3 py-1 text-xs font-medium" :class="statusClass(s)">
          {{ t(`tax.documents.status.${s}`) }} · {{ docs.counts[s] ?? 0 }}
        </span>
      </div>

      <section class="rounded-lg bg-white shadow">
        <div v-if="canManageTax && selected.length > 0" class="flex flex-wrap items-center gap-2 border-b border-line px-4 py-3" data-testid="documents-actions">
          <span class="text-sm text-secondary-700">{{ t('tax.documents.selected', { count: selected.length }, selected.length) }}</span>
          <DsButton size="sm" data-testid="documents-request-office" @click="openOffice">{{ t('tax.documents.requestOffice') }}</DsButton>
          <DsButton size="sm" variant="secondary" data-testid="documents-request-owner" @click="openOwner">{{ t('tax.documents.requestOwner') }}</DsButton>
          <DsButton v-if="selectedAnswered" size="sm" variant="secondary" data-testid="documents-send-back" @click="openSendBack">{{ t('tax.documents.sendBack') }}</DsButton>
          <DsButton size="sm" variant="secondary" data-testid="documents-not-available" @click="openNotAvailable">{{ t('tax.documents.markNotAvailable') }}</DsButton>
          <DsButton size="sm" variant="secondary" data-testid="documents-reset" @click="act('reset')">{{ t('tax.documents.reset') }}</DsButton>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-line text-sm">
            <thead>
              <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-500">
                <th v-if="canManageTax" class="w-8 px-4 py-3"><span class="sr-only">{{ t('tax.documents.select') }}</span></th>
                <th class="px-4 py-3">{{ t('tax.documents.columns.year') }}</th>
                <th class="px-4 py-3">{{ t('tax.documents.columns.document') }}</th>
                <th class="px-4 py-3">{{ t('tax.documents.columns.about') }}</th>
                <th class="px-4 py-3">{{ t('tax.documents.columns.status') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line">
              <tr v-for="d in docs.documents" :key="d.key" :data-testid="`document-${d.key}`">
                <td v-if="canManageTax" class="px-4 py-3">
                  <input
                    v-if="d.status !== 'held'"
                    v-model="selected"
                    type="checkbox"
                    :value="d.key"
                    :aria-label="t('tax.documents.select')"
                    :data-testid="`document-select-${d.key}`"
                  />
                </td>
                <td class="px-4 py-3 tabular-nums">{{ d.fiscal_year }}</td>
                <td class="px-4 py-3 font-medium text-ink">
                  {{ d.kind === 'certificate' ? certificateName(d.certificate_kind) : t(`tax.documents.kind.${d.kind}`) }}
                </td>
                <td class="px-4 py-3 text-secondary-700">
                  <template v-if="d.kind === 'notice'">
                    {{ d.properties || d.asset_label }}
                    <span v-if="d.article_number" class="block text-xs text-secondary-500">{{ t('tax.files.articleNumberShort', { number: d.article_number }) }}</span>
                  </template>
                  <template v-else-if="d.kind === 'receipt'">
                    {{ t(`tax.documents.payment.${d.payment_kind}`) }} · {{ d.paid_on ? formatCalendarDate(d.paid_on) : '' }}
                    <span class="block text-xs text-secondary-500 tabular-nums">{{ money(d.amount ?? 0, d.currency) }}</span>
                  </template>
                  <span v-if="d.accounting_post" class="block text-xs text-secondary-500">{{ t('tax.register.postShort', { post: d.accounting_post }) }}</span>
                </td>
                <td class="px-4 py-3">
                  <span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium" :class="statusClass(d.status)" :data-status="d.status" :data-testid="`document-status-${d.key}`">{{ t(`tax.documents.status.${d.status}`) }}</span>
                  <span v-if="d.file_missing" class="ml-1 text-xs text-warning-700">{{ t('tax.documents.fileMissing') }}</span>
                  <span v-if="d.status === 'requested' && d.requested_from" class="block text-xs text-secondary-500">
                    {{ t(`tax.documents.requestedFrom.${d.requested_from}`, { date: d.requested_at ? formatCalendarDate(d.requested_at) : '' }) }}
                  </span>
                  <span v-if="d.status === 'not_available' && d.reason" class="block text-xs text-secondary-500">{{ d.reason }}</span>
                  <span v-if="d.status === 'requested' && d.requested_from === 'owner' && d.reason" class="block text-xs text-warning-700">
                    {{ t('tax.documents.sentBack', { reason: d.reason }) }}
                  </span>
                  <span v-if="d.status === 'not_held' && d.owner_note" class="block text-xs text-secondary-500">{{ t('tax.documents.ownerNote', { note: d.owner_note }) }}</span>
                  <button
                    v-if="d.status === 'received' && d.owner_file_id"
                    type="button"
                    class="block text-xs font-medium text-primary-700 hover:underline"
                    :data-testid="`document-owner-file-${d.key}`"
                    @click="openFile(d.owner_file_id)"
                  >{{ t('tax.documents.openOwnerFile') }}</button>
                  <router-link v-if="d.status === 'held' && link(d)" :to="link(d)!" class="block text-xs font-medium text-primary-700 hover:underline">{{ t('tax.documents.open') }}</router-link>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- The owner's tax report and the document pack (P0.5c) -->
      <TaxOwnerReportPanel :owner-id="docs.owner_id" :profile-id="profileId" :first-year="docs.from_year" />

      <!-- Arrears payment plans agreed with the tax office (P0.4g) -->
      <TaxArrearsPlansPanel :profile-id="profileId" />

      <!-- The expanded tax service for this owner (P0.5e) -->
      <TaxOwnerServicesPanel :owner-id="docs.owner_id" :profile-id="profileId" />

      <!-- Certificates -->
      <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="documents-certificates">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-lg font-medium text-ink">{{ t('tax.documents.certificates.title') }}</h2>
            <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.documents.certificates.help') }}</p>
          </div>
          <DsButton v-if="canManageTax && docs.certificate_kinds.length" size="sm" variant="secondary" data-testid="certificate-record" @click="openCertificate">
            {{ t('tax.documents.certificates.record') }}
          </DsButton>
        </div>
        <p v-if="!docs.certificate_kinds.length" class="mt-3 text-sm text-secondary-500">{{ t('tax.documents.certificates.none') }}</p>
        <div v-for="k in docs.certificate_kinds" :key="k.code" class="mt-4 rounded-md border border-line p-4" :data-testid="`certificate-kind-${k.code}`">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p class="font-medium text-ink">{{ label(k.name) }}</p>
              <p class="text-xs text-secondary-500">{{ label(k.issuer) }} · {{ t('tax.documents.certificates.days', { days: k.days_to_issue }) }}</p>
            </div>
            <DsButton
              v-if="canManageTax"
              size="sm"
              :disabled="k.blocked"
              :data-testid="`certificate-ask-${k.code}`"
              @click="askCertificate(k)"
            >{{ t('tax.documents.certificates.ask', { year: k.default_year }) }}</DsButton>
          </div>
          <p v-if="k.blocked" class="mt-2 rounded bg-warning-50 p-2 text-sm text-warning-800" :data-testid="`certificate-blocked-${k.code}`">
            {{ t('tax.documents.certificates.blocked', { amount: money(docs.unpaid_due) }) }}
          </p>
          <div v-if="(k.requirements[locale] ?? k.requirements.en ?? []).length" class="mt-2 text-sm text-secondary-700">
            <p class="text-xs font-medium uppercase tracking-wider text-secondary-500">{{ t('tax.documents.certificates.needs') }}</p>
            <ul class="mt-1 list-disc pl-5">
              <li v-for="r in k.requirements[locale] ?? k.requirements.en" :key="r">{{ r }}</li>
            </ul>
          </div>
        </div>
        <ul v-if="docs.certificates.length" class="mt-4 divide-y divide-line text-sm">
          <li v-for="c in docs.certificates" :key="c.id" class="flex flex-wrap items-center justify-between gap-2 py-2" :data-testid="`certificate-${c.id}`">
            <span>
              <span class="font-medium text-ink">{{ certificateName(c.kind) }} · {{ c.fiscal_year }}</span>
              <span class="block text-xs text-secondary-500">
                <template v-if="c.issued_on">{{ t('tax.documents.certificates.issuedOn', { date: formatCalendarDate(c.issued_on) }) }}</template>
                <template v-if="c.valid_until"> · {{ t('tax.documents.certificates.validUntil', { date: formatCalendarDate(c.valid_until) }) }}</template>
                <template v-if="c.issuing_office"> · {{ c.issuing_office }}</template>
              </span>
            </span>
            <DsBadge :tone="c.valid ? 'success' : 'warning'">{{ c.valid ? t('tax.documents.certificates.valid') : c.file_id ? t('tax.documents.certificates.expired') : t('tax.documents.fileMissing') }}</DsBadge>
          </li>
        </ul>
      </section>
    </template>

    <!-- Ask the tax office -->
    <DsDialog v-model:open="officeOpen" :title="t('tax.documents.requestOffice')" :subtitle="t('tax.documents.officeHelp')" testid="documents-office-dialog" :close-label="t('common.close')">
      <DsField :label="t('tax.documents.note')">
        <textarea v-model="note" rows="3" maxlength="1000" class="w-full rounded-lg border-line text-sm" data-testid="documents-office-note"></textarea>
      </DsField>
      <template #footer>
        <DsButton variant="secondary" @click="officeOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" data-testid="documents-office-submit" @click="act('request_at_office')">{{ t('tax.documents.requestOffice') }}</DsButton>
      </template>
    </DsDialog>

    <!-- Ask the owner -->
    <DsDialog v-model:open="ownerOpen" :title="t('tax.documents.requestOwner')" :subtitle="t('tax.documents.ownerHelp')" testid="documents-owner-dialog" :close-label="t('common.close')">
      <DsField :label="t('tax.documents.noteToOwner')">
        <textarea v-model="note" rows="3" maxlength="1000" class="w-full rounded-lg border-line text-sm" data-testid="documents-owner-note"></textarea>
      </DsField>
      <template #footer>
        <DsButton variant="secondary" @click="ownerOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" data-testid="documents-owner-submit" @click="act('request_from_owner')">{{ t('tax.documents.requestOwner') }}</DsButton>
      </template>
    </DsDialog>

    <!-- Send back to the owner -->
    <DsDialog v-model:open="sendBackOpen" :title="t('tax.documents.sendBack')" :subtitle="t('tax.documents.sendBackHelp')" testid="documents-send-back-dialog" :close-label="t('common.close')">
      <DsField :label="t('tax.documents.sendBackReason')" required>
        <textarea v-model="reason" rows="3" maxlength="1000" class="w-full rounded-lg border-line text-sm" data-testid="documents-send-back-reason"></textarea>
      </DsField>
      <template #footer>
        <DsButton variant="secondary" @click="sendBackOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" :disabled="!reason.trim()" data-testid="documents-send-back-submit" @click="act('send_back', selectedAnsweredKeys)">{{ t('tax.documents.sendBack') }}</DsButton>
      </template>
    </DsDialog>

    <!-- Record or propose the owner's authorization -->
    <DsDialog
      v-model:open="authOpen"
      :title="auth.source === 'contract' ? t('tax.documents.authorization.fromContract') : t('tax.documents.authorization.propose')"
      :subtitle="auth.source === 'contract' ? t('tax.documents.authorization.contractHelp') : t('tax.documents.authorization.proposeHelp')"
      testid="authorization-dialog"
      :close-label="t('common.close')"
    >
      <div class="space-y-4">
        <fieldset>
          <legend class="text-sm font-medium text-ink">{{ t('tax.documents.authorization.kinds') }}</legend>
          <div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
            <label v-for="k in KINDS" :key="k" class="flex items-center gap-2 text-sm">
              <input v-model="auth.kinds" type="checkbox" :value="k" :data-testid="`authorization-kind-${k}`" />
              {{ t(`tax.documents.kind.${k}`) }}
            </label>
          </div>
        </fieldset>
        <DsField v-if="auth.source === 'contract'" :label="t('tax.documents.authorization.signedOn')" required>
          <DsInput v-model="auth.signedOn" type="date" data-testid="authorization-signed-on" />
        </DsField>
        <DsField :label="t('tax.documents.authorization.validTo')" :hint="t('tax.documents.authorization.validToHint')">
          <DsInput v-model="auth.validTo" type="date" data-testid="authorization-valid-to" />
        </DsField>
        <DsField v-if="auth.source === 'contract'" :label="t('tax.documents.authorization.contractFile')">
          <FileDropZone compact accept=".pdf,image/*" :max-size-mb="20" :aria-label="t('tax.documents.authorization.contractFile')" :file-name="auth.file?.name" input-test-id="authorization-file" @files="(f: File[]) => (auth.file = f[0] ?? null)" />
        </DsField>
      </div>
      <template #footer>
        <DsButton variant="secondary" @click="authOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton
          :loading="working"
          :disabled="!auth.kinds.length || (auth.source === 'contract' && !auth.signedOn)"
          data-testid="authorization-save"
          @click="saveAuthorization"
        >{{ auth.source === 'contract' ? t('common.save') : t('tax.documents.authorization.propose') }}</DsButton>
      </template>
    </DsDialog>

    <!-- Revoke the authorization -->
    <DsDialog v-model:open="revokeOpen" :title="t('tax.documents.authorization.revoke')" :subtitle="t('tax.documents.authorization.revokeHelp')" testid="authorization-revoke-dialog" :close-label="t('common.close')">
      <template #footer>
        <DsButton variant="secondary" @click="revokeOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton variant="danger" :loading="working" data-testid="authorization-revoke-submit" @click="revokeAuthorization">{{ t('tax.documents.authorization.revoke') }}</DsButton>
      </template>
    </DsDialog>

    <!-- Not available -->
    <DsDialog v-model:open="naOpen" :title="t('tax.documents.markNotAvailable')" testid="documents-na-dialog" :close-label="t('common.close')">
      <DsField :label="t('tax.documents.reason')" required>
        <textarea v-model="reason" rows="3" maxlength="1000" class="w-full rounded-lg border-line text-sm" :placeholder="t('tax.documents.reasonPlaceholder')" data-testid="documents-na-reason"></textarea>
      </DsField>
      <template #footer>
        <DsButton variant="secondary" @click="naOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" :disabled="!reason.trim()" data-testid="documents-na-submit" @click="act('mark_not_available')">{{ t('tax.documents.markNotAvailable') }}</DsButton>
      </template>
    </DsDialog>

    <!-- Record a certificate -->
    <DsDialog v-model:open="certOpen" :title="t('tax.documents.certificates.record')" testid="certificate-dialog" :close-label="t('common.close')">
      <form class="space-y-4" @submit.prevent="saveCertificate">
        <DsField :label="t('tax.documents.certificates.kind')" required>
          <select v-model="cert.kind" class="w-full rounded-lg border-line text-sm" data-testid="certificate-kind">
            <option v-for="k in docs?.certificate_kinds ?? []" :key="k.code" :value="k.code">{{ label(k.name) }}</option>
          </select>
        </DsField>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <DsField :label="t('tax.documents.certificates.year')" required>
            <DsInput v-model="cert.year" inputmode="numeric" data-testid="certificate-year" />
          </DsField>
          <DsField :label="t('tax.documents.certificates.issued')">
            <DsInput v-model="cert.issuedOn" type="date" data-testid="certificate-issued-on" />
          </DsField>
        </div>
        <DsField :label="t('tax.documents.certificates.office')">
          <DsInput v-model="cert.office" data-testid="certificate-office" />
        </DsField>
        <DsField :label="t('tax.documents.certificates.file')">
          <FileDropZone compact accept=".pdf,image/*" :max-size-mb="20" :aria-label="t('tax.documents.certificates.file')" :file-name="cert.file?.name" input-test-id="certificate-file" @files="(f: File[]) => (cert.file = f[0] ?? null)" />
        </DsField>
      </form>
      <template #footer>
        <DsButton variant="secondary" @click="certOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" :disabled="!cert.kind || !Number(cert.year)" data-testid="certificate-save" @click="saveCertificate">{{ t('common.save') }}</DsButton>
      </template>
    </DsDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRoute } from 'vue-router'
import type { RouteLocationRaw } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsDialog, DsField, DsInput } from '@/shared/components/ds'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import TaxOwnerReportPanel from '../components/TaxOwnerReportPanel.vue'
import TaxOwnerServicesPanel from '../components/TaxOwnerServicesPanel.vue'
import TaxArrearsPlansPanel from '../components/TaxArrearsPlansPanel.vue'
import { uploadFile } from '@/services/fileUploadService'
import {
  taxDocumentApi,
  type CertificateKind,
  type DocumentAction,
  type DocumentKind,
  type DocumentStatus,
  type TaxAuthorization,
  type TaxDocument,
  type TaxpayerDocuments
} from '@/services/taxDocumentApi'
import propertyTaxApi from '@/services/propertyTaxApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { taxApiError } from '../utils/taxApiError'

const STATUSES: DocumentStatus[] = ['missing', 'requested', 'received', 'not_held', 'not_available', 'held']
const KINDS: DocumentKind[] = ['notice', 'statement', 'receipt', 'certificate']

const { t, te, locale } = useI18n()
const route = useRoute()
const toast = useToast()
const { canManageTax } = useTaxPermissions()
const profileId = computed(() => String(route.params.id))

const docs = ref<TaxpayerDocuments | null>(null)
const loading = ref(false)
const loadError = ref(false)
const fromYear = ref<number>(0)
const selected = ref<string[]>([])
const working = ref(false)
const officeOpen = ref(false)
const naOpen = ref(false)
const certOpen = ref(false)
const note = ref('')
const reason = ref('')
const cert = reactive({ kind: '', year: '', issuedOn: '', office: '', file: null as File | null })
const ownerOpen = ref(false)
const sendBackOpen = ref(false)
const authOpen = ref(false)
const revokeOpen = ref(false)
const auth = reactive({
  source: 'contract' as 'contract' | 'owner_portal',
  kinds: [...KINDS] as DocumentKind[],
  signedOn: '',
  validTo: '',
  file: null as File | null
})

// Documents the owner answered for (a file or "I do not have it"): the ones that can be sent back.
const selectedAnsweredKeys = computed(() =>
  selected.value.filter((k) => {
    const d = docs.value?.documents.find((x) => x.key === k)
    return d?.requested_from === 'owner' && (d.status === 'received' || d.status === 'not_held')
  })
)
const selectedAnswered = computed(() => selectedAnsweredKeys.value.length > 0)

const yearOptions = computed(() => {
  const to = new Date().getFullYear()
  const years: number[] = []
  for (let y = to; y >= to - 12; y--) years.push(y)
  return years
})

const money = (minor: number, currency?: string) => formatMoney(fromMinorUnits(minor, currency || 'XOF'), currency || undefined)
const label = (m: Record<string, string>) => m[locale.value] ?? m.en ?? Object.values(m)[0] ?? ''
const certificateName = (code?: string) => {
  const k = docs.value?.certificate_kinds.find((x) => x.code === code)
  return k ? label(k.name) : t('tax.documents.kind.certificate')
}

function statusClass(s: DocumentStatus): string {
  switch (s) {
    case 'held':
      return 'bg-success-50 text-success-700'
    case 'missing':
      return 'bg-danger-50 text-danger-700'
    case 'requested':
      return 'bg-info-50 text-info-700'
    case 'received':
    case 'not_held':
      return 'bg-warning-50 text-warning-800'
    default:
      return 'bg-gray-100 text-gray-700'
  }
}

function link(d: TaxDocument): RouteLocationRaw | null {
  switch (d.kind) {
    case 'notice':
      return d.dossier_id ? { name: 'property-tax-file', params: { id: d.dossier_id } } : null
    case 'statement':
      return d.held_by ? { name: 'property-tax-statement', params: { id: d.held_by } } : null
    case 'receipt':
      return d.held_by ? { name: 'property-tax-receipt', params: { id: d.held_by } } : null
  }
  return null
}

function errorMessage(err: unknown): string {
  const { code } = taxApiError(err)
  const key = code ? `tax.documents.errors.${code.replace(/\./g, '_')}` : ''
  return key && te(key) ? t(key) : t('tax.files.errors.generic')
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    docs.value = await taxDocumentApi.get(profileId.value, fromYear.value || undefined)
    if (!fromYear.value) fromYear.value = docs.value.from_year
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

function openOffice(): void {
  note.value = ''
  officeOpen.value = true
}

function openNotAvailable(): void {
  reason.value = ''
  naOpen.value = true
}

function openOwner(): void {
  note.value = ''
  ownerOpen.value = true
}

function openSendBack(): void {
  reason.value = ''
  sendBackOpen.value = true
}

async function openFile(fileId: string): Promise<void> {
  try {
    const url = await propertyTaxApi.fileUrl(fileId)
    if (url) window.open(url, '_blank', 'noopener')
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

function authorizationSummary(a: TaxAuthorization): string {
  if (a.status === 'proposed') return t('tax.documents.authorization.proposedOn', { date: formatCalendarDate(a.created_at) })
  const date = formatCalendarDate(a.contract_signed_on ?? a.approved_at ?? a.valid_from)
  const until = a.valid_to ? t('tax.documents.authorization.until', { date: formatCalendarDate(a.valid_to) }) : ''
  return `${t(`tax.documents.authorization.source.${a.source}`, { date })}${until}`
}

function openAuthorization(source: 'contract' | 'owner_portal'): void {
  auth.source = source
  auth.kinds = [...KINDS]
  auth.signedOn = ''
  auth.validTo = ''
  auth.file = null
  authOpen.value = true
}

async function saveAuthorization(): Promise<void> {
  working.value = true
  try {
    const fileId = auth.file ? (await uploadFile(auth.file, { entityType: 'tax_authorization', category: 'contract_document' })).id : undefined
    await taxDocumentApi.createAuthorization({
      taxpayer_profile_id: profileId.value,
      kinds: auth.kinds,
      source: auth.source,
      contract_signed_on: auth.source === 'contract' && auth.signedOn ? `${auth.signedOn}T00:00:00Z` : undefined,
      valid_to: auth.validTo ? `${auth.validTo}T00:00:00Z` : undefined,
      file_id: fileId
    })
    authOpen.value = false
    toast.success(t(auth.source === 'contract' ? 'tax.documents.authorization.recorded' : 'tax.documents.authorization.proposed'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

async function revokeAuthorization(): Promise<void> {
  if (!docs.value?.authorization) return
  working.value = true
  try {
    await taxDocumentApi.revokeAuthorization(docs.value.authorization.id)
    revokeOpen.value = false
    toast.success(t('tax.documents.authorization.revoked'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

async function act(action: DocumentAction, keys = selected.value): Promise<void> {
  if (!keys.length) return
  working.value = true
  try {
    docs.value = await taxDocumentApi.update(profileId.value, {
      action,
      keys,
      reason: action === 'mark_not_available' || action === 'send_back' ? reason.value.trim() : undefined,
      note: action === 'request_at_office' || action === 'request_from_owner' ? note.value.trim() : undefined,
      from_year: fromYear.value || undefined
    })
    selected.value = []
    officeOpen.value = naOpen.value = ownerOpen.value = sendBackOpen.value = false
    toast.success(t(`tax.documents.done.${action}`))
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

function askCertificate(k: CertificateKind): void {
  selected.value = [`certificate:${k.code}:${k.default_year}`]
  openOffice()
}

function openCertificate(): void {
  const k = docs.value?.certificate_kinds[0]
  cert.kind = k?.code ?? ''
  cert.year = k ? String(k.default_year) : ''
  cert.issuedOn = ''
  cert.office = ''
  cert.file = null
  certOpen.value = true
}

async function saveCertificate(): Promise<void> {
  if (!cert.kind || !Number(cert.year)) return
  working.value = true
  try {
    const fileId = cert.file ? (await uploadFile(cert.file, { entityType: 'tax_certificate', category: 'financial_document' })).id : undefined
    await taxDocumentApi.createCertificate({
      taxpayer_profile_id: profileId.value,
      kind: cert.kind,
      fiscal_year: Number(cert.year),
      issued_on: cert.issuedOn ? `${cert.issuedOn}T00:00:00Z` : undefined,
      issuing_office: cert.office.trim() || undefined,
      file_id: fileId
    })
    certOpen.value = false
    toast.success(t('tax.documents.certificates.saved'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

watch(fromYear, (y, old) => {
  if (old && y !== old) load()
})
onMounted(load)
</script>
