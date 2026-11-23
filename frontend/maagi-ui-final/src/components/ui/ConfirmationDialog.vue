<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import Dialog from '@/components/ui/dialog/Dialog.vue'
import DialogContent from '@/components/ui/dialog/DialogContent.vue'
import DialogHeader from '@/components/ui/dialog/DialogHeader.vue'
import DialogTitle from '@/components/ui/dialog/DialogTitle.vue'
import DialogDescription from '@/components/ui/dialog/DialogDescription.vue'
import DialogFooter from '@/components/ui/dialog/DialogFooter.vue'
import Button from '@/components/ui/Button.vue'
import { AlertTriangle, Info, HelpCircle, XCircle, CheckCircle } from 'lucide-vue-next'

const { t } = useTranslation()

export type ConfirmationType = 'danger' | 'warning' | 'info' | 'success' | 'default'

interface Props {
  isOpen: boolean
  title: string
  message: string
  type?: ConfirmationType
  confirmText?: string
  cancelText?: string
  isLoading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  type: 'default',
  confirmText: '',
  cancelText: '',
  isLoading: false,
})

// Computed default texts with translations
const defaultConfirmText = computed(() => {
  if (props.confirmText) return props.confirmText
  return t('common.buttons.confirm', 'Confirm')
})

const defaultCancelText = computed(() => {
  if (props.cancelText) return props.cancelText
  return t('common.buttons.cancel', 'Cancel')
})

const emit = defineEmits<{
  confirm: []
  cancel: []
  'update:isOpen': [value: boolean]
}>()

const isOpenModel = computed({
  get: () => props.isOpen,
  set: (value) => emit('update:isOpen', value),
})

const icon = computed(() => {
  switch (props.type) {
    case 'danger':
      return XCircle
    case 'warning':
      return AlertTriangle
    case 'info':
      return Info
    case 'success':
      return CheckCircle
    default:
      return HelpCircle
  }
})

// Design system colors - blue & Slate
const iconColor = computed(() => {
  switch (props.type) {
    case 'danger':
      return 'text-red-600'
    case 'warning':
      return 'text-amber-600'
    case 'info':
      return 'text-primary'
    case 'success':
      return 'text-primary'
    default:
      return 'text-[#475569]'
  }
})

const iconBgColor = computed(() => {
  switch (props.type) {
    case 'danger':
      return 'bg-red-50'
    case 'warning':
      return 'bg-amber-50'
    case 'info':
      return 'bg-primary-50'
    case 'success':
      return 'bg-[#F0F5F4]'
    default:
      return 'bg-[#F8FAFC]'
  }
})

const confirmButtonVariant = computed(() => {
  switch (props.type) {
    case 'danger':
      return 'destructive'
    case 'warning':
      return 'default'
    case 'info':
      return 'default'
    case 'success':
      return 'default'
    default:
      return 'default'
  }
})

// Note: confirmButtonClass is handled via variant prop, no need for separate class

const handleConfirm = () => {
  emit('confirm')
}

const handleCancel = () => {
  emit('cancel')
  isOpenModel.value = false
}
</script>

<template>
  <Dialog :open="isOpenModel" @update:open="(val) => (isOpenModel = val)">
    <DialogContent
      class="sm:max-w-lg"
      :class="[
        'animate-in fade-in-0 zoom-in-95 slide-in-from-left-1/2 slide-in-from-top-[48%]',
        'duration-300 ease-out',
      ]"
    >
      <DialogHeader class="pb-4">
        <div class="flex items-start gap-4">
          <!-- Icon with background -->
          <div
            :class="[
              'flex items-center justify-center w-12 h-12 rounded-xl transition-all duration-300 shrink-0',
              iconBgColor,
            ]"
          >
            <component
              :is="icon"
              :class="['w-6 h-6 transition-transform duration-300', iconColor]"
            />
          </div>

          <!-- Title and Message -->
          <div class="flex-1 min-w-0">
            <DialogTitle class="text-lg font-semibold text-[#0F172A] mb-2">
              {{ title }}
            </DialogTitle>
            <DialogDescription class="text-sm text-[#475569] leading-relaxed">
              {{ message }}
            </DialogDescription>
          </div>
        </div>
      </DialogHeader>

      <DialogFooter class="gap-3 pt-6 border-t border-[#E2E8F0]">
        <Button
          type="button"
          variant="outline"
          @click="handleCancel"
          :disabled="isLoading"
          class="min-w-[100px] border-[#E2E8F0] text-[#475569] hover:bg-[#F8FAFC] hover:text-[#0F172A] transition-all duration-200"
        >
          {{ defaultCancelText }}
        </Button>
        <Button
          type="button"
          :variant="confirmButtonVariant"
          @click="handleConfirm"
          :disabled="isLoading"
          class="min-w-[100px] transition-all duration-200 hover:scale-[1.02] active:scale-[0.98]"
        >
          <span v-if="!isLoading" class="flex items-center gap-2">
            {{ defaultConfirmText }}
          </span>
          <span v-else class="flex items-center gap-2">
            <svg
              class="animate-spin h-4 w-4"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              ></circle>
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              ></path>
            </svg>
            {{ t('common.processing', 'Processing...') }}
          </span>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<style scoped>
@keyframes fade-in {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

@keyframes zoom-in {
  from {
    transform: scale(0.95);
  }
  to {
    transform: scale(1);
  }
}

@keyframes slide-in {
  from {
    transform: translate(-50%, -48%);
  }
  to {
    transform: translate(-50%, -50%);
  }
}
</style>
