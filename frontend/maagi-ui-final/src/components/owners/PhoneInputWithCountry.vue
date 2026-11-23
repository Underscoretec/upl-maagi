<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  PHONE_COUNTRY_CODES,
  DEFAULT_DIAL_CODE,
  parsePhone,
} from '@/data/phoneCountryCodes'

const { t } = useTranslation()

const props = withDefaults(
  defineProps<{
    modelValue: string
    required?: boolean
    disabled?: boolean
    inputClass?: string
  }>(),
  {
    required: false,
    disabled: false,
    inputClass: '',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const selectedDialCode = ref(DEFAULT_DIAL_CODE)
const localNumber = ref('')

function buildFullPhone(): string {
  const digits = localNumber.value.replace(/\D/g, '')
  if (!digits) return selectedDialCode.value
  const codeDigits = selectedDialCode.value.replace(/\D/g, '')
  return `+${codeDigits}${digits}`
}

function syncFromModel() {
  const { dialCode, local } = parsePhone(props.modelValue)
  selectedDialCode.value = dialCode
  localNumber.value = local
}

syncFromModel()
watch(
  () => props.modelValue,
  () => {
    if (buildFullPhone() !== props.modelValue) syncFromModel()
  },
)

function onCodeChange() {
  emit('update:modelValue', buildFullPhone())
}

function setSelectedCode(value: string) {
  selectedDialCode.value = value
  onCodeChange()
}

function onLocalInput(e: Event) {
  const target = e.target as HTMLInputElement
  localNumber.value = target.value
  emit('update:modelValue', buildFullPhone())
}

const selectClass = computed(
  () =>
    `phone-input-select text-sm min-h-[42px] pl-2 pr-6 py-2.5 border border-zinc-200 rounded-l-lg bg-white text-zinc-900 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all disabled:opacity-50 disabled:cursor-not-allowed ${props.inputClass}`,
)
const inputClassComputed = computed(
  () =>
    `phone-input-number flex-1 min-w-0 text-sm min-h-[42px] pl-4 pr-4 py-2.5 border border-zinc-200 border-l-0 rounded-r-lg bg-white text-zinc-900 placeholder:text-zinc-500 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all disabled:opacity-50 disabled:cursor-not-allowed ${props.inputClass}`,
)
</script>

<template>
  <div class="flex w-full rounded-md shadow-sm">
    <select
      :value="selectedDialCode"
      :required="required"
      :disabled="disabled"
      :class="selectClass"
      class=" max-w-[95px] shrink-0"
      @change="(e) => setSelectedCode((e.target as HTMLSelectElement).value)"
    >
      <option
        v-for="item in PHONE_COUNTRY_CODES"
        :key="item.dialCode"
        :value="item.dialCode"
      >
        {{ item.dialCode }}
      </option>
    </select>
    <input
      :value="localNumber"
      type="tel"
      :required="required"
      :disabled="disabled"
      :class="inputClassComputed"
      :placeholder="t('owners.onboarding.basicInfo.phonePlaceholder', 'Number')"
      autocomplete="tel-national"
      @input="onLocalInput"
    />
  </div>
</template>

<style scoped>
.phone-input-select:focus,
.phone-input-number:focus {
  z-index: 1;
}
</style>
