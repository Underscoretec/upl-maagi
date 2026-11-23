<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import { maintenanceApi, type CreateMaintenanceRequestInput } from '@/services/maintenanceApi'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { renterApi } from '@/services/renterApi'
import { maintenanceRequestSchema } from '@/utils/validation'
import { ArrowLeft, Wrench, AlertCircle } from 'lucide-vue-next'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/utils/toast'

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const authStore = useAuthStore()

const activeLeases = ref<Lease[]>([])
const loadError = ref<string | null>(null)
const isSubmitting = ref(false)
const isLoading = ref(true)

const isRenter = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = (user.roles || []) as Array<{ name?: string; slug?: string }>
  return roles.some((role) => {
    const slug = role.slug?.toLowerCase() || ''
    const name = role.name?.toLowerCase() || ''
    return slug === 'tenant' || slug === 'renter' || slug.includes('tenant') || slug.includes('renter')
      || name.includes('tenant') || name.includes('renter')
  })
})

const breadcrumbItems = computed(() => [
  { label: t('maintenance.requests.title', 'Maintenance Requests'), path: '/renter-maintenance' },
  { label: t('maintenance.requests.create', 'Create Request') },
])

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

// Resolve signed-in renter profile, then fetch leases scoped to that renter.
async function loadMyLeases() {
  loadError.value = null
  activeLeases.value = []
  if (!authStore.user?.id) {
    loadError.value = t('maintenance.form.noLeasesHelp', 'No active leases found. Please contact your property manager.')
    return
  }
  try {
    let allLeases: Lease[] = []

    // Step 1: Try to resolve renter profile (may 403)
    let signedInRenter: { id: string } | null = null
    try {
      signedInRenter = await renterApi.getRenterByUserId(authStore.user.id)
    } catch (error: any) {
      if (error?.response?.status !== 403) {
        console.warn('Failed to resolve renter profile:', error)
      }
    }

    // Step 2: Fetch leases independently
    try {
      const leaseRes = await leaseApi.listLeases({
        ...(signedInRenter ? { renter_id: signedInRenter.id } : {}),
        page: 1,
        page_size: 100,
      })
      const authEmail = (authStore.user?.email || '').trim().toLowerCase()
      allLeases = (leaseRes.leases || []).filter((lease) => {
        const leaseEmail = (lease.renter_email || '').trim().toLowerCase()
        if (signedInRenter) {
          return lease.renter_id === signedInRenter.id || (!!authEmail && leaseEmail === authEmail)
        }
        return !!authEmail && leaseEmail === authEmail
      })
    } catch (error: any) {
      if (error?.response?.status === 403) {
        allLeases = []
      } else {
        throw error
      }
    }
    activeLeases.value = allLeases
    if (allLeases.length === 1) {
      const first = allLeases[0]
      if (first) setFieldValue('property_id', first.property_id)
    }
    const leaseIdFromQuery = route.query.lease_id as string
    if (leaseIdFromQuery && allLeases.some((l) => l.id === leaseIdFromQuery)) {
      const lease = allLeases.find((l) => l.id === leaseIdFromQuery)
      if (lease) setFieldValue('property_id', lease.property_id)
    }
  } catch (err) {
    console.error('Failed to load my leases:', err)
    loadError.value = t('maintenance.form.noLeasesHelp', 'No active leases found. Please contact your property manager.')
  }
}

const onSubmit = handleSubmit(async (values) => {
  if (!values.property_id) return
  isSubmitting.value = true
  try {
    const payload: CreateMaintenanceRequestInput = {
      property_id: values.property_id,
      requestor_id: authStore.user?.id || '',
      requestor_type: 'tenant',
      title: values.title.trim(),
      description: values.description.trim(),
      category: values.category,
      priority: values.priority,
      ...(values.requested_date && { requested_date: values.requested_date }),
      ...(values.estimated_cost != null && { estimated_cost: values.estimated_cost }),
      ...(values.notes?.trim() && { notes: values.notes.trim() }),
    }
    await maintenanceApi.createRequest(payload)
    toast.success({
      key: 'toasts.maintenance.requestCreated',
      fallback: 'Maintenance request created successfully',
    }, { timeout: 3000 })
    router.push({ name: 'renter-maintenance-list' })
  } catch (error: unknown) {
    console.error('Failed to create maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.createFailed',
      fallback: error instanceof Error ? error.message : 'Failed to create maintenance request',
    }, { timeout: 5000 })
  } finally {
    isSubmitting.value = false
  }
})

function handleCancel() {
  router.push({ name: 'renter-maintenance-list' })
}

onMounted(async () => {
  if (!isRenter.value) {
    router.replace({ name: 'renter-maintenance-list' })
    return
  }
  isLoading.value = true
  await loadMyLeases()
  isLoading.value = false
})
</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <div v-if="!isRenter" class="flex items-center justify-center min-h-[40vh]">
        <p class="text-zinc-500">{{ t('common.labels.loading', 'Loading...') }}</p>
      </div>

      <template v-else>
        <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
          <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary-500" />
        </div>

        <template v-else>
          <!-- Page header: normal design -->
          <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
              <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">{{ t('maintenance.requests.create', 'Create Maintenance Request') }}</h1>
              <p class="text-sm text-zinc-500 mt-1">{{ t('maintenance.form.createDescription', 'Submit a new maintenance request for your property.') }}</p>
            </div>
            <button
              type="button"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-2xl border border-zinc-200 bg-white text-sm font-medium text-zinc-700 hover:bg-zinc-50 transition-colors"
              @click="handleCancel"
            >
              <ArrowLeft class="w-4 h-4" />
              {{ t('common.buttons.back', 'Back') }}
            </button>
          </div>

          <div class="max-w-2xl mx-auto">

          <form v-if="activeLeases.length > 0" @submit="onSubmit" class="bg-card border border-slate-100 rounded-3xl p-8 space-y-6">
            <!-- Lease (property) for this renter -->
            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.propertyOrLease', 'Your property / lease') }}
                <span class="text-red-500">*</span>
              </label>
              <select
                v-model="propertyId"
                class="w-full px-4 py-2.5 border rounded-2xl focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="propertyIdError ? 'border-red-500 focus:ring-red-500' : 'border-slate-200 focus:ring-primary/20 focus:border-primary'"
              >
                <option value="">{{ t('maintenance.form.selectLease', 'Select your lease') }}</option>
                <option
                  v-for="lease in activeLeases"
                  :key="lease.id"
                  :value="lease.property_id"
                >
                  {{ lease.property_name || lease.property_code || lease.property?.title || t('maintenance.form.leaseId', 'Lease') }}{{ lease.unit_number ? ` – ${lease.unit_number}` : '' }}
                </option>
              </select>
              <p v-if="propertyIdError" class="text-sm text-red-500 mt-1">{{ propertyIdError }}</p>
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.title', 'Title') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                v-model="title"
                type="text"
                :placeholder="t('maintenance.form.titlePlaceholder', 'Enter a brief title for the maintenance request')"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="titleError ? 'border-red-500 focus:ring-red-500' : 'border-slate-200 focus:ring-primary/20 focus:border-primary'"
              />
              <p v-if="titleError" class="text-sm text-red-500 mt-1">{{ titleError }}</p>
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.description', 'Description') }}
                <span class="text-red-500">*</span>
              </label>
              <textarea
                v-model="description"
                rows="6"
                :placeholder="t('maintenance.form.descriptionPlaceholder', 'Describe the maintenance issue in detail...')"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors resize-y"
                :class="descriptionError ? 'border-red-500 focus:ring-red-500' : 'border-slate-200 focus:ring-primary/20 focus:border-primary'"
              />
              <p v-if="descriptionError" class="text-sm text-red-500 mt-1">{{ descriptionError }}</p>
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.category', 'Category') }}
                <span class="text-red-500">*</span>
              </label>
              <select
                v-model="category"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="categoryError ? 'border-red-500 focus:ring-red-500' : 'border-slate-200 focus:ring-primary/20 focus:border-primary'"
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
              <p v-if="categoryError" class="text-sm text-red-500 mt-1">{{ categoryError }}</p>
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.priority', 'Priority') }}
                <span class="text-red-500">*</span>
              </label>
              <select
                v-model="priority"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="priorityError ? 'border-red-500 focus:ring-red-500' : 'border-slate-200 focus:ring-primary/20 focus:border-primary'"
              >
                <option value="low">{{ t('maintenance.priority.low', 'Low') }}</option>
                <option value="medium">{{ t('maintenance.priority.medium', 'Medium') }}</option>
                <option value="high">{{ t('maintenance.priority.high', 'High') }}</option>
                <option value="emergency">{{ t('maintenance.priority.emergency', 'Emergency') }}</option>
              </select>
              <p v-if="priorityError" class="text-sm text-red-500 mt-1">{{ priorityError }}</p>
              <p v-else class="text-xs text-muted-foreground mt-1">
                <AlertCircle class="w-3 h-3 inline mr-1" />
                {{ t('maintenance.form.priorityHelp', 'Emergency: Use for urgent issues like water leaks, no power, etc.') }}
              </p>
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.requestedDate', 'Requested Date') }}
                {{ t('common.optional', '(Optional)') }}
              </label>
              <DatePicker
                v-model="requestedDateComputed"
                :disable-past="true"
                :placeholder="t('maintenance.form.selectRequestedDate', 'Select requested date')"
              />
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.estimatedCost', 'Estimated Cost') }}
                {{ t('common.optional', '(Optional)') }}
              </label>
              <input
                v-model.number="estimatedCost"
                type="number"
                step="0.01"
                min="0"
                :placeholder="t('maintenance.form.estimatedCostPlaceholder', 'Enter estimated cost if known')"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="estimatedCostError ? 'border-red-500 focus:ring-red-500' : 'border-slate-200 focus:ring-primary/20 focus:border-primary'"
              />
              <p v-if="estimatedCostError" class="text-sm text-red-500 mt-1">{{ estimatedCostError }}</p>
            </div>

            <div>
              <label class="block text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">
                {{ t('maintenance.form.notes', 'Additional Notes') }}
                {{ t('common.optional', '(Optional)') }}
              </label>
              <textarea
                v-model="notes"
                rows="3"
                :placeholder="t('maintenance.form.notesPlaceholder', 'Any additional information or special instructions...')"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary text-foreground bg-background transition-colors resize-y"
              />
            </div>

            <div class="flex justify-end gap-3 pt-6 border-t border-slate-100">
              <button
                type="button"
                @click="handleCancel"
                class="px-5 py-2.5 rounded-2xl border border-slate-200 hover:bg-slate-50 transition-colors text-sm font-bold text-slate-700"
              >
                {{ t('common.buttons.cancel', 'Cancel') }}
              </button>
              <button
                type="submit"
                :disabled="isSubmitting"
                class="px-6 py-2.5 rounded-2xl text-sm font-bold text-white disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                style="background-color: var(--color-primary);"
              >
                <span v-if="isSubmitting">{{ t('maintenance.requests.creating', 'Creating...') }}</span>
                <span v-else>{{ t('maintenance.requests.create', 'Create Request') }}</span>
              </button>
            </div>
          </form>

          <div v-else class="border border-amber-200 rounded-3xl p-8 bg-amber-50 dark:bg-amber-950/30 dark:border-amber-800">
            <p class="text-amber-800 dark:text-amber-200 font-bold">
              {{ t('maintenance.form.noLeases', 'No active leases found') }}
            </p>
            <p class="mt-2 text-sm text-amber-700 dark:text-amber-300">
              {{ loadError || t('maintenance.form.noLeasesHelp', 'No active leases found. Please contact your property manager.') }}
            </p>
            <button
              type="button"
              @click="handleCancel"
              class="mt-6 inline-flex items-center gap-2 px-5 py-2.5 rounded-2xl border border-slate-200 text-sm font-bold text-slate-700 hover:bg-slate-50"
            >
              <ArrowLeft class="w-4 h-4" />
              {{ t('common.buttons.back', 'Back') }}
            </button>
          </div>
          </div>
        </template>
      </template>
    </div>
  </div>
</template>
