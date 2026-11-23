<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="absolute inset-0 bg-black/30" @click="$emit('close')"></div>
    <div class="relative flex max-h-[90vh] w-full max-w-xl flex-col rounded-lg bg-white shadow-xl">
      <div class="flex items-center justify-between border-b border-gray-200 px-5 py-3">
        <div>
          <h2 class="text-sm font-semibold text-gray-900">{{ t('moveEvents.bareme.title') }}</h2>
          <p class="text-[11px] text-gray-500">{{ t('moveEvents.bareme.subtitle') }}</p>
        </div>
        <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100" @click="$emit('close')"><XMarkIcon class="h-5 w-5" /></button>
      </div>

      <div v-if="loading" class="px-5 py-8 text-center text-sm text-gray-400">{{ t('common.loading') }}</div>

      <template v-else>
        <div class="flex-1 space-y-4 overflow-y-auto px-5 py-4">
          <!-- Custom (L2) items -->
          <section>
            <h3 class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.bareme.custom') }}</h3>
            <div class="space-y-1.5">
              <div v-for="(it, i) in items" :key="i" class="flex items-center gap-2">
                <input v-model="it.code" :placeholder="t('moveEvents.bareme.codePh')" class="w-32 rounded border border-gray-300 px-2 py-1 text-xs" />
                <input v-model="it.label" :placeholder="t('moveEvents.bareme.labelPh')" class="flex-1 rounded border border-gray-300 px-2 py-1 text-xs" />
                <input v-model.number="it.amountMajor" type="number" step="any" :placeholder="t('moveEvents.bareme.amountPh')" class="w-24 rounded border border-gray-300 px-2 py-1 text-right text-xs" />
                <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-500" @click="items.splice(i, 1)"><TrashIcon class="h-4 w-4" /></button>
              </div>
            </div>
            <button type="button" class="mt-1 text-xs font-medium text-primary-600 hover:underline" @click="items.push({ code: '', label: '', amountMajor: 0 })">+ {{ t('moveEvents.bareme.add') }}</button>
          </section>

          <!-- Inherited (country pack) reference -->
          <section v-if="inherited.length">
            <h3 class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.bareme.inherited') }}</h3>
            <ul class="space-y-0.5 text-xs text-gray-500">
              <li v-for="c in inherited" :key="c.code" class="flex justify-between">
                <span>{{ c.label }} <span class="text-gray-400">({{ c.code }})</span></span>
                <span>{{ money(c.default_amount) }}</span>
              </li>
            </ul>
            <p class="mt-1 text-[11px] text-gray-400">{{ t('moveEvents.bareme.inheritedHint') }}</p>
          </section>

          <p v-if="error" class="text-xs text-red-600">{{ error }}</p>
        </div>

        <div class="flex items-center justify-between border-t border-gray-200 px-5 py-3">
          <button v-if="hasOverride" type="button" class="text-xs font-medium text-gray-500 hover:text-red-600" :disabled="busy" @click="reset">{{ t('moveEvents.bareme.reset') }}</button>
          <span v-else></span>
          <div class="flex items-center gap-2">
            <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy" @click="$emit('close')">{{ t('common.cancel') }}</button>
            <button type="button" class="btn-primary px-3 py-1.5 text-sm" :disabled="busy" @click="save">{{ t('common.save') }}</button>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { moveEventService } from '@/services/moveEventService'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import type { ChargeScheduleEditor as EditorData, ChargeScheduleItem, Money } from '@/types/moveEvent'

const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
const { t } = useI18n()

const loading = ref(true)
const busy = ref(false)
const error = ref('')
const data = ref<EditorData | null>(null)
const items = ref<Array<{ code: string; label: string; amountMajor: number }>>([])

const currency = computed(() => items.value.length || !data.value?.effective.length ? 'XOF' : (data.value?.effective[0]?.default_amount.currency || 'XOF'))
const overrideCodes = computed(() => new Set((data.value?.override ?? []).map((o) => o.code)))
// Inherited = effective items not overridden by the tenant (read-only reference).
const inherited = computed(() => (data.value?.effective ?? []).filter((e) => !overrideCodes.value.has(e.code)))
const hasOverride = computed(() => (data.value?.override?.length ?? 0) > 0)

function money(m: Money): string { return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency) }

function seed(d: EditorData): void {
  data.value = d
  items.value = d.override.map((o) => ({ code: o.code, label: o.label, amountMajor: fromMinorUnits(o.default_amount.amount, o.default_amount.currency) }))
}

async function load(): Promise<void> {
  loading.value = true
  try { seed(await moveEventService.getChargeScheduleEditor()) }
  catch (err: unknown) { error.value = errMsg(err, t('moveEvents.bareme.loadFailed')) }
  finally { loading.value = false }
}

async function save(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const payload: ChargeScheduleItem[] = items.value
      .filter((it) => it.code.trim())
      .map((it) => ({ code: it.code.trim(), label: it.label.trim(), default_amount: { amount: toMinorUnits(Number(it.amountMajor) || 0, currency.value), currency: currency.value } }))
    await moveEventService.saveChargeScheduleOverride(payload)
    emit('saved')
    emit('close')
  } catch (err: unknown) { error.value = errMsg(err, t('moveEvents.bareme.saveFailed')) }
  finally { busy.value = false }
}

async function reset(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try { await moveEventService.resetChargeScheduleOverride(); emit('saved'); emit('close') }
  catch (err: unknown) { error.value = errMsg(err, t('moveEvents.bareme.saveFailed')) }
  finally { busy.value = false }
}

function errMsg(err: unknown, fallback: string): string {
  const e = err as { response?: { data?: { message?: string } }; message?: string }
  return e?.response?.data?.message || e?.message || fallback
}

onMounted(load)
</script>
