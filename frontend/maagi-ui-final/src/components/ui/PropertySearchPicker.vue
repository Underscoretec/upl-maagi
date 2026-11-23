<script setup lang="ts">
/**
 * Searchable property input for filter panels. Optional locked state when opened from Property Detail.
 * When permission is set and backend has returned 403 for it, shows a locked placeholder instead of the input.
 */
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Lock } from 'lucide-vue-next'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import { useRolePermissions } from '@/composables/useRolePermissions'

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    /** When true, selection is fixed (e.g. opened from Property Detail page). */
    locked?: boolean
    disabled?: boolean
    /** Permission slug (e.g. 'properties:read'). When backend returned 403, show locked state instead of input. */
    permission?: string
  }>(),
  { placeholder: '', locked: false, disabled: false, permission: undefined }
)
const { t } = useTranslation()
const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return result || fallback
}

const { isDenied, record403Permission } = useRolePermissions()
const permissionLocked = computed(() => props.permission != null && isDenied(props.permission))

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const searchQuery = ref('')
const isOpen = ref(false)
const properties = ref<Property[]>([])
const isLoading = ref(false)
const selectedProperty = ref<Property | null>(null)

const displayLabel = computed(() => {
  if (selectedProperty.value) {
    return selectedProperty.value.title || selectedProperty.value.property_code || selectedProperty.value.id
  }
  return ''
})

const fetchProperties = async () => {
  if (!searchQuery.value.trim()) {
    properties.value = []
    return
  }
  isLoading.value = true
  try {
    const res = await propertyApi.getProperties({
      search: searchQuery.value,
      page: 1,
      page_size: 20,
    })
    properties.value = res.data?.properties ?? []
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (props.permission && err?.response?.status === 403) record403Permission(props.permission)
    properties.value = []
  } finally {
    isLoading.value = false
  }
}

watch(searchQuery, () => {
  fetchProperties()
})

watch(
  () => props.modelValue,
  (id) => {
    if (!id) {
      selectedProperty.value = null
      return
    }
    const found = properties.value.find((p) => p.id === id)
    if (found) selectedProperty.value = found
    else selectedProperty.value = null
  },
  { immediate: true }
)

const select = (p: Property) => {
  emit('update:modelValue', p.id)
  selectedProperty.value = p
  searchQuery.value = ''
  isOpen.value = false
}

const clear = () => {
  emit('update:modelValue', '')
  selectedProperty.value = null
  searchQuery.value = ''
  isOpen.value = false
}
</script>

<template>
  <div class="space-y-2">
    <label class="block text-sm font-medium text-[#0F172A]">
      {{ locked ? getLabel('owners.filters.propertyLocked', 'Property (locked)') : getLabel('owners.filters.property', 'Property') }}
      <span v-if="locked" class="ml-1 inline-flex text-[#64748B]" :title="getLabel('owners.filters.propertyLockedHint', 'Filter is locked to current property')">
        <Lock class="h-3.5 w-3.5" />
      </span>
    </label>
    <!-- Permission denied: backend returned 403 for properties:read -->
    <div
      v-if="permissionLocked"
      class="flex items-center gap-2 rounded-lg border border-[#E2E8F0] bg-[#F8FAFC] px-3 py-2.5 text-sm text-[#64748B]"
    >
      <Lock class="h-4 w-4 shrink-0 text-[#94A3B8]" aria-hidden />
      <span>{{ getLabel('common.askManagerToScheduleVisit', "You don't have access to the property list. Ask your manager to schedule the visit.") }}</span>
    </div>
    <div v-else-if="locked && modelValue" class="rounded-lg border border-[#E2E8F0] bg-[#F8FAFC] px-3 py-2 text-sm text-[#475569]">
      {{ displayLabel || modelValue }}
    </div>
    <div v-else class="relative">
      <div
        v-if="!isOpen && modelValue && displayLabel"
        class="flex items-center justify-between rounded-lg border border-[#E2E8F0] bg-white px-3 py-2 text-sm"
      >
        <span class="text-[#0F172A]">{{ displayLabel }}</span>
        <button
          v-if="!disabled"
          type="button"
          class="rounded p-1 text-[#64748B] hover:bg-[#F1F5F9] hover:text-[#0F172A]"
          aria-label="Clear property"
          @click="clear"
        >
          <X class="h-4 w-4" />
        </button>
      </div>
      <template v-else>
        <div class="relative">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="placeholder || getLabel('owners.filters.searchPropertyPlaceholder', 'Search by property name or code...')"
            :disabled="disabled"
            class="w-full rounded-lg border border-[#E2E8F0] bg-white py-2 pl-9 pr-3 text-sm text-[#0F172A] placeholder:text-[#94A3B8] focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20"
            @focus="isOpen = true"
          />
        </div>
        <div
          v-if="isOpen && (searchQuery || properties.length)"
          class="absolute top-full left-0 right-0 z-10 mt-1 max-h-48 overflow-auto rounded-lg border border-[#E2E8F0] bg-white shadow-lg"
        >
          <div v-if="isLoading" class="p-3 text-center text-sm text-[#64748B]">{{ getLabel('common.labels.searching', 'Searching...') }}</div>
          <template v-else-if="!properties.length">
            <div class="p-3 text-sm text-[#64748B]">{{ getLabel('owners.filters.noPropertiesMatch', 'No properties match.') }}</div>
          </template>
          <button
            v-for="p in properties"
            :key="p.id"
            type="button"
            class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-[#0F172A] hover:bg-[#F8FAFC]"
            @click="select(p)"
          >
            {{ p.title || p.property_code || p.id }}
          </button>
        </div>
      </template>
    </div>
  </div>
</template>
