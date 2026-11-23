<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-100"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        class="fixed inset-0 z-[60] bg-black/50 flex items-center justify-center p-4"
        data-testid="confirm-dialog-backdrop"
        @click.self="$emit('cancel')"
      >
        <div
          class="bg-white rounded-lg shadow-xl w-full max-w-md p-6"
          role="dialog"
          aria-modal="true"
          @keydown.esc="$emit('cancel')"
        >
          <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ title }}</h3>
          <p class="text-sm text-gray-600 mb-5">{{ body }}</p>

          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
              data-testid="confirm-cancel"
              :disabled="busy"
              @click="$emit('cancel')"
            >
              {{ t('customizations.financial.actions.cancel') }}
            </button>
            <button
              type="button"
              :class="[
                'px-3 py-1.5 text-sm font-medium text-white rounded-md disabled:opacity-60 disabled:cursor-not-allowed',
                variant === 'danger'
                  ? 'bg-red-600 hover:bg-red-700'
                  : 'bg-primary-600 hover:bg-primary-700',
              ]"
              data-testid="confirm-action"
              :disabled="busy"
              @click="$emit('confirm')"
            >
              {{ busy ? t('customizations.financial.saving') : actionLabel }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

defineProps<{
  open: boolean
  title: string
  body: string
  actionLabel: string
  variant?: 'danger' | 'primary'
  busy?: boolean
}>()

defineEmits<{
  (e: 'confirm'): void
  (e: 'cancel'): void
}>()
</script>
