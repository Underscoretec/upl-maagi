<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { RENTER_PAGE_SIZES } from '../types'

/** Rows per page, shown under the table beside "Showing …". */
const model = defineModel<number>({ required: true })

const { t } = useI18n()
</script>

<template>
  <Select :model-value="String(model)" @update:model-value="model = Number($event)">
    <SelectTrigger size="sm" class="w-auto" :aria-label="t('renters.filters.pageSize')">
      <SelectValue />
    </SelectTrigger>
    <SelectContent>
      <SelectItem v-for="size in RENTER_PAGE_SIZES" :key="size" :value="String(size)">
        {{ t('renters.filters.perPage', { count: size }) }}
      </SelectItem>
    </SelectContent>
  </Select>
</template>
