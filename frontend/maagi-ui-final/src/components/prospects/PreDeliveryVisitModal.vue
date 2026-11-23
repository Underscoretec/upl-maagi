<script setup lang="ts">
import { ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import * as yup from 'yup'
import { Home, X, CheckCircle, AlertCircle } from 'lucide-vue-next'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/utils/toast'

interface Props {
  isOpen: boolean
  prospectId: string
  renterId?: string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  success: [data: { visitDate: string; condition: string; additionalWorkNeeded: boolean; workDescription?: string; reportUrl?: string }]
}>()

const { t } = useTranslation()

const visitSchema = yup.object({
  visitDate: yup.string().required('Visit date is required'),
  condition: yup.string().required('Property condition is required'),
  additionalWorkNeeded: yup.boolean().default(false),
  workDescription: yup.string().when('additionalWorkNeeded', {
    is: true,
    then: (schema) => schema.required('Work description is required when additional work is needed'),
    otherwise: (schema) => schema.optional(),
  }),
})

const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(visitSchema),
  initialValues: {
    visitDate: new Date().toISOString().split('T')[0],
    condition: '',
    additionalWorkNeeded: false,
    workDescription: '',
  },
})

const { value: visitDate, errorMessage: visitDateError } = useField<string>('visitDate')
const { value: condition, errorMessage: conditionError } = useField<string>('condition')
const { value: additionalWorkNeeded } = useField<boolean>('additionalWorkNeeded')
const { value: workDescription, errorMessage: workDescriptionError } = useField<string>('workDescription')

const isSubmitting = ref(false)

const onSubmit = handleSubmit(async (values) => {
  isSubmitting.value = true
  try {
    // TODO: Call API to record pre-delivery visit
    // const response = await prospectApi.recordPreDeliveryVisit(props.prospectId, {
    //   visit_date: values.visitDate,
    //   condition: values.condition,
    //   additional_work_needed: values.additionalWorkNeeded,
    //   work_description: values.workDescription,
    // })

    emit('success', {
      visitDate: values.visitDate,
      condition: values.condition,
      additionalWorkNeeded: values.additionalWorkNeeded,
      workDescription: values.workDescription || undefined,
    })

    resetForm()
    emit('close')

    toast.success({
      key: 'toasts.prospect.preDeliveryVisitRecorded',
      fallback: 'Pre-delivery visit recorded successfully',
    }, { timeout: 3000 })
  } catch (error) {
    console.error('Failed to record pre-delivery visit:', error)
    toast.error({
      key: 'toasts.prospect.preDeliveryVisitFailed',
      fallback: 'Failed to record pre-delivery visit',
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
          <Home class="w-5 h-5 text-primary" />
          <h2 class="text-xl font-semibold text-foreground">
            {{ t('prospects.activities.preDeliveryVisit', 'Pre-Delivery Visit') }}
          </h2>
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
        <!-- Visit Date -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.visitDate', 'Visit Date') }}
            <span class="text-red-500">*</span>
          </label>
          <DatePicker
            v-model="visitDate"
            :disable-future="true"
            :placeholder="t('prospects.activities.selectVisitDate', 'Select visit date')"
            :error="visitDateError"
          />
          <p v-if="visitDateError" class="text-sm text-red-500 mt-1">{{ visitDateError }}</p>
        </div>

        <!-- Property Condition -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.propertyCondition', 'Property Condition') }}
            <span class="text-red-500">*</span>
          </label>
          <textarea
            v-model="condition"
            rows="4"
            :placeholder="t('prospects.activities.conditionPlaceholder', 'Describe the property condition, any issues found, etc...')"
            class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors resize-y"
            :class="conditionError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
          ></textarea>
          <p v-if="conditionError" class="text-sm text-red-500 mt-1">{{ conditionError }}</p>
        </div>

        <!-- Additional Work Needed -->
        <div>
          <label class="flex items-center gap-2 cursor-pointer">
            <input
              v-model="additionalWorkNeeded"
              type="checkbox"
              class="w-4 h-4 text-primary focus:ring-primary rounded"
            />
            <span class="text-sm font-medium text-foreground">
              {{ t('prospects.activities.additionalWorkNeeded', 'Additional work needed') }}
            </span>
          </label>
        </div>

        <!-- Work Description (if additional work needed) -->
        <div v-if="additionalWorkNeeded">
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.workDescription', 'Work Description') }}
            <span class="text-red-500">*</span>
          </label>
          <textarea
            v-model="workDescription"
            rows="3"
            :placeholder="t('prospects.activities.workDescriptionPlaceholder', 'Describe what additional work is needed...')"
            class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors resize-y"
            :class="workDescriptionError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
          ></textarea>
          <p v-if="workDescriptionError" class="text-sm text-red-500 mt-1">{{ workDescriptionError }}</p>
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
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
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

