<script setup lang="ts">
import { ref, computed, Teleport } from 'vue'
import { useTranslation } from 'i18next-vue'
import { CheckCircle, XCircle, X, MessageSquare } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

interface Props {
  isOpen: boolean
  visitId?: string
  propertyName?: string
  prospectName?: string
}

interface Emits {
  (e: 'close'): void
  (e: 'success', data: { interested: boolean; reasons?: string; comments?: string; interest_level?: string }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useTranslation()

const isSubmitting = ref(false)
const isInterested = ref<boolean | null>(null)
const interestLevel = ref('')
const reasons = ref('')
const comments = ref('')

const interestLevels = [
  { value: 'not_interested', label: t('prospects.visits.notInterested', 'Not Interested') },
  { value: 'somewhat', label: t('prospects.visits.somewhatInterested', 'Somewhat Interested') },
  { value: 'very', label: t('prospects.visits.veryInterested', 'Very Interested') },
  { value: 'ready_to_apply', label: t('prospects.visits.readyToApply', 'Ready to Apply') },
]

const isFormValid = computed(() => {
  if (isInterested.value === null) return false
  if (isInterested.value === false && !reasons.value.trim()) return false
  return true
})

const handleInterested = (interested: boolean) => {
  isInterested.value = interested
  if (interested) {
    interestLevel.value = 'somewhat'
  } else {
    interestLevel.value = 'not_interested'
    reasons.value = ''
  }
}

const handleSubmit = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  try {
    emit('success', {
      interested: isInterested.value!,
      interest_level: isInterested.value ? interestLevel.value : 'not_interested',
      reasons: isInterested.value === false ? reasons.value : undefined,
      comments: comments.value || undefined,
    })
    
    // Reset form
    isInterested.value = null
    interestLevel.value = ''
    reasons.value = ''
    comments.value = ''
  } catch (error) {
    console.error('Failed to capture visit result:', error)
  } finally {
    isSubmitting.value = false
  }
}

const handleClose = () => {
  // Reset form
  isInterested.value = null
  interestLevel.value = ''
  reasons.value = ''
  comments.value = ''
  emit('close')
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
      @click.self="handleClose"
    >
      <div class="bg-white rounded-2xl shadow-xl w-full max-w-2xl max-h-[90vh] overflow-hidden flex flex-col">
        <!-- Header -->
        <div class="flex items-center justify-between p-6 border-b border-zinc-200">
          <div>
            <h2 class="text-xl font-semibold text-zinc-900">
              {{ t('prospects.visits.captureResult', 'Capture Visit Result') }}
            </h2>
            <p v-if="propertyName" class="text-sm text-zinc-600 mt-1">
              {{ propertyName }}
            </p>
          </div>
          <button
            @click="handleClose"
            class="p-2 hover:bg-zinc-100 rounded-2xl transition-colors"
          >
            <X class="w-5 h-5 text-zinc-500" />
          </button>
        </div>

        <!-- Content -->
        <div class="flex-1 overflow-y-auto p-6">
          <div class="space-y-6">
            <!-- Client Interested Question -->
            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-4">
                {{ t('prospects.visits.clientInterested', 'Is the client interested?') }} *
              </label>
              <div class="grid grid-cols-2 gap-4">
                <button
                  @click="handleInterested(true)"
                  :class="[
                    'p-4 border-2 rounded-2xl transition-all flex items-center justify-center gap-3',
                    isInterested === true
                      ? 'border-primary-500 bg-primary-50 text-primary-700'
                      : 'border-zinc-200 hover:border-zinc-300 text-zinc-700'
                  ]"
                >
                  <CheckCircle class="w-5 h-5" />
                  <span class="font-medium">{{ t('common.yes', 'Yes') }}</span>
                </button>
                <button
                  @click="handleInterested(false)"
                  :class="[
                    'p-4 border-2 rounded-2xl transition-all flex items-center justify-center gap-3',
                    isInterested === false
                      ? 'border-red-500 bg-red-50 text-red-700'
                      : 'border-zinc-200 hover:border-zinc-300 text-zinc-700'
                  ]"
                >
                  <XCircle class="w-5 h-5" />
                  <span class="font-medium">{{ t('common.no', 'No') }}</span>
                </button>
              </div>
            </div>

            <!-- Interest Level (if interested) -->
            <div v-if="isInterested === true">
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('prospects.visits.interestLevel', 'Interest Level') }}
              </label>
              <select
                v-model="interestLevel"
                class="w-full px-3 py-2 border border-zinc-300 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option
                  v-for="level in interestLevels.filter(l => l.value !== 'not_interested')"
                  :key="level.value"
                  :value="level.value"
                >
                  {{ level.label }}
                </option>
              </select>
            </div>

            <!-- Reasons (if not interested) -->
            <div v-if="isInterested === false">
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('prospects.visits.reasons', 'Reasons / Comments') }} *
              </label>
              <textarea
                v-model="reasons"
                rows="4"
                class="w-full px-3 py-2 border border-zinc-300 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary-500"
                :placeholder="t('prospects.visits.reasonsPlaceholder', 'Please capture the reasons why the client is not interested...')"
                required
              />
            </div>

            <!-- Additional Comments -->
            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                <MessageSquare class="w-4 h-4 inline mr-1" />
                {{ t('prospects.visits.additionalComments', 'Additional Comments') }}
              </label>
              <textarea
                v-model="comments"
                rows="3"
                class="w-full px-3 py-2 border border-zinc-300 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary-500"
                :placeholder="t('prospects.visits.commentsPlaceholder', 'Any additional notes about the visit...')"
              />
            </div>
          </div>
        </div>

        <!-- Footer -->
        <div class="p-6 border-t border-zinc-200 flex items-center justify-end gap-3">
          <Button variant="outline" @click="handleClose">
            {{ t('common.buttons.cancel', 'Cancel') }}
          </Button>
          <Button
            variant="default"
            @click="handleSubmit"
            :disabled="!isFormValid || isSubmitting"
          >
            {{ isSubmitting ? t('common.labels.loading', 'Saving...') : t('common.buttons.save', 'Save') }}
          </Button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

