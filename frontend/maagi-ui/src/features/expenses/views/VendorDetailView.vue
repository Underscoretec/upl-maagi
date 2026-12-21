<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Breadcrumb -->
    <nav class="bg-white border-b border-gray-200 px-6 py-3">
      <ol class="flex items-center space-x-2 text-sm">
        <li>
          <router-link :to="{ name: 'vendors-list' }" class="text-gray-500 hover:text-gray-700">
            {{ t('vendors.list.title') }}
          </router-link>
        </li>
        <li class="text-gray-400">/</li>
        <li class="text-gray-900 font-medium truncate">
          {{ vendor?.display_name ?? t('common.loading') }}
        </li>
      </ol>
    </nav>

    <div v-if="isLoading && !vendor" class="flex justify-center py-16" aria-live="polite">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
    </div>

    <div v-else-if="error && !vendor" class="max-w-3xl mx-auto px-6 py-12">
      <div class="bg-red-50 border border-red-200 rounded-lg p-6 text-center" role="alert">
        <p class="text-red-700">{{ error }}</p>
      </div>
    </div>

    <div v-else-if="vendor" class="max-w-3xl mx-auto px-6 py-6 space-y-4">
      <!-- Header -->
      <div class="bg-white rounded-lg border border-gray-200 p-5">
        <div class="flex items-start justify-between gap-4 flex-wrap">
          <div>
            <h1 class="text-xl font-bold text-gray-900">{{ vendor.display_name }}</h1>
            <p class="text-sm text-gray-500 mt-0.5">
              {{ t(`vendors.kind.${vendor.vendor_kind}`) }}
              <template v-if="vendor.legal_name"> — {{ vendor.legal_name }}</template>
            </p>
          </div>
          <span
            :class="[
              'inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium',
              vendor.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-500',
            ]"
          >
            {{ t(`vendors.status.${vendor.status}`) }}
          </span>
        </div>
      </div>

      <!-- Tabs -->
      <div class="bg-white rounded-lg border border-gray-200">
        <nav class="flex border-b border-gray-200 px-4" aria-label="Tabs">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            :class="[
              'whitespace-nowrap py-3 px-2 border-b-2 text-sm font-medium transition-colors',
              activeTab === tab.id
                ? 'border-primary-600 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700',
            ]"
            :aria-selected="activeTab === tab.id"
            role="tab"
            @click="activeTab = tab.id"
          >
            {{ t(tab.label) }}
          </button>
        </nav>

        <div class="p-5">
          <!-- Overview -->
          <template v-if="activeTab === 'overview'">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
              <div v-if="vendor.email">
                <dt class="text-gray-500">{{ t('common.email') }}</dt>
                <dd class="text-gray-900">{{ vendor.email }}</dd>
              </div>
              <div v-if="vendor.phone">
                <dt class="text-gray-500">{{ t('common.phone') }}</dt>
                <dd class="text-gray-900">{{ vendor.phone }}</dd>
              </div>
              <div v-if="vendor.tax_id">
                <dt class="text-gray-500">{{ t('vendors.fields.taxId') }}</dt>
                <dd class="text-gray-900">{{ vendor.tax_id }}</dd>
              </div>
              <div v-if="vendor.payment_terms">
                <dt class="text-gray-500">{{ t('vendors.fields.paymentTerms') }}</dt>
                <dd class="text-gray-900">{{ vendor.payment_terms }}</dd>
              </div>
              <div v-if="vendor.notes" class="col-span-2">
                <dt class="text-gray-500">{{ t('common.notes') }}</dt>
                <dd class="text-gray-900">{{ vendor.notes }}</dd>
              </div>
            </dl>
          </template>

          <!-- Account balance -->
          <template v-else-if="activeTab === 'account'">
            <VendorAccountBalance :vendor-id="vendor.id" />
          </template>

          <!-- Payment accounts: where vendor payments are paid into -->
          <template v-else-if="activeTab === 'payment-accounts'">
            <VendorPaymentAccounts :vendor-id="vendor.id" :vendor-name="vendor.display_name" />
          </template>

          <!-- Expense history -->
          <template v-else-if="activeTab === 'expenses'">
            <div v-if="expensesLoading" class="flex justify-center py-8" aria-live="polite">
              <div class="h-6 w-6 animate-spin rounded-full border-2 border-primary-500 border-t-transparent" />
            </div>
            <ul v-else-if="vendorExpenses.length" class="space-y-2">
              <li v-for="exp in vendorExpenses" :key="exp.id">
                <router-link
                  :to="{ name: 'expenses-detail', params: { id: exp.id } }"
                  class="block focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded-lg"
                >
                  <ExpenseCard :expense="exp" compact />
                </router-link>
              </li>
            </ul>
            <p v-else class="text-sm text-gray-400 text-center py-6">
              {{ t('vendors.expenses.empty') }}
            </p>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { vendorsApiClient } from '../services/vendorApi'
import VendorAccountBalance from '../components/VendorAccountBalance.vue'
import VendorPaymentAccounts from '../components/VendorPaymentAccounts.vue'
import ExpenseCard from '../components/ExpenseCard.vue'
import type { Vendor } from '../types/vendor'
import type { Expense } from '../types/expense'

const route = useRoute()
const { t } = useI18n()

const vendor = ref<Vendor | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)
const activeTab = ref(typeof route.query.tab === 'string' ? route.query.tab : 'overview')
const vendorExpenses = ref<Expense[]>([])
const expensesLoading = ref(false)

const tabs = [
  { id: 'overview', label: 'vendors.tabs.overview' },
  { id: 'account', label: 'vendors.tabs.account' },
  { id: 'payment-accounts', label: 'vendors.tabs.paymentAccounts' },
  { id: 'expenses', label: 'vendors.tabs.expenses' },
]

onMounted(async () => {
  const id = route.params.id as string
  isLoading.value = true
  try {
    vendor.value = await vendorsApiClient.getVendor(id)
    loadExpenses(id)
  } catch (err: unknown) {
    error.value = err instanceof Error ? err.message : t('vendors.detail.loadError')
  } finally {
    isLoading.value = false
  }
})

async function loadExpenses(id: string) {
  expensesLoading.value = true
  try {
    const result = await vendorsApiClient.getVendorExpenses(id)
    vendorExpenses.value = result.expenses
  } catch {
    vendorExpenses.value = []
  } finally {
    expensesLoading.value = false
  }
}
</script>
