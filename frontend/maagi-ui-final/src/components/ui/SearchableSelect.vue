<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { ChevronDown, Check, X } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'
const { t } = useTranslation()

interface Option {
  value: string
  label: string
  [key: string]: any
}

interface Props {
  modelValue?: string
  options: Option[]
  placeholder?: string
  searchPlaceholder?: string
  label?: string
  required?: boolean
  disabled?: boolean
  loading?: boolean
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: 'Select an option...',
  searchPlaceholder: 'Search...',
  required: false,
  disabled: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const isOpen = ref(false)
const searchQuery = ref('')
const dropdownRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLElement | null>(null)

const selectedOption = computed(() => {
  return props.options.find((opt) => opt.value === props.modelValue)
})

const filteredOptions = computed(() => {
  if (!searchQuery.value) return props.options
  const query = searchQuery.value.toLowerCase()
  return props.options.filter(
    (opt) =>
      opt.label.toLowerCase().includes(query) ||
      opt.value.toLowerCase().includes(query),
  )
})

const displayValue = computed(() => {
  return selectedOption.value?.label || props.placeholder
})

const handleSelect = (option: Option) => {
  emit('update:modelValue', option.value)
  isOpen.value = false
  searchQuery.value = ''
}

const handleClear = (e: Event) => {
  e.stopPropagation()
  emit('update:modelValue', '')
  searchQuery.value = ''
}

const handleClickOutside = (event: MouseEvent) => {
  if (
    dropdownRef.value &&
    !dropdownRef.value.contains(event.target as Node) &&
    triggerRef.value &&
    !triggerRef.value.contains(event.target as Node)
  ) {
    isOpen.value = false
    searchQuery.value = ''
  }
}

watch(isOpen, (open) => {
  if (open) {
    document.addEventListener('click', handleClickOutside)
    // Focus search input when dropdown opens
    setTimeout(() => {
      const searchInput = dropdownRef.value?.querySelector('input')
      searchInput?.focus()
    }, 0)
  } else {
    document.removeEventListener('click', handleClickOutside)
  }
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <div class="relative" :class="props.class">
    <label v-if="label" class="block text-sm font-medium text-foreground mb-2">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>

    <!-- Trigger Button -->
    <button
      ref="triggerRef"
      type="button"
      :disabled="disabled"
      @click="isOpen = !isOpen"
      :class="[
        'w-full flex items-center justify-between px-3 py-2 border border-zinc-200/60 rounded-md shadow-sm',
        'focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary',
        'bg-background text-foreground',
        'disabled:opacity-50 disabled:cursor-not-allowed',
        isOpen && 'ring-2 ring-primary border-primary',
      ]"
    >
      <span
        :class="[
          'flex-1 text-left truncate',
          !selectedOption && 'text-muted-foreground',
        ]"
      >
        {{ displayValue }}
      </span>
      <div class="flex items-center gap-2 ml-2">
        <button
          v-if="selectedOption && !disabled"
          @click.stop="handleClear"
          class="text-muted-foreground hover:text-foreground transition-colors"
        >
          <X class="w-4 h-4" />
        </button>
        <ChevronDown
          :class="[
            'w-4 h-4 text-muted-foreground transition-transform',
            isOpen && 'transform rotate-180',
          ]"
        />
      </div>
    </button>

    <!-- Dropdown -->
    <Transition
      enter-active-class="transition ease-out duration-200"
      enter-from-class="opacity-0 scale-95"
      enter-to-class="opacity-100 scale-100"
      leave-active-class="transition ease-in duration-150"
      leave-from-class="opacity-100 scale-100"
      leave-to-class="opacity-0 scale-95"
    >
      <div
        v-if="isOpen"
        ref="dropdownRef"
        class="absolute z-50 min-w-full w-max max-w-[min(90vw,28rem)] mt-1 bg-card border border-zinc-200/60 rounded-md shadow-lg max-h-60 overflow-hidden"
      >
        <!-- Search Input -->
        <div class="p-2 border-b border-border">
          <div class="relative">
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="searchPlaceholder"
              class="w-full pl-3 pr-3 py-1.5 text-sm border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary bg-background text-foreground"
              @click.stop
            />
          </div>
        </div>

        <!-- Options List -->
        <div class="max-h-48 overflow-y-auto">
          <div
            v-if="loading"
            class="px-3 py-4 text-sm text-muted-foreground text-center flex items-center justify-center gap-2"
          >
            <svg class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
            {{ t('common.loading', 'Loading…') }}
          </div>
          <div
            v-else-if="filteredOptions.length === 0"
            class="px-3 py-2 text-sm text-muted-foreground text-center"
          >
            {{ t('common.placeholders.noOptionsFound', 'No options found') }}
          </div>
          <button
            v-for="option in filteredOptions"
            :key="option.value"
            type="button"
            @click="handleSelect(option)"
            :class="[
              'w-full flex items-center justify-between px-3 py-2 text-sm text-left',
              'hover:bg-accent hover:text-accent-foreground transition-colors',
              'cursor-pointer',
              selectedOption?.value === option.value && 'bg-accent text-accent-foreground',
            ]"
          >
            <span class="whitespace-nowrap">{{ option.label }}</span>
            <Check
              v-if="selectedOption?.value === option.value"
              class="w-4 h-4 text-primary flex-shrink-0 ml-2"
            />
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

