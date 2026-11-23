<script setup lang="ts">
import { ref, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import * as yup from 'yup'
import { AlertCircle, X } from 'lucide-vue-next'
import { toast } from '@/utils/toast'

interface Props {
  isOpen: boolean
  prospectId: string
  context: 'visit' | 'interview' | 'approval'
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  success: [data: { reason: string; comments?: string }]
}>()

const { t } = useTranslation()

const rejectionSchema = yup.object({
  reason: yup.string().required('Reason is required').min(10, 'Reason must be at least 10 characters'),
  comments: yup.string().optional(),
})

const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(rejectionSchema),
  initialValues: {
    reason: '',
    comments: '',
  },
})

const { value: reason, errorMessage: reasonError } = useField<string>('reason')
const { value: comments } = useField<string>('comments')

const isSubmitting = ref(false)

const modalTitle = computed(() => {
  switch (props.context) {
    case 'visit':
      return t('prospects.activities.captureRejectionReason', 'Capture Rejection Reason')
    case 'interview':
      return t('prospects.activities.captureInterviewRejection', 'Capture Interview Rejection')
    case 'approval':
      return t('prospects.activities.captureApprovalRejection', 'Capture Approval Rejection')
    default:
      return t('prospects.activities.captureRejectionReason', 'Capture Rejection Reason')
  }
})

const onSubmit = handleSubmit(async (values) => {
  isSubmitting.value = true
  try {
    emit('success', {
      reason: values.reason,
      comments: values.comments || undefined,
    })
    
    resetForm()
    emit('close')
    
    toast.success({
      key: 'toasts.prospect.rejectionCaptured',
      fallback: 'Rejection reason captured successfully',
    }, { timeout: 3000 })
  } catch (error) {
    console.error('Failed to capture rejection reason:', error)
    toast.error({
      key: 'toasts.prospect.rejectionFailed',
      fallback: 'Failed to capture rejection reason',
    }, { timeout: 5000 })
  } finally {
    isSubmitting.value = false
  }
})

const handleClose = () => {
  resetForm()
  emit('close')
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm"
    @click.self="handleClose"
  >
    <div class="bg-card border border-border rounded-2xl shadow-xl w-full max-w-md mx-4 max-h-[90vh] overflow-y-auto">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-border">
        <div class="flex items-center gap-3">
          <AlertCircle class="w-5 h-5 text-destructive" />
          <h2 class="text-xl font-semibold text-foreground">{{ modalTitle }}</h2>
        </div>
        <button
          @click="handleClose"
          class="p-1 rounded-md hover:bg-accent transition-colors"
        >
          <X class="w-5 h-5 text-muted-foreground" />
        </button>
      </div>

      <!-- Form -->
      <form @submit.prevent="onSubmit" class="p-6 space-y-6">
        <!-- Reason -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.reason', 'Reason') }}
            <span class="text-red-500">*</span>
          </label>
          <textarea
            v-model="reason"
            rows="4"
            :placeholder="t('prospects.activities.reasonPlaceholder', 'Please provide a detailed reason for the rejection...')"
            class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors resize-y"
            :class="reasonError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
          ></textarea>
          <p v-if="reasonError" class="text-sm text-red-500 mt-1">{{ reasonError }}</p>
        </div>

        <!-- Additional Comments -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.additionalComments', 'Additional Comments') }}
            {{ t('common.optional', '(Optional)') }}
          </label>
          <textarea
            v-model="comments"
            rows="3"
            :placeholder="t('prospects.activities.commentsPlaceholder', 'Add any additional comments...')"
            class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors resize-y"
          ></textarea>
        </div>

        <!-- Actions -->
        <div class="flex justify-end gap-3 pt-4 border-t border-border">
          <button
            type="button"
            @click="handleClose"
            class="px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="px-4 py-2 rounded-md bg-destructive text-destructive-foreground hover:bg-destructive/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            <span v-if="isSubmitting">
              {{ t('prospects.activities.saving', 'Saving...') }}
            </span>
            <span v-else>
              {{ t('prospects.activities.save', 'Save') }}
            </span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

