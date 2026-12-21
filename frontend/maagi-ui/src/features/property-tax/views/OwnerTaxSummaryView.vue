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

    <div v-else>
      <!-- Header -->
      <div class="mb-6">
        <div class="flex items-center space-x-3">
          <div class="bg-blue-100 rounded-full p-3">
            <UsersIcon class="h-8 w-8 text-blue-600" />
          </div>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ titledName(ownerName, ownerSalutation, t) }}</h1>
            <p class="text-sm text-gray-500">
              Owner Code: {{ ownerCode }} | Tax Year {{ taxYear }}
            </p>
          </div>
        </div>
      </div>

      <!-- Owner Total Summary -->
      <div class="bg-white shadow rounded-lg p-6 mb-6">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">Total Tax Summary</h2>
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <div class="text-center p-4 bg-blue-50 rounded-lg">
            <div class="text-sm font-medium text-blue-700">Total Properties</div>
            <div class="text-2xl font-bold text-blue-900">{{ properties.length }}</div>
          </div>
          <div class="text-center p-4 bg-gray-100 rounded-lg">
            <div class="text-sm font-medium text-gray-700">Total Assessed</div>
            <div class="text-2xl font-bold text-gray-900">{{ formatMoney(totalAssessed) }}</div>
          </div>
          <div class="text-center p-4 bg-green-50 rounded-lg">
            <div class="text-sm font-medium text-green-700">Total Paid</div>
            <div class="text-2xl font-bold text-green-600">{{ formatMoney(totalPaid) }}</div>
          </div>
          <div class="text-center p-4 rounded-lg" :class="totalBalance > 0 ? 'bg-red-50' : 'bg-green-50'">
            <div class="text-sm font-medium" :class="totalBalance > 0 ? 'text-red-700' : 'text-green-700'">Total Balance</div>
            <div class="text-2xl font-bold" :class="totalBalance > 0 ? 'text-red-600' : 'text-green-600'">
              {{ formatMoney(totalBalance) }}
            </div>
          </div>
        </div>
      </div>

      <!-- Properties List (Expandable) -->
      <div class="space-y-4">
        <h2 class="text-lg font-semibold text-gray-900">Properties ({{ properties.length }})</h2>

        <div v-for="property in properties" :key="property.id" class="bg-white shadow rounded-lg overflow-hidden">
          <!-- Property Header (Clickable to expand) -->
          <div
            @click="toggleProperty(property.id)"
            class="px-6 py-4 flex items-center justify-between cursor-pointer hover:bg-gray-50"
          >
            <div class="flex items-center space-x-4">
              <BuildingOfficeIcon class="h-6 w-6 text-gray-400" />
              <div>
                <div class="font-medium text-gray-900">{{ property.name || property.code }}</div>
                <div class="text-sm text-gray-500">{{ property.code }}</div>
              </div>
            </div>
            <div class="flex items-center space-x-6">
              <div class="text-right px-3 py-1 bg-gray-100 rounded">
                <div class="text-xs font-medium text-gray-600">Assessed</div>
                <div class="font-bold text-gray-900">{{ formatMoney(property.assessed) }}</div>
              </div>
              <div class="text-right px-3 py-1 bg-green-50 rounded">
                <div class="text-xs font-medium text-green-700">Paid</div>
                <div class="font-bold text-green-600">{{ formatMoney(property.paid) }}</div>
              </div>
              <div class="text-right px-3 py-1 rounded" :class="property.balance > 0 ? 'bg-red-50' : 'bg-green-50'">
                <div class="text-xs font-medium" :class="property.balance > 0 ? 'text-red-700' : 'text-green-700'">Balance</div>
                <div class="font-bold" :class="property.balance > 0 ? 'text-red-600' : 'text-green-600'">
                  {{ formatMoney(property.balance) }}
                </div>
              </div>
              <ChevronDownIcon
                class="h-5 w-5 text-gray-400 transition-transform"
                :class="{ 'rotate-180': expandedProperties.has(property.id) }"
              />
            </div>
          </div>

          <!-- Property Details (Expanded) -->
          <div v-if="expandedProperties.has(property.id)" class="border-t border-gray-200 px-6 py-4 bg-gray-50">
            <!-- View Property Detail Link -->
            <div class="mb-4">
              <router-link
                v-if="property.declarationId"
                :to="{ name: 'property-tax-declaration-detail', params: { id: property.declarationId }, query: { year: taxYear } }"
                class="text-blue-600 hover:text-blue-800 text-sm font-medium"
              >
                View Property Detail &rarr;
              </router-link>
            </div>

            <!-- Monthly Payment Summary -->
            <div class="mb-4">
              <h4 class="text-sm font-medium text-gray-700 mb-2">Monthly Payments</h4>
              <div class="grid grid-cols-12 gap-2">
                <div
                  v-for="month in 12"
                  :key="month"
                  class="text-center p-3 rounded-lg"
                  :class="getMonthClass(property.monthlyPayments[month], property.assessed)"
                >
                  <div class="text-xs font-medium text-gray-700 mb-1">{{ getMonthAbbr(month) }}</div>
                  <div class="text-sm font-semibold text-gray-900">{{ formatMoney(property.monthlyPayments[month] || 0) }}</div>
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

            <!-- Payment History for this Property -->
            <div>
              <h4 class="text-sm font-medium text-gray-700 mb-2">Payment History ({{ property.payments.length }})</h4>
              <div v-if="property.payments.length === 0" class="text-sm text-gray-500 italic">
                No payments recorded for this property
              </div>
              <table v-else class="min-w-full text-sm">
                <thead>
                  <tr class="text-left text-gray-500">
                    <th class="pb-2">Date</th>
                    <th class="pb-2">Reference</th>
                    <th class="pb-2">Method</th>
                    <th class="pb-2 text-right">Amount</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="payment in property.payments" :key="payment.id" class="border-t border-gray-200">
                    <td class="py-2">{{ formatDate(payment.paymentDate) }}</td>
                    <td class="py-2 text-gray-600">{{ payment.reference }}</td>
                    <td class="py-2">{{ payment.paymentMethod }}</td>
                    <td class="py-2 text-right font-medium">{{ formatMoney(payment.amount) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div v-if="properties.length === 0" class="bg-white shadow rounded-lg p-8 text-center">
          <BuildingOfficeIcon class="h-12 w-12 text-gray-300 mx-auto mb-4" />
          <p class="text-gray-500">No tax records found for this owner in {{ taxYear }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowLeftIcon,
  BuildingOfficeIcon,
  UsersIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import propertyTaxApi from '@/services/propertyTaxApi'
import { formatMoney } from '@/utils/currency'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// State
const loading = ref(true)
const ownerCode = ref('')
const ownerName = ref('')
const ownerSalutation = ref('')
const taxYear = ref(new Date().getFullYear())
const properties = ref<any[]>([])
const expandedProperties = ref<Set<string>>(new Set())

// Computed totals
const totalAssessed = computed(() =>
  properties.value.reduce((sum, p) => sum + (p.assessed || 0), 0)
)
const totalPaid = computed(() =>
  properties.value.reduce((sum, p) => sum + (p.paid || 0), 0)
)
const totalBalance = computed(() =>
  properties.value.reduce((sum, p) => sum + (p.balance || 0), 0)
)

// Methods
function goBack() {
  router.back()
}

function toggleProperty(propertyId: string) {
  if (expandedProperties.value.has(propertyId)) {
    expandedProperties.value.delete(propertyId)
  } else {
    expandedProperties.value.add(propertyId)
  }
}

// formatMoney imported from @/utils/currency

function formatDate(dateStr: string): string {
  return formatCalendarDate(dateStr, { format: { day: 'numeric', month: 'short', year: 'numeric' } })
}

function getMonthAbbr(month: number): string {
  const abbrs = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
  return abbrs[month - 1] || ''
}

function getMonthClass(amount: number | undefined, annualAssessed: number): string {
  if (!amount || amount === 0) return 'bg-gray-100'
  // Monthly target = quarterly amount / 3 = annual / 12
  const monthlyTarget = annualAssessed / 12
  if (amount >= monthlyTarget) return 'bg-green-100'
  if (amount > 0) return 'bg-yellow-100'
  return 'bg-gray-100'
}

async function fetchOwnerData() {
  loading.value = true
  try {
    ownerCode.value = route.params.ownerCode as string
    taxYear.value = route.query.year ? parseInt(route.query.year as string) : new Date().getFullYear()

    // Fetch this owner's declarations for the year (filtered by the server)
    const response = await propertyTaxApi.listDeclarations({
      year: taxYear.value,
      limit: 100,
      ownerCode: ownerCode.value
    })

    // Filter declarations for this owner
    const ownerDeclarations = (response.data?.declarations || []).filter(
      (d: any) => d.ownerCode === ownerCode.value
    )

    if (ownerDeclarations.length > 0) {
      ownerName.value = ownerDeclarations[0].ownerName || 'Unknown Owner'
      ownerSalutation.value = ownerDeclarations[0].ownerSalutation || ''
    }

    // Fetch all payments for this year
    const paymentResponse = await propertyTaxApi.listTaxPayments({
      taxYear: taxYear.value,
      limit: 1000
    })
    const allPayments = paymentResponse?.payments || []

    // Group declarations and payments by property
    const propertyMap = new Map<string, any>()

    for (const decl of ownerDeclarations) {
      const propertyId = decl.propertyId || decl.id // Use declaration ID as fallback
      const propertyKey = decl.propertyCode || propertyId

      // Get payments for this property
      const propertyPayments = allPayments.filter((p: any) =>
        p.propertyId === propertyId ||
        (p.taxAccountId === decl.taxAccountId && !p.propertyId)
      )

      // Build monthly payments map
      const monthlyPayments: Record<number, number> = {}
      propertyPayments.forEach((p: any) => {
        const month = p.paymentMonth || new Date(p.paymentDate).getMonth() + 1
        monthlyPayments[month] = (monthlyPayments[month] || 0) + (p.amount || 0)
      })

      // Calculate totals
      const assessed = decl.annualTax?.amount || decl.annualTax || 0
      const paid = propertyPayments.reduce((sum: number, p: any) => sum + (p.amount || 0), 0)

      propertyMap.set(propertyKey, {
        id: propertyId,
        declarationId: decl.id,
        code: decl.propertyCode || '-',
        name: decl.propertyName || decl.propertyCode || 'Unknown Property',
        assessed,
        paid,
        balance: assessed - paid,
        monthlyPayments,
        payments: propertyPayments.map((p: any) => ({
          id: p.id,
          paymentDate: p.paymentDate,
          reference: p.paymentReference || p.receiptNumber || '-',
          paymentMethod: p.paymentMethod || 'unknown',
          amount: p.amount || 0
        }))
      })
    }

    properties.value = Array.from(propertyMap.values())

    // Auto-expand first property if there's only one
    if (properties.value.length === 1) {
      expandedProperties.value.add(properties.value[0].id)
    }

  } catch (error) {
    console.error('Failed to fetch owner data:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchOwnerData()
})
</script>
