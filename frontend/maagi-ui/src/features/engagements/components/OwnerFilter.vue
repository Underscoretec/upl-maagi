<template>
  <div ref="root" class="relative w-full lg:w-56">
    <div
      v-if="modelValue"
      class="flex items-center justify-between gap-2 rounded-md border border-primary-300 bg-primary-50 px-3 py-2 text-sm text-primary-900"
      data-testid="owner-filter-picked"
    >
      <span class="truncate" :title="pickedName">{{ pickedName || modelValue }}</span>
      <button
        type="button"
        class="rounded text-primary-700 hover:text-primary-900 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :aria-label="t('engagements.list.clearOwner')"
        :title="t('engagements.list.clearOwner')"
        data-testid="owner-filter-clear"
        @click="clear"
      >
        <XMarkIcon class="h-4 w-4" aria-hidden="true" />
      </button>
    </div>
    <template v-else>
      <input
        v-model="query"
        type="search"
        role="combobox"
        autocomplete="off"
        :aria-label="t('engagements.list.ownerFilter')"
        :aria-expanded="open"
        aria-autocomplete="list"
        :placeholder="t('engagements.list.ownerPlaceholder')"
        class="w-full rounded-md border-gray-300 text-sm focus:ring-primary-500 focus:border-primary-500"
        data-testid="owner-filter-input"
        @input="onInput"
        @keydown.esc="open = false"
      />
      <ul
        v-if="open"
        role="listbox"
        class="absolute z-30 mt-1 w-full max-h-56 overflow-y-auto rounded-md border border-gray-200 bg-white shadow-lg text-sm"
      >
        <li v-if="results.length === 0" class="px-3 py-2 text-gray-500">{{ t('engagements.list.noOwners') }}</li>
        <li v-for="o in results" :key="o.id" role="option" :aria-selected="false">
          <button
            type="button"
            class="w-full px-3 py-2 text-left hover:bg-gray-50 focus:bg-gray-100 focus:outline-none"
            data-testid="owner-filter-result"
            @click="pick(o)"
          >
            {{ o.name }}
          </button>
        </li>
      </ul>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { ownerService } from '@/services/ownerService'
import { titledPartyName } from '@/utils/partyName'

defineProps<{ modelValue: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', id: string): void }>()

const { t } = useI18n()
const root = ref<HTMLElement | null>(null)
const query = ref('')
const open = ref(false)
const pickedName = ref('')
const results = ref<{ id: string; name: string }[]>([])
let timer: ReturnType<typeof setTimeout> | undefined
let seq = 0

function onInput() {
  clearTimeout(timer)
  const q = query.value.trim()
  if (q.length < 2) {
    results.value = []
    open.value = false
    return
  }
  timer = setTimeout(async () => {
    const mine = ++seq
    try {
      const res = await ownerService.getOwners({ search: q, limit: 10 })
      if (mine !== seq) return
      results.value = (res?.owners ?? []).map(o => ({
        id: o.id,
        name: titledPartyName(o, t) || o.email || o.id
      }))
    } catch {
      results.value = []
    }
    open.value = true
  }, 250)
}

function pick(o: { id: string; name: string }) {
  pickedName.value = o.name
  open.value = false
  results.value = []
  query.value = ''
  emit('update:modelValue', o.id)
}

function clear() {
  pickedName.value = ''
  emit('update:modelValue', '')
}

function onDocClick(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) open.value = false
}
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  clearTimeout(timer)
})
</script>
