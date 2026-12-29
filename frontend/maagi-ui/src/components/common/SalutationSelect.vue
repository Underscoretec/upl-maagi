<template>
  <SelectMenu
    v-bind="passthrough"
    :model-value="modelValue ?? ''"
    :options="options"
    :placeholder="t('salutation.none')"
    @update:model-value="(v: string) => emit('update:modelValue', v)"
  />
</template>

<script setup lang="ts">
/**
 * Title (civilité) select for a person's name: Mr, Mrs, Miss, Dr, Me, Prof.
 * Renders a SelectMenu (the form supplies the "Title" label; id, data-testid and
 * aria attributes fall through to it). v-model is the code, '' when none.
 *
 * Only titles the current language can print are offered (those with a
 * salutation.short.* form): Me (Maître) has no English form, so it is offered
 * in French only, and kept in English when the record already has it.
 */
import { computed, useAttrs } from 'vue'
import { useI18n } from 'vue-i18n'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { SALUTATION_CODES } from '@/utils/salutation'

defineOptions({ inheritAttrs: false })
const props = defineProps<{ modelValue?: string | null }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const { t, te } = useI18n()
const attrs = useAttrs()
// The form's `input` class styled the native select; the menu has its own look.
const passthrough = computed(() => Object.fromEntries(Object.entries(attrs).filter(([key]) => key !== 'class')))

const codes = computed(() =>
  SALUTATION_CODES.filter((code) => te(`salutation.short.${code}`) || code === props.modelValue),
)
const options = computed(() => [
  { value: '', label: t('salutation.none') },
  ...codes.value.map((code) => ({ value: code, label: t(`salutation.options.${code}`) })),
])
</script>
