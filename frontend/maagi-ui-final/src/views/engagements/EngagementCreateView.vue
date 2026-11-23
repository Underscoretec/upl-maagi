<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useEngagementStore } from '@/stores/engagementStore'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import type { EngagementType } from '@/types/engagement'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import DatePicker from '@/components/ui/DatePicker.vue'

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const store = useEngagementStore()
const { can: _can } = useRolePermissions()
void _can
// Engagement create access intentionally open at the UI layer; backend
// authorizes the POST /engagements call. See EngagementDetailView for context.
const canManageEngagements = computed(() => true)

const properties = ref<Property[]>([])
const propertyId = ref('')
const engagementType = ref<EngagementType>('rental')
const startDate = ref('')
const endDate = ref('')
const commissionRate = ref('')
const notes = ref('')
const isSubmitting = ref(false)
const isLoading = ref(false)
const formError = ref('')

const preselectedPropertyId = computed(() => (route.query.propertyId as string) || '')

onMounted(async () => {
  if (!canManageEngagements.value) {
    router.replace({ name: 'engagements' })
    return
  }
  isLoading.value = true
  try {
    const res = await propertyApi.getProperties({ page: 1, page_size: 100 })
    properties.value = res.data?.properties ?? []
  } catch {
    properties.value = []
  } finally {
    isLoading.value = false
  }
  if (preselectedPropertyId.value) {
    propertyId.value = preselectedPropertyId.value
  }
})

const breadcrumbs = computed(() => [
  { label: t('engagements.title', 'Engagements'), path: '/engagements' },
  { label: t('engagements.createEngagement', 'New engagement'), path: '' },
])

const typeOptions: { value: EngagementType; label: string }[] = [
  { value: 'rental', label: t('engagements.types.rental', 'Rental') },
  { value: 'sales', label: t('engagements.types.sales', 'Sales') },
  { value: 'tax', label: t('engagements.types.tax', 'Tax') },
]

/** Backend expects RFC3339; DatePicker v-model is YYYY-MM-DD. */
function toRFC3339(dateOnly: string): string {
  if (!dateOnly) return ''
  return `${dateOnly}T00:00:00Z`
}

function clearError() {
  formError.value = ''
}

async function submit() {
  if (!propertyId.value) return
  clearError()
  isSubmitting.value = true
  try {
    const payload = {
      property_id: propertyId.value,
      engagement_type: engagementType.value,
      start_date: startDate.value ? toRFC3339(startDate.value) : undefined,
      end_date: endDate.value ? toRFC3339(endDate.value) : undefined,
      commission_rate: commissionRate.value ? parseFloat(commissionRate.value) : undefined,
      notes: notes.value || undefined,
    }
    const created = await store.createEngagement(payload)
    router.push({ name: 'engagements-detail', params: { id: created.id } })
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string; details?: string } }; message?: string }
    const msg = err.response?.data?.message ?? err.response?.data?.details ?? (e instanceof Error ? e.message : String(e))
    formError.value = msg || t('engagements.errors.createFailed', 'Failed to create engagement.')
  } finally {
    isSubmitting.value = false
  }
}

function handleCancel() {
  router.push({ name: 'engagements' })
}
</script>

<template>
  <div class="max-w-7xl mx-auto pb-28">
    <div class="max-w-3xl mx-auto space-y-6">
      <PageHeader
        :title="t('engagements.createEngagement', 'New Engagement')"
        :description="t('engagements.subtitle', 'Create a new property mandate')"
        :breadcrumbs="breadcrumbs"
      />

      <!-- Error alert -->
      <div
        v-if="formError"
        class="flex items-start gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700"
        role="alert"
      >
        <span class="shrink-0 mt-0.5">⚠</span>
        <span>{{ formError }}</span>
      </div>

      <!-- Form card -->
      <form
        id="engagement-create-form"
        class="rounded-2xl border border-zinc-200 bg-white p-6 sm:p-8 shadow-sm space-y-6"
        @submit.prevent="submit"
      >
        <!-- Section: Property -->
        <div>
          <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-3">
            {{ t('engagements.selectProperty', 'Property') }}
          </p>
          <SearchableSelect
            v-model="propertyId"
            :options="
              properties.map((p) => ({
                value: p.id,
                label: `${p.title || ''}${p.property_code ? ` · ${p.property_code}` : ''}${p.address?.city || p.city ? ` · ${p.address?.city || p.city}` : ''}`.trim() || p.id,
              }))
            "
            :placeholder="t('engagements.selectPropertyPlaceholder', 'Select a property')"
            @update:model-value="clearError"
          />
        </div>

        <hr class="border-zinc-200" />

        <!-- Section: Engagement details -->
        <div>
          <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-4">
            {{ t('engagements.details', 'Engagement Details') }}
          </p>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
            <div>
              <label class="block text-xs font-semibold text-zinc-900 mb-1.5">
                {{ t('engagements.type', 'Type') }} <RequiredField :required="true" />
              </label>
              <select
                v-model="engagementType"
                required
                class="w-full rounded-xl border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20 transition-colors"
                @change="clearError"
              >
                <option v-for="opt in typeOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-semibold text-zinc-900 mb-1.5">
                {{ t('engagements.commissionRate', 'Commission Rate (%)') }}
              </label>
              <input
                v-model="commissionRate"
                type="number"
                step="0.01"
                min="0"
                :placeholder="t('engagements.commissionPlaceholder', 'e.g. 5.00')"
                class="w-full rounded-xl border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-500 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20 transition-colors"
              />
            </div>
          </div>
        </div>

        <hr class="border-zinc-200" />

        <!-- Section: Duration -->
        <div>
          <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-4">
            {{ t('engagements.duration', 'Duration') }}
          </p>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
            <div>
              <label class="block text-xs font-semibold text-zinc-900 mb-1.5">
                {{ t('engagements.startDate', 'Start Date') }}
              </label>
              <DatePicker
                v-model="startDate"
                class="w-full"
                :placeholder="t('engagements.startDate', 'Start Date')"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-zinc-900 mb-1.5">
                {{ t('engagements.endDate', 'End Date') }}
              </label>
              <DatePicker
                v-model="endDate"
                class="w-full"
                :placeholder="t('engagements.endDate', 'End Date')"
              />
            </div>
          </div>
        </div>

        <hr class="border-zinc-200" />

        <!-- Section: Notes -->
        <div>
          <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-3">
            {{ t('engagements.notes', 'Notes') }}
          </p>
          <textarea
            v-model="notes"
            rows="3"
            :placeholder="t('engagements.notesPlaceholder', 'Add any relevant notes about this engagement...')"
            class="w-full rounded-xl border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-500 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20 resize-y transition-colors"
          />
        </div>
      </form>
    </div>

    <FormFixedFooter
      :left-label="t('engagements.form.cancel', 'Cancel')"
      :right-label="isSubmitting ? t('common.buttons.creating', 'Creating...') : t('engagements.form.submit', 'Create Engagement')"
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting || !propertyId"
      content-class="max-w-3xl mx-auto justify-end"
      @left-click="handleCancel"
      @right-click="submit"
    />
  </div>
</template>
