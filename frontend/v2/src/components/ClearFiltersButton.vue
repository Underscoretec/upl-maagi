<script setup lang="ts">
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'

/** "Clear filters", next to a list's filters; the toolbar shows it only while one is on. */
const emit = defineEmits<{ clear: [] }>()

const { t } = useI18n()
</script>

<template>
  <Button
    variant="ghost"
    size="lg"
    class="rounded-full px-3 text-muted-foreground"
    data-testid="clear-filters"
    @click="emit('clear')"
  >
    <X />
    {{ t('common.filter.clear') }}
  </Button>
</template>
