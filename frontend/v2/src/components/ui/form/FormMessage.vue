<script lang="ts" setup>
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFormField } from './useFormField'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()

const { error, formMessageId } = useFormField()

// MAAGI change: schema messages are i18n keys (e.g. 'auth.validation.emailRequired').
// Translating here, at render time, keeps errors in sync with a language switch.
// Plain text messages are shown as they are.
const { t, te } = useI18n()
const message = computed(() => {
  const value = error.value
  if (!value) return ''
  return te(value) ? t(value) : value
})
</script>

<template>
  <p
    v-if="message"
    :id="formMessageId"
    data-slot="form-message"
    :class="cn('text-destructive text-sm', props.class)"
  >
    {{ message }}
  </p>
</template>
