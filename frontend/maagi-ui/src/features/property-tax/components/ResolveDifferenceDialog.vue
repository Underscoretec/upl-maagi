<script setup lang="ts">
/**
 * Resolving the differences of one statement row (property tax redesign P0.5a): an outcome from the list and an
 * optional note. Nothing on the tax file changes; the row's task closes.
 */
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton, DsDialog, DsField } from '@/shared/components/ds'
import { RESOLUTION_OUTCOMES, type ResolutionOutcome, type StatementRow } from '../utils/taxStatements'

const props = defineProps<{ open: boolean; row: StatementRow | null; saving?: boolean }>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  (e: 'resolve', payload: { row: StatementRow; outcome: ResolutionOutcome; note: string }): void
}>()
const { t } = useI18n()

const outcome = ref<ResolutionOutcome>('dgi_corrected')
const note = ref('')

watch(
  () => props.open,
  (o) => {
    if (o) {
      outcome.value = 'dgi_corrected'
      note.value = ''
    }
  }
)

function submit() {
  if (!props.row) return
  emit('resolve', { row: props.row, outcome: outcome.value, note: note.value.trim() })
}
</script>

<template>
  <DsDialog
    :open="open"
    :title="t('tax.statements.resolve.title')"
    :subtitle="row ? t('tax.statements.outcome.rowTitle', { position: row.position, year: row.fiscal_year }) : ''"
    testid="resolve-difference-dialog"
    :close-label="t('common.close')"
    @update:open="emit('update:open', $event)"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <fieldset>
        <legend class="text-sm font-medium text-ink">{{ t('tax.statements.resolve.outcome') }}</legend>
        <div class="mt-2 space-y-2">
          <label v-for="o in RESOLUTION_OUTCOMES" :key="o" class="flex items-start gap-2 text-sm text-secondary-700">
            <input v-model="outcome" type="radio" name="resolution-outcome" :value="o" class="mt-0.5" :data-testid="`resolve-outcome-${o}`" />
            <span>{{ t(`tax.statements.resolve.outcomes.${o}`) }}</span>
          </label>
        </div>
      </fieldset>
      <DsField :label="t('tax.statements.resolve.note')" :hint="t('tax.statements.resolve.noteHelp')">
        <textarea v-model="note" rows="3" maxlength="2000" class="w-full rounded-lg border-line text-sm" data-testid="resolve-note"></textarea>
      </DsField>
    </form>
    <template #footer>
      <DsButton variant="secondary" @click="emit('update:open', false)">{{ t('common.cancel') }}</DsButton>
      <DsButton :loading="saving" data-testid="resolve-submit" @click="submit">{{ t('tax.statements.resolve.submit') }}</DsButton>
    </template>
  </DsDialog>
</template>
