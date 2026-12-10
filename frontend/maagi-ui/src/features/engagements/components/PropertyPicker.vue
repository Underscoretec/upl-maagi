<template>
  <div ref="root" class="relative">
    <label :for="inputId" class="block text-sm font-medium text-gray-700 mb-1">
      {{ t('engagements.property') }} <span aria-hidden="true">*</span>
    </label>
    <div class="relative">
      <input
        :id="inputId"
        v-model="query"
        type="text"
        role="combobox"
        autocomplete="off"
        aria-autocomplete="list"
        :aria-expanded="open"
        :aria-controls="listId"
        :aria-activedescendant="open && filtered[active] ? `${listId}-${active}` : undefined"
        :aria-invalid="invalid || undefined"
        :disabled="disabled"
        :placeholder="t('engagements.propertySearchPlaceholder')"
        class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-9 disabled:bg-gray-50 disabled:text-gray-600"
        @focus="open = true"
        @input="onInput"
        @keydown.down.prevent="move(1)"
        @keydown.up.prevent="move(-1)"
        @keydown.enter="onEnter"
        @keydown.esc="open = false"
      />
      <button
        v-if="modelValue && !disabled"
        type="button"
        class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500 rounded"
        :aria-label="t('engagements.clearProperty')"
        @click="clear"
      >
        <XMarkIcon class="h-4 w-4" aria-hidden="true" />
      </button>
    </div>

    <ul
      v-show="open && !disabled"
      :id="listId"
      role="listbox"
      class="absolute z-30 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-72 overflow-y-auto"
    >
      <li v-if="loading" class="px-4 py-3 text-sm text-gray-500">{{ t('common.loading') }}</li>
      <li v-else-if="filtered.length === 0" class="px-4 py-3 text-sm text-gray-500">
        {{ t('engagements.noProperties') }}
      </li>
      <li
        v-for="(option, i) in filtered"
        :id="`${listId}-${i}`"
        :key="option.id"
        role="option"
        :aria-selected="option.id === modelValue"
        class="px-4 py-2.5 cursor-pointer border-b border-gray-100 last:border-b-0"
        :class="i === active ? 'bg-blue-50' : 'hover:bg-gray-50'"
        @mousedown.prevent="select(option)"
        @mousemove="active = i"
      >
        <div class="text-sm font-medium text-gray-900">{{ option.title }}</div>
        <div v-if="option.subtitle" class="text-xs text-gray-500">{{ option.subtitle }}</div>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon } from '@heroicons/vue/24/outline'

export interface PropertyOption {
  id: string
  title: string
  subtitle: string
  ownerId?: string
  ownerName?: string
}

const props = defineProps<{
  modelValue: string
  options: PropertyOption[]
  loading?: boolean
  disabled?: boolean
  invalid?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', id: string): void
  (e: 'select', option: PropertyOption | null): void
}>()

const { t } = useI18n()
const uid = Math.random().toString(36).slice(2, 8)
const inputId = `engagement-property-${uid}`
const listId = `engagement-property-list-${uid}`

const root = ref<HTMLElement | null>(null)
const query = ref('')
const open = ref(false)
const active = ref(0)

const selected = computed(() => props.options.find(o => o.id === props.modelValue) || null)

// Keep the text in sync with the selection (also when it is set from outside).
watch(
  [() => props.modelValue, () => props.options],
  () => {
    if (selected.value) query.value = selected.value.title
    else if (!props.modelValue) query.value = ''
  },
  { immediate: true }
)

const filtered = computed(() => {
  const q = query.value.toLowerCase().trim()
  // While the text equals the selection, show the full list so it can be changed.
  if (!q || (selected.value && q === selected.value.title.toLowerCase())) return props.options.slice(0, 20)
  return props.options
    .filter(o => matchesSearch(`${o.title} ${o.subtitle} ${o.ownerName || ''}`, q))
    .slice(0, 20)
})

function onInput() {
  open.value = true
  active.value = 0
}

function move(delta: number) {
  open.value = true
  const n = filtered.value.length
  if (n === 0) return
  active.value = (active.value + delta + n) % n
}

function onEnter(e: KeyboardEvent) {
  if (!open.value) return
  const option = filtered.value[active.value]
  if (option) {
    e.preventDefault()
    select(option)
  }
}

function select(option: PropertyOption) {
  query.value = option.title
  open.value = false
  emit('update:modelValue', option.id)
  emit('select', option)
}

function clear() {
  query.value = ''
  emit('update:modelValue', '')
  emit('select', null)
}

function onDocClick(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) open.value = false
}

onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
</script>
