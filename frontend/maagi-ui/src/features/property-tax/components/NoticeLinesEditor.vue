<template>
  <div class="space-y-2" data-testid="notice-lines-editor">
    <div class="overflow-x-auto">
      <table class="min-w-full text-sm">
        <thead>
          <tr class="text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="py-2 pr-2">{{ t('tax.files.lines.code') }}</th>
            <th class="py-2 pr-2">{{ t('tax.files.lines.nature') }}</th>
            <th class="py-2 pr-2 text-right">{{ t('tax.files.lines.base') }}</th>
            <th class="py-2 pr-2 text-right">{{ t('tax.files.lines.rate') }}</th>
            <th class="py-2 pr-2 text-right">{{ t('tax.files.lines.amount') }}</th>
            <th class="py-2"><span class="sr-only">{{ t('tax.files.lines.remove') }}</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(line, i) in lines" :key="i" class="align-top" :data-testid="`notice-line-row-${i}`">
            <td class="w-24 py-1 pr-2">
              <DsInput
                :model-value="line.nature_code"
                size="sm"
                :list="datalistId"
                :aria-label="t('tax.files.lines.code')"
                autocomplete="off"
                :data-testid="`notice-line-code-${i}`"
                @update:model-value="(v: string) => onCode(line, v)"
              />
            </td>
            <td class="min-w-[14rem] py-1 pr-2">
              <DsInput
                v-model="line.nature_label"
                size="sm"
                :aria-label="t('tax.files.lines.nature')"
                maxlength="200"
                :data-testid="`notice-line-nature-${i}`"
              />
              <p class="mt-1 text-xs" :data-testid="`notice-line-link-${i}`">
                <DsBadge v-if="linkOf(line) === 'unmapped'" tone="warning" size="sm">{{ t('tax.files.lines.unmapped') }}</DsBadge>
                <span v-else-if="linkOf(line)" class="text-gray-500">{{ t('tax.files.lines.linkedTo', { tax: componentLabel(linkOf(line)) }) }}</span>
              </p>
            </td>
            <td class="w-36 py-1 pr-2">
              <DsInput
                :model-value="line.base"
                size="sm"
                type="number"
                min="0"
                step="1"
                inputmode="numeric"
                class="text-right tabular-nums"
                :aria-label="t('tax.files.lines.base')"
                :data-testid="`notice-line-base-${i}`"
                @update:model-value="(v: string) => setNumber(line, 'base', v)"
              />
            </td>
            <td class="w-24 py-1 pr-2">
              <DsInput
                :model-value="line.rate"
                size="sm"
                type="number"
                min="0"
                step="any"
                inputmode="decimal"
                class="text-right tabular-nums"
                :aria-label="t('tax.files.lines.rate')"
                :data-testid="`notice-line-rate-${i}`"
                @update:model-value="(v: string) => setNumber(line, 'rate', v)"
              />
            </td>
            <td class="w-40 py-1 pr-2">
              <DsInput
                :model-value="line.amount"
                size="sm"
                type="number"
                min="0"
                step="1"
                inputmode="numeric"
                class="text-right tabular-nums"
                :aria-label="t('tax.files.lines.amount')"
                :data-testid="`notice-line-amount-${i}`"
                @update:model-value="(v: string) => setAmount(line, v)"
              />
            </td>
            <td class="py-1">
              <DsIconButton
                v-if="lines.length > 1"
                :label="t('tax.files.lines.remove')"
                size="sm"
                :data-testid="`notice-line-remove-${i}`"
                @click="lines.splice(i, 1)"
              >
                <XMarkIcon class="h-4 w-4" />
              </DsIconButton>
            </td>
          </tr>
        </tbody>
      </table>
      <datalist :id="datalistId">
        <option v-for="c in natureCodes" :key="c.code" :value="c.code">{{ c.label }}</option>
      </datalist>
    </div>
    <DsButton variant="ghost" size="sm" data-testid="notice-line-add" @click="lines.push(emptyNoticeLine())">
      <template #icon><PlusIcon class="h-4 w-4" /></template>
      {{ t('tax.files.lines.add') }}
    </DsButton>
    <p class="text-xs text-gray-500">{{ t('tax.files.lines.help', { currency: currencySymbol(currency) }) }}</p>
  </div>
</template>

<script setup lang="ts">
/**
 * The lines of a tax notice as the tax authority prints them: nature code, nature, base, rate and amount.
 * The amount is computed from base × rate until the user types it. A code the country pack knows fills
 * the nature and shows the tax it is linked to; a code it does not link is kept and flagged.
 */
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PlusIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsIconButton, DsInput } from '@/shared/components/ds'
import { currencySymbol } from '@/utils/currency'
import { amountFromBase, emptyNoticeLine, findNatureCode, type NatureCode, type NoticeLineDraft } from '../utils/taxFiles'

const props = defineProps<{
  natureCodes: NatureCode[]
  currency: string
  /** Names a tax of the year (country pack label, in the page's language). */
  componentLabel: (code: string) => string
}>()
const lines = defineModel<NoticeLineDraft[]>({ required: true })
const { t } = useI18n()
const datalistId = `notice-nature-codes-${useId()}`

/** The tax a line is linked to, 'unmapped' for a code the pack does not link, '' while no code is typed. */
function linkOf(line: NoticeLineDraft): string {
  if (!line.nature_code.trim()) return ''
  return findNatureCode(props.natureCodes, line.nature_code)?.component || 'unmapped'
}

function onCode(line: NoticeLineDraft, v: string) {
  line.nature_code = v
  const known = findNatureCode(props.natureCodes, line.nature_code)
  if (known && !line.nature_label.trim()) line.nature_label = known.label
}

function parse(v: string): number | null {
  if (v === '' || v === null || v === undefined) return null
  const n = Number(v)
  return Number.isFinite(n) ? n : null
}

function setNumber(line: NoticeLineDraft, key: 'base' | 'rate', v: string) {
  line[key] = parse(v)
  if (!line.amount_edited) line.amount = amountFromBase(line.base, line.rate)
}

function setAmount(line: NoticeLineDraft, v: string) {
  line.amount = parse(v)
  line.amount_edited = line.amount !== null
}
</script>
