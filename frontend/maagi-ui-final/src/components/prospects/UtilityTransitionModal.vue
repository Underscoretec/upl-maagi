<script setup lang="ts">
import { ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import * as yup from 'yup'
import { Zap, Droplets, X, CheckCircle } from 'lucide-vue-next'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/utils/toast'

interface Props {
  isOpen: boolean
  renterId: string
  propertyId: string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  success: [data: { waterTransitioned: boolean; electricityTransitioned: boolean; transitionDate: string }]
}>()

const { t } = useTranslation()

const transitionSchema = yup.object({
  transitionDate: yup.string().required('Transition date is required'),
  waterTransitioned: yup.boolean().default(false),
  electricityTransitioned: yup.boolean().default(false),
})

const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(transitionSchema),
  initialValues: {
    transitionDate: new Date().toISOString().split('T')[0],
    waterTransitioned: false,
    electricityTransitioned: false,
  },
})

const { value: transitionDate, errorMessage: transitionDateError } = useField<string>('transitionDate')
const { value: waterTransitioned } = useField<boolean>('waterTransitioned')
const { value: electricityTransitioned } = useField<boolean>('electricityTransitioned')

const isSubmitting = ref(false)

const onSubmit = handleSubmit(async (values) => {
  if (!values.waterTransitioned && !values.electricityTransitioned) {
    toast.error({
      key: 'toasts.prospect.selectUtility',
      fallback: 'Please select at least one utility to transition',
    }, { timeout: 3000 })
    return
  }

  isSubmitting.value = true
  try {
    // TODO: Call API to transition utilities
    // await prospectApi.transitionUtilities(props.renterId, props.propertyId, {
    //   transition_date: values.transitionDate,
    //   water: values.waterTransitioned,
    //   electricity: values.electricityTransitioned,
    // })

    emit('success', {
      waterTransitioned: values.waterTransitioned,
      electricityTransitioned: values.electricityTransitioned,
      transitionDate: values.transitionDate,
    })

    resetForm()
    emit('close')

    toast.success({
      key: 'toasts.prospect.utilitiesTransitioned',
      fallback: 'Utilities transitioned successfully',
    }, { timeout: 3000 })
  } catch (error) {
    console.error('Failed to transition utilities:', error)
    toast.error({
      key: 'toasts.prospect.utilitiesTransitionFailed',
      fallback: 'Failed to transition utilities',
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
    <div class="bg-card border border-border rounded-2xl shadow-xl w-full max-w-md mx-4">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-border">
        <div class="flex items-center gap-3">
          <Zap class="w-5 h-5 text-primary" />
          <h2 class="text-xl font-semibold text-foreground">
            {{ t('prospects.activities.transitionUtilities', 'Transition Utilities') }}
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
        <!-- Transition Date -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.transitionDate', 'Transition Date') }}
            <span class="text-red-500">*</span>
          </label>
          <DatePicker
            v-model="transitionDate"
            :placeholder="t('prospects.activities.selectTransitionDate', 'Select transition date')"
            :error="transitionDateError"
          />
          <p v-if="transitionDateError" class="text-sm text-red-500 mt-1">{{ transitionDateError }}</p>
        </div>

        <!-- Utilities -->
        <div class="space-y-3">
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.selectUtilities', 'Select utilities to transition') }}
          </label>

          <label class="flex items-center gap-3 p-3 border border-border rounded-md hover:bg-accent/50 cursor-pointer transition-colors">
            <input
              v-model="waterTransitioned"
              type="checkbox"
              class="w-4 h-4 text-primary focus:ring-primary rounded"
            />
            <Droplets class="w-5 h-5 text-primary-500" />
            <span class="text-sm font-medium text-foreground">
              {{ t('prospects.activities.water', 'Water') }}
            </span>
          </label>

          <label class="flex items-center gap-3 p-3 border border-border rounded-md hover:bg-accent/50 cursor-pointer transition-colors">
            <input
              v-model="electricityTransitioned"
              type="checkbox"
              class="w-4 h-4 text-primary focus:ring-primary rounded"
            />
            <Zap class="w-5 h-5 text-yellow-500" />
            <span class="text-sm font-medium text-foreground">
              {{ t('prospects.activities.electricity', 'Electricity') }}
            </span>
          </label>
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
              {{ t('prospects.activities.transitioning', 'Transitioning...') }}
            </span>
            <span v-else>
              {{ t('prospects.activities.transition', 'Transition') }}
            </span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

