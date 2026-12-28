<script setup lang="ts">
import { Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { useExpenseSummary } from '../composables/useExpenseSummary'
import ExpenseSection from './ExpenseSection.vue'

/** What is about to be recorded, step by step, each with a way back to change it. */
const emit = defineEmits<{ edit: [step: number] }>()

const { t } = useI18n()
const sections = useExpenseSummary()
</script>

<template>
  <ExpenseSection
    :title="t('finance.create.sections.review')"
    :description="t('finance.create.sections.reviewHint')"
  >
    <div class="grid gap-4" data-testid="expense-review">
      <section
        v-for="section in sections"
        :key="section.id"
        class="grid gap-3 rounded-lg border p-3 sm:p-4"
      >
        <header class="flex items-center justify-between gap-3">
          <h3 class="text-table font-medium">{{ t(`finance.create.steps.${section.id}`) }}</h3>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            :aria-label="
              t('finance.create.editStep', { step: t(`finance.create.steps.${section.id}`) })
            "
            :data-testid="`expense-edit-${section.id}`"
            @click="emit('edit', section.step)"
          >
            <Pencil />{{ t('finance.create.edit') }}
          </Button>
        </header>
        <p v-if="section.rows.length === 0" class="text-table text-muted-foreground">
          {{ t('finance.create.nothingAdded') }}
        </p>
        <dl v-else class="grid gap-3 text-table @lg:grid-cols-2">
          <div
            v-for="item in section.rows"
            :key="item.id"
            class="grid min-w-0 gap-0.5"
            :class="item.id === 'description' && '@lg:col-span-2'"
          >
            <dt class="text-xs text-muted-foreground">{{ item.label }}</dt>
            <dd class="font-medium wrap-break-word" :data-testid="`expense-review-${item.id}`">
              {{ item.value }}
            </dd>
          </div>
        </dl>
      </section>
    </div>
  </ExpenseSection>
</template>
