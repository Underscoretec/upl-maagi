<script setup lang="ts">
/**
 * PromptDialog — modal text-area prompt replacing window.prompt().
 *
 * Props:
 *  - isOpen       : v-model-compatible open state
 *  - title        : dialog title
 *  - message      : supporting copy shown above the input
 *  - placeholder  : textarea placeholder
 *  - confirmText  : confirm button label (defaults to common.buttons.confirm)
 *  - cancelText   : cancel button label (defaults to common.buttons.cancel)
 *  - type         : 'default' | 'danger' | 'warning' (colour of icon + button)
 *  - minLength    : optional minimum character count for validity
 *  - initialValue : pre-filled value
 *  - isLoading    : disables confirm while an action is in flight
 *
 * Emits:
 *  - confirm(value)  : when user submits a valid value
 *  - cancel          : when user cancels / closes the dialog
 *  - update:isOpen   : open/close sync
 */
import { computed, ref, watch, nextTick } from 'vue'
import { useTranslation } from 'i18next-vue'
import Dialog from '@/components/ui/dialog/Dialog.vue'
import DialogContent from '@/components/ui/dialog/DialogContent.vue'
import DialogHeader from '@/components/ui/dialog/DialogHeader.vue'
import DialogTitle from '@/components/ui/dialog/DialogTitle.vue'
import DialogDescription from '@/components/ui/dialog/DialogDescription.vue'
import DialogFooter from '@/components/ui/dialog/DialogFooter.vue'
import { MessageSquare, AlertTriangle, XCircle, Loader2 } from 'lucide-vue-next'

const { t } = useTranslation()

type PromptType = 'default' | 'danger' | 'warning'

interface Props {
  isOpen: boolean
  title: string
  message?: string
  placeholder?: string
  confirmText?: string
  cancelText?: string
  type?: PromptType
  minLength?: number
  initialValue?: string
  isLoading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  message: '',
  placeholder: '',
  confirmText: '',
  cancelText: '',
  type: 'default',
  minLength: 0,
  initialValue: '',
  isLoading: false,
})

const emit = defineEmits<{
  confirm: [value: string]
  cancel: []
  'update:isOpen': [value: boolean]
}>()

const value = ref(props.initialValue)
const textareaRef = ref<HTMLTextAreaElement | null>(null)

const trimmed = computed(() => value.value.trim())
const remaining = computed(() => Math.max(0, props.minLength - trimmed.value.length))
const isValid = computed(() => trimmed.value.length >= props.minLength)

const confirmLabel = computed(() =>
  props.confirmText || (t('common.buttons.confirm', 'Confirm') as string),
)
const cancelLabel = computed(() =>
  props.cancelText || (t('common.buttons.cancel', 'Cancel') as string),
)

// i18next interpolation uses `{{var}}` — when that lives inside a Vue template
// mustache the compiler tries to parse it as JS and crashes
// ("Unterminated string constant"). Precomputing keeps the template free
// of nested braces.
const minCharsLabel = computed(() =>
  t('common.prompt.minChars', 'At least {{n}} characters required', { n: props.minLength }) as string,
)
const remainingLabel = computed(() =>
  t('common.prompt.remaining', '{{n}} more to go', { n: remaining.value }) as string,
)

const icon = computed(() => {
  if (props.type === 'danger') return XCircle
  if (props.type === 'warning') return AlertTriangle
  return MessageSquare
})
const iconWrapClass = computed(() => {
  if (props.type === 'danger') return 'bg-destructive/10 text-destructive'
  if (props.type === 'warning') return 'bg-amber-500/10 text-amber-600'
  return 'bg-primary/10 text-primary'
})
const confirmBtnClass = computed(() => {
  if (props.type === 'danger')
    return 'inline-flex min-w-[110px] items-center justify-center gap-2 rounded-lg bg-destructive px-3 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-destructive/90 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'
  return 'inline-flex min-w-[110px] items-center justify-center gap-2 rounded-lg bg-primary-700 px-3 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'
})
const cancelBtnClass =
  'inline-flex min-w-[90px] items-center justify-center rounded-lg border border-input bg-background px-3 py-2 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'

function onCancel() {
  emit('cancel')
  emit('update:isOpen', false)
}
function onConfirm() {
  if (!isValid.value || props.isLoading) return
  emit('confirm', trimmed.value)
}

watch(
  () => props.isOpen,
  async (open) => {
    if (open) {
      value.value = props.initialValue
      await nextTick()
      textareaRef.value?.focus()
    }
  },
)

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault()
    onCancel()
  } else if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
    e.preventDefault()
    onConfirm()
  }
}
</script>

<template>
  <Dialog :open="isOpen" @update:open="(v) => emit('update:isOpen', v)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader class="pb-3">
        <div class="flex items-start gap-3">
          <div
            :class="[
              'flex h-10 w-10 shrink-0 items-center justify-center rounded-lg',
              iconWrapClass,
            ]"
          >
            <component :is="icon" class="h-5 w-5" />
          </div>
          <div class="flex-1 min-w-0">
            <DialogTitle class="text-base font-semibold text-foreground">{{ title }}</DialogTitle>
            <DialogDescription v-if="message" class="mt-1 text-sm text-muted-foreground">
              {{ message }}
            </DialogDescription>
          </div>
        </div>
      </DialogHeader>

      <div class="px-1">
        <textarea
          ref="textareaRef"
          v-model="value"
          :placeholder="placeholder"
          :disabled="isLoading"
          rows="4"
          class="w-full rounded-lg border border-input bg-background px-3 py-2 text-sm text-foreground shadow-sm transition focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20 disabled:cursor-not-allowed disabled:opacity-60"
          @keydown="onKeydown"
        />
        <p
          v-if="minLength > 0"
          class="mt-1.5 text-xs"
          :class="remaining > 0 ? 'text-muted-foreground' : 'text-emerald-600'"
        >
          <span v-if="remaining > 0">
            {{ minCharsLabel }} · {{ remainingLabel }}
          </span>
          <span v-else>
            {{ t('common.prompt.ok', 'OK to submit') }}
          </span>
        </p>
      </div>

      <DialogFooter class="gap-2 border-t border-border pt-4">
        <button type="button" :class="cancelBtnClass" :disabled="isLoading" @click="onCancel">
          {{ cancelLabel }}
        </button>
        <button type="button" :class="confirmBtnClass" :disabled="!isValid || isLoading" @click="onConfirm">
          <Loader2 v-if="isLoading" class="h-4 w-4 animate-spin" />
          {{ confirmLabel }}
        </button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
