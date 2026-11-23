<template>
  <TransitionRoot as="template" :show="state.open">
    <Dialog as="div" class="relative z-[60]" @close="onCancel">
      <div class="fixed inset-0 bg-black/30" aria-hidden="true" />
      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <DialogPanel class="w-full max-w-lg rounded-xl bg-white p-6 text-left shadow-xl">
            <DialogTitle as="h3" class="text-lg font-semibold text-gray-900">
              {{ title }}
            </DialogTitle>

            <p v-if="state.request.summary" class="mt-2 text-sm text-gray-700" data-testid="reason-summary">
              {{ state.request.summary }}
            </p>
            <ul
              v-if="(state.request.details ?? []).length"
              class="mt-2 list-disc space-y-0.5 pl-5 text-sm text-gray-600"
            >
              <li v-for="(line, i) in state.request.details ?? []" :key="i">{{ line }}</li>
            </ul>

            <p
              v-if="isInheritKind"
              class="mt-3 rounded-md bg-amber-50 p-2 text-sm text-amber-800"
              role="note"
              data-testid="reason-inherit-note"
            >
              {{ t('changeReason.inheritNote') }}
            </p>

            <div class="mt-4">
              <label :for="textareaId" class="block text-sm font-medium text-gray-900">
                {{ t('changeReason.label') }}
                <span class="text-red-600" aria-hidden="true">*</span>
              </label>
              <textarea
                :id="textareaId"
                ref="textareaRef"
                v-model="text"
                rows="3"
                :maxlength="CHANGE_REASON_MAX_LENGTH"
                required
                aria-required="true"
                :aria-invalid="touched && !valid"
                :aria-describedby="`${textareaId}-help`"
                class="mt-1 block w-full rounded-md border border-gray-300 px-3 py-2 text-sm shadow-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                :placeholder="t('changeReason.placeholder')"
                @blur="onBlur"
              />
              <div :id="`${textareaId}-help`" class="mt-1 flex justify-between text-xs">
                <span :class="touched && !valid ? 'text-red-600' : 'text-gray-500'" :role="touched && !valid ? 'alert' : undefined">
                  {{ helpText }}
                </span>
                <span class="text-gray-500">{{ text.trim().length }}/{{ CHANGE_REASON_MAX_LENGTH }}</span>
              </div>
            </div>

            <div class="mt-5 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <button
                type="button"
                data-testid="reason-cancel"
                class="inline-flex justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-gray-500"
                @click="onCancel"
              >
                {{ t('changeReason.cancel') }}
              </button>
              <button
                type="button"
                data-testid="reason-confirm"
                :disabled="!valid"
                class="inline-flex justify-center rounded-md px-3 py-2 text-sm font-semibold text-white focus:outline-none focus:ring-2 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                :class="isDestructive ? 'bg-red-600 hover:bg-red-700 focus:ring-red-500' : 'bg-blue-600 hover:bg-blue-700 focus:ring-blue-500'"
                @click="onConfirm"
              >
                {{ state.request.confirmLabel || t('changeReason.confirm') }}
              </button>
            </div>
          </DialogPanel>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot } from '@headlessui/vue'
import {
  CHANGE_REASON_MAX_LENGTH,
  useChangeReason,
  validateChangeReason,
} from '@/composables/useChangeReason'

const { t } = useI18n()
const { state, resolveChangeReason } = useChangeReason()

const textareaId = 'change-reason-textarea'
const text = ref('')
const touched = ref(false)
const textareaRef = ref<HTMLTextAreaElement | null>(null)

const validation = computed(() => validateChangeReason(text.value))
const valid = computed(() => validation.value === 'ok')
const isInheritKind = computed(() => state.request.kind === 'reset')
const isDestructive = computed(() => state.request.kind === 'reset' || state.request.kind === 'delete')

const title = computed(
  () => state.request.title || t(`changeReason.title.${state.request.kind ?? 'save'}`)
)

const helpText = computed(() => {
  if (touched.value && validation.value === 'required') return t('changeReason.errors.required')
  if (touched.value && validation.value === 'tooShort') return t('changeReason.errors.tooShort')
  return t('changeReason.help')
})

watch(
  () => state.open,
  async (open) => {
    if (open) {
      text.value = ''
      touched.value = false
      await nextTick()
      textareaRef.value?.focus()
    }
  }
)

function onBlur() {
  touched.value = true
}

function onConfirm() {
  touched.value = true
  if (!valid.value) return
  resolveChangeReason(text.value)
}

function onCancel() {
  resolveChangeReason(null)
}
</script>
