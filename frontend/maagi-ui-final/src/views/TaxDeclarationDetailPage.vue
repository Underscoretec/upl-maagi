<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { taxApi } from '@/services/taxApi'
import type { TaxDeclarationDetail, Money } from '@/types/tax'
import PageHeader from '@/components/ui/PageHeader.vue'
import { Receipt, ArrowLeft } from 'lucide-vue-next'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()

const declaration = ref<TaxDeclarationDetail | null>(null)
const loading = ref(true)
const error = ref('')

const id = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('tax.propertyTax', 'Property tax'), to: { name: 'property-tax-dashboard' } },
  { label: t('tax.declarations', 'Tax declarations'), to: { name: 'property-tax-declarations' } },
  { label: declaration.value?.filing_reference ?? t('tax.declarationDetail', 'Declaration detail') },
])

function formatMoneyFromObj(m?: Money): string {
  if (!m) return '—'
  const cur = m.currency === 'XAF' ? 'XAF' : 'XOF'
  const f = String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

function formatDate(s?: string): string {
  if (!s) return '—'
  return new Date(s).toLocaleDateString(undefined, { dateStyle: 'medium' })
}

function statusBadgeClass(status: string): string {
  const map: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-500',
    filed: 'bg-sky-100 text-sky-700',
    partial: 'bg-amber-100 text-amber-700',
    paid: 'bg-green-50 text-primary',
    overdue: 'bg-red-100 text-red-700',
  }
  return map[status?.toLowerCase()] ?? 'bg-zinc-100 text-zinc-500'
}

async function load() {
  if (!id.value) return
  loading.value = true
  error.value = ''
  try {
    declaration.value = await taxApi.getDeclaration(id.value)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load declaration'
    declaration.value = null
  } finally {
    loading.value = false
  }
}

function goBack() {
  router.push({ name: 'property-tax-declarations' })
}

onMounted(load)
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="declaration?.filing_reference ?? t('tax.declarationDetail', 'Declaration detail')"
      :description="declaration ? `${t('tax.taxYear', 'Tax year')}: ${declaration.tax_year} · ${declaration.owner_name || declaration.owner_code || '—'}` : undefined"
      :breadcrumbs="breadcrumbItems"
    />

    <div v-if="loading" class="flex items-center justify-center min-h-[200px]">
      <div class="h-10 w-10 animate-spin rounded-full border-4 border-zinc-200 border-t-primary" />
    </div>
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-sm font-medium text-red-700">{{ error }}</p>
      <button
        type="button"
        @click="load"
        class="mt-3 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
      >
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>
    <template v-else-if="declaration">
      <div class="mt-6 grid gap-6 lg:grid-cols-2">
        <div class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <h3 class="text-sm font-semibold text-zinc-600 mb-4">{{ t('tax.amounts', 'Amounts') }}</h3>
          <dl class="space-y-3 text-sm">
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.declaredAmount', 'Declared amount') }}</dt>
              <dd class="font-medium tabular-nums">{{ formatMoneyFromObj(declaration.declared_amount) }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.previousArrears', 'Previous arrears') }}</dt>
              <dd class="font-medium tabular-nums">{{ formatMoneyFromObj(declaration.previous_arrears) }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.penalties', 'Penalties') }}</dt>
              <dd class="font-medium tabular-nums">{{ formatMoneyFromObj(declaration.penalties) }}</dd>
            </div>
            <div class="flex justify-between border-t border-zinc-100 pt-3">
              <dt class="text-zinc-900 font-medium">{{ t('tax.totalDue', 'Total due') }}</dt>
              <dd class="font-semibold tabular-nums">{{ formatMoneyFromObj(declaration.total_due) }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.totalPaid', 'Total paid') }}</dt>
              <dd class="font-medium tabular-nums text-primary">{{ formatMoneyFromObj(declaration.total_paid) }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.balance', 'Balance') }}</dt>
              <dd class="font-medium tabular-nums">{{ formatMoneyFromObj(declaration.balance) }}</dd>
            </div>
          </dl>
        </div>
        <div class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <h3 class="text-sm font-semibold text-zinc-600 mb-4">{{ t('tax.details', 'Details') }}</h3>
          <dl class="space-y-3 text-sm">
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('common.status', 'Status') }}</dt>
              <dd>
                <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', statusBadgeClass(declaration.status)]">
                  {{ declaration.status }}
                </span>
              </dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.owner', 'Owner') }}</dt>
              <dd class="font-medium">{{ declaration.owner_name || declaration.owner_code || '—' }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.property', 'Property') }}</dt>
              <dd class="font-medium">{{ declaration.property_name || declaration.property_code || '—' }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.taxCenter', 'Tax center') }}</dt>
              <dd class="font-medium">{{ declaration.tax_center || '—' }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.filingDeadline', 'Filing deadline') }}</dt>
              <dd class="font-medium">{{ formatDate(declaration.filing_deadline) }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-zinc-500">{{ t('tax.submittedDate', 'Submitted date') }}</dt>
              <dd class="font-medium">{{ formatDate(declaration.submitted_date) }}</dd>
            </div>
          </dl>
        </div>
      </div>
      <div v-if="declaration.notes" class="mt-6 rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
        <h3 class="text-sm font-semibold text-zinc-600 mb-2">{{ t('common.notes', 'Notes') }}</h3>
        <p class="text-sm text-zinc-500">{{ declaration.notes }}</p>
      </div>
    </template>
    </div>
  </div>
</template>
