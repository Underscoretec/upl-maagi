<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useFormatting } from '@/composables/useFormatting'
import { useAuthStore } from '@/stores/auth'
import { propertyApi } from '@/services/propertyApi'
import { maintenanceApi } from '@/services/maintenanceApi'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { invoiceApi } from '@/services/invoiceApi'
import { renterApi } from '@/services/renterApi'
import type { Renter } from '@/types/renter'
import type { Property } from '@/types'
import { PropertyType, PropertyStatus } from '@/types/property'
import type { MaintenanceRequest } from '@/services/maintenanceApi'
import {
  Home,
  Wrench,
  Plus,
  Calendar,
  Receipt,
  Clock,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'

const router = useRouter()
const { t } = useTranslation()
const { date } = useFormatting()
const authStore = useAuthStore()

const renter = ref<Renter | null>(null)
const property = ref<Property | null>(null)
const leases = ref<Lease[]>([])
const properties = ref<Property[]>([])
const maintenanceRequests = ref<MaintenanceRequest[]>([])
const isLoading = ref(true)

// Fallback string in script to avoid Vue parsing "{{name}}" in template
const helloFallback = 'Hello, {{name}}'
const welcomeHeading = computed(() =>
  t('renters.dashboard.hello', helloFallback, { name: renter.value?.first_name || t('renters.renter', 'Renter') })
)

const loadRenterData = async () => {
  isLoading.value = true
  try {
    if (!authStore.user?.id) {
      return
    }

    // Prefer renter-scoped query and defensively keep only this renter's leases.
    let allLeases: Lease[] = []
    let signedInRenter: { id: string } | null = null

    // Step 1: Resolve the renter profile.
    //
    // Prefer /rental/renters/me — works for any authenticated renter without
    // agency-side permissions. The legacy /by-user/:id endpoint requires
    // elevated rights and silently 403s for renters, leaving signedInRenter
    // null and forcing a broad unfiltered lease fetch (which then hides
    // party-leases via email-only matching).
    try {
      signedInRenter = await renterApi.getMyRenterProfile()
    } catch (meError: any) {
      // Fall back to the by-user endpoint for non-renter callers (e.g.
      // an agency staff member impersonating a renter view in dev).
      try {
        signedInRenter = await renterApi.getRenterByUserId(authStore.user.id)
      } catch (error: any) {
        if (error?.response?.status !== 403 && meError?.response?.status !== 403) {
          console.warn('Failed to resolve renter profile:', error)
        }
      }
    }

    // Step 2: Fetch leases via the renter portal endpoint (caller-scoped on
    // the backend; no client-side filter needed). Falls back to the agency
    // listLeases call only if the /me endpoint isn't reachable — but that
    // path is gated to renters who actually have a /me profile, so it
    // rarely fires in production.
    try {
      if (signedInRenter) {
        const meLeases = await renterApi.getMyLeases({ status: 'active', page: 1, limit: 100 })
        allLeases = (meLeases.leases || []) as unknown as Lease[]
      } else {
        const leaseRes = await leaseApi.listLeases({ page: 1, page_size: 100 })
        const authEmail = (authStore.user?.email || '').trim().toLowerCase()
        allLeases = (leaseRes.leases || []).filter((lease) => {
          const leaseEmail = (lease.renter_email || '').trim().toLowerCase()
          return !!authEmail && leaseEmail === authEmail
        })
      }
    } catch (error: any) {
      if (error?.response?.status === 403 || error?.response?.status === 404) {
        allLeases = []
      } else {
        throw error
      }
    }
    const normalized = allLeases.map((l: Lease) => ({
      ...l,
      status: String((l as any).status || '').toLowerCase(),
    })) as Lease[]
    // Show leases the renter has any active relationship to. 'active' covers
    // leases currently in effect; 'pending' covers signed-but-not-yet-started
    // (typical for new co-renter additions). Closed/cancelled/draft are still
    // hidden because the renter cannot act on those.
    leases.value = normalized.filter((l: Lease) =>
      ['active', 'pending'].includes(l.status),
    )

    // Build renter from first active lease (id = renter profile id, name/email from lease) or minimal fallback from auth user.
    const firstLease = leases.value[0]
    if (firstLease) {
      const nameParts = (firstLease.renter_name || '').trim().split(/\s+/)
      const firstName = nameParts[0] || ''
      const lastName = nameParts.slice(1).join(' ') || ''
      renter.value = {
        id: firstLease.renter_id,
        user_id: authStore.user?.id,
        first_name: firstName,
        last_name: lastName,
        email: firstLease.renter_email || authStore.user?.email || '',
        phone: firstLease.renter_phone || authStore.user?.phone || '',
        status: 'active',
        verification_status: 'pending',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        created_by: authStore.user?.id || '',
        updated_by: authStore.user?.id || '',
        tenant_id: authStore.user?.tenantId || '',
        metadata: {},
      } as Renter
    } else if (authStore.user) {
      renter.value = {
        id: authStore.user.id,
        user_id: authStore.user.id,
        first_name: authStore.user.firstName || '',
        last_name: authStore.user.lastName || '',
        email: authStore.user.email,
        phone: authStore.user.phone || '',
        status: 'active',
        verification_status: 'pending',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        created_by: authStore.user.id,
        updated_by: authStore.user.id,
        tenant_id: authStore.user.tenantId || '',
        metadata: {},
      } as Renter
    }

    // Build property objects from lease data (renters cannot call GET /properties/:id)
    const now = new Date().toISOString()
    properties.value = leases.value.map((lease: Lease): Property => {
      if (lease.property) {
        return {
          id: lease.property.id,
          created_at: now,
          updated_at: now,
          updated_by: '',
          tenant_id: '',
          version: 1,
          title: lease.property.title,
          description: '',
          property_type: PropertyType.APARTMENT,
          property_status: PropertyStatus.RENTED,
          address: lease.property.address
            ? {
                street: lease.property.address.street || '',
                city: lease.property.address.city || '',
                district: '',
                country: lease.property.address.country || '',
              }
            : { street: '', city: '', district: '', country: '' },
          neighborhood: '',
          city: lease.property.address?.city || '',
          region: '',
          country: lease.property.address?.country || '',
          gps: { latitude: 0, longitude: 0 },
          characteristics: {
            total_area: 0,
            living_area: 0,
            land_area: 0,
            bedrooms: 0,
            bathrooms: 0,
            floors: 0,
            parking_spaces: 0,
            condition: 'good',
            furnishing: 'unfurnished',
            features: {
              has_garden: false,
              has_pool: false,
              has_balcony: false,
              has_terrace: false,
              has_elevator: false,
              has_security: false,
              has_air_conditioning: false,
              has_central_heating: false,
              has_fireplace: false,
              has_storage: false,
              pet_friendly: false,
              accessible_design: false,
            },
            utilities: {
              electricity: false,
              water: false,
              gas: false,
              internet: false,
              cable_tv: false,
              waste_collection: false,
            },
          },
          property_code: '',
          property_code_version: 1,
          owner_id: '',
          manager_id: '',
          purchase_price: { amount: 0, currency: 'XOF' },
          current_value: { amount: 0, currency: 'XOF' },
          documents: [],
          images: [],
          legal_info: {},
          created_by: '',
        }
      }
      return {
        id: lease.property_id,
        created_at: now,
        updated_at: now,
        updated_by: '',
        tenant_id: '',
        version: 1,
        title: lease.property_name || lease.property_code || `Property ${lease.property_id.slice(-8)}`,
        description: '',
        property_type: PropertyType.APARTMENT,
        property_status: PropertyStatus.RENTED,
        address: { street: 'Address not available', city: 'City not available', district: '', country: '' },
        neighborhood: '',
        city: 'City not available',
        region: '',
        country: '',
        gps: { latitude: 0, longitude: 0 },
        characteristics: {
          total_area: 0,
          living_area: 0,
          land_area: 0,
          bedrooms: 0,
          bathrooms: 0,
          floors: 0,
          parking_spaces: 0,
          condition: 'good',
          furnishing: 'unfurnished',
          features: {
            has_garden: false,
            has_pool: false,
            has_balcony: false,
            has_terrace: false,
            has_elevator: false,
            has_security: false,
            has_air_conditioning: false,
            has_central_heating: false,
            has_fireplace: false,
            has_storage: false,
            pet_friendly: false,
            accessible_design: false,
          },
          utilities: {
            electricity: false,
            water: false,
            gas: false,
            internet: false,
            cable_tv: false,
            waste_collection: false,
          },
        },
        property_code: '',
        property_code_version: 1,
        owner_id: '',
        manager_id: '',
        purchase_price: { amount: 0, currency: 'XOF' },
        current_value: { amount: 0, currency: 'XOF' },
        documents: [],
        images: [],
        legal_info: {},
        created_by: '',
      }
    })

    if (properties.value.length > 0 && properties.value[0]) {
      property.value = properties.value[0]
    }

    // Load maintenance requests (filter by current user)
    try {
      const requestsResponse = await maintenanceApi.listRequests({
        page: 1,
        page_size: 10,
      })
      maintenanceRequests.value = (requestsResponse.requests || []).filter(
        (req: MaintenanceRequest) => req.requestor_id === authStore.user?.id || req.reported_by === authStore.user?.id,
      )
    } catch (error) {
      console.error('Failed to load maintenance requests:', error)
    }
  } catch (error) {
    console.error('Failed to load renter data:', error)
  } finally {
    isLoading.value = false
  }
}

const handlePayRent = async (leaseId: string) => {
  try {
    // Get the latest unpaid invoice for this lease
    const invoicesResponse = await invoiceApi.getInvoices({
      renter_id: renter.value?.id || authStore.user?.id,
      status: 'sent',
      page: 1,
      page_size: 10,
    })

    // Find invoice for this lease
    const leaseInvoice = invoicesResponse.data.invoices.find(
      (inv: any) => inv.property_id === leases.value.find(l => l.id === leaseId)?.property_id
    )

    if (leaseInvoice) {
      router.push({
        path: `/payment/${leaseInvoice.id}`,
        query: { leaseId }
      })
    } else {
      // If no invoice found, redirect to renter invoices page (dedicated page for renters)
      router.push({ name: 'renter-invoices', query: { leaseId } })
    }
  } catch (error) {
    console.error('Failed to load invoice:', error)
    // Fallback to renter invoices page
    router.push({ name: 'renter-invoices', query: { leaseId } })
  }
}

const createMaintenanceRequest = () => {
  if (properties.value.length > 0 && properties.value[0]?.id) {
    // Use the first property if multiple exist
    router.push({
      path: '/renter/maintenance/requests/create',
      query: { property_id: properties.value[0].id },
    })
  } else {
    router.push('/renter/maintenance/requests/create')
  }
}

const viewMaintenanceRequest = (id: string) => {
  router.push(`/maintenance/requests/${id}`)
}

const formatDate = (dateString?: string) => {
  if (!dateString) return t('common.notAvailable', 'N/A')
  return date(dateString)
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  if (currency === 'XOF') {
    return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  }
  const c = currency || 'USD'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (c === 'XOF' || c === 'XAF') ? `${f} FCFA` : `${f} ${c}`
}

/** Split currency into { amount: '400 000', code: 'FCFA' } for differential sizing */
const splitCurrency = (amount: number, currency: string = 'XOF') => {
  const full = formatCurrency(amount, currency)
  // Try to separate the currency code from the number
  const match = full.match(/^([A-Z\u00A0 ]+)(.+)$/) || full.match(/^(.+?)([A-Z]{3,}.*)$/)
  if (match && match[1] && match[2]) {
    return { code: match[1].trim(), amount: match[2].trim() }
  }
  return { code: currency, amount: full }
}

/** Title case a string: "villa basse" → "Villa Basse" */
const toTitleCase = (s: string) => s.replace(/\b\w/g, c => c.toUpperCase())

/** Currently selected lease index for quick stats */
const selectedLeaseIndex = ref(0)
const selectedLease = computed(() => leases.value[selectedLeaseIndex.value] || leases.value[0])
const showLeaseSwitcher = ref(false)

const getNextDueDate = (lease: Lease) => {
  if (!lease.lease_terms?.payment_day) {
    // If no payment day, use start date + 1 month
    const startDate = new Date(lease.start_date)
    const nextMonth = new Date(startDate.getFullYear(), startDate.getMonth() + 1, startDate.getDate())
    return nextMonth.toLocaleDateString('en-GB', { day: '2-digit', month: '2-digit', year: 'numeric' })
  }

  const now = new Date()
  const paymentDay = lease.lease_terms.payment_day
  const currentDay = now.getDate()

  let nextMonth = now.getMonth()
  let nextYear = now.getFullYear()

  if (currentDay >= paymentDay) {
    nextMonth += 1
    if (nextMonth > 11) {
      nextMonth = 0
      nextYear += 1
    }
  }

  const nextDueDate = new Date(nextYear, nextMonth, paymentDay)
  return nextDueDate.toLocaleDateString('en-GB', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const getOrdinalNumber = (num: number) => {
  const suffixes = ['th', 'st', 'nd', 'rd']
  const v = num % 100
  const suffix = suffixes[(v - 20) % 10] || suffixes[v] || suffixes[0] || 'th'
  return num + suffix
}

const getLeaseStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    'active': t('leases.status.active', 'Active'),
    'pending': t('leases.status.pending', 'Pending'),
    'expired': t('leases.status.expired', 'Expired'),
    'terminated': t('leases.status.terminated', 'Terminated'),
    'draft': t('leases.status.draft', 'Draft'),
    'cancelled': t('leases.status.cancelled', 'Cancelled'),
  }
  return statusMap[status] || status
}

const getLeaseStatusBadge = (status: string) => {
  const badgeMap: Record<string, string> = {
    'active': 'bg-green-100 text-green-800',
    'pending': 'bg-yellow-100 text-yellow-800',
    'expired': 'bg-red-100 text-red-800',
    'terminated': 'bg-zinc-100 text-zinc-800',
    'draft': 'bg-zinc-100 text-zinc-800',
    'cancelled': 'bg-zinc-100 text-zinc-800',
  }
  return badgeMap[status] || 'bg-zinc-100 text-zinc-800'
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    pending: 'bg-zinc-100 text-zinc-500',
    approved: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    rejected: 'bg-destructive/10 text-destructive',
    assigned: 'bg-primary/10 text-primary',
    in_progress: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    completed: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-zinc-100 text-zinc-500',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.pending
}

const daysUntilLeaseEnd = (lease: Lease) => {
  if (!lease.end_date) return null
  const end = new Date(lease.end_date)
  const now = new Date()
  now.setHours(0, 0, 0, 0)
  end.setHours(0, 0, 0, 0)
  return Math.ceil((end.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
}

const expiringLeaseBanner = computed(() => {
  const active = leases.value.filter((l: Lease) => l.status === 'active' && l.end_date)
  for (const lease of active) {
    const days = daysUntilLeaseEnd(lease)
    if (days != null && days >= 0 && days <= 60) {
      return { lease, days, strong: days <= 30 }
    }
  }
  return null
})

const expiringLeaseBannerText = computed(() => {
  const b = expiringLeaseBanner.value
  if (!b) return ''
  return t('renters.dashboard.leaseExpiringBanner', 'Your lease ends in {{days}} days (on {{date}}). Contact the agency about renewal.', {
    days: b.days,
    date: formatDate(b.lease.end_date),
  })
})

const daysUntilNextPayment = computed(() => {
  const lease = leases.value[0]
  if (!lease?.lease_terms?.payment_day) return null
  const now = new Date()
  const payDay = lease.lease_terms.payment_day
  let month = now.getMonth()
  let year = now.getFullYear()
  if (now.getDate() >= payDay) {
    month += 1
    if (month > 11) { month = 0; year += 1 }
  }
  const next = new Date(year, month, payDay)
  return Math.ceil((next.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
})

const heroSubtext = computed(() => {
  const lease = leases.value[0]
  if (!lease) return t('renters.dashboard.noLeaseSubtext', 'No active lease on your account.')
  const days = daysUntilNextPayment.value
  if (days != null && days > 0) {
    return t('renters.dashboard.rentDueIn', 'Your rent for {{property}} is due in {{days}} days.', {
      property: lease.property_name || lease.property_code || 'your property',
      days,
    })
  }
  return t('renters.dashboard.rentDueToday', 'Your rent for {{property}} is due today.', {
    property: lease.property_name || lease.property_code || 'your property',
  })
})

const tenancyDays = computed(() => {
  const lease = leases.value[0]
  if (!lease?.start_date) return 0
  const start = new Date(lease.start_date)
  const now = new Date()
  return Math.max(0, Math.ceil((now.getTime() - start.getTime()) / (1000 * 60 * 60 * 24)))
})

/**
 * Localised "X days left / restants" label. Pulled into a computed because
 * inlining the t(...) call with options blew up the Vue template compiler
 * on certain string-literal sequences.
 */
const daysLeftLabel = computed(() => {
  const lease = selectedLease.value
  if (!lease) return '—'
  const days = daysUntilLeaseEnd(lease)
  if (days == null) return '—'
  return t('renters.dashboard.daysLeft', { days, defaultValue: `${days} left` })
})

onMounted(() => {
  loadRenterData()
})
</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary-500" />
      </div>

      <template v-else>
        <!-- Hero Greeting -->
        <div class="mb-2">
          <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">
            {{ welcomeHeading }}
          </h1>
          <p class="text-sm text-zinc-500 mt-1">{{ heroSubtext }}</p>
        </div>

        <!-- Lease expiry banner -->
        <div
          v-if="expiringLeaseBanner"
          :class="[
            'rounded-2xl border px-5 py-3',
            expiringLeaseBanner.strong
              ? 'bg-amber-50 border-amber-200'
              : 'bg-primary-50 border-primary-200',
          ]"
        >
          <p :class="[expiringLeaseBanner.strong ? 'text-amber-800 font-medium text-sm' : 'text-primary-700 text-sm']">
            {{ expiringLeaseBannerText }}
          </p>
        </div>

        <!-- Main content: Single Hero Lease Card (left) + Quick Stats (right) -->
        <template v-if="leases.length > 0">
          <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
            <!-- Lease Hero Card -->
            <div class="lg:col-span-7 bg-white border border-zinc-100 rounded-3xl shadow-sm overflow-hidden">
              <!-- Header with property switcher -->
              <div class="flex items-center justify-between px-8 pt-7 pb-4">
                <div class="relative min-w-0">
                  <!-- Property name / switcher -->
                  <button
                    v-if="leases.length > 1"
                    type="button"
                    class="flex items-center gap-2 group"
                    @click="showLeaseSwitcher = !showLeaseSwitcher"
                  >
                    <p class="text-base font-semibold text-zinc-900 truncate">{{ toTitleCase(selectedLease?.property_name || selectedLease?.property_code || 'Property') }}</p>
                    <svg class="w-4 h-4 text-zinc-400 group-hover:text-zinc-600 transition-transform" :class="showLeaseSwitcher ? 'rotate-180' : ''" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" /></svg>
                  </button>
                  <p v-else class="text-base font-semibold text-zinc-900 truncate">{{ toTitleCase(selectedLease?.property_name || selectedLease?.property_code || 'Property') }}</p>

                  <p v-if="selectedLease?.property?.address" class="text-xs text-zinc-400 mt-0.5">{{ selectedLease.property.address.street }}, {{ selectedLease.property.address.city }}</p>

                  <!-- Dropdown -->
                  <div
                    v-if="showLeaseSwitcher && leases.length > 1"
                    class="absolute top-full left-0 mt-2 w-72 bg-white border border-zinc-200 rounded-2xl shadow-lg z-20 py-2 overflow-hidden"
                  >
                    <button
                      v-for="(lease, idx) in leases"
                      :key="lease.id"
                      type="button"
                      class="w-full flex items-center justify-between px-4 py-3 text-left text-sm hover:bg-zinc-50 transition-colors"
                      :class="selectedLeaseIndex === idx ? 'bg-primary-50' : ''"
                      @click="selectedLeaseIndex = idx; showLeaseSwitcher = false"
                    >
                      <div class="min-w-0">
                        <p class="font-medium text-zinc-900 truncate">{{ toTitleCase(lease.property_name || lease.property_code || 'Property') }}</p>
                        <p class="text-xs text-zinc-400 tabular-nums">{{ formatCurrency(lease.monthly_rent?.amount || 0, lease.monthly_rent?.currency || 'XOF') }}</p>
                      </div>
                      <span v-if="selectedLeaseIndex === idx" class="w-1.5 h-1.5 rounded-full bg-primary shrink-0 ml-3" />
                    </button>
                  </div>
                </div>

                <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[10px] font-medium uppercase tracking-wider shrink-0" :class="getLeaseStatusBadge(selectedLease?.status || '')">
                  <span class="w-1.5 h-1.5 rounded-full" :class="selectedLease?.status === 'active' ? 'bg-green-500 animate-pulse' : 'bg-zinc-400'" />
                  {{ getLeaseStatusText(selectedLease?.status || '') }}
                </span>
              </div>

              <!-- Pagination dots (multi-lease indicator) -->
              <div v-if="leases.length > 1" class="flex items-center gap-1.5 px-8 pb-3">
                <button
                  v-for="(_, idx) in leases"
                  :key="idx"
                  type="button"
                  class="w-1.5 h-1.5 rounded-full transition-all"
                  :class="selectedLeaseIndex === idx ? 'bg-primary w-4' : 'bg-zinc-300'"
                  @click="selectedLeaseIndex = idx"
                />
              </div>

              <!-- Rent highlight -->
              <div class="mx-8 mb-5 rounded-2xl bg-zinc-50/80 border border-zinc-200/60 px-6 py-5">
                <div class="flex items-end justify-between">
                  <div>
                    <p class="text-xs text-zinc-400 font-medium mb-1.5">{{ t('renters.dashboard.monthlyRent', 'Monthly Rent') }}</p>
                    <p class="tabular-nums">
                      <span class="text-3xl font-semibold text-zinc-900 tracking-tight">{{ splitCurrency(selectedLease?.monthly_rent?.amount || 0, selectedLease?.monthly_rent?.currency || 'XOF').amount }}</span>
                      <span class="text-sm text-zinc-400 font-medium ml-1.5">{{ splitCurrency(selectedLease?.monthly_rent?.amount || 0, selectedLease?.monthly_rent?.currency || 'XOF').code }}</span>
                    </p>
                  </div>
                  <div class="text-right">
                    <p class="text-xs text-zinc-400 font-medium mb-1.5">{{ t('renters.dashboard.nextDueDate', 'Next Due') }}</p>
                    <p class="text-base font-semibold text-zinc-900 tabular-nums">{{ selectedLease ? getNextDueDate(selectedLease) : '—' }}</p>
                  </div>
                </div>
              </div>

              <!-- Details row with dividers -->
              <div class="flex items-center divide-x divide-zinc-100 px-8 pb-5">
                <div class="flex-1 pr-6">
                  <p class="text-xs text-zinc-400 font-medium mb-1">{{ t('renters.dashboard.leaseExpires', 'Lease Expires') }}</p>
                  <p class="text-sm text-zinc-900">{{ formatDate(selectedLease?.end_date) }}</p>
                </div>
                <div class="flex-1 pl-6">
                  <p class="text-xs text-zinc-400 font-medium mb-1">{{ t('renters.dashboard.securityDeposit', 'Security Deposit') }}</p>
                  <p class="text-sm text-zinc-900 tabular-nums">{{ formatCurrency(selectedLease?.security_deposit?.amount || 0, selectedLease?.security_deposit?.currency || 'XOF') }}</p>
                </div>
              </div>

              <!-- Actions -->
              <div class="flex gap-3 px-8 pb-7">
                <button
                  type="button"
                  class="flex-1 py-3 bg-primary text-white rounded-2xl text-sm font-medium hover:bg-primary-700 active:bg-primary-700 transition-colors flex items-center justify-center gap-2"
                  @click="selectedLease && handlePayRent(selectedLease.id)"
                >
                  <Receipt class="w-4 h-4" />
                  {{ t('renters.dashboard.payRent', 'Pay Rent') }}
                </button>
                <button
                  type="button"
                  class="flex-1 py-3 border border-zinc-200 text-zinc-600 rounded-2xl text-sm font-medium hover:bg-zinc-50 transition-colors flex items-center justify-center gap-2"
                  @click="selectedLease && router.push({ path: '/renter/maintenance/requests/create', query: { leaseId: selectedLease.id } })"
                >
                  <Wrench class="w-4 h-4" />
                  {{ t('renters.dashboard.reportIssue', 'Report Issue') }}
                </button>
              </div>
            </div>

            <!-- Quick Stats sidebar -->
            <div class="lg:col-span-5 space-y-4">

              <!-- Next payment countdown -->
              <div class="bg-white border border-zinc-100 rounded-3xl shadow-sm p-6">
                <p class="text-xs text-zinc-400 font-medium mb-1.5">{{ t('renters.dashboard.nextPaymentIn', 'Next payment in') }}</p>
                <p class="tabular-nums">
                  <span class="text-3xl font-semibold text-zinc-900 tracking-tight">{{ daysUntilNextPayment != null ? daysUntilNextPayment : '—' }}</span>
                  <span class="text-base text-zinc-400 font-normal ml-1">{{ t('renters.dashboard.days', 'days') }}</span>
                </p>
              </div>

              <!-- Days as renter -->
              <div class="bg-white border border-zinc-100 rounded-3xl shadow-sm p-6">
                <p class="text-xs text-zinc-400 font-medium mb-1.5">{{ t('renters.dashboard.daysAsRenter', 'Days as renter') }}</p>
                <p class="tabular-nums">
                  <span class="text-3xl font-semibold text-zinc-900 tracking-tight">{{ tenancyDays }}</span>
                  <span class="text-base text-zinc-400 font-normal ml-1">{{ t('renters.dashboard.days', 'days') }}</span>
                </p>
              </div>

              <!-- Lease period progress -->
              <div class="bg-white border border-zinc-100 rounded-3xl shadow-sm p-6">
                <p class="text-xs text-zinc-400 font-medium mb-3">{{ t('renters.dashboard.leasePeriod', 'Lease period') }}</p>
                <div class="flex items-center gap-3">
                  <div class="flex-1">
                    <div class="h-2 bg-zinc-100 rounded-full overflow-hidden">
                      <div
                        class="h-full rounded-full transition-all bg-gradient-to-r from-primary to-primary-400"
                        :style="{ width: `${selectedLease ? Math.min(100, Math.max(2, (tenancyDays / Math.max(1, (daysUntilLeaseEnd(selectedLease) || 0) + tenancyDays)) * 100)) : 0}%` }"
                      />
                    </div>
                  </div>
                  <!-- Single interpolated key — pass the count so {{days}} actually substitutes (was rendering literally as "{{days}} restants" in FR). -->
                  <span class="text-xs font-medium text-zinc-500 tabular-nums shrink-0">{{ daysLeftLabel }}</span>
                </div>
              </div>

              <!-- Quick links -->
              <div class="bg-white border border-zinc-100 rounded-3xl shadow-sm p-6">
                <p class="text-xs text-zinc-400 font-medium mb-3">{{ t('renters.dashboard.quickLinks', 'Quick links') }}</p>
                <div class="space-y-1">
                  <button
                    type="button"
                    class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm text-zinc-700 hover:bg-zinc-50 transition-colors text-left"
                    @click="router.push({ name: 'renter-invoices' })"
                  >
                    <Receipt class="w-4 h-4 text-zinc-400 shrink-0" />
                    {{ t('renters.dashboard.viewInvoices', 'View Invoices') }}
                  </button>
                  <button
                    type="button"
                    class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm text-zinc-700 hover:bg-zinc-50 transition-colors text-left"
                    @click="router.push({ name: 'renter-payment-history' })"
                  >
                    <Clock class="w-4 h-4 text-zinc-400 shrink-0" />
                    {{ t('renters.dashboard.paymentHistory', 'Payment History') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- No lease empty state -->
        <div v-else class="text-center py-16 bg-white border border-zinc-100 rounded-3xl shadow-sm">
          <Home class="w-12 h-12 text-zinc-300 mx-auto mb-4" />
          <h3 class="text-base font-semibold text-zinc-900 mb-1">{{ t('renters.dashboard.noActiveLeases', 'No Active Leases') }}</h3>
          <p class="text-sm text-zinc-500">{{ t('renters.dashboard.noActiveLeasesHint', 'You don\'t have any active lease agreements at the moment.') }}</p>
        </div>

        <!-- Maintenance Requests -->
        <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-8">
          <div class="flex items-center justify-between mb-6">
            <h3 class="text-lg font-semibold text-zinc-900">{{ t('renters.dashboard.maintenanceRequests', 'Maintenance Requests') }}</h3>
            <button
              v-if="properties.length > 0 && maintenanceRequests.length > 0"
              @click="createMaintenanceRequest"
              class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-medium text-primary hover:bg-primary-50 transition-colors"
            >
              <Plus class="w-3.5 h-3.5" />
              {{ t('renters.dashboard.newRequest', 'New Request') }}
            </button>
          </div>
          <div v-if="maintenanceRequests.length === 0" class="text-center py-10 rounded-2xl bg-zinc-50 border border-zinc-100">
            <Home class="w-8 h-8 text-zinc-300 mx-auto mb-3" />
            <p class="text-sm font-medium text-zinc-700 mb-1">{{ t('renters.dashboard.everythingLooksGood', 'Everything looks good!') }}</p>
            <p class="text-xs text-zinc-400 mb-4">{{ t('renters.dashboard.noIssuesDescription', 'If something needs fixing, let us know and we\'ll send help.') }}</p>
            <button
              v-if="properties.length > 0"
              @click="createMaintenanceRequest"
              class="inline-flex items-center gap-2 px-5 py-2.5 rounded-2xl text-sm font-medium text-white transition-colors bg-primary hover:bg-primary-700"
            >
              <Plus class="w-4 h-4" />
              {{ t('renters.dashboard.reportIssue', 'Report Issue') }}
            </button>
          </div>
          <div v-else class="space-y-3">
            <button
              v-for="request in maintenanceRequests"
              :key="request.id"
              type="button"
              class="w-full flex items-center justify-between p-4 bg-zinc-50 rounded-2xl border border-zinc-100 hover:bg-zinc-100/50 transition-colors text-left"
              @click="viewMaintenanceRequest(request.id)"
            >
              <div class="flex items-center gap-3 min-w-0">
                <div
                  class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0"
                  :class="request.priority === 'emergency' ? 'bg-rose-100 text-rose-600' : request.priority === 'high' ? 'bg-amber-100 text-amber-600' : 'bg-primary-100 text-primary'"
                >
                  <Wrench class="w-4 h-4" />
                </div>
                <div class="min-w-0">
                  <p class="text-sm font-medium text-zinc-900 truncate">{{ request.title }}</p>
                  <p class="text-xs text-zinc-400 mt-0.5">{{ formatDate(request.requested_date) }} · {{ t(`maintenance.status.${request.status}`, request.status) }}</p>
                </div>
              </div>
              <span
                :class="[
                  'px-2 py-0.5 rounded-lg text-[10px] font-medium uppercase shrink-0',
                  getStatusBadgeClass(request.status),
                ]"
              >
                {{ t(`maintenance.status.${request.status}`, request.status) }}
              </span>
            </button>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

