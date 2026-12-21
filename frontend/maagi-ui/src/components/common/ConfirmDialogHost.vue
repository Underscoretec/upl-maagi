<template>
  <Teleport to="body">
    <div
      v-if="state.open"
      class="fixed inset-0 z-[70] flex items-center justify-center bg-black/40 p-4"
      data-testid="confirm-dialog"
      @click.self="cancel"
      @keydown.esc="cancel"
    >
      <form
        role="alertdialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        :aria-describedby="messageId"
        class="w-full max-w-md rounded-xl bg-white p-6 shadow-2xl"
        @submit.prevent="confirm"
      >
        <div class="flex items-start gap-3">
          <span
            class="flex h-10 w-10 flex-none items-center justify-center rounded-full"
            :class="danger ? 'bg-red-100 text-red-600' : 'bg-primary-100 text-primary-600'"
            aria-hidden="true"
          >
            <ExclamationTriangleIcon v-if="danger" class="h-5 w-5" />
            <QuestionMarkCircleIcon v-else class="h-5 w-5" />
          </span>
          <div class="min-w-0 flex-1">
            <h2 :id="titleId" class="text-base font-semibold text-gray-900">{{ state.request.title || t('common.confirmDialog.title') }}</h2>
            <p :id="messageId" class="mt-1 whitespace-pre-line text-sm text-gray-600">{{ state.request.message }}</p>
            <label v-if="state.kind === 'prompt'" class="mt-4 block">
              <span v-if="state.request.inputLabel" class="mb-1 block text-sm font-medium text-gray-700">{{ state.request.inputLabel }}</span>
              <input
                id="confirm-dialog-input"
                ref="input"
                v-model="text"
                type="text"
                class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
                :placeholder="state.request.placeholder"
                data-testid="confirm-dialog-input"
              />
            </label>
          </div>
        </div>
        <div class="mt-6 flex flex-wrap justify-end gap-2">
          <button ref="cancelButton" type="button" class="btn-secondary text-sm" data-testid="confirm-dialog-cancel" @click="cancel">
            {{ state.request.cancelLabel || t('common.cancel') }}
          </button>
          <button
            type="submit"
            class="text-sm"
            :class="danger ? 'btn-danger' : 'btn-primary'"
            :disabled="state.kind === 'prompt' && required && !text.trim()"
            data-testid="confirm-dialog-confirm"
          >
            {{ state.request.confirmLabel || (danger ? t('common.delete') : t('common.confirmDialog.confirm')) }}
          </button>
        </div>
      </form>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon, QuestionMarkCircleIcon } from '@heroicons/vue/24/outline'
import { resolveDialog, useConfirmDialogState } from '@/composables/useConfirmDialog'

const { t } = useI18n()
const state = useConfirmDialogState()
const text = ref('')
const input = ref<HTMLInputElement | null>(null)
const cancelButton = ref<HTMLButtonElement | null>(null)
const titleId = 'confirm-dialog-title'
const messageId = 'confirm-dialog-message'

const danger = computed(() => state.request.tone === 'danger')
const required = computed(() => state.request.required !== false)

watch(() => state.open, async open => {
  if (!open) return
  text.value = state.request.initialValue ?? ''
  await nextTick()
  // Focus the field for a prompt; for a destructive confirm, focus Cancel so Enter does not delete.
  if (state.kind === 'prompt') input.value?.focus()
  else cancelButton.value?.focus()
})

function confirm(): void {
  if (state.kind === 'prompt') {
    if (required.value && !text.value.trim()) return
    resolveDialog(text.value)
  } else {
    resolveDialog('')
  }
}

function cancel(): void {
  resolveDialog(null)
}
</script>
