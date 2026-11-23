<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { taxApi } from '@/services/taxApi'
import { ownerApi } from '@/services/ownerApi'
import type { Owner } from '@/types/owner'
import type { PropertyTaxAccount, PropertyTaxAssessment } from '@/types/tax'
import { FileBarChart, Building2, Receipt, Calendar, LayoutDashboard } from 'lucide-vue-next'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'

const router = useRouter()
const { t } = useTranslation()
const authStore = useAuthStore()

const owner = ref<Owner | null>(null)
const accounts = ref<PropertyTaxAccount[]>([])
const assessmentsResponse = ref<{ data: PropertyTaxAssessment[]; total: number }>({ data: [], total: 0 })
const isLoading = ref(true)
const selectedYear = ref(new Date().getFullYear())

const breadcrumbItems = computed(() => [
  { label: t('owner.tax.title', 'Tax Center') },
])

// Resolve owner id from /owners/me/home (owner_profile.id) so tax APIs use correct owner; fallback metadata.owner_id or user.id.
async function resolveOwnerId(): Promise<string | null> {
  const u = authStore.user
  if (!u?.id) return null
  let oid: string
  try {
    const home = await ownerApi.getMyHome()
    const id = (home?.owner_profile as { id?: string } | undefined)?.id
    oid = id ?? (u.metadata as { owner_id?: string } | undefined)?.owner_id ?? u.id
  } catch {
    const meta = u.metadata as { owner_id?: string } | undefined
    oid = meta?.owner_id ?? u.id
  }
  owner.value = {
    id: oid,
    first_name: u.firstName ?? '',
    last_name: u.lastName ?? '',
    email: u.email ?? '',
    owner_type: 'individual',
    status: 'active',
  } as Owner
  return oid
}

// Summary from assessments (current year)
const allAssessments = computed(() => assessmentsResponse.value.data)
const currentYearAssessments = computed(() =>
  allAssessments.value.filter((a) => a.tax_year === selectedYear.value),
)
const summary = computed(() => {
  const list = currentYearAssessments.value
  let totalAssessed = 0
  let totalPaid = 0
  let balanceDue = 0
  let overdueCount = 0
  for (const a of list) {
    totalAssessed += a.final_tax_amount?.amount ?? 0
    totalPaid += a.total_paid?.amount ?? 0
    balanceDue += a.balance_due?.amount ?? 0
    const status = (a.payment_status ?? '') as string
    if (status === 'overdue' || status === 'delinquent') overdueCount++
  }
  return { totalAssessed, totalPaid, balanceDue, overdueCount }
})

const upcomingDue = computed(() => {
  const in30Days = new Date()
  in30Days.setDate(in30Days.getDate() + 30)
  return currentYearAssessments.value.filter((a) => {
    const status = (a.payment_status ?? '') as string
    if (status !== 'pending' && status !== 'partial') return false
    const due = a.due_date ? new Date(a.due_date) : null
    if (!due) return false
    const now = new Date()
    return due >= now && due <= in30Days
  })
})

function formatMoney(amount: number, currency: string = 'XOF'): string {
  if (currency === 'XOF' || currency === 'XAF') {
    return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  }
  const c = currency || 'USD'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (c === 'XOF' || c === 'XAF') ? `${f} FCFA` : `${f} ${c}`
}

function formatDate(dateStr?: string): string {
  if (!dateStr) return '—'
  return new Date(dateStr).toLocaleDateString()
}

function paymentStatusBadge(status: string): string {
  const map: Record<string, string> = {
    pending: 'bg-muted text-muted-foreground',
    partial: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400',
    paid: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400',
    overdue: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400',
    delinquent: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400',
  }
  return map[status] ?? 'bg-muted text-muted-foreground'
}

async function loadData() {
  isLoading.value = true
  accounts.value = []
  assessmentsResponse.value = { data: [], total: 0 }
  try {
    const ownerId = await resolveOwnerId()
    if (!ownerId) {
      isLoading.value = false
      return
    }

    const [accountsList, assessmentsResp] = await Promise.all([
      taxApi.listAccountsByOwner(ownerId),
      taxApi.listAssessmentsByOwner(ownerId, { limit: 200, offset: 0 }),
    ])
    accounts.value = accountsList
    assessmentsResponse.value = {
      data: assessmentsResp.data ?? [],
      total: assessmentsResp.total ?? 0,
    }
  } catch (e) {
    console.error('Failed to load tax data:', e)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => loadData())
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Page header: normal design -->
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <Breadcrumb :items="breadcrumbItems" class="!mb-4" />
          <h1 class="text-3xl sm:text-4xl font-bold text-foreground">{{ t('owner.tax.title', 'Tax Center') }}</h1>
          <p class="text-sm text-muted-foreground mt-1">{{ t('owner.tax.description', 'View your property tax accounts and assessments. Your agency manages registration and payments.') }}</p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
          @click="router.push({ name: 'owner-dashboard' })"
        >
          <LayoutDashboard class="w-4 h-4" />
          {{ t('common.backToDashboard', 'Back to Dashboard') }}
        </button>
      </div>

      <!-- How it works (collapsible) -->
      <details class="group rounded-xl border border-slate-200 bg-slate-50/80 dark:bg-slate-900/50 dark:border-slate-700 max-w-3xl">
        <summary class="cursor-pointer list-none px-4 py-3 text-sm font-medium text-foreground hover:bg-slate-100/80 dark:hover:bg-slate-800/50 rounded-xl flex items-center gap-2">
          <span>{{ t('owner.tax.howItWorksTitle', 'How property tax works') }}</span>
          <span class="text-muted-foreground group-open:rotate-180 transition-transform" aria-hidden="true">▼</span>
        </summary>
        <div class="px-4 pb-4 pt-1 space-y-2 text-sm text-muted-foreground border-t border-slate-200 dark:border-slate-700 mt-1">
          <p><strong class="text-foreground">1.</strong> {{ t('owner.tax.howItWorksStep1', 'Tax account — Your registration with the tax authority for a given area (e.g. one per jurisdiction). Your agency adds this so your properties can be billed.') }}</p>
          <p><strong class="text-foreground">2.</strong> {{ t('owner.tax.howItWorksStep2', 'Assessment — A specific tax bill: one per property per year. It shows the amount, due date, and whether it’s paid. Your agency adds assessments to your account.') }}</p>
          <p><strong class="text-foreground">3.</strong> {{ t('owner.tax.howItWorksStep3', 'Payments — Your agency (or you if self-managed) pays the tax authority and records payments here. You see updated totals and status in this page.') }}</p>
        </div>
      </details>

      <!-- Loading -->
      <div v-if="isLoading" class="flex items-center justify-center min-h-[40vh]">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary" />
      </div>

      <template v-else>
        <!-- No owner resolved -->
        <div
          v-if="!owner"
          class="bg-card border border-slate-100 rounded-3xl shadow-sm p-10 text-center max-w-xl mx-auto"
        >
          <FileBarChart class="w-16 h-16 text-slate-300 mx-auto mb-4" />
          <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">{{ t('owner.tax.noAccess', 'Tax information not available') }}</p>
          <h3 class="text-xl font-bold text-foreground mb-2">
            {{ t('owner.tax.noAccess', 'Tax information not available') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-6">
            {{ t('owner.tax.noAccessHint', 'Your account may not be linked to an owner profile. Contact your agency to get access.') }}
          </p>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click="router.push({ name: 'owner-dashboard' })"
          >
            {{ t('common.backToDashboard', 'Back to Dashboard') }}
          </button>
        </div>

        <template v-else>
          <!-- Summary cards: executive style -->
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
            <div class="bg-card rounded-3xl border border-slate-100 p-8 shadow-sm">
              <div class="flex items-end justify-between">
                <div>
                  <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.tax.totalAssessed', 'Total assessed') }} ({{ selectedYear }})</p>
                  <h3 class="text-3xl font-bold text-slate-900 tracking-tight tabular-nums">{{ formatMoney(summary.totalAssessed) }}</h3>
                </div>
                <div class="w-12 h-12 bg-slate-50 rounded-2xl flex items-center justify-center border border-slate-100 text-slate-600">
                  <FileBarChart class="w-6 h-6" />
                </div>
              </div>
            </div>
            <div class="bg-card rounded-3xl border border-slate-100 p-8 shadow-sm">
              <div class="flex items-end justify-between">
                <div>
                  <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.tax.totalPaid', 'Total paid') }} ({{ selectedYear }})</p>
                  <h3 class="text-3xl font-bold text-primary tracking-tight tabular-nums">{{ formatMoney(summary.totalPaid) }}</h3>
                </div>
                <div class="w-12 h-12 bg-primary-50 rounded-2xl flex items-center justify-center border border-primary-100 text-primary">
                  <Receipt class="w-6 h-6" />
                </div>
              </div>
            </div>
            <div class="bg-card rounded-3xl border border-slate-100 p-8 shadow-sm">
              <div class="flex items-end justify-between">
                <div>
                  <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.tax.balanceDue', 'Balance due') }}</p>
                  <h3 class="text-3xl font-bold text-amber-600 tracking-tight tabular-nums">{{ formatMoney(summary.balanceDue) }}</h3>
                </div>
              </div>
            </div>
            <div class="bg-card rounded-3xl border border-slate-100 p-8 shadow-sm">
              <div class="flex items-end justify-between">
                <div>
                  <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.tax.overdue', 'Overdue') }}</p>
                  <h3 class="text-3xl font-bold tracking-tight tabular-nums" :class="summary.overdueCount ? 'text-red-600' : 'text-slate-400'">{{ summary.overdueCount }}</h3>
                </div>
              </div>
            </div>
          </div>

          <!-- Year filter -->
          <div class="flex items-center gap-3">
            <label for="tax-year" class="text-sm font-medium text-foreground">{{ t('owner.tax.year', 'Year') }}:</label>
            <select
              id="tax-year"
              v-model.number="selectedYear"
              class="rounded-lg border border-border bg-card px-4 py-2 text-sm text-foreground focus:ring-2 focus:ring-ring focus:border-ring outline-none"
            >
              <option v-for="y in [new Date().getFullYear(), new Date().getFullYear() - 1, new Date().getFullYear() - 2]" :key="y" :value="y">
                {{ y }}
              </option>
            </select>
          </div>

          <!-- Upcoming due -->
          <div v-if="upcomingDue.length > 0" class="bg-amber-50 dark:bg-amber-950/20 border border-amber-200 dark:border-amber-800 rounded-xl p-6">
            <div class="flex items-center gap-3 mb-3">
              <div class="w-px h-5 bg-amber-300 rounded-full" aria-hidden="true" />
              <Calendar class="h-5 w-5 text-amber-600" />
              <span class="text-sm font-bold text-amber-800 dark:text-amber-200 uppercase tracking-[0.2em]">{{ t('owner.tax.dueSoon', 'Due in the next 30 days') }}</span>
            </div>
            <ul class="text-sm text-amber-800 dark:text-amber-200 space-y-1.5">
              <li v-for="a in upcomingDue" :key="a.id" class="flex flex-wrap items-center gap-2">
                <span class="font-medium">{{ a.assessment_number }}</span>
                <span>—</span>
                <span class="tabular-nums">{{ formatMoney(a.balance_due?.amount ?? 0, a.balance_due?.currency) }}</span>
                <span class="text-amber-600 dark:text-amber-400">{{ t('common.labels.due', 'due') }} {{ formatDate(a.due_date) }}</span>
              </li>
            </ul>
          </div>

          <!-- Tax accounts -->
          <div class="bg-card border border-slate-100 rounded-3xl shadow-sm overflow-hidden">
            <div class="px-8 py-6 border-b border-slate-100 flex items-center gap-3">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <div class="w-10 h-10 rounded-2xl bg-slate-50 border border-slate-100 flex items-center justify-center text-slate-600">
                <Building2 class="w-5 h-5" />
              </div>
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">
                {{ t('owner.tax.accounts', 'Tax accounts') }}
              </h2>
            </div>
            <div class="p-8">
              <p class="text-sm text-muted-foreground mb-6">
                {{ t('owner.tax.accountsHint', 'Property tax registrations (NCC/tax ID per jurisdiction). Managed by your agency.') }}
              </p>
              <div v-if="accounts.length === 0" class="text-center py-10 text-muted-foreground rounded-xl border border-dashed border-slate-200">
                {{ t('owner.tax.noAccounts', 'No tax accounts registered yet. Your agency will add them when needed.') }}
              </div>
              <ul v-else class="space-y-4">
                <li
                  v-for="acc in accounts"
                  :key="acc.id"
                  class="border border-slate-100 rounded-xl p-5 flex flex-wrap items-center justify-between gap-4 hover:bg-slate-50/50 transition-colors"
                >
                  <div>
                    <p class="font-semibold text-foreground">{{ acc.jurisdiction_name || acc.jurisdiction_code }}</p>
                    <p class="text-sm text-muted-foreground mt-0.5">
                      {{ t('owner.tax.status', 'Status') }}: {{ acc.status }}
                      · {{ t('owner.tax.management', 'Management') }}: {{ acc.current_management_type }}
                      <span v-if="acc.account_number_last4"> · ****{{ acc.account_number_last4 }}</span>
                    </p>
                    <p v-if="acc.registration_date" class="text-xs text-muted-foreground mt-1">
                      {{ t('owner.tax.registered', 'Registered') }}: {{ formatDate(acc.registration_date) }}
                    </p>
                  </div>
                </li>
              </ul>
            </div>
          </div>

          <!-- Assessments -->
          <div class="bg-card border border-slate-100 rounded-3xl shadow-sm overflow-hidden">
            <div class="px-8 py-6 border-b border-slate-100 flex items-center gap-3">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <div class="w-10 h-10 rounded-2xl bg-slate-50 border border-slate-100 flex items-center justify-center text-slate-600">
                <Receipt class="w-5 h-5" />
              </div>
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">
                {{ t('owner.tax.assessments', 'Property tax assessments') }}
              </h2>
            </div>
            <div class="p-8 overflow-x-auto">
              <p class="text-sm text-muted-foreground mb-6">
                {{ t('owner.tax.assessmentsHint', 'Amounts, due dates, and payment status. Payments are managed by your agency.') }}
              </p>
              <div v-if="currentYearAssessments.length === 0" class="text-center py-10 text-muted-foreground rounded-xl border border-dashed border-slate-200">
                {{ t('owner.tax.noAssessments', 'No assessments for this year.') }}
              </div>
              <table v-else class="w-full text-sm">
                <thead>
                  <tr class="border-b border-slate-100 text-left">
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.assessmentNumber', 'Assessment #') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.property', 'Property') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.taxYear', 'Year') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.assessedValue', 'Assessed value') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.taxAmount', 'Tax amount') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.dueDate', 'Due date') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.status', 'Status') }}</th>
                    <th class="py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.tax.balanceDue', 'Balance due') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="a in currentYearAssessments"
                    :key="a.id"
                    class="border-b border-slate-100 hover:bg-slate-50/50 transition-colors"
                  >
                    <td class="py-4 px-4 font-medium text-foreground">{{ a.assessment_number }}</td>
                    <td class="py-4 px-4 text-muted-foreground">{{ a.property_id }}</td>
                    <td class="py-4 px-4 text-foreground">{{ a.tax_year }}</td>
                    <td class="py-4 px-4 text-foreground tabular-nums">{{ formatMoney(a.assessed_value?.amount ?? 0, a.assessed_value?.currency) }}</td>
                    <td class="py-4 px-4 text-foreground tabular-nums">{{ formatMoney(a.final_tax_amount?.amount ?? 0, a.final_tax_amount?.currency) }}</td>
                    <td class="py-4 px-4 text-muted-foreground">{{ formatDate(a.due_date) }}</td>
                    <td class="py-4 px-4">
                      <span
                        :class="['px-2.5 py-0.5 rounded-full text-xs font-medium', paymentStatusBadge(a.payment_status)]"
                      >
                        {{ a.payment_status }}
                      </span>
                    </td>
                    <td class="py-4 px-4 text-foreground tabular-nums font-medium">{{ formatMoney(a.balance_due?.amount ?? 0, a.balance_due?.currency) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </template>
      </template>
    </div>
  </div>
</template>
