<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { RouterLink } from 'vue-router'
import {
  ArrowRight,
  BookOpen,
  CreditCard,
  FileText,
  PieChart,
  Receipt,
  TrendingUp,
  Wallet,
  Hash,
  AlertCircle,
} from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { invoiceApi } from '@/services/invoiceApi'
import { paymentApi } from '@/services/paymentApi'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const { record403Permission } = useRolePermissions()

const isLoading = ref(true)
// Store a flag — not the translated string. Resolving t() at error-time and
// caching the result freezes the message in whatever locale was active then,
// so switching language afterwards leaves the wrong text on screen. Keep
// the truthy/falsy state here and translate reactively in `loadErrorMessage`.
const hasLoadError = ref(false)
const loadErrorMessage = computed(() =>
  hasLoadError.value
    ? t('features.finance.overview.loadError', 'Could not load finance summary.')
    : '',
)
const currency = ref('XOF')
const totalInvoiced = ref(0)
const totalPaid = ref(0)
const totalOutstanding = ref(0)
const totalPayments = ref(0)

const formatCurrency = (amount: number, cur = 'XOF') => {
  const c = cur || 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (c === 'XOF' || c === 'XAF') ? `${f} FCFA` : `${f} ${c}`
}

const collectionRate = computed(() => {
  if (totalInvoiced.value <= 0) return totalPaid.value > 0 ? 100 : 0
  return Math.min(100, Math.round((totalPaid.value / totalInvoiced.value) * 100))
})

const breadcrumbItems = computed(() => [
  { label: t('features.navigation.categories.finance', 'Finance'), path: '/finance/overview' },
  { label: t('features.finance.overview.title', 'Financial Overview'), path: '/finance/overview' },
])

type QuickAccent = 'blue' | 'violet' | 'amber' | 'sky' | 'rose'

const quickLinks: {
  name: string
  titleKey: string
  titleFb: string
  descKey: string
  descFb: string
  to: { name: string; query?: Record<string, string> }
  accent: QuickAccent
}[] = [
  {
    name: 'ledger',
    titleKey: 'features.finance.accountLedger.title',
    titleFb: 'Account Ledger',
    descKey: 'features.finance.accountLedger.cardHint',
    descFb: 'Inspect renter and owner ledgers.',
    to: { name: 'finance-account-ledger' },
    accent: 'violet',
  },
  {
    name: 'payments',
    titleKey: 'features.finance.paymentCenter.title',
    titleFb: 'Payment Center',
    descKey: 'features.finance.paymentCenter.cardHint',
    descFb: 'Manage payment processing and statuses.',
    to: { name: 'finance-payment-center' },
    accent: 'amber',
  },
  {
    name: 'invoices',
    titleKey: 'features.navigation.invoices',
    titleFb: 'Invoices',
    descKey: 'features.finance.overview.linkInvoicesDesc',
    descFb: 'Create, send, and track invoices.',
    to: { name: 'invoices' },
    accent: 'blue',
  },
  {
    name: 'reports',
    titleKey: 'features.navigation.reports',
    titleFb: 'Reports',
    descKey: 'features.finance.overview.linkReportsDesc',
    descFb: 'Revenue trends and analytics.',
    to: { name: 'reports' },
    accent: 'sky',
  },
  {
    name: 'rent',
    titleKey: 'rentPayments.title',
    titleFb: 'Rent Payments',
    descKey: 'features.finance.overview.linkRentDesc',
    descFb: 'Due rent, arrears, and collections.',
    to: { name: 'rent-payments' },
    accent: 'rose',
  },
]

const accentRing: Record<QuickAccent, string> = {
  blue: 'ring-primary-500/20 hover:border-primary-300/60',
  violet: 'ring-violet-500/20 hover:border-violet-300/60',
  amber: 'ring-amber-500/20 hover:border-amber-300/60',
  sky: 'ring-sky-500/20 hover:border-sky-300/60',
  rose: 'ring-rose-500/20 hover:border-rose-300/60',
}

const accentIconBg: Record<QuickAccent, string> = {
  blue: 'bg-primary-500/15 text-primary-700',
  violet: 'bg-violet-500/15 text-violet-700',
  amber: 'bg-amber-500/15 text-amber-700',
  sky: 'bg-sky-500/15 text-sky-700',
  rose: 'bg-rose-500/15 text-rose-700',
}

const loadOverview = async () => {
  isLoading.value = true
  hasLoadError.value = false
  try {
    const [summary, paymentsResponse] = await Promise.all([
      invoiceApi.getInvoiceSummary(),
      paymentApi.listFinancialPayments({ page: 1, page_size: 1 }),
    ])
    currency.value = summary.currency || 'XOF'
    totalInvoiced.value = summary.total_invoiced || 0
    totalPaid.value = summary.total_paid || 0
    totalOutstanding.value = summary.total_outstanding || 0
    totalPayments.value = paymentsResponse.data?.total || 0
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('financial:read')
    hasLoadError.value = true
    console.error(e)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  void loadOverview()
})
</script>

<template>
  <div class="bg-background text-foreground">
    <!-- LockOverlay removed (issue #477) — trust backend access control -->
    <div class="max-w-[1600px] mx-auto space-y-8">
      <PageHeader
        :title="t('features.finance.overview.title', 'Financial Overview')"
        :description="t('features.finance.overview.subtitle', 'Track key finance metrics and jump into core finance workflows.')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <RouterLink
            :to="{ name: 'finance-payment-center' }"
            class="inline-flex items-center gap-2 rounded-md bg-primary px-3 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 transition-colors"
          >
            <CreditCard class="w-4 h-4" />
            {{ t('features.finance.paymentCenter.title', 'Payment Center') }}
          </RouterLink>
        </template>
      </PageHeader>

      <!-- KPI cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <!-- Total Invoiced -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground leading-none">
              {{ t('features.finance.overview.totalInvoiced', 'Total invoiced') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-primary-700/10 flex items-center justify-center">
              <Receipt class="w-3 h-3 text-primary-700" />
            </div>
          </div>
          <p v-if="isLoading" class="h-6 w-24 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold text-foreground tabular-nums leading-tight">
            {{ formatCurrency(totalInvoiced, currency) }}
          </p>
        </div>

        <!-- Total Paid -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground leading-none">
              {{ t('features.finance.overview.totalPaid', 'Total paid') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-primary-700/10 flex items-center justify-center">
              <Wallet class="w-3 h-3 text-primary-700" />
            </div>
          </div>
          <p v-if="isLoading" class="h-6 w-24 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold text-primary tabular-nums leading-tight">
            {{ formatCurrency(totalPaid, currency) }}
          </p>
        </div>

        <!-- Outstanding -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground leading-none">
              {{ t('features.finance.overview.totalOutstanding', 'Outstanding') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-amber-100 flex items-center justify-center">
              <AlertCircle class="w-3 h-3 text-amber-600" />
            </div>
          </div>
          <p v-if="isLoading" class="h-6 w-24 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold text-amber-600 tabular-nums leading-tight">
            {{ formatCurrency(totalOutstanding, currency) }}
          </p>
        </div>

        <!-- Collection Rate -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground leading-none">
              {{ t('features.finance.overview.collectionRate', 'Collection rate') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-primary-700/10 flex items-center justify-center">
              <TrendingUp class="w-3 h-3 text-primary-700" />
            </div>
          </div>
          <p v-if="isLoading" class="h-6 w-16 bg-muted rounded animate-pulse" />
          <template v-else>
            <p class="text-xl font-semibold text-foreground tabular-nums leading-tight">
              {{ collectionRate }}%
            </p>
            <div class="w-full h-1.5 bg-muted rounded-full overflow-hidden mt-1.5">
              <div
                class="h-full bg-primary-500 rounded-full transition-all"
                :style="{ width: `${Math.min(100, Math.max(0, collectionRate))}%` }"
              />
            </div>
          </template>
        </div>
      </div>

      <p
        v-if="hasLoadError"
        class="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
        role="alert"
      >
        {{ loadErrorMessage }}
      </p>

      <!-- Quick links -->
      <section :aria-label="t('features.finance.overview.quickActions', 'Quick actions')">
        <div class="flex items-center justify-between gap-4 mb-5">
          <h2 class="text-lg font-semibold tracking-tight text-foreground">
            {{ t('features.finance.overview.quickActions', 'Quick actions') }}
          </h2>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-4">
          <RouterLink
            v-for="link in quickLinks"
            :key="link.name"
            :to="link.to"
            class="group relative overflow-hidden flex flex-col rounded-xl border border-border bg-card p-5 transition-all duration-300 ring-2 ring-transparent"
            :class="accentRing[link.accent]"
          >
            <BookOpen
              v-if="link.name === 'ledger'"
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-36 h-36 -rotate-12 text-foreground/[0.03]"
            />
            <CreditCard
              v-else-if="link.name === 'payments'"
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-36 h-36 -rotate-12 text-foreground/[0.03]"
            />
            <FileText
              v-else-if="link.name === 'invoices'"
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-36 h-36 -rotate-12 text-foreground/[0.03]"
            />
            <PieChart
              v-else-if="link.name === 'reports'"
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-36 h-36 -rotate-12 text-foreground/[0.03]"
            />
            <Wallet
              v-else
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-36 h-36 -rotate-12 text-foreground/[0.03]"
            />
            <div class="flex items-start justify-between gap-3">
              <div
                class="w-12 h-12 rounded-2xl flex items-center justify-center shrink-0"
                :class="accentIconBg[link.accent]"
              >
                <BookOpen v-if="link.name === 'ledger'" class="w-6 h-6" />
                <CreditCard v-else-if="link.name === 'payments'" class="w-6 h-6" />
                <FileText v-else-if="link.name === 'invoices'" class="w-6 h-6" />
                <PieChart v-else-if="link.name === 'reports'" class="w-6 h-6" />
                <Wallet v-else class="w-6 h-6" />
              </div>
              <ArrowRight
                class="w-5 h-5 text-muted-foreground opacity-0 -translate-x-1 group-hover:opacity-100 group-hover:translate-x-0 transition-all shrink-0"
              />
            </div>
            <p class="mt-4 font-bold text-foreground leading-snug">
              {{ t(link.titleKey, link.titleFb) }}
            </p>
            <p class="mt-1.5 text-xs text-muted-foreground leading-relaxed flex-1">
              {{ t(link.descKey, link.descFb) }}
            </p>
          </RouterLink>
        </div>
      </section>
    </div>
  </div>
</template>
