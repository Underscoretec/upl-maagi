<!--
  ConfigOwnerReviewRulesPanel — which generated owner statements wait for review
  (agency setting statements.owner.review_rules). The others are finalized as
  ready to send; sending always stays manual.
-->
<template>
  <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="cfg-owner-review-rules-panel">
    <div class="border-b border-gray-100 px-5 py-4">
      <h3 class="text-[15px] font-semibold text-gray-900">{{ t('ownerStatements.rules.title') }}</h3>
      <p class="text-xs text-gray-500">{{ t('ownerStatements.rules.description') }}</p>
    </div>

    <div v-if="loading" class="py-8 text-center"><div class="mx-auto h-6 w-6 animate-spin rounded-full border-b-2 border-primary-600"></div></div>

    <fieldset v-else class="space-y-1 px-5 py-4">
      <legend class="sr-only">{{ t('ownerStatements.rules.title') }}</legend>
      <label for="rr-owes" class="flex min-h-[40px] items-center gap-3 text-sm text-gray-800">
        <input id="rr-owes" v-model="rules.owner_owes_agency" type="checkbox" class="h-4 w-4 text-primary-600" />
        {{ t('ownerStatements.rules.ownerOwes') }}
      </label>
      <div class="flex min-h-[40px] flex-wrap items-center gap-3 text-sm text-gray-800">
        <input id="rr-change" v-model="netChangeOn" type="checkbox" class="h-4 w-4 text-primary-600" />
        <label for="rr-change">{{ t('ownerStatements.rules.netChange') }}</label>
        <input
          v-model.number="netChangePercent"
          type="number"
          min="1"
          max="1000"
          :disabled="!netChangeOn"
          :aria-label="t('ownerStatements.rules.netChange')"
          class="h-9 w-20 rounded-md border border-gray-300 px-2 text-sm disabled:bg-gray-100"
          data-testid="rr-change-percent"
        />
        <span>{{ t('ownerStatements.rules.netChangeUnit') }}</span>
      </div>
      <label for="rr-held" class="flex min-h-[40px] items-center gap-3 text-sm text-gray-800">
        <input id="rr-held" v-model="rules.held_or_adjusted" type="checkbox" class="h-4 w-4 text-primary-600" />
        {{ t('ownerStatements.rules.heldOrAdjusted') }}
      </label>
      <label for="rr-norent" class="flex min-h-[40px] items-center gap-3 text-sm text-gray-800">
        <input id="rr-norent" v-model="rules.no_rent" type="checkbox" class="h-4 w-4 text-primary-600" />
        {{ t('ownerStatements.rules.noRent') }}
      </label>
      <label for="rr-always" class="flex min-h-[40px] items-center gap-3 text-sm text-gray-800">
        <input id="rr-always" v-model="rules.always" type="checkbox" class="h-4 w-4 text-primary-600" data-testid="rr-always" />
        {{ t('ownerStatements.rules.always') }}
      </label>
    </fieldset>

    <div class="flex items-center justify-end gap-3 border-t border-gray-100 px-5 py-3">
      <span v-if="saved" class="text-sm text-green-600">{{ t('ownerStatements.rules.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" role="alert">{{ error }}</span>
      <button
        type="button"
        class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty"
        data-testid="rr-save"
        @click="save"
      >{{ t('ownerStatements.rules.save') }}</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi } from '@/services/configApi'

const emit = defineEmits<{ (e: 'saved'): void }>()
const { t } = useI18n()

const KEY = 'statements.owner.review_rules'

interface ReviewRules {
  owner_owes_agency: boolean
  net_change_percent: number
  held_or_adjusted: boolean
  no_rent: boolean
  always: boolean
}
const DEFAULTS: ReviewRules = { owner_owes_agency: true, net_change_percent: 30, held_or_adjusted: true, no_rent: false, always: false }

const rules = reactive<ReviewRules>({ ...DEFAULTS })
const loadedJson = ref(JSON.stringify(DEFAULTS))
const netChangeOn = ref(true)
const netChangePercent = ref(30)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

function current(): ReviewRules {
  return { ...rules, net_change_percent: netChangeOn.value ? Math.max(1, Number(netChangePercent.value) || 30) : 0 }
}
const isDirty = computed(() => JSON.stringify(current()) !== loadedJson.value)

function apply(v: Partial<ReviewRules>) {
  Object.assign(rules, DEFAULTS, v)
  netChangeOn.value = rules.net_change_percent > 0
  netChangePercent.value = rules.net_change_percent > 0 ? rules.net_change_percent : 30
  loadedJson.value = JSON.stringify(current())
}

async function load() {
  try {
    const eff = await configApi.getEffective()
    const raw = eff.knobs.find((k) => k.key === KEY)?.value
    const value = typeof raw === 'string' ? JSON.parse(raw) : raw
    apply(value && typeof value === 'object' ? (value as Partial<ReviewRules>) : {})
  } catch {
    error.value = t('ownerStatements.rules.loadError')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function save() {
  const reason = await requestChangeReason({ kind: 'save', summary: t('ownerStatements.rules.changeSummary') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const value = current()
    await configApi.setKnob(KEY, value, reason)
    apply(value)
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch {
    error.value = t('ownerStatements.rules.saveError')
  } finally {
    saving.value = false
  }
}
</script>
