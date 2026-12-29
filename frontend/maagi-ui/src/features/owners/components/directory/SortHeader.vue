<template>
  <button
    type="button"
    class="inline-flex items-center gap-1 rounded uppercase tracking-wider hover:text-gray-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
    :class="active ? 'text-gray-900' : ''"
    :aria-label="t('ownerDirectory.sort.by', { column: label })"
    :data-testid="`sort-${column}`"
    @click="emit('sort', column)"
  >
    {{ label }}
    <ArrowUpIcon v-if="active && sortOrder === 'asc'" class="h-3.5 w-3.5" aria-hidden="true" />
    <ArrowDownIcon v-else-if="active" class="h-3.5 w-3.5" aria-hidden="true" />
  </button>
</template>

<script setup lang="ts">
/** A sortable column header: the arrow shows the current direction of the active column. */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDownIcon, ArrowUpIcon } from '@heroicons/vue/20/solid'
import { SORTABLE, type SortField, type SortOrder } from '../../utils/ownerDirectory'

const props = defineProps<{ column: string; label: string; sortBy: SortField | ''; sortOrder: SortOrder }>()
const emit = defineEmits<{ (e: 'sort', column: string): void }>()
const { t } = useI18n()
const active = computed(() => props.sortBy === SORTABLE[props.column])
</script>
