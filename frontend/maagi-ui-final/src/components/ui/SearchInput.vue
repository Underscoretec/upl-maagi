<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { Search, X } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'

interface Props {
  modelValue?: string
  placeholder?: string
  showSearchButton?: boolean
  searchButtonText?: string
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: '',
  placeholder: undefined,
  showSearchButton: true,
  searchButtonText: undefined,
})

const { t } = useTranslation()

const placeholderText = computed(() => props.placeholder || t('common.placeholders.search', 'Search...'))
const buttonText = computed(() => props.searchButtonText || t('common.buttons.search', 'Search'))

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'search': [value: string]
  'clear': []
}>()

const searchInput = ref(props.modelValue || '')
const isFocused = ref(false)

// Watch external modelValue changes
watch(
  () => props.modelValue,
  (newValue) => {
    if (newValue !== searchInput.value) {
      searchInput.value = newValue || ''
    }
  },
  { immediate: true },
)

// Auto-search debounce timer
let autoSearchTimer: ReturnType<typeof setTimeout> | null = null

// Watch internal input changes — auto-search after 4+ characters with debounce
watch(searchInput, (newValue) => {
  emit('update:modelValue', newValue)
  // Auto-trigger search after 4 characters (300ms debounce)
  if (autoSearchTimer) clearTimeout(autoSearchTimer)
  const trimmed = newValue.trim()
  if (trimmed.length >= 4) {
    autoSearchTimer = setTimeout(() => {
      emit('search', trimmed)
    }, 300)
  } else if (trimmed.length === 0) {
    // Clear search results when input is emptied
    emit('search', '')
  }
})

// Handle search
const handleSearch = () => {
  if (autoSearchTimer) clearTimeout(autoSearchTimer)
  const trimmedValue = searchInput.value.trim()
  emit('search', trimmedValue)
}

// Handle Enter key
const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Enter') {
    handleSearch()
  }
}

// Handle clear
const handleClear = () => {
  searchInput.value = ''
  emit('update:modelValue', '')
  emit('clear')
}
</script>

<template>
  <div class="relative flex-1 flex items-center gap-3" :class="props.class">
    <div class="relative flex-1 group">

      <input
        v-model="searchInput"
        type="text"
        @keydown="handleKeydown"
        @focus="isFocused = true"
        @blur="isFocused = false"
        :placeholder="placeholderText"
        :class="[
          'w-full pl-4   pr-11 py-3.5 rounded-xl border border-border/60 bg-background/95 backdrop-blur-sm text-foreground placeholder:text-muted-foreground/50 focus:outline-none focus:ring-2 focus:ring-primary/10 focus:border-primary/60 transition-all duration-200 text-sm font-medium shadow-sm  hover:border-border/80 focus:shadow-md focus:bg-background',
          isFocused ? 'pl-8' : 'pl-11'
        ]"
      />
      <button
        v-if="searchInput"
        @click="handleClear"
        class="absolute right-3 top-1/2 -translate-y-1/2 p-1.5 rounded-lg text-muted-foreground/60 hover:text-foreground hover:bg-muted/60 active:bg-muted transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:ring-offset-1"
        type="button"
        :aria-label="t('common.clearSearch', 'Clear search')"
      >
        <X class="w-3.5 h-3.5" />
      </button>
    </div>
    <!-- Search Button -->
    <button
      v-if="showSearchButton"
      @click="handleSearch"
      class="inline-flex items-center justify-center gap-2 px-5 py-3.5 rounded-xl bg-primary text-white hover:bg-primary/90 active:scale-[0.98] transition-all duration-200 text-sm font-semibold shadow-sm focus:outline-none focus:ring-2 focus:ring-primary/40 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:scale-100 whitespace-nowrap"
      type="button"
      :disabled="!searchInput.trim()"
    >
      <!-- <Search class="w-4 h-4" /> -->
      <span class="hidden sm:inline">{{ buttonText }}</span>
    </button>
  </div>
</template>

