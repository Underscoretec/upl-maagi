<script setup lang="ts">
import { ref, watch } from 'vue'
import { LoaderCircle, Search, X } from '@lucide/vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from '@/components/ui/input-group'

/**
 * The search box of a list. What is typed is sent after a short pause
 * (`debounce`), trimmed; Enter sends it at once and Escape clears it. Nothing is
 * sent when only spaces changed, or while an accented letter is still being
 * composed. The list owns the value (it lives in the URL): when it changes from
 * outside (back button, "Clear filters") the box follows. The text is bound as
 * typed; the server escapes it, so nothing is filtered out here but the length.
 */
defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    /** The search the list applies now. */
    modelValue: string
    label: string
    placeholder?: string
    /** The list is loading: a spinner replaces the magnifier. */
    busy?: boolean
    debounce?: number
    maxLength?: number
  }>(),
  { placeholder: undefined, busy: false, debounce: 300, maxLength: 100 },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const { t } = useI18n()

const text = ref(props.modelValue)
let composing = false
/** The last text sent: Enter then the pause must not send it twice before the list catches up. */
let lastSent = props.modelValue

/** Send the trimmed text, unless the list applies it already or it was just sent. */
function send() {
  const value = text.value.trim().slice(0, props.maxLength)
  if (value === props.modelValue || value === lastSent) return
  lastSent = value
  emit('update:modelValue', value)
}
const sendLater = useDebounceFn(send, () => props.debounce)

// A change from outside the box (URL, "Clear filters") comes back into it,
// unless it is what is already typed (give or take spaces).
watch(
  () => props.modelValue,
  (value) => {
    lastSent = value
    if (value !== text.value.trim()) text.value = value
  },
)

function onInput(value: string | number) {
  text.value = String(value)
  if (!composing) void sendLater()
}
function onCompositionEnd() {
  composing = false
  void sendLater()
}
function now() {
  if (composing) return
  send()
}
function clear() {
  text.value = ''
  send()
}
</script>

<template>
  <div role="search" class="w-full sm:w-72" v-bind="$attrs">
    <InputGroup class="h-8 rounded-full">
      <InputGroupAddon>
        <LoaderCircle
          v-if="busy"
          class="animate-spin motion-reduce:animate-none"
          aria-hidden="true"
          data-testid="list-search-busy"
        />
        <Search v-else aria-hidden="true" />
      </InputGroupAddon>
      <InputGroupInput
        :model-value="text"
        type="search"
        :maxlength="maxLength"
        :aria-label="label"
        :placeholder="placeholder"
        autocomplete="off"
        spellcheck="false"
        class="text-[0.8125rem] md:text-[0.8125rem] [&::-webkit-search-cancel-button]:appearance-none"
        data-testid="list-search-input"
        @update:model-value="onInput"
        @compositionstart="composing = true"
        @compositionend="onCompositionEnd"
        @keydown.enter.prevent="now"
        @keydown.esc="text ? ($event.stopPropagation(), clear()) : undefined"
      />
      <InputGroupAddon v-if="text" align="inline-end">
        <InputGroupButton
          size="icon-xs"
          class="rounded-full"
          :aria-label="t('common.search.clear')"
          data-testid="list-search-clear"
          @click="clear"
        >
          <X aria-hidden="true" />
        </InputGroupButton>
      </InputGroupAddon>
    </InputGroup>
  </div>
</template>
