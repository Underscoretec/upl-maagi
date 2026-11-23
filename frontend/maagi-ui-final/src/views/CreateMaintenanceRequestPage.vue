<script setup lang="ts">
/**
 * Agency-side create-maintenance-request flow.
 *
 * Per the maagi-ui POC (features/maintenance/views/CreateMaintenanceRequestView.vue)
 * the agency does NOT start by picking a property. Instead they:
 *   1. Search for a renter
 *   2. Pick one of that renter's active leases
 *   3. property_id (and unit_id if present) are derived from the selected lease
 *
 * This mirrors real ops: the agent is reacting to a tenant call, they know
 * the tenant but not always which unit. Letting them search by renter and
 * then auto-fill property eliminates a class of mis-filed tickets.
 *
 * Renters submit their own requests through RenterCreateMaintenanceRequestPage
 * — that flow is untouched.
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import { maintenanceApi, type CreateMaintenanceRequestInput } from '@/services/maintenanceApi'
import { renterApi } from '@/services/renterApi'
import { leaseApi } from '@/services/leaseApi'
import type { Renter } from '@/types/renter'
import type { Lease } from '@/services/leaseApi'
import { maintenanceRequestSchema } from '@/utils/validation'
import { Search, CheckCircle2, X } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/utils/toast'

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const authStore = useAuthStore()
const { record403Permission } = useRolePermissions()

// --- Renter search state ---
const renterSearchQuery = ref('')
const renterSearchResults = ref<Renter[]>([])
const isSearchingRenters = ref(false)
const selectedRenter = ref<Renter | null>(null)
const showRenterDropdown = ref(false)

// --- Lease state (populated after renter selection) ---
const renterLeases = ref<Lease[]>([])
const isLoadingLeases = ref(false)
const selectedLease = ref<Lease | null>(null)
const leaseLoadError = ref<string | null>(null)

const isSubmitting = ref(false)

const breadcrumbItems = computed(() => [
  { label: t('maintenance.requests.title', 'Maintenance Requests'), path: '/maintenance/requests' },
  { label: t('maintenance.requests.create', 'Create Request') },
])

// Form validation — identical schema to before. property_id is still the
// authoritative field; it gets written by `selectLease()` rather than by a
// user-facing dropdown.
const { handleSubmit, setFieldValue } = useForm<CreateMaintenanceRequestInput>({
  validationSchema: toTypedSchema(maintenanceRequestSchema),
  initialValues: {
    property_id: '',
    title: '',
    description: '',
    priority: 'medium',
    requested_date: new Date().toISOString().split('T')[0],
    estimated_cost: undefined,
    notes: '',
  },
})

const { value: propertyId, errorMessage: propertyIdError } = useField<string>('property_id')
const { value: title, errorMessage: titleError } = useField<string>('title')
const { value: description, errorMessage: descriptionError } = useField<string>('description')
const { value: category, errorMessage: categoryError } = useField<'plumbing' | 'electrical' | 'hvac' | 'carpentry' | 'painting' | 'flooring' | 'roofing' | 'landscaping' | 'appliance' | 'security' | 'cleaning' | 'general' | 'emergency'>('category')
const { value: priority, errorMessage: priorityError } = useField<'low' | 'medium' | 'high' | 'emergency'>('priority')
const { value: requestedDate } = useField<string | undefined>('requested_date')
const { value: estimatedCost, errorMessage: estimatedCostError } = useField<number | undefined>('estimated_cost')
const { value: notes } = useField<string | undefined>('notes')

const requestedDateComputed = computed({
  get(): string {
    return requestedDate.value || ''
  },
  set(value: string) {
    requestedDate.value = value
  },
})

// --- Renter search (debounced) ---
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
watch(renterSearchQuery, (q) => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  const query = (q || '').trim()
  // If user clears input or typed less than 2 chars, collapse dropdown.
  if (query.length < 2) {
    renterSearchResults.value = []
    showRenterDropdown.value = false
    return
  }
  searchDebounceTimer = setTimeout(async () => {
    isSearchingRenters.value = true
    try {
      const resp = await renterApi.getRenters({ search: query, page: 1, page_size: 20 })
      renterSearchResults.value = resp.data?.renters ?? []
      showRenterDropdown.value = true
    } catch (err) {
      console.error('Renter search failed:', err)
      renterSearchResults.value = []
    } finally {
      isSearchingRenters.value = false
    }
  }, 300)
})

const renterDisplayName = (r: Renter): string => {
  const name = `${r.first_name ?? ''} ${r.last_name ?? ''}`.trim()
  return name || r.email || r.id
}

async function selectRenter(renter: Renter) {
  selectedRenter.value = renter
  renterSearchQuery.value = renterDisplayName(renter)
  showRenterDropdown.value = false
  renterSearchResults.value = []

  // Load leases for this renter. Auto-select if exactly one.
  isLoadingLeases.value = true
  leaseLoadError.value = null
  selectedLease.value = null
  setFieldValue('property_id', '')
  try {
    const leases = await leaseApi.getLeasesByRenter(renter.id)
    // Prefer active leases; surface all if no active ones exist so the
    // agent is never silently blocked by a stale status filter.
    const activeLeases = leases.filter((l) => l.status === 'active')
    renterLeases.value = activeLeases.length > 0 ? activeLeases : leases
    if (renterLeases.value.length === 1 && renterLeases.value[0]) {
      selectLease(renterLeases.value[0])
    }
  } catch (err) {
    console.error('Failed to load leases for renter:', err)
    leaseLoadError.value = t('maintenance.form.leaseLoadFailed', 'Could not load leases for this renter.')
    renterLeases.value = []
  } finally {
    isLoadingLeases.value = false
  }
}

function clearRenter() {
  selectedRenter.value = null
  renterSearchQuery.value = ''
  renterLeases.value = []
  selectedLease.value = null
  setFieldValue('property_id', '')
}

function selectLease(lease: Lease) {
  selectedLease.value = lease
  // property_id on the lease is optional in the type but always populated
  // for active leases by the backend; fall back to empty string and let
  // validation catch the rare bad row.
  setFieldValue('property_id', lease.property_id || '')
}

const selectedLeaseSummary = computed(() => {
  const l = selectedLease.value
  if (!l) return null
  const parts: string[] = []
  if (l.property?.title) parts.push(l.property.title)
  if (l.lease_number) parts.push(l.lease_number)
  return parts.join(' • ') || l.id.slice(-8)
})

const onSubmit = handleSubmit(async (values) => {
  if (!selectedRenter.value) {
    toast.error({ key: 'maintenance.form.renterRequired', fallback: 'Select a renter first.' })
    return
  }
  if (!selectedLease.value) {
    toast.error({ key: 'maintenance.form.leaseRequired', fallback: 'Select a lease for this renter.' })
    return
  }

  isSubmitting.value = true
  try {
    const user = authStore.user
    // Agency/manager-initiated request → property_manager requestor type.
    // (Renters hit a separate route, so we no longer need the owner branch.)
    let requestorType: CreateMaintenanceRequestInput['requestor_type'] = 'property_manager'
    if (user?.roles?.some((role: { name?: string; slug?: string }) => {
      const slug = role.slug?.toLowerCase() || ''
      const name = role.name?.toLowerCase() || ''
      if (slug.includes('agency')) return false
      return slug === 'property_owner' || (name.includes('owner') && !name.includes('agency'))
    })) {
      requestorType = 'owner'
    }

    const payload: CreateMaintenanceRequestInput = {
      property_id: values.property_id,
      requestor_id: user?.id || '',
      requestor_type: requestorType,
      title: values.title.trim(),
      description: values.description.trim(),
      category: values.category,
      priority: values.priority,
      ...(values.requested_date && { requested_date: values.requested_date }),
      ...(values.estimated_cost && { estimated_cost: values.estimated_cost }),
      ...(values.notes?.trim() && { notes: values.notes.trim() }),
    }

    await maintenanceApi.createRequest(payload)

    toast.success({
      key: 'toasts.maintenance.requestCreated',
      fallback: 'Maintenance request created successfully',
    }, { timeout: 3000 })

    router.push('/maintenance/requests')
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('maintenance:write')
    console.error('Failed to create maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.createFailed',
      fallback: error instanceof Error ? error.message : 'Failed to create maintenance request',
    }, { timeout: 5000 })
  } finally {
    isSubmitting.value = false
  }
})

const handleCancel = () => {
  router.push('/maintenance/requests')
}

// Deep-link support: if a renter_id arrives in the query string (e.g.
// "create request" CTA from a renter detail page), pre-load that renter.
onMounted(async () => {
  const preselectRenterId = route.query.renter_id as string | undefined
  if (preselectRenterId) {
    try {
      const renter = await renterApi.getRenterById(preselectRenterId)
      if (renter) await selectRenter(renter)
    } catch (err) {
      console.warn('Pre-select renter failed:', err)
    }
  }
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <div class="max-w-3xl mx-auto">
      <PageHeader
        :title="t('maintenance.requests.create', 'Create Maintenance Request')"
        :description="t('maintenance.form.subtitleRenter', 'Search for the renter, pick their lease, then file the request.')"
        :breadcrumbs="breadcrumbItems"
      />

      <form @submit="onSubmit">
        <!-- Section: Renter & Lease -->
        <div class="bg-card rounded-2xl border border-border p-6 mb-6">
          <h2 class="text-sm font-semibold text-foreground uppercase tracking-wide mb-5">
            {{ t('maintenance.form.sectionRenter', 'Renter & lease') }}
          </h2>

          <!-- Renter search -->
          <div class="mb-5">
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('maintenance.form.renter', 'Renter') }} <span class="text-red-500">*</span>
            </label>

            <!-- Selected renter chip -->
            <div
              v-if="selectedRenter"
              class="flex items-center justify-between gap-3 px-3 py-2.5 border border-border rounded-lg bg-muted/40"
            >
              <div class="flex items-center gap-2 min-w-0">
                <CheckCircle2 class="h-4 w-4 text-primary shrink-0" />
                <div class="min-w-0">
                  <p class="text-sm font-medium text-foreground truncate">{{ renterDisplayName(selectedRenter) }}</p>
                  <p v-if="selectedRenter.email" class="text-xs text-muted-foreground truncate">{{ selectedRenter.email }}</p>
                </div>
              </div>
              <button
                type="button"
                class="text-xs text-muted-foreground hover:text-foreground flex items-center gap-1"
                @click="clearRenter"
              >
                <X class="h-3.5 w-3.5" />
                {{ t('common.change', 'Change') }}
              </button>
            </div>

            <!-- Search input + results -->
            <div v-else class="relative">
              <div class="relative">
                <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none" />
                <input
                  v-model="renterSearchQuery"
                  type="text"
                  :placeholder="t('maintenance.form.renterSearchPlaceholder', 'Search by name, email, or phone…')"
                  class="w-full pl-9 pr-3 py-2.5 border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
                  @focus="renterSearchResults.length > 0 && (showRenterDropdown = true)"
                />
              </div>
              <!-- Dropdown -->
              <div
                v-if="showRenterDropdown && (renterSearchResults.length > 0 || isSearchingRenters)"
                class="absolute z-20 mt-1 w-full bg-card border border-border rounded-lg shadow-lg max-h-64 overflow-y-auto"
              >
                <div v-if="isSearchingRenters" class="px-3 py-2.5 text-sm text-muted-foreground">
                  {{ t('common.searching', 'Searching…') }}
                </div>
                <button
                  v-for="renter in renterSearchResults"
                  :key="renter.id"
                  type="button"
                  class="w-full text-left px-3 py-2.5 hover:bg-accent transition-colors border-b border-border last:border-b-0"
                  @click="selectRenter(renter)"
                >
                  <p class="text-sm font-medium text-foreground">{{ renterDisplayName(renter) }}</p>
                  <p v-if="renter.email" class="text-xs text-muted-foreground">{{ renter.email }}</p>
                </button>
              </div>
              <p
                v-if="renterSearchQuery.length >= 2 && !isSearchingRenters && renterSearchResults.length === 0 && !selectedRenter"
                class="text-xs text-muted-foreground mt-1"
              >
                {{ t('maintenance.form.renterNoMatch', 'No renters matched that search.') }}
              </p>
            </div>
          </div>

          <!-- Lease picker — only once a renter is selected -->
          <div v-if="selectedRenter">
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('maintenance.form.lease', 'Lease') }} <span class="text-red-500">*</span>
            </label>

            <div v-if="isLoadingLeases" class="text-sm text-muted-foreground py-2">
              {{ t('maintenance.form.leaseLoading', 'Loading leases…') }}
            </div>
            <div v-else-if="leaseLoadError" class="text-sm text-red-500 py-2">{{ leaseLoadError }}</div>
            <div v-else-if="renterLeases.length === 0" class="text-sm text-muted-foreground py-2">
              {{ t('maintenance.form.leaseNone', 'This renter has no leases on file.') }}
            </div>
            <div v-else class="space-y-2">
              <button
                v-for="lease in renterLeases"
                :key="lease.id"
                type="button"
                class="w-full text-left px-3 py-2.5 border rounded-lg transition-colors"
                :class="selectedLease?.id === lease.id
                  ? 'border-primary bg-primary/5'
                  : 'border-border hover:bg-accent'"
                @click="selectLease(lease)"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-foreground truncate">
                      {{ lease.property?.title || lease.lease_number || lease.id.slice(-8) }}
                    </p>
                    <p class="text-xs text-muted-foreground">
                      {{ t('maintenance.form.leaseNumber', 'Lease #') }}{{ lease.lease_number || lease.id.slice(-8) }}
                      <span v-if="lease.status" class="ml-2 capitalize">· {{ lease.status }}</span>
                    </p>
                  </div>
                  <CheckCircle2
                    v-if="selectedLease?.id === lease.id"
                    class="h-4 w-4 text-primary shrink-0 mt-0.5"
                  />
                </div>
              </button>
            </div>

            <!-- Hidden field so validation picks up property_id -->
            <input type="hidden" :value="propertyId" />
            <p v-if="propertyIdError && !selectedLease" class="text-xs text-red-500 mt-1">
              {{ t('maintenance.form.leaseRequired', 'Select a lease for this renter.') }}
            </p>

            <!-- Derived property summary (read-only confirmation) -->
            <div v-if="selectedLeaseSummary" class="mt-3 px-3 py-2 rounded-md bg-muted/40 text-xs text-muted-foreground">
              {{ t('maintenance.form.propertyDerived', 'Property') }}: {{ selectedLeaseSummary }}
            </div>
          </div>
        </div>

        <!-- Section: Issue Details -->
        <div class="bg-card rounded-2xl border border-border p-6 mb-6">
          <h2 class="text-sm font-semibold text-foreground uppercase tracking-wide mb-5">{{ t('maintenance.form.sectionIssue', 'Issue details') }}</h2>
          <div class="space-y-5">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ t('maintenance.form.title', 'Title') }} <span class="text-red-500">*</span>
              </label>
              <input
                v-model="title"
                type="text"
                :placeholder="t('maintenance.form.titlePlaceholder', 'Brief title for the issue')"
                class="w-full px-3 py-2.5 border rounded-lg text-sm focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="titleError ? 'border-red-400 focus:ring-red-400' : 'border-border focus:ring-primary'"
              />
              <p v-if="titleError" class="text-xs text-red-500 mt-1">{{ titleError }}</p>
            </div>

            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ t('maintenance.form.description', 'Description') }} <span class="text-red-500">*</span>
              </label>
              <textarea
                v-model="description"
                rows="4"
                :placeholder="t('maintenance.form.descriptionPlaceholder', 'Describe the maintenance issue in detail...')"
                class="w-full px-3 py-2.5 border rounded-lg text-sm focus:outline-none focus:ring-2 text-foreground bg-background transition-colors resize-y"
                :class="descriptionError ? 'border-red-400 focus:ring-red-400' : 'border-border focus:ring-primary'"
              ></textarea>
              <p v-if="descriptionError" class="text-xs text-red-500 mt-1">{{ descriptionError }}</p>
            </div>
          </div>
        </div>

        <!-- Section: Classification -->
        <div class="bg-card rounded-2xl border border-border p-6 mb-6">
          <h2 class="text-sm font-semibold text-foreground uppercase tracking-wide mb-5">{{ t('maintenance.form.sectionClassification', 'Classification') }}</h2>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ t('maintenance.form.category', 'Category') }} <span class="text-red-500">*</span>
              </label>
              <select
                v-model="category"
                class="w-full px-3 py-2.5 border rounded-lg text-sm focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="categoryError ? 'border-red-400 focus:ring-red-400' : 'border-border focus:ring-primary'"
              >
                <option value="plumbing">{{ t('maintenance.category.plumbing', 'Plumbing') }}</option>
                <option value="electrical">{{ t('maintenance.category.electrical', 'Electrical') }}</option>
                <option value="hvac">{{ t('maintenance.category.hvac', 'HVAC') }}</option>
                <option value="carpentry">{{ t('maintenance.category.carpentry', 'Carpentry') }}</option>
                <option value="painting">{{ t('maintenance.category.painting', 'Painting') }}</option>
                <option value="flooring">{{ t('maintenance.category.flooring', 'Flooring') }}</option>
                <option value="roofing">{{ t('maintenance.category.roofing', 'Roofing') }}</option>
                <option value="landscaping">{{ t('maintenance.category.landscaping', 'Landscaping') }}</option>
                <option value="appliance">{{ t('maintenance.category.appliance', 'Appliance') }}</option>
                <option value="security">{{ t('maintenance.category.security', 'Security') }}</option>
                <option value="cleaning">{{ t('maintenance.category.cleaning', 'Cleaning') }}</option>
                <option value="general">{{ t('maintenance.category.general', 'General') }}</option>
                <option value="emergency">{{ t('maintenance.category.emergency', 'Emergency') }}</option>
              </select>
              <p v-if="categoryError" class="text-xs text-red-500 mt-1">{{ categoryError }}</p>
            </div>

            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ t('maintenance.form.priority', 'Priority') }} <span class="text-red-500">*</span>
              </label>
              <select
                v-model="priority"
                class="w-full px-3 py-2.5 border rounded-lg text-sm focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="priorityError ? 'border-red-400 focus:ring-red-400' : 'border-border focus:ring-primary'"
              >
                <option value="low">{{ t('maintenance.priority.low', 'Low') }}</option>
                <option value="medium">{{ t('maintenance.priority.medium', 'Medium') }}</option>
                <option value="high">{{ t('maintenance.priority.high', 'High') }}</option>
                <option value="emergency">{{ t('maintenance.priority.emergency', 'Emergency') }}</option>
              </select>
              <p v-if="priorityError" class="text-xs text-red-500 mt-1">{{ priorityError }}</p>
              <p v-else class="text-[11px] text-muted-foreground mt-1">
                {{ t('maintenance.form.priorityHelp', 'Emergency: Use for urgent issues like water leaks, no power, etc.') }}
              </p>
            </div>
          </div>
        </div>

        <!-- Section: Additional Info -->
        <div class="bg-card rounded-2xl border border-border p-6 mb-6">
          <h2 class="text-sm font-semibold text-foreground uppercase tracking-wide mb-5">{{ t('maintenance.form.sectionAdditional', 'Additional information') }}</h2>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ t('maintenance.form.requestedDate', 'Preferred date') }}
                <span class="text-muted-foreground font-normal text-xs ml-1">{{ t('common.optional', '(Optional)') }}</span>
              </label>
              <DatePicker
                v-model="requestedDateComputed"
                :disable-past="true"
                :placeholder="t('maintenance.form.selectRequestedDate', 'Select date')"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ t('maintenance.form.estimatedCost', 'Estimated cost') }}
                <span class="text-muted-foreground font-normal text-xs ml-1">{{ t('common.optional', '(Optional)') }}</span>
              </label>
              <input
                v-model.number="estimatedCost"
                type="number"
                step="0.01"
                min="0"
                :placeholder="t('maintenance.form.estimatedCostPlaceholder', '0.00')"
                class="w-full px-3 py-2.5 border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              />
              <p v-if="estimatedCostError" class="text-xs text-red-500 mt-1">{{ estimatedCostError }}</p>
            </div>
          </div>

          <div class="mt-5">
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('maintenance.form.notes', 'Notes') }}
              <span class="text-muted-foreground font-normal text-xs ml-1">{{ t('common.optional', '(Optional)') }}</span>
            </label>
            <textarea
              v-model="notes"
              rows="3"
              :placeholder="t('maintenance.form.notesPlaceholder', 'Any additional information or special instructions...')"
              class="w-full px-3 py-2.5 border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors resize-y"
            ></textarea>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex justify-end gap-3">
          <button
            type="button"
            @click="handleCancel"
            class="px-5 py-2.5 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="submit"
            :disabled="isSubmitting || !selectedRenter || !selectedLease"
            class="px-5 py-2.5 rounded-lg bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isSubmitting ? t('maintenance.requests.creating', 'Creating...') : t('maintenance.requests.create', 'Create Request') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
