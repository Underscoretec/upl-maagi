<template>
  <div>
    <label class="block text-sm font-medium text-gray-700 mb-1" :for="inputId">{{ label }}</label>
    <div v-if="modelValue" class="flex items-center justify-between rounded border border-gray-300 px-3 py-2 text-sm" data-testid="owner-picked">
      <span>{{ pickedName || modelValue }}</span>
      <button type="button" class="text-primary-600 text-xs" data-testid="owner-clear" @click="clear">{{ t('financial.ownerPicker.change') }}</button>
    </div>
    <template v-else>
      <input
        :id="inputId"
        v-model="query"
        type="search"
        class="input w-full"
        :placeholder="t('financial.ownerPicker.searchPlaceholder')"
        data-testid="owner-search"
        @input="onInput"
      />
      <ul v-if="results.length" class="mt-1 max-h-40 overflow-y-auto rounded border border-gray-200 bg-white text-sm" data-testid="owner-results">
        <li v-for="o in results" :key="o.id">
          <button type="button" class="w-full px-3 py-2 text-left hover:bg-gray-50" data-testid="owner-result" @click="pick(o)">{{ o.name }}</button>
        </li>
      </ul>
      <p v-else-if="searched" class="mt-1 text-xs text-gray-500">{{ t('financial.ownerPicker.none') }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ownerService } from '@/services/ownerService'

const props = defineProps<{ modelValue: string; label: string; inputId?: string; initialName?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const { t } = useI18n()
const query = ref('')
const results = ref<{ id: string; name: string }[]>([])
const pickedName = ref(props.modelValue ? props.initialName ?? '' : '')
const searched = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined

function onInput() {
  if (timer) clearTimeout(timer)
  timer = setTimeout(search, 250)
}

async function search() {
  const q = query.value.trim()
  if (q.length < 2) {
    results.value = []
    searched.value = false
    return
  }
  try {
    const res = await ownerService.getOwners({ search: q, limit: 10 })
    results.value = (res?.owners ?? []).map((o) => ({ id: o.id, name: titledPartyName(o, t) || ownerService.computeOwnerName(o) || o.email || o.id }))
  } catch {
    results.value = []
  }
  searched.value = true
}

function pick(o: { id: string; name: string }) {
  pickedName.value = o.name
  results.value = []
  emit('update:modelValue', o.id)
}

function clear() {
  pickedName.value = ''
  query.value = ''
  searched.value = false
  emit('update:modelValue', '')
}
</script>
