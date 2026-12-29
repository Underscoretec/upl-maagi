<template>
  <div v-if="options.length > 0" class="min-w-0" data-testid="legal-form-subcategory-field">
    <label :for="id" class="label">{{ label }}</label>
    <SelectMenu
      :id="id"
      :model-value="modelValue"
      :options="items"
      :placeholder="t('legal_form.subcategory_unknown')"
      :data-testid="testid"
      @update:model-value="(v: string) => emit('update:modelValue', v)"
    />
    <p class="mt-1 text-xs text-gray-500">{{ t('legal_form.subcategory_hint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import { useLegalFormSubcategories } from '@/composables/useLegalFormSubcategories'
import { useLegalForms } from '@/composables/useLegalForms'

const props = withDefaults(
  defineProps<{ legalForm: string; modelValue: string; id?: string; testid?: string }>(),
  { id: 'legalFormSubcategory', testid: undefined },
)
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()
const { t } = useI18n()
const { options } = useLegalFormSubcategories(toRef(props, 'legalForm'))
const { labelFor } = useLegalForms()
const legalFormLabel = computed(() => labelFor(props.legalForm) || props.legalForm.toUpperCase())
// "SCI type", the same wording as the guidance panel.
const label = computed(() => t('legal_form.subcategory_label', { form: legalFormLabel.value }))

const items = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('legal_form.subcategory_unknown'), description: t('legal_form.subcategory_unknown_hint') },
  ...options.value.map((o) => ({ value: o.value, label: o.label, description: o.description })),
])
</script>
