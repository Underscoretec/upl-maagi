<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { TEAM_PAGE_SIZES } from '../types'

/** Rows per page, shown under the table beside "Showing …". */
const model = defineModel<number>({ required: true })

const { t } = useI18n()
</script>

<template>
  <Select :model-value="String(model)" @update:model-value="model = Number($event)">
    <SelectTrigger
      size="sm"
      class="w-auto"
      :aria-label="t('team.filters.pageSize')"
      data-testid="team-page-size"
    >
      <SelectValue />
    </SelectTrigger>
    <SelectContent>
      <SelectItem v-for="size in TEAM_PAGE_SIZES" :key="size" :value="String(size)">
        {{ t('team.filters.perPage', { count: size }) }}
      </SelectItem>
    </SelectContent>
  </Select>
</template>
