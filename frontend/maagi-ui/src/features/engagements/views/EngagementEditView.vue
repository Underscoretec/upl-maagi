<template>
  <div class="p-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <div v-else-if="currentEngagement">
      <!-- Page Header -->
      <div class="mb-6">
        <div class="flex items-center gap-4">
          <button
            @click="goBack"
            class="p-2 rounded-lg hover:bg-gray-100"
            :aria-label="t('common.back')"
          >
            <ArrowLeftIcon class="h-6 w-6 text-gray-600" />
          </button>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ t('engagements.editEngagement') }}</h1>
            <p class="mt-1 text-sm text-gray-500">
              #{{ currentEngagement.id?.slice(-8).toUpperCase() }}
            </p>
          </div>
        </div>
      </div>

      <!-- Edit Form -->
      <div class="bg-white rounded-lg border p-6 max-w-2xl">
        <form @submit.prevent="handleSubmit">
          <div class="space-y-4 mb-6">
            <!-- Start Date -->
            <div>
              <label for="start_date" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('engagements.startDate') }}
              </label>
              <input
                id="start_date"
                v-model="form.start_date"
                type="date"
                class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
              />
            </div>

            <!-- End Date -->
            <div>
              <label for="end_date" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('engagements.endDate') }}
              </label>
              <input
                id="end_date"
                v-model="form.end_date"
                type="date"
                class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
              />
            </div>

            <!-- Commission Rate -->
            <div>
              <label for="commission_rate" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('engagements.commissionRate') }}
              </label>
              <div class="relative">
                <input
                  id="commission_rate"
                  v-model.number="form.commission_rate"
                  type="number"
                  step="0.01"
                  min="0"
                  max="100"
                  :placeholder="t('engagements.commissionPlaceholder')"
                  class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-8"
                />
                <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-sm">%</span>
              </div>

              <!-- Rate changes take effect from a date; earlier periods keep the previous rate -->
              <div
                v-if="commissionChanged"
                data-testid="commission-effective-from-block"
                class="mt-3 rounded-md border border-amber-200 bg-amber-50 p-3"
              >
                <label for="commission_effective_from" class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('commissions.form.from') }}
                </label>
                <input
                  id="commission_effective_from"
                  v-model="form.commission_effective_from"
                  data-testid="commission-effective-from"
                  type="date"
                  class="w-full sm:w-56 rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
                />
                <p class="mt-2 text-xs text-gray-600">{{ t('commissions.engagement.fromHint') }}</p>
              </div>
            </div>

            <!-- Notes -->
            <div>
              <label for="notes" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('engagements.notes') }}
              </label>
              <textarea
                id="notes"
                v-model="form.notes"
                rows="3"
                :placeholder="t('engagements.notesPlaceholder')"
                class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
              ></textarea>
            </div>
          </div>

          <!-- Form Actions -->
          <div class="flex items-center justify-end gap-3 pt-4 border-t">
            <button
              type="button"
              @click="goBack"
              class="btn-outline"
            >
              {{ t('engagements.form.cancel') }}
            </button>
            <button
              type="submit"
              class="btn-primary"
              :disabled="isUpdating"
            >
              <span v-if="isUpdating" class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2"></span>
              {{ t('engagements.form.save') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { useEngagement } from '../composables/useEngagement'
import { useEngagementNavigation } from '../composables/useEngagementNavigation'
import type { UpdateEngagementRequest } from '@/types/engagement'
import { todayInputValue } from '@/features/commissions/commissionDisplay'

const { t } = useI18n()
const route = useRoute()

const {
  currentEngagement,
  isLoading,
  isUpdating,
  fetchEngagement,
  updateEngagement
} = useEngagement()

const { navigateToEngagement, goBack } = useEngagementNavigation()

const form = ref({
  start_date: '',
  end_date: '',
  commission_rate: null as number | null,
  commission_effective_from: todayInputValue(),
  notes: ''
})

// The "From" date only matters once the rate differs from what is saved.
const commissionChanged = computed(() => {
  const saved = currentEngagement.value?.commission_rate ?? null
  const entered = form.value.commission_rate
  if (entered === null || (entered as unknown) === '') return false
  return entered !== saved
})

function toDateInputValue(dateStr?: string): string {
  if (!dateStr) return ''
  return dateStr.slice(0, 10)
}

async function handleSubmit() {
  if (!currentEngagement.value) return

  const toISODateTime = (dateStr: string): string | undefined => {
    if (!dateStr) return undefined
    if (dateStr.includes('T')) return dateStr
    return `${dateStr}T00:00:00Z`
  }

  const data: UpdateEngagementRequest = {
    start_date: toISODateTime(form.value.start_date),
    end_date: toISODateTime(form.value.end_date),
    commission_rate: form.value.commission_rate ?? undefined,
    notes: form.value.notes
  }
  if (commissionChanged.value && form.value.commission_effective_from) {
    data.commission_effective_from = toISODateTime(form.value.commission_effective_from)
  }

  const updated = await updateEngagement(currentEngagement.value.id, data)
  if (updated) {
    navigateToEngagement(updated.id)
  }
}

onMounted(async () => {
  const id = route.params.id as string
  if (id) {
    await fetchEngagement(id)
    if (currentEngagement.value) {
      form.value = {
        start_date: toDateInputValue(currentEngagement.value.start_date),
        end_date: toDateInputValue(currentEngagement.value.end_date),
        commission_rate: currentEngagement.value.commission_rate ?? null,
        commission_effective_from: todayInputValue(),
        notes: currentEngagement.value.notes || ''
      }
    }
  }
})
</script>
