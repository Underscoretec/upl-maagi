<!--
  TaxOfficeVisitView — the visit sheet of an accounting post (property tax redesign P0.5b2): for each taxpayer whose
  documents were asked for at that tax office, who they are, their taxpayer account number, the taxable assets with
  their references, the documents to obtain and the authorization the agency acts under. One visit, or one session
  online, covers the post. The page prints as the sheet.
-->
<template>
  <div class="space-y-6 p-6 print:p-0" data-testid="tax-office-visit">
    <div class="flex flex-wrap items-start justify-between gap-4 print:hidden">
      <router-link :to="{ name: 'property-tax-register' }" class="inline-flex items-center gap-1 text-sm text-secondary-600 hover:text-ink">
        <ArrowLeftIcon class="h-4 w-4" aria-hidden="true" />{{ t('tax.visit.back') }}
      </router-link>
      <div class="flex flex-wrap gap-2">
        <DsButton v-if="canManageTax && visit?.taxpayers.length" size="sm" :loading="recording" data-testid="visit-done" @click="markDone">
          {{ t('tax.visit.done') }}
        </DsButton>
        <DsButton size="sm" variant="secondary" data-testid="visit-print" @click="print">{{ t('tax.visit.print') }}</DsButton>
      </div>
    </div>

    <div v-if="loading" class="flex h-40 items-center justify-center"><div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div></div>
    <p v-else-if="loadError" class="rounded-md bg-danger-50 p-4 text-sm text-danger-700" role="alert">{{ t('tax.visit.loadError') }}</p>

    <template v-else-if="visit">
      <header>
        <h1 class="text-2xl font-bold text-ink">{{ visit.accounting_post ? t('tax.visit.title', { post: visit.accounting_post }) : t('tax.visit.titleNoPost') }}</h1>
        <p class="mt-1 text-sm text-secondary-600">
          {{ t('tax.visit.subtitle', { count: visit.taxpayers.length, date: formatCalendarDate(visit.generated_at) }, visit.taxpayers.length) }}
        </p>
      </header>

      <p v-if="!visit.taxpayers.length" class="rounded-md bg-gray-50 p-4 text-sm text-secondary-600" data-testid="visit-empty">{{ t('tax.visit.empty') }}</p>

      <article
        v-for="tp in visit.taxpayers"
        :key="tp.taxpayer_profile_id"
        class="break-inside-avoid rounded-lg border border-line bg-white p-4 sm:p-5"
        :data-testid="`visit-taxpayer-${tp.taxpayer_profile_id}`"
      >
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <h2 class="text-lg font-semibold text-ink">{{ titledName(tp.owner_name, tp.owner_salutation, t) }}<span v-if="tp.owner_code" class="ml-2 text-sm font-normal text-secondary-500">{{ tp.owner_code }}</span></h2>
          <p class="text-sm tabular-nums text-secondary-700">
            {{ t('tax.visit.accountNumber') }} : <span class="font-medium text-ink">{{ tp.account_number || t('tax.visit.noAccountNumber') }}</span>
          </p>
        </div>
        <dl class="mt-3 grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
          <div>
            <dt class="text-xs font-medium uppercase tracking-wider text-secondary-500">{{ t('tax.visit.assets') }}</dt>
            <dd>
              <ul class="mt-1 space-y-0.5">
                <li v-for="a in tp.assets" :key="`${a.label}|${a.reference}`">
                  {{ a.label }}<span v-if="a.reference" class="text-secondary-500"> · {{ a.reference }}</span>
                  <span v-if="a.properties && a.properties !== a.label" class="block text-xs text-secondary-500">{{ a.properties }}</span>
                </li>
              </ul>
            </dd>
          </div>
          <div>
            <dt class="text-xs font-medium uppercase tracking-wider text-secondary-500">{{ t('tax.visit.authorization') }}</dt>
            <dd class="mt-1" :data-testid="`visit-authorization-${tp.taxpayer_profile_id}`">
              <template v-if="tp.authorization && tp.authorization.status === 'approved'">
                {{ t(`tax.documents.authorization.source.${tp.authorization.source}`, { date: formatCalendarDate(tp.authorization.contract_signed_on ?? tp.authorization.approved_at ?? tp.authorization.valid_from) }) }}
              </template>
              <span v-else class="text-warning-700">{{ t('tax.visit.noAuthorization') }}</span>
            </dd>
          </div>
        </dl>
        <table class="mt-4 min-w-full divide-y divide-line text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-500">
              <th class="w-6 py-2"><span class="sr-only">{{ t('tax.visit.obtained') }}</span></th>
              <th class="py-2 pr-4">{{ t('tax.documents.columns.year') }}</th>
              <th class="py-2 pr-4">{{ t('tax.documents.columns.document') }}</th>
              <th class="py-2">{{ t('tax.documents.columns.about') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="d in tp.documents" :key="d.key" :data-testid="`visit-document-${d.key}`">
              <td class="py-2"><span class="inline-block h-4 w-4 rounded border border-secondary-400" aria-hidden="true"></span></td>
              <td class="py-2 pr-4 tabular-nums">{{ d.fiscal_year }}</td>
              <td class="py-2 pr-4 font-medium text-ink">{{ t(`tax.documents.kind.${d.kind}`) }}</td>
              <td class="py-2 text-secondary-700">
                <template v-if="d.kind === 'notice'">{{ d.properties || d.asset_label }}<span v-if="d.article_number"> · {{ t('tax.files.articleNumberShort', { number: d.article_number }) }}</span></template>
                <template v-else-if="d.kind === 'receipt'">{{ d.paid_on ? formatCalendarDate(d.paid_on) : '' }} · <span class="tabular-nums">{{ money(d.amount ?? 0, d.currency) }}</span></template>
              </td>
            </tr>
          </tbody>
        </table>
      </article>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRoute } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { DsButton } from '@/shared/components/ds'
import { taxDocumentApi, type OfficeVisit } from '@/services/taxDocumentApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useToast } from '@/composables/useToast'
import { useTaxPermissions } from '../composables/useTaxPermissions'

const { t } = useI18n()
const route = useRoute()
const post = computed(() => (typeof route.query.post === 'string' ? route.query.post : ''))

const visit = ref<OfficeVisit | null>(null)
const recording = ref(false)
const toast = useToast()
const { canManageTax } = useTaxPermissions()
const loading = ref(false)
const loadError = ref(false)

const money = (minor: number, currency?: string) => formatMoney(fromMinorUnits(minor, currency || 'XOF'), currency || undefined)

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    visit.value = await taxDocumentApi.officeVisit(post.value)
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

async function markDone(): Promise<void> {
  recording.value = true
  try {
    const res = await taxDocumentApi.recordOfficeVisit(post.value || 'none')
    toast.success(res.recorded ? t('tax.visit.doneToast', { count: res.recorded }, res.recorded) : t('tax.visit.doneAlready'))
  } catch {
    toast.error(t('tax.visit.doneError'))
  } finally {
    recording.value = false
  }
}

function print(): void {
  window.print()
}

watch(post, load)
onMounted(load)
</script>
