<template>
  <div class="p-6">
    <!-- Back Navigation -->
    <button @click="goBack" class="flex items-center text-gray-600 hover:text-gray-900 mb-4">
      <ArrowLeftIcon class="h-4 w-4 mr-2" />
      {{ t('common.back') }}
    </button>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
    </div>

    <div v-else-if="declaration">
      <!-- Header -->
      <div class="mb-6 flex flex-col lg:flex-row lg:items-start lg:justify-between gap-4">
        <div class="flex-1 min-w-0">
          <h1 class="text-2xl font-bold text-gray-900">{{ titledName(declaration.ownerName, declaration.ownerSalutation, t) }}</h1>
          <p class="mt-1 text-sm text-gray-500 max-w-xl">
            Tax Year {{ declaration.taxYear }} - {{ declaration.taxCenter }}
          </p>
          <!-- Property Info (if linked to a specific property) -->
          <div v-if="declaration.propertyName || declaration.propertyCode" class="mt-2">
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-md text-sm font-medium bg-blue-100 text-blue-800">
              <BuildingOfficeIcon class="h-4 w-4 mr-1" />
              {{ declaration.propertyName || declaration.propertyCode }}
            </span>
          </div>
        </div>
        <div class="flex items-center space-x-3 flex-shrink-0">
          <!-- View Owner Summary Link -->
          <router-link
            v-if="declaration.ownerCode"
            :to="{ name: 'owner-tax-summary', params: { ownerCode: declaration.ownerCode }, query: { year: declaration.taxYear } }"
            class="btn-outline text-sm whitespace-nowrap"
          >
            <UsersIcon class="h-4 w-4 mr-2" />
            View Owner Summary
          </router-link>
          <button v-if="canManageTax" @click="recordPayment" class="btn-primary whitespace-nowrap">
            <CurrencyDollarIcon class="h-4 w-4 mr-2" />
            {{ t('propertyTax.actions.recordPayment') }}
          </button>
          <button @click="generateReport" class="btn-outline whitespace-nowrap">
            <DocumentTextIcon class="h-4 w-4 mr-2" />
            {{ t('common.report') }}
          </button>
        </div>
      </div>

      <!-- Summary Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white shadow rounded-lg p-4">
          <div class="text-sm font-medium text-gray-500">{{ t('propertyTax.summary.totalDue') }}</div>
          <div class="mt-1 text-2xl font-semibold text-gray-900">{{ formatMoney(getTotalDue()) }}</div>
        </div>
        <div class="bg-white shadow rounded-lg p-4">
          <div class="text-sm font-medium text-gray-500">{{ t('propertyTax.summary.totalPaid') }}</div>
          <div class="mt-1 text-2xl font-semibold text-green-600">{{ formatMoney(getTotalPaid()) }}</div>
        </div>
        <div class="bg-white shadow rounded-lg p-4">
          <div class="text-sm font-medium text-gray-500">{{ t('propertyTax.summary.totalRemaining') }}</div>
          <div class="mt-1 text-2xl font-semibold" :class="getBalance() > 0 ? 'text-red-600' : 'text-green-600'">
            {{ formatMoney(getBalance()) }}
          </div>
        </div>
        <div class="bg-white shadow rounded-lg p-4">
          <div class="text-sm font-medium text-gray-500">Collection Rate</div>
          <div class="mt-1 text-2xl font-semibold text-blue-600">{{ collectionRate }}%</div>
        </div>
      </div>

      <!-- Tax Breakdown Card (shown when there are arrears or penalties) -->
      <div v-if="hasArrearsOrPenalties" class="bg-white shadow rounded-lg mb-6">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">Tax Breakdown</h2>
        </div>
        <div class="p-6">
          <div class="max-w-xs">
            <div class="flex justify-between py-2">
              <span class="text-sm text-gray-600">Annual Tax</span>
              <span class="text-sm font-medium text-gray-900">{{ formatMoney(getAnnualTaxAmount()) }}</span>
            </div>
            <div v-if="getPreviousArrears() > 0" class="flex justify-between py-2">
              <span class="text-sm text-gray-600">+ Previous Arrears</span>
              <span class="text-sm font-medium text-orange-600">{{ formatMoney(getPreviousArrears()) }}</span>
            </div>
            <div v-if="getPenalties() > 0" class="flex justify-between py-2">
              <span class="text-sm text-gray-600">+ Penalties</span>
              <span class="text-sm font-medium text-red-600">{{ formatMoney(getPenalties()) }}</span>
            </div>
            <div class="flex justify-between py-2 border-t border-gray-200 mt-2 pt-3">
              <span class="text-sm font-semibold text-gray-900">Total Due</span>
              <span class="text-sm font-bold text-gray-900">{{ formatMoney(getTotalDue()) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Quarterly Installments Section -->
      <div class="bg-white shadow rounded-lg mb-6">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ t('propertyTax.installments') }}</h2>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div
              v-for="(installment, index) in declaration.installments"
              :key="installment.id || index"
              class="border rounded-lg p-4"
              :class="getInstallmentBorderClass(installment)"
            >
              <div class="flex items-center justify-between mb-2">
                <span class="text-sm font-medium text-gray-900">Q{{ index + 1 }}</span>
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                  :class="getStatusBadgeClass(installment)"
                >
                  {{ getStatusLabel(installment) }}
                </span>
              </div>
              <div class="text-xs text-gray-500 mb-2">
                {{ t(`propertyTax.quarter.${getQuarterKey(index + 1)}`) }}
              </div>
              <div class="text-lg font-semibold text-gray-900 mb-1">
                {{ formatMoney(installment.amount?.amount || getQuarterlyAmount()) }}
              </div>
              <div class="text-sm text-gray-600">
                Paid: {{ formatMoney(installment.paid_amount?.amount || 0) }}
              </div>
              <div v-if="(installment.penalty_amount?.amount || 0) > 0" class="text-sm text-red-600 mt-1">
                Penalty: {{ formatMoney(installment.penalty_amount?.amount || 0) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Monthly Payment Grid -->
      <div class="bg-white shadow rounded-lg mb-6">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">Monthly Payment Tracking</h2>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-12 gap-2">
            <div
              v-for="month in 12"
              :key="month"
              class="text-center p-3 rounded-lg"
              :class="getMonthClass(month)"
            >
              <div class="text-xs font-medium text-gray-700 mb-1">
                {{ getMonthName(month) }}
              </div>
              <div class="text-sm font-semibold text-gray-900">
                {{ formatMoney(getMonthlyPayment(month)) }}
              </div>
            </div>
          </div>
          <div class="mt-4 flex items-center justify-center gap-4 text-xs text-gray-500">
            <span class="inline-flex items-center">
              <span class="w-3 h-3 rounded bg-green-100 mr-1"></span>
              Paid
            </span>
            <span class="inline-flex items-center">
              <span class="w-3 h-3 rounded bg-yellow-100 mr-1"></span>
              Partial
            </span>
            <span class="inline-flex items-center">
              <span class="w-3 h-3 rounded bg-gray-100 mr-1"></span>
              Pending
            </span>
          </div>
        </div>
      </div>

      <!-- Payment History -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ t('propertyTax.summary.paymentHistory') }}</h2>
        </div>
        <div class="p-6">
          <table class="min-w-full divide-y divide-gray-200" v-if="payments.length > 0">
            <thead>
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Date</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Reference</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Method</th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Amount</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
              <tr v-for="payment in payments" :key="payment.id">
                <td class="px-4 py-3 text-sm text-gray-900">{{ formatDate(payment.paymentDate) }}</td>
                <td class="px-4 py-3 text-sm text-gray-600">{{ payment.reference }}</td>
                <td class="px-4 py-3 text-sm text-gray-600">{{ payment.paymentMethod }}</td>
                <td class="px-4 py-3 text-sm text-gray-900 text-right font-medium">{{ formatMoney(payment.amount?.amount || 0) }}</td>
                <td class="px-4 py-3">
                  <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
                    {{ payment.status }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
          <div v-else class="text-center py-8 text-gray-500">
            No payment records found
          </div>
        </div>
      </div>
    </div>

    <!-- Not Found -->
    <div v-else class="text-center py-12">
      <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900">Declaration not found</h3>
      <p class="mt-1 text-sm text-gray-500">The tax declaration you're looking for doesn't exist or has been removed.</p>
      <router-link :to="{ name: 'property-tax-declaration-records' }" class="mt-4 inline-flex items-center btn-primary">
        Back to Tax Records
      </router-link>
    </div>

    <!-- Record Payment Modal -->
    <RecordTaxPaymentModal
      :is-open="showPaymentModal"
      :declaration="declaration"
      @close="showPaymentModal = false"
      @success="handlePaymentSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { titledPartyName, titledName } from '@/utils/partyName'
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowLeftIcon,
  CurrencyDollarIcon,
  DocumentTextIcon,
  BuildingOfficeIcon,
  UsersIcon
} from '@heroicons/vue/24/outline'
import propertyTaxApi, { type TaxDeclaration } from '@/services/propertyTaxApi'
import RecordTaxPaymentModal from '../components/RecordTaxPaymentModal.vue'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import { ownerService } from '@/services/ownerService'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'

const { t } = useI18n()
const { canManageTax } = useTaxPermissions()
const route = useRoute()
const router = useRouter()
const { getAccount } = usePropertyTaxAccount()

// State
const loading = ref(true)
const declaration = ref<TaxDeclaration | null>(null)
const payments = ref<any[]>([])
const monthlyPayments = ref<Record<number, number>>({})
const showPaymentModal = ref(false)

// Helper to get annual tax amount safely (from backend's declared_amount)
function getAnnualTaxAmount(): number {
  if (!declaration.value) return 0
  // Try annualTax first (set from declared_amount)
  if (declaration.value.annualTax) {
    if (typeof declaration.value.annualTax === 'object' && declaration.value.annualTax !== null) {
      return declaration.value.annualTax.amount || 0
    }
    return Number(declaration.value.annualTax) || 0
  }
  // Fallback to totalDue if available
  if (declaration.value.totalDue) {
    if (typeof declaration.value.totalDue === 'object' && declaration.value.totalDue !== null) {
      return (declaration.value.totalDue as any).amount || 0
    }
    return Number(declaration.value.totalDue) || 0
  }
  return 0
}

// Helper to get total paid at PROPERTY level (from filtered payments array)
// IMPORTANT: Backend's totalPaid is at owner/account level (all properties combined)
// We need to calculate from the property-filtered payments array instead
function getTotalPaid(): number {
  if (!declaration.value) return 0

  // PRIMARY: Calculate from filtered payments array (property-specific)
  // This array is already filtered by propertyId in fetchPaymentsForAccount()
  if (payments.value.length > 0) {
    return payments.value.reduce((sum, p) => {
      const amt = typeof p.amount === 'object' ? p.amount?.amount : p.amount
      return sum + (amt || 0)
    }, 0)
  }

  // FALLBACK: Sum from monthlyPayments map (also property-specific)
  const monthlyTotal = Object.values(monthlyPayments.value).reduce((sum, amt) => sum + (amt || 0), 0)
  if (monthlyTotal > 0) {
    return monthlyTotal
  }

  // LAST FALLBACK: try installments (if no payments fetched yet)
  if (declaration.value.installments && declaration.value.installments.length > 0) {
    return declaration.value.installments.reduce((sum, inst) => sum + (inst.paid_amount?.amount || 0), 0)
  }

  return 0
}

// Helper to get previous arrears
function getPreviousArrears(): number {
  if (!declaration.value) return 0
  return declaration.value.previousArrears || 0
}

// Helper to get penalties
function getPenalties(): number {
  if (!declaration.value) return 0
  return declaration.value.penalties || 0
}

// Helper to get total due (annual tax + arrears + penalties)
function getTotalDue(): number {
  return getAnnualTaxAmount() + getPreviousArrears() + getPenalties()
}

// Computed to check if there are arrears or penalties
const hasArrearsOrPenalties = computed(() => {
  return getPreviousArrears() > 0 || getPenalties() > 0
})

// Helper to get balance at PROPERTY level
// IMPORTANT: Always calculate from total due - total paid
function getBalance(): number {
  if (!declaration.value) return 0
  // Always calculate: total due - total paid
  return getTotalDue() - getTotalPaid()
}

// Computed collection rate (based on total due including arrears/penalties)
const collectionRate = computed(() => {
  const totalDue = getTotalDue()
  if (totalDue === 0) return 0
  const paid = getTotalPaid()
  return Math.round((paid / totalDue) * 100)
})

// Methods
// formatMoney imported from @/utils/currency

function formatDate(dateStr: string | undefined): string {
  return formatCalendarDate(dateStr, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function getQuarterlyAmount(): number {
  const annual = getAnnualTaxAmount()
  return Math.round(annual / 4)
}

function getQuarterKey(quarter: number): string {
  const keys: Record<number, string> = { 1: 'mar15', 2: 'jun15', 3: 'sep15', 4: 'dec15' }
  return keys[quarter] || 'mar15'
}

function getStatusLabel(installment: any): string {
  if (!installment) return t('propertyTax.installmentStatus.future')
  const paid = installment.paid_amount?.amount || 0
  const target = installment.amount?.amount || getQuarterlyAmount()
  if (paid >= target) return t('propertyTax.installmentStatus.paid')
  if (paid > 0) return t('propertyTax.installmentStatus.partial')
  const dueDate = installment.due_date ? new Date(installment.due_date) : new Date()
  if (dueDate < new Date()) return t('propertyTax.installmentStatus.late')
  return t('propertyTax.installmentStatus.due')
}

function getStatusBadgeClass(installment: any): string {
  if (!installment) return 'bg-gray-100 text-gray-800'
  const paid = installment.paid_amount?.amount || 0
  const target = installment.amount?.amount || getQuarterlyAmount()
  if (paid >= target) return 'bg-green-100 text-green-800'
  if (paid > 0) return 'bg-blue-100 text-blue-800'
  const dueDate = installment.due_date ? new Date(installment.due_date) : new Date()
  if (dueDate < new Date()) return 'bg-red-100 text-red-800'
  return 'bg-yellow-100 text-yellow-800'
}

function getInstallmentBorderClass(installment: any): string {
  if (!installment) return 'border-gray-200'
  const paid = installment.paid_amount?.amount || 0
  const target = installment.amount?.amount || getQuarterlyAmount()
  if (paid >= target) return 'border-green-300 bg-green-50'
  if (paid > 0) return 'border-blue-300 bg-blue-50'
  const dueDate = installment.due_date ? new Date(installment.due_date) : new Date()
  if (dueDate < new Date()) return 'border-red-300 bg-red-50'
  return 'border-yellow-300 bg-yellow-50'
}

function getMonthName(month: number): string {
  return formatCalendarDate(new Date(Date.UTC(2025, month - 1, 1)), { format: { month: 'short' } })
}

function getMonthlyPayment(month: number): number {
  return monthlyPayments.value[month] || 0
}

function getMonthClass(month: number): string {
  const payment = monthlyPayments.value[month] || 0
  const quarterlyAmount = getQuarterlyAmount() / 3
  if (payment >= quarterlyAmount) return 'bg-green-100'
  if (payment > 0) return 'bg-yellow-100'
  return 'bg-gray-100'
}

function goBack() {
  // Preserve the year when going back to the list
  const year = route.query.year
  router.push({
    name: 'property-tax-declaration-records',
    query: year ? { year } : {}
  })
}

function recordPayment() {
  showPaymentModal.value = true
}

function handlePaymentSuccess() {
  showPaymentModal.value = false
  fetchDeclaration() // Refresh data
}

function generateReport() {
  // TODO: Generate report
  console.log('Generate report for declaration:', declaration.value?.id)
}

async function fetchDeclaration() {
  loading.value = true
  try {
    const id = route.params.id as string

    // Check if this is a PropertyTaxAccount-based record (synthetic ID with acct- prefix)
    if (id.startsWith('acct-')) {
      const accountId = id.replace('acct-', '')
      await fetchPropertyTaxAccount(accountId)
      return
    }

    // Use the dedicated GET endpoint for a single declaration
    try {
      const declarationData = await propertyTaxApi.getTaxDeclaration(id)
      if (declarationData) {
        // Map the response to the expected format
        const taxYear = declarationData.tax_year || (route.query.year ? parseInt(route.query.year as string) : new Date().getFullYear())
        const propertyId = declarationData.property_id || ''
        declaration.value = {
          id: declarationData.id,
          taxAccountId: declarationData.tax_account_id,
          propertyId, // Store property ID for payment filtering
          taxYear,
          ownerName: declarationData.owner_name || 'Unknown Owner',
          ownerCode: declarationData.owner_code || '',
          propertyName: declarationData.property_name || '',
          propertyCode: declarationData.property_code || '',
          taxCenter: declarationData.tax_center || '',
          annualTax: declarationData.declared_amount,
          totalDue: declarationData.total_due,
          totalPaid: declarationData.total_paid,
          balance: declarationData.balance,
          previousArrears: declarationData.previous_arrears?.amount || 0,
          penalties: declarationData.penalties?.amount || 0,
          status: declarationData.status || 'pending',
          installments: declarationData.installments || [],
          legalStatus: declarationData.legal_status,
          hasLegalProceeding: !!declarationData.legal_status
        } as TaxDeclaration

        // Fetch payments for this tax account, year, and property (filtered to this property only)
        await fetchPaymentsForAccount(declarationData.tax_account_id, taxYear, propertyId || undefined)
        return
      }
    } catch (err) {
      console.warn('Failed to fetch declaration by ID, falling back to list:', err)
    }

    // Fallback: Search in list (for backwards compatibility)
    const yearParam = route.query.year ? parseInt(route.query.year as string) : new Date().getFullYear()
    const response = await propertyTaxApi.listDeclarations({ year: yearParam, limit: 1000 })
    const found = response.data?.declarations?.find((d: any) => d.id === id)
    if (found) {
      declaration.value = found

      // Fetch payments if we have a tax account ID (filtered to this property only)
      if (found.taxAccountId) {
        const propertyId = found.propertyId || ''
        await fetchPaymentsForAccount(found.taxAccountId, found.taxYear || yearParam, propertyId || undefined)
      } else {
        // Fallback: Extract monthly payments from installments if available
        if (found.installments) {
          found.installments.forEach((inst: any, idx: number) => {
            const quarterStartMonth = idx * 3 + 1
            const paidPerMonth = (inst.paid_amount?.amount || 0) / 3
            for (let m = 0; m < 3; m++) {
              monthlyPayments.value[quarterStartMonth + m] = paidPerMonth
            }
          })
        }
      }
    }
  } catch (error) {
    console.error('Failed to fetch declaration:', error)
  } finally {
    loading.value = false
  }
}

// Fetch payments for a specific tax account, year, and optionally filtered by property
async function fetchPaymentsForAccount(taxAccountId: string, taxYear: number, propertyId?: string) {
  try {
    // Fetch all payments for this tax year
    const paymentResponse = await propertyTaxApi.listTaxPayments({
      taxYear,
      limit: 500
    })

    if (paymentResponse && paymentResponse.payments) {
      // Filter payments for this specific tax account
      let filteredPayments = paymentResponse.payments.filter(
        (p: any) => p.taxAccountId === taxAccountId
      )

      // Further filter by property ID if provided (Property-level view)
      if (propertyId) {
        filteredPayments = filteredPayments.filter(
          (p: any) => p.propertyId === propertyId
        )
        console.log('[TaxDeclarationDetail] Filtered to property:', propertyId, 'Count:', filteredPayments.length)
      }

      // Map to payment history format
      payments.value = filteredPayments.map((p: any) => ({
        id: p.id,
        propertyId: p.propertyId,
        paymentDate: p.paymentDate,
        reference: p.paymentReference || p.receiptNumber || '-',
        paymentMethod: p.paymentMethod || 'unknown',
        amount: { amount: p.amount || 0, currency: p.currency || getDefaultCurrency() },
        status: p.paymentStatus || 'completed'
      }))

      // Build monthly payments map from filtered payments
      monthlyPayments.value = {}
      filteredPayments.forEach((p: any) => {
        const month = p.paymentMonth || new Date(p.paymentDate).getMonth() + 1
        const amount = p.amount || 0
        monthlyPayments.value[month] = (monthlyPayments.value[month] || 0) + amount
      })

      console.log('[TaxDeclarationDetail] Loaded payments:', payments.value.length, 'Monthly:', monthlyPayments.value)
    }
  } catch (error) {
    console.warn('Failed to fetch payments for account:', error)
  }
}

async function fetchPropertyTaxAccount(accountId: string) {
  try {
    const account = await getAccount(accountId)
    if (!account) return

    // Resolve owner name
    let ownerName = account.owner_code || 'Unknown Owner'
    try {
      const owner = await ownerService.getOwner(account.owner_id)
      ownerName = titledPartyName(owner, t) || 'Unknown Owner'
    } catch (ownerError) {
      console.warn('Failed to fetch owner details:', ownerError)
    }

    // Create a TaxDeclaration-like object from the PropertyTaxAccount
    // Note: PropertyTaxAccount doesn't store financial data - amounts default to 0
    // A TaxDeclaration needs to be created for actual financial tracking
    const currentYear = new Date().getFullYear()
    declaration.value = {
      id: `acct-${account.id}`,
      taxAccountId: account.id,
      taxYear: currentYear,
      ownerName,
      ownerCode: account.owner_code,
      propertyName: '',
      propertyCode: '',
      taxCenter: account.jurisdiction_name || '',
      annualTax: 0,
      previousArrears: 0,
      penalties: 0,
      totalDue: 0,
      totalPaid: 0,
      balance: 0,
      status: 'pending',
      legalStatus: undefined,
      installments: [
        { quarter: 1, amount: { amount: 0, currency: getDefaultCurrency() }, paid_amount: { amount: 0, currency: getDefaultCurrency() }, status: 'pending', due_date: `${currentYear}-03-15` },
        { quarter: 2, amount: { amount: 0, currency: getDefaultCurrency() }, paid_amount: { amount: 0, currency: getDefaultCurrency() }, status: 'pending', due_date: `${currentYear}-06-15` },
        { quarter: 3, amount: { amount: 0, currency: getDefaultCurrency() }, paid_amount: { amount: 0, currency: getDefaultCurrency() }, status: 'pending', due_date: `${currentYear}-09-15` },
        { quarter: 4, amount: { amount: 0, currency: getDefaultCurrency() }, paid_amount: { amount: 0, currency: getDefaultCurrency() }, status: 'pending', due_date: `${currentYear}-12-15` },
      ]
    } as TaxDeclaration
  } catch (error) {
    console.error('Failed to fetch property tax account:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchDeclaration()
})
</script>
