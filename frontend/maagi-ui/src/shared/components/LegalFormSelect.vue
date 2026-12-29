<template>
  <div v-if="menuOptions.length > 0" class="min-w-0">
    <label :for="id" class="label">{{ t('legal_form.label') }}</label>
    <SelectMenu
      :id="id"
      v-bind="$attrs"
      :model-value="menuValue"
      :options="items"
      :placeholder="t('legal_form.not_specified')"
      searchable
      :search-placeholder="t('legal_form.search')"
      :search-label="t('legal_form.label')"
      :empty-text="t('legal_form.no_match')"
      @update:model-value="onPick"
    />
  </div>
  <!-- The member of a grouped form (SA: board of directors or general administrator), beside the legal form -->
  <div v-if="activeGroup" class="min-w-0" data-testid="legal-form-governance-field">
    <label :for="governanceId" class="label">{{ governanceLabel }}</label>
    <SelectMenu
      :id="governanceId"
      :model-value="governanceValue"
      :options="governanceItems"
      :placeholder="t('legal_form.not_specified')"
      :data-testid="governanceTestid"
      @update:model-value="onGovernance"
    />
  </div>
</template>

<script setup lang="ts">
/**
 * Legal form of an organisation, from the country pack. A form that comes in variants (SA) shows once, and
 * choosing it reveals a second field for the variant; the stored value is always the variant's code, so
 * records written before the grouping read back as SA with the structure preselected.
 */
import { computed, ref, toRef, useAttrs, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import { useLegalForms } from '@/composables/useLegalForms'

// Attributes (data-testid, ...) go on the legal form trigger, not on the wrapper.
defineOptions({ inheritAttrs: false })

const props = defineProps<{ modelValue: string; id?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const { t, te } = useI18n()
const attrs = useAttrs()
const current = computed(() => props.modelValue)
const { menuOptions, groups, groupOf } = useLegalForms(toRef(() => current.value))

// A group chosen before its member: the legal form stays unset until the member is.
const pendingGroup = ref('')
watch(
  () => props.modelValue,
  (v) => {
    if (v) pendingGroup.value = ''
  },
)

const storedGroup = computed(() => groupOf(props.modelValue))
const activeGroup = computed(() => storedGroup.value ?? groups.value.find((g) => g.value === pendingGroup.value))
const menuValue = computed(() => storedGroup.value?.value ?? (pendingGroup.value || props.modelValue || ''))

const items = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('legal_form.not_specified') },
  ...menuOptions.value.map((o) => ({ value: o.value, label: o.label, description: o.description, aliases: o.aliases })),
])

const governanceId = computed(() => `${props.id ?? 'legalForm'}-governance`)
const baseTestid = computed(() => attrs['data-testid'] as string | undefined)
const governanceTestid = computed(() => (baseTestid.value ? `${baseTestid.value}-governance` : undefined))
const governanceLabel = computed(() => {
  const key = activeGroup.value?.variantLabelKey
  return key && te(key) ? t(key) : t('legal_form.governance')
})
const governanceItems = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('legal_form.not_specified') },
  ...(activeGroup.value?.members ?? []).map((m) => ({ value: m.value, label: m.label })),
])
const governanceValue = computed(() => (storedGroup.value ? props.modelValue : ''))

function onPick(value: string) {
  const group = groups.value.find((g) => g.value === value)
  if (group) {
    if (storedGroup.value?.value === group.value) return
    pendingGroup.value = group.value
    emit('update:modelValue', '')
    return
  }
  pendingGroup.value = ''
  emit('update:modelValue', value)
}

function onGovernance(value: string) {
  emit('update:modelValue', value)
}
</script>
