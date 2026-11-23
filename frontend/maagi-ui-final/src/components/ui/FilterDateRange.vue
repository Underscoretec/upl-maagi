<script setup lang="ts">
/**
 * Date range filter using the custom DatePicker component (From / To).
 */
import { ref, watch, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar } from 'lucide-vue-next'
import DatePicker from '@/components/ui/DatePicker.vue'

export interface DateRangeValue {
  from?: string // YYYY-MM-DD
  to?: string   // YYYY-MM-DD
}

const props = withDefaults(
  defineProps<{
    modelValue?: DateRangeValue | null
    label?: string
    disabled?: boolean
    fromPlaceholder?: string
    toPlaceholder?: string
  }>(),
  {
    label: 'Joined date',
    disabled: false,
    fromPlaceholder: '',
    toPlaceholder: '',
  }
)
const { t } = useTranslation()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return result || fallback
}

const emit = defineEmits<{
  'update:modelValue': [value: DateRangeValue | null]
}>()

const from = ref<string>(props.modelValue?.from ?? '')
const to = ref<string>(props.modelValue?.to ?? '')

const hasActive = computed(() => !!(from.value || to.value))

const commit = () => {
  if (!from.value && !to.value) {
    emit('update:modelValue', null)
    return
  }
  emit('update:modelValue', {
    from: from.value || undefined,
    to: to.value || undefined,
  })
}

watch([from, to], () => commit())

watch(
  () => props.modelValue,
  (v) => {
    from.value = v?.from ?? ''
    to.value = v?.to ?? ''
  },
  { immediate: true }
)
</script>

<template>
  <div class="space-y-3">
    <label class="block text-sm font-medium text-[#0F172A]">
      <span class="inline-flex items-center gap-1.5">
        <Calendar class="h-4 w-4 text-[#64748B]" />
        {{ label }}
      </span>
    </label>
    <div class="grid grid-cols-2 gap-2">
      <DatePicker
        v-model="from"
        :placeholder="fromPlaceholder || getLabel('common.labels.from', 'From')"
        :disabled="disabled"
        size="sm"
        class="w-full"
      />
      <DatePicker
        v-model="to"
        :min="from || undefined"
        :placeholder="toPlaceholder || getLabel('common.labels.to', 'To')"
        :disabled="disabled"
        size="sm"
        class="w-full"
      />
    </div>
  </div>
</template>
