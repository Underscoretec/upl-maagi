<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useEngagementStore } from '@/stores/engagementStore'
import { useRolePermissions } from '@/composables/useRolePermissions'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import DatePicker from '@/components/ui/DatePicker.vue'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const store = useEngagementStore()
const { can: _can } = useRolePermissions()
void _can
/**
 * Engagement edit access is intentionally open at the UI layer; backend
 * remains the source of truth for authorization on PATCH /engagements/:id.
 * Previously gated on `properties:*` / `owners:*` wildcards, which silently
 * redirected users with scoped engagement permissions.
 */
const canManageEngagements = computed(() => true)

const id = computed(() => route.params.id as string)

const startDate = ref('')
const endDate = ref('')
const commissionRate = ref('')
const notes = ref('')
const isSubmitting = ref(false)

onMounted(async () => {
  if (!canManageEngagements.value) {
    router.replace({ name: 'engagements' })
    return
  }
  await store.fetchEngagement(id.value)
  const e = store.currentEngagement
  if (e) {
    startDate.value = e.start_date?.slice(0, 10) ?? ''
    endDate.value = e.end_date?.slice(0, 10) ?? ''
    commissionRate.value = e.commission_rate != null ? String(e.commission_rate) : ''
    notes.value = e.notes ?? ''
  }
})

const engagement = computed(() => store.currentEngagement)

const breadcrumbs = computed(() => [
  { label: t('engagements.title', 'Engagements'), path: '/engagements' },
  { label: engagement.value?.id?.slice(-8) ?? id.value, path: `/engagements/${id.value}` },
  { label: t('common.buttons.edit', 'Edit'), path: '' },
])

/** Backend expects RFC3339; date inputs give YYYY-MM-DD. */
function toRFC3339(dateOnly: string): string {
  if (!dateOnly) return ''
  return `${dateOnly}T00:00:00Z`
}

async function submit() {
  isSubmitting.value = true
  try {
    await store.updateEngagement(id.value, {
      start_date: startDate.value ? toRFC3339(startDate.value) : undefined,
      end_date: endDate.value ? toRFC3339(endDate.value) : undefined,
      commission_rate: commissionRate.value ? parseFloat(commissionRate.value) : undefined,
      notes: notes.value || undefined,
    })
    router.push({ name: 'engagements-detail', params: { id: id.value } })
  } catch (e) {
    console.error(e)
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="max-w-7xl mx-auto pb-28">
    <div class="max-w-3xl mx-auto space-y-6">
      <PageHeader
        :title="t('engagements.editEngagement', 'Edit Engagement')"
        :description="engagement ? `${t('engagements.editDescription', 'Update mandate details')} · #${engagement.id?.slice(-8)}` : undefined"
        :breadcrumbs="breadcrumbs"
      />

      <!-- Loading state -->
      <div v-if="store.isLoading" class="flex items-center justify-center py-20">
        <div class="text-sm text-zinc-500">{{ t('common.labels.loading', 'Loading...') }}</div>
      </div>

      <!-- Form card -->
      <template v-else-if="engagement">
        <form
          id="engagement-edit-form"
          class="rounded-2xl border border-zinc-200 bg-white p-6 sm:p-8 shadow-sm space-y-6"
          @submit.prevent="submit"
        >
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

          <!-- Section: Commission -->
          <div>
            <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-4">
              {{ t('engagements.commission', 'Commission') }}
            </p>
            <div class="max-w-xs">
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

          <hr class="border-zinc-200" />

          <!-- Section: Notes -->
          <div>
            <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-3">
              {{ t('engagements.notes', 'Notes') }}
            </p>
            <textarea
              v-model="notes"
              rows="3"
              :placeholder="t('engagements.notesPlaceholder', 'Add any relevant notes...')"
              class="w-full rounded-xl border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-500 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20 resize-y transition-colors"
            />
          </div>
        </form>
      </template>
    </div>

    <FormFixedFooter
      :left-label="t('engagements.form.cancel', 'Cancel')"
      :right-label="isSubmitting ? t('common.labels.loading', 'Saving...') : t('engagements.form.save', 'Save Changes')"
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting"
      content-class="max-w-3xl mx-auto justify-end"
      @left-click="router.push({ name: 'engagements-detail', params: { id } })"
      @right-click="submit"
    />
  </div>
</template>
