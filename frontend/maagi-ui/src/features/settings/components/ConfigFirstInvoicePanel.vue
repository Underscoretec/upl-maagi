<template>
  <div class="grid grid-cols-1 xl:grid-cols-[1fr_380px] gap-6" data-testid="cfg-first-invoice-panel">
    <!-- ───────────────────────── Editor ───────────────────────── -->
    <section class="bg-white border border-gray-200 rounded-2xl shadow-sm self-start flex flex-col">
      <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
        <span class="w-9 h-9 rounded-xl bg-indigo-50 text-indigo-600 flex items-center justify-center flex-shrink-0">
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M7 2.5h7l4 4v15H7z" /><path d="M14 2.5v4h4" /><path d="M10 13h5M10 16h5" /></svg>
        </span>
        <div class="min-w-0">
          <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.firstInvoice.title') }}</h3>
          <p class="text-xs text-gray-500">{{ t('configuration.firstInvoice.subtitle') }}</p>
        </div>
        <!-- Provenance badge: reflects the SAVED config (custom override vs recommended defaults). -->
        <span v-if="!loading" class="ml-auto inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium flex-shrink-0"
          :class="hasCustom ? 'bg-indigo-50 text-indigo-700' : 'bg-gray-100 text-gray-600'" data-testid="cfg-fi-badge">
          <svg v-if="hasCustom" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M4 20h4L18.5 9.5a2.1 2.1 0 0 0-3-3L5 17v3z" /></svg>
          <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M5 13l4 4L19 7" /></svg>
          {{ hasCustom ? t('configuration.firstInvoice.badge.customized') : t('configuration.firstInvoice.badge.default') }}
        </span>
      </div>

      <div v-if="loading" class="py-10 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

      <div v-else class="px-5 py-2 flex-1">
        <!-- Lease type -->
        <div class="grid grid-cols-[180px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label class="text-sm font-medium text-gray-700 pt-1.5">{{ t('configuration.firstInvoice.leaseType.label') }}</label>
          <div>
            <div class="inline-flex gap-2">
              <button v-for="lt in (['residential','commercial'] as const)" :key="lt" type="button" :data-testid="`cfg-fi-type-${lt}`"
                class="rounded-lg border px-4 py-2 text-sm font-medium"
                :class="leaseType === lt ? 'border-primary-600 bg-primary-50 text-primary-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
                @click="leaseType = lt">{{ t(`configuration.firstInvoice.leaseType.${lt}`) }}</button>
            </div>
            <p class="mt-1.5 text-xs text-gray-500">{{ t(`configuration.firstInvoice.leaseTypeHelp.${leaseType}`) }}</p>
          </div>
        </div>

        <!-- Registration track (residential only — drives the <500k composition) -->
        <div v-if="leaseType === 'residential'" class="grid grid-cols-[180px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label class="text-sm font-medium text-gray-700 pt-1.5 inline-flex items-center gap-1.5">
            {{ t('configuration.firstInvoice.track.label') }}
            <span class="text-gray-400" :title="t('configuration.firstInvoice.track.help')"><svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg></span>
          </label>
          <div>
            <div class="inline-flex gap-2">
              <button v-for="tk in (['enregistrement','legalisation'] as const)" :key="tk" type="button" :data-testid="`cfg-fi-track-${tk}`"
                class="rounded-lg border px-4 py-2 text-sm font-medium"
                :class="track === tk ? 'border-primary-600 bg-primary-50 text-primary-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
                @click="track = tk">{{ t(`configuration.firstInvoice.track.${tk}`) }}</button>
            </div>
            <p class="mt-1.5 text-xs text-gray-500">{{ t('configuration.firstInvoice.track.help') }}</p>
          </div>
        </div>

        <!-- Security deposit -->
        <div class="grid grid-cols-[180px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label for="fi-deposit" class="text-sm font-medium text-gray-700 pt-2 inline-flex items-center gap-1.5">
            {{ t('configuration.firstInvoice.deposit') }}
            <span class="text-gray-400" :title="t('configuration.firstInvoice.depositHelp')"><svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg></span>
          </label>
          <div>
            <div class="inline-flex items-stretch rounded-lg border border-gray-300 overflow-hidden">
              <input id="fi-deposit" v-model.number="deposit" type="number" min="0" max="12" data-testid="cfg-fi-deposit"
                class="w-16 px-3 py-2 text-sm text-center border-0 focus:ring-0" />
              <div class="flex flex-col border-l border-gray-200">
                <button type="button" class="px-2 flex-1 text-gray-400 hover:text-gray-700 text-[10px] leading-none" @click="step('deposit', 1)">▲</button>
                <button type="button" class="px-2 flex-1 text-gray-400 hover:text-gray-700 text-[10px] leading-none border-t border-gray-200" @click="step('deposit', -1)">▼</button>
              </div>
            </div>
            <span class="ml-2 text-sm text-gray-500">{{ t('configuration.firstInvoice.months') }}</span>
            <p class="mt-1 text-xs text-gray-500">{{ t('configuration.firstInvoice.depositHelp') }}</p>
          </div>
        </div>

        <!-- Advance rent -->
        <div class="grid grid-cols-[180px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label for="fi-advance" class="text-sm font-medium text-gray-700 pt-2 inline-flex items-center gap-1.5">
            {{ t('configuration.firstInvoice.advance') }}
            <span class="text-gray-400" :title="t('configuration.firstInvoice.advanceHelp')"><svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg></span>
          </label>
          <div>
            <div class="inline-flex items-stretch rounded-lg border border-gray-300 overflow-hidden">
              <input id="fi-advance" v-model.number="advance" type="number" min="0" max="12" data-testid="cfg-fi-advance"
                class="w-16 px-3 py-2 text-sm text-center border-0 focus:ring-0" />
              <div class="flex flex-col border-l border-gray-200">
                <button type="button" class="px-2 flex-1 text-gray-400 hover:text-gray-700 text-[10px] leading-none" @click="step('advance', 1)">▲</button>
                <button type="button" class="px-2 flex-1 text-gray-400 hover:text-gray-700 text-[10px] leading-none border-t border-gray-200" @click="step('advance', -1)">▼</button>
              </div>
            </div>
            <span class="ml-2 text-sm text-gray-500">{{ t('configuration.firstInvoice.months') }}</span>
            <p class="mt-1 text-xs text-gray-500">{{ t('configuration.firstInvoice.advanceHelp') }}</p>
          </div>
        </div>

        <!-- Included fees: label + description + calculation rule + live amount. A fee that can't apply to
             the simulated lease (e.g. commercial-only key money on a residential lease) is greyed, not
             interactive, and never shows as selected. -->
        <div class="grid grid-cols-[180px_1fr] gap-4 items-start py-3.5">
          <label class="text-sm font-medium text-gray-700 pt-0.5">{{ t('configuration.firstInvoice.fees') }}</label>
          <div>
            <p v-if="!includedFees.length && !addableFees.length" class="text-sm text-gray-400 py-1">{{ t('configuration.renewal.noFees', 'No fees in the catalog yet.') }}</p>
            <!-- Included (country-default) fees -->
            <div v-for="fee in includedFees" :key="fee.code" class="grid grid-cols-[18px_1fr_auto] items-start gap-2.5 py-2 border-b border-gray-50 last:border-0"
              :class="{ 'opacity-45': !feeApplicableHere(fee.code) }">
              <input v-if="feeApplicableHere(fee.code)" type="checkbox" :checked="selectedFees.has(fee.code)" :data-testid="`cfg-fi-fee-${fee.code}`"
                class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 cursor-pointer" @change="toggleFee(fee.code)" />
              <span v-else class="mt-0.5 h-4 w-4 flex items-center justify-center text-gray-300" :data-testid="`cfg-fi-fee-${fee.code}-na`">–</span>
              <div class="min-w-0">
                <div class="text-sm text-gray-900">{{ feeLabel(fee.code) }}</div>
                <div class="text-xs text-gray-500 leading-tight">{{ feeDesc(fee.code) }}</div>
              </div>
              <div class="text-right">
                <div v-if="feeApplied(fee.code)" class="text-sm font-medium text-gray-900 tabular-nums">{{ money(feeAmount(fee.code)) }}</div>
                <div v-else-if="feeApplicableHere(fee.code) && feeIsOperator(fee.code)" class="text-xs text-indigo-500">{{ t('configuration.firstInvoice.rule.enterInPreview') }}</div>
                <div v-else-if="!feeApplicableHere(fee.code)" class="text-xs text-gray-400">{{ t('configuration.firstInvoice.notApplicable') }}</div>
                <div v-else class="text-sm text-gray-300">—</div>
                <div class="text-[11px] text-gray-400">{{ ruleText(fee.code) }}</div>
              </div>
            </div>
            <!-- Optional fees (off by default) -->
            <div v-if="addableFees.length" class="pt-2">
              <button type="button" data-testid="cfg-fi-addfee" class="inline-flex items-center gap-1 text-xs font-medium text-primary-600 hover:text-primary-700" @click="showOptional = !showOptional">
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path :d="showOptional ? 'M5 12h14' : 'M12 5v14M5 12h14'" /></svg>
                {{ showOptional ? t('configuration.firstInvoice.hideOptional') : t('configuration.firstInvoice.addFee', { n: addableFees.length }) }}
              </button>
              <div v-if="showOptional" class="mt-1">
                <div v-for="fee in addableFees" :key="fee.code" class="grid grid-cols-[18px_1fr_auto] items-start gap-2.5 py-2 border-b border-gray-50 last:border-0">
                  <input type="checkbox" :checked="selectedFees.has(fee.code)" :data-testid="`cfg-fi-fee-${fee.code}`"
                    class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 cursor-pointer" @change="toggleFee(fee.code)" />
                  <div class="min-w-0">
                    <div class="text-sm text-gray-900">{{ feeLabel(fee.code) }}</div>
                    <div class="text-xs text-gray-500 leading-tight">{{ feeDesc(fee.code) }}</div>
                  </div>
                  <div class="text-right text-[11px] text-gray-400">{{ ruleText(fee.code) }}</div>
                </div>
              </div>
            </div>
            <p class="mt-2 text-xs text-gray-500">{{ t('configuration.firstInvoice.feesHelp') }}</p>
          </div>
        </div>

        <p class="text-xs text-gray-400 mt-2 leading-relaxed">{{ t('configuration.firstInvoice.appliesNote') }}</p>
      </div>

      <!-- Footer actions -->
      <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-between gap-3">
        <button type="button" class="inline-flex items-center gap-2 rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
          :disabled="saving || loading || !hasCustom" data-testid="cfg-fi-reset" @click="reset">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 1 0 2.6-6.4M3 4v4h4" /></svg>
          {{ t('configuration.firstInvoice.reset') }}
        </button>
        <div class="flex items-center gap-3">
          <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-fi-saved">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
          <span v-if="error" class="text-sm text-red-600">{{ error }}</span>
          <button type="button" class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
            :disabled="saving || loading || !isDirty" data-testid="cfg-fi-save" @click="save">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
            {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
          </button>
        </div>
      </div>
    </section>

    <!-- ───────────────────────── Rail ───────────────────────── -->
    <aside class="self-start space-y-4">
      <!-- How it works -->
      <div class="bg-[#EEF4FF] border border-[#DCE8FF] rounded-2xl p-4">
        <div class="flex items-center gap-2 mb-1.5">
          <svg class="w-4 h-4 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.firstInvoice.howItWorks.title') }}</span>
        </div>
        <p class="text-xs text-gray-600 leading-relaxed">{{ t('configuration.firstInvoice.howItWorks.body') }}</p>
      </div>

      <!-- Billing timeline (example) -->
      <div class="bg-white border border-gray-200 rounded-2xl shadow-sm p-4">
        <div class="flex items-center gap-2 mb-0.5">
          <svg class="w-4 h-4 text-gray-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4.5" width="18" height="16" rx="2" /><path d="M3 9h18M8 3v3M16 3v3" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.firstInvoice.timeline.title') }}</span>
        </div>
        <p class="text-xs text-gray-500 mb-3">{{ t('configuration.firstInvoice.timeline.forLease', { date: fmt(timeline.start) }) }}</p>
        <ol class="relative border-l-2 border-gray-100 ml-1.5 space-y-4">
          <li class="pl-4 relative">
            <span class="absolute -left-[9px] top-1 w-3.5 h-3.5 rounded-full border-2 border-gray-300 bg-white"></span>
            <p class="text-sm font-semibold text-gray-900">{{ fmt(timeline.start) }}</p>
            <p class="text-[13px] text-gray-700">{{ t('configuration.firstInvoice.timeline.signed') }}</p>
            <p class="text-xs text-gray-400">{{ t(advance > 0 ? 'configuration.firstInvoice.timeline.signedDetail' : 'configuration.firstInvoice.timeline.signedDetailNoAdvance', { deposit, advance }) }}</p>
          </li>
          <li v-if="advance > 0" class="pl-4 relative">
            <span class="absolute -left-[9px] top-1 w-3.5 h-3.5 rounded-full border-2 border-gray-300 bg-white"></span>
            <p class="text-sm font-semibold text-gray-900">{{ fmt(timeline.periodStart) }}</p>
            <p class="text-[13px] text-gray-700">{{ t('configuration.firstInvoice.timeline.periodStart') }}</p>
            <p class="text-xs text-gray-400">{{ t('configuration.firstInvoice.timeline.periodStartDetail') }}</p>
          </li>
          <li class="pl-4 relative">
            <span class="absolute -left-[10px] top-0.5 w-4 h-4 rounded-full bg-green-500 flex items-center justify-center">
              <svg class="w-2.5 h-2.5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3.5"><path d="M5 13l4 4L19 7" /></svg>
            </span>
            <div class="rounded-lg bg-green-50 -ml-1 px-2.5 py-1.5">
              <p class="text-sm font-semibold text-green-800" data-testid="cfg-fi-nextdue">{{ fmt(timeline.nextDue) }}</p>
              <p class="text-[13px] text-green-700">{{ t('configuration.firstInvoice.timeline.nextDue') }}</p>
              <p class="text-xs text-green-600/80">{{ t('configuration.firstInvoice.timeline.nextDueDetail') }}</p>
            </div>
          </li>
        </ol>
      </div>

      <!-- First invoice preview -->
      <div class="bg-white border border-gray-200 rounded-2xl shadow-sm p-4">
        <div class="flex items-center gap-2 mb-3 flex-wrap">
          <svg class="w-4 h-4 text-gray-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M7 2.5h7l4 4v15H7z" /><path d="M14 2.5v4h4" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.firstInvoice.previewHeading') }}</span>
          <span v-if="isDirty" class="inline-flex items-center rounded-full bg-amber-100 text-amber-700 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide" data-testid="cfg-fi-unsaved">{{ t('configuration.firstInvoice.unsaved') }}</span>
          <div class="ml-auto flex items-center gap-3">
            <label class="flex items-center gap-1.5 text-xs text-gray-500">
              {{ t('configuration.firstInvoice.sim.term') }}
              <input v-model.number="termMonths" type="number" min="1" max="120" data-testid="cfg-fi-term"
                class="w-16 rounded-md border border-gray-300 px-2 py-1 text-xs bg-white focus:border-primary-500 focus:ring-primary-500" />
            </label>
            <label class="flex items-center gap-1.5 text-xs text-gray-500">
              {{ t('configuration.firstInvoice.sampleRent') }}
              <input v-model="sampleRent" type="number" min="0" data-testid="cfg-fi-sample-rent"
                class="w-24 rounded-md border border-gray-300 px-2 py-1 text-xs bg-white focus:border-primary-500 focus:ring-primary-500" @input="schedulePreview" />
            </label>
          </div>
        </div>

        <!-- Per-fee sim inputs: stamp page count, monthly charges amount, negotiated key money -->
        <div v-if="inputFees.length" class="mb-3 rounded-lg bg-indigo-50/60 border border-indigo-100 p-2.5 space-y-2" data-testid="cfg-fi-operator-inputs">
          <div v-for="f in inputFees" :key="f.code" class="flex items-center justify-between gap-2">
            <label :for="`sim-${f.code}`" class="text-xs font-medium text-gray-700">{{ f.label }}</label>
            <div class="flex items-center gap-1.5">
              <input :id="`sim-${f.code}`" v-model.number="simInputs[f.code]" type="number" min="0" :data-testid="`cfg-fi-operator-${f.code}`"
                class="w-24 rounded-md border border-gray-300 px-2 py-1 text-xs text-right bg-white focus:border-primary-500 focus:ring-primary-500"
                @input="f.mode !== 'operator' && schedulePreview()" />
              <span class="text-[11px] text-gray-400 w-14">{{ f.mode === 'quantity' ? f.hint : (f.mode === 'amount' ? f.hint : (preview?.currency || 'XOF')) }}</span>
            </div>
          </div>
        </div>

        <div v-if="previewLoading" class="py-8 text-center"><div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div></div>
        <template v-else-if="previewRows.length">
          <table class="w-full text-sm">
            <tbody>
              <tr
                v-for="row in displayRows" :key="row.code" class="border-b border-dashed border-[#E6EBF5]"
                :class="{ 'bg-indigo-50/60': dragOverCode === row.code && dragCode !== row.code, 'opacity-50': dragCode === row.code }"
                :draggable="row.orderable" :data-testid="`cfg-fi-line-${row.code}`"
                @dragstart="onDragStart(row.code, $event)" @dragover="onDragOver(row.code, $event)"
                @drop="onDrop(row.code, $event)" @dragend="onDragEnd"
              >
                <td class="py-1.5 pr-1 w-5 text-gray-300" :class="{ 'cursor-grab': row.orderable }">
                  <span v-if="row.orderable" :title="t('configuration.firstInvoice.lineOrder.dragHandle')" aria-hidden="true">⠿</span>
                </td>
                <td class="py-1.5 text-gray-700">{{ row.label }}</td>
                <td class="py-1.5 text-right tabular-nums font-medium text-gray-900">{{ money(row.amount) }}</td>
                <td class="py-1.5 pl-2 w-14 whitespace-nowrap text-right">
                  <template v-if="row.orderable">
                    <button type="button" :data-testid="`cfg-fi-line-up-${row.code}`" class="px-1 text-gray-500 hover:text-gray-900 disabled:opacity-25"
                      :disabled="orderIndex(row.code) <= 0" :aria-label="t('configuration.firstInvoice.lineOrder.moveUp', { label: row.label })"
                      @click="moveRow(row.code, -1)">▲</button>
                    <button type="button" :data-testid="`cfg-fi-line-down-${row.code}`" class="px-1 text-gray-500 hover:text-gray-900 disabled:opacity-25"
                      :disabled="orderIndex(row.code) >= orderedCodes.length - 1" :aria-label="t('configuration.firstInvoice.lineOrder.moveDown', { label: row.label })"
                      @click="moveRow(row.code, 1)">▼</button>
                  </template>
                </td>
              </tr>
              <tr class="border-t-2 border-[#C6D3F6]">
                <td></td>
                <td class="pt-2.5 font-bold text-gray-900">{{ t('configuration.firstInvoice.total') }}</td>
                <td class="pt-2.5 text-right tabular-nums font-bold text-primary-700" data-testid="cfg-fi-total">{{ money(previewTotal) }}</td>
                <td></td>
              </tr>
            </tbody>
          </table>
          <!-- Line order: drag rows or use the arrows, then save (persisted as billing.first_payment.line_order). -->
          <div class="mt-3 rounded-lg bg-gray-50 border border-gray-100 p-2.5" data-testid="cfg-fi-line-order">
            <p class="text-[11px] text-gray-500 leading-relaxed">{{ t('configuration.firstInvoice.lineOrder.hint') }}</p>
            <div class="mt-2 flex flex-wrap items-center gap-2">
              <button type="button" data-testid="cfg-fi-order-save" class="rounded-md bg-primary-600 px-3 py-1 text-xs font-medium text-white hover:bg-primary-700 disabled:opacity-40"
                :disabled="!orderDirty || orderSaving" @click="saveLineOrder">{{ t('configuration.firstInvoice.lineOrder.save') }}</button>
              <button type="button" data-testid="cfg-fi-order-reset" class="rounded-md border border-gray-300 bg-white px-3 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
                :disabled="!hasCustomOrder || orderSaving" @click="resetLineOrder">{{ t('configuration.firstInvoice.lineOrder.reset') }}</button>
              <span v-if="orderDirty" class="text-[11px] text-amber-700">{{ t('configuration.firstInvoice.lineOrder.unsaved') }}</span>
              <span v-else-if="orderSaved" class="text-[11px] text-green-600">{{ t('configuration.firstInvoice.lineOrder.saved') }}</span>
              <span v-if="orderError" class="text-[11px] text-red-600" role="alert">{{ orderError }}</span>
            </div>
            <p class="sr-only" role="status" aria-live="polite" data-testid="cfg-fi-order-live">{{ orderAnnouncement }}</p>
          </div>
          <p class="mt-3 text-[11px] text-gray-500 leading-relaxed">{{ t('configuration.firstInvoice.previewNote') }}</p>
        </template>
        <p v-else class="py-6 text-center text-xs text-gray-400">{{ t('configuration.firstInvoice.rulesOnly') }}</p>
      </div>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, nextTick, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { configApi, type FirstInvoicePreview, type PreviewFeeRule } from '@/services/configApi'
import { leaseDefaultsApi, type EffectiveFee } from '@/services/leaseDefaultsApi'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { requestChangeReason } from '@/composables/useChangeReason'
import {
  LINE_ORDER_KEY,
  applyLineOrder,
  buildLineOrderValue,
  isOrderableLineCode,
  moveLine,
  orderableCodes,
  parseLineOrder,
  reorderLines,
  resetLineOrderValue,
  sameOrder,
} from '../utils/firstInvoiceLineOrder'

const { t, locale } = useI18n()

// ── Saved composition (shared across lease types — see per-type follow-up) ──
const deposit = ref<number>(2)
const advance = ref<number>(1)
const selectedFees = ref<Set<string>>(new Set())
const catalog = ref<EffectiveFee[]>([])

// ── Preview simulation params (not saved config) ──
const leaseType = ref<'residential' | 'commercial'>('residential')
const track = ref<'enregistrement' | 'legalisation'>('enregistrement')
const sampleRent = ref<string>('250000')

// ── Billing cadence (for the example timeline) ──
const cadence = reactive({ dueDay: 1, frequency: 'monthly' })

const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const preview = ref<FirstInvoicePreview | null>(null)
const previewLoading = ref(false)
let previewTimer: ReturnType<typeof setTimeout> | undefined

// Saved baseline (for dirty-tracking) + per-field provenance (for the badge / reset eligibility).
let loadedFp = { deposit: 2, advance: 1, fees: [] as string[] }
const origins = reactive<{ deposit: string; advance: string; fees: string }>({ deposit: 'inherited', advance: 'inherited', fees: 'inherited' })

const isDirty = computed(() =>
  deposit.value !== loadedFp.deposit ||
  advance.value !== loadedFp.advance ||
  JSON.stringify([...selectedFees.value].sort()) !== JSON.stringify([...loadedFp.fees].sort()),
)
const hasCustom = computed(() => origins.deposit === 'custom' || origins.advance === 'custom' || origins.fees === 'custom')

// Per-fee rule view from the live preview (keyed by code), carrying the calculation rule + applicability.
const feeRuleByCode = computed(() => {
  const m = new Map<string, PreviewFeeRule>()
  for (const r of preview.value?.feeRules ?? []) m.set(r.code, r)
  return m
})
function feeApplied(code: string): boolean { return feeRuleByCode.value.get(code)?.applied ?? false }
function feeAmount(code: string): number { return feeRuleByCode.value.get(code)?.computedMinor ?? 0 }
// Does the fee apply to the CURRENTLY-simulated lease (type/rent/track)? Drives greying of, e.g., the
// commercial-only key money on a residential lease — so it never looks "selected" where it can't apply.
function feeApplicableHere(code: string): boolean { return feeRuleByCode.value.get(code)?.appliesHere ?? false }
function feeIsOperator(code: string): boolean { return feeRuleByCode.value.get(code)?.operatorInput ?? false }

// A plain-language description of a fee's calculation rule (e.g. "1× rent", "2.5% of rent × term",
// "2.5% of annual rent", "500 F CFA × 15", "per prepaid month", "Negotiated"). From the server rule.
function ruleText(code: string): string {
  const r = feeRuleByCode.value.get(code)
  if (!r) return ''
  if (r.operatorInput) return t('configuration.firstInvoice.rule.negotiated')
  const cur = preview.value?.currency || 'XOF'
  const amt = Number(r.amount) || 0
  if (r.kind === 'percent_of_monthly_rent' || r.kind === 'percent_of_base') {
    const mult = amt / 10000 // basis points → multiplier of the base
    const base = r.base || 'monthly_rent'
    if (base === 'monthly_rent' && Number.isInteger(mult) && mult >= 1) {
      return t('configuration.firstInvoice.rule.timesRent', { n: mult })
    }
    const pct = +(mult * 100).toFixed(2)
    if (base === 'monthly_rent_times_lease_months') return t('configuration.firstInvoice.rule.pctRentTerm', { pct })
    if (base === 'annual_rent') return t('configuration.firstInvoice.rule.pctAnnualRent', { pct })
    return t('configuration.firstInvoice.rule.pctRent', { pct })
  }
  if (r.kind === 'fixed_per_unit') {
    return t('configuration.firstInvoice.rule.perUnit', { amount: formatMoney(fromMinorUnits(amt, cur), cur), qty: r.quantity ?? 1 })
  }
  if (r.kind === 'fixed_per_prepaid_month') {
    return t('configuration.firstInvoice.rule.perPrepaidMonth', { n: advance.value })
  }
  return formatMoney(fromMinorUnits(amt, cur), cur) // fixed
}

// ── Preview sim inputs ──
// term (registration = % of rent × term, 1 year default) + per-fee inputs: stamp page count
// (fixed_per_unit → server), monthly charges amount (fixed_per_prepaid_month → server), and the
// negotiated key-money amount (operator_input → added client-side, since the engine skips it).
const termMonths = ref<number>(12)
const simInputs = reactive<Record<string, number>>({})
type SimMode = 'quantity' | 'amount' | 'operator'
const inputFees = computed(() => {
  const out: { code: string; mode: SimMode; label: string; hint: string }[] = []
  for (const r of preview.value?.feeRules ?? []) {
    if (!r.appliesHere || !selectedFees.value.has(r.code)) continue
    if (r.operatorInput) out.push({ code: r.code, mode: 'operator', label: feeLabel(r.code), hint: '' })
    else if (r.kind === 'fixed_per_unit') out.push({ code: r.code, mode: 'quantity', label: feeLabel(r.code), hint: t('configuration.firstInvoice.sim.units') })
    else if (r.kind === 'fixed_per_prepaid_month') out.push({ code: r.code, mode: 'amount', label: feeLabel(r.code), hint: t('configuration.firstInvoice.sim.perMonth') })
  }
  return out
})
// Seed each input the first time its fee appears (page count from the rule; amounts start at 0).
watch(inputFees, (fees) => {
  for (const f of fees) {
    if (simInputs[f.code] === undefined) {
      const r = feeRuleByCode.value.get(f.code)
      simInputs[f.code] = f.mode === 'quantity' ? Number(r?.quantity ?? 1) : 0
    }
  }
}, { immediate: true })
const operatorFees = computed(() => inputFees.value.filter((f) => f.mode === 'operator'))
function operatorExtraMinor(): number {
  const cur = preview.value?.currency || 'XOF'
  return operatorFees.value.reduce((s, f) => s + toMinorUnits(Math.max(0, Number(simInputs[f.code]) || 0), cur), 0)
}
// Simulated rows = server-composed lines + the client-side key-money line(s); total adds both.
const previewRows = computed(() => {
  const rows = (preview.value?.lines ?? []).map((l) => ({ code: l.code, label: lineLabel(l), amount: l.totalMinor }))
  const cur = preview.value?.currency || 'XOF'
  for (const f of operatorFees.value) rows.push({ code: f.code, label: f.label, amount: toMinorUnits(Math.max(0, Number(simInputs[f.code]) || 0), cur) })
  return rows
})

// ── Line order (billing.first_payment.line_order) ──
// `savedLineOrder` = the persisted knob ([] = default order). `localOrder` = the admin's pending
// (unsaved) arrangement; null = follow the server-composed order.
const savedLineOrder = ref<string[]>([])
const localOrder = ref<string[] | null>(null)
const orderSaving = ref(false)
const orderSaved = ref(false)
const orderError = ref('')
const orderAnnouncement = ref('')
const dragCode = ref<string | null>(null)
const dragOverCode = ref<string | null>(null)

const displayRows = computed(() =>
  applyLineOrder(previewRows.value, localOrder.value).map((r) => ({ ...r, orderable: isOrderableLineCode(r.code) })),
)
const orderedCodes = computed(() => orderableCodes(displayRows.value))
// The order the server currently renders (what "no pending change" means).
const serverCodes = computed(() => orderableCodes(previewRows.value))
const orderDirty = computed(() => localOrder.value !== null && !sameOrder(orderedCodes.value, serverCodes.value))
const hasCustomOrder = computed(() => savedLineOrder.value.length > 0)
function orderIndex(code: string): number { return orderedCodes.value.indexOf(code) }
function rowLabel(code: string): string { return displayRows.value.find((r) => r.code === code)?.label ?? code }

function setLocalOrder(next: string[], movedCode: string) {
  localOrder.value = next
  orderSaved.value = false
  orderError.value = ''
  orderAnnouncement.value = t('configuration.firstInvoice.lineOrder.moved', {
    label: rowLabel(movedCode), pos: next.indexOf(movedCode) + 1, total: next.length,
  })
}
function moveRow(code: string, delta: number) {
  const idx = orderIndex(code)
  if (idx < 0) return
  setLocalOrder(moveLine(orderedCodes.value, idx, delta), code)
  // Moving a DOM node drops focus: put it back on the same direction button (or the other at an edge).
  void nextTick(() => {
    const same = document.querySelector<HTMLButtonElement>(`[data-testid="cfg-fi-line-${delta < 0 ? 'up' : 'down'}-${code}"]`)
    const other = document.querySelector<HTMLButtonElement>(`[data-testid="cfg-fi-line-${delta < 0 ? 'down' : 'up'}-${code}"]`)
    ;(same && !same.disabled ? same : other)?.focus()
  })
}
function onDragStart(code: string, e: DragEvent) {
  if (!isOrderableLineCode(code)) { e.preventDefault(); return }
  dragCode.value = code
  if (e.dataTransfer) { e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', code) }
}
function onDragOver(code: string, e: DragEvent) {
  if (dragCode.value === null || !isOrderableLineCode(code)) return
  e.preventDefault()
  dragOverCode.value = code
}
function onDrop(code: string, e: DragEvent) {
  e.preventDefault()
  const from = dragCode.value
  onDragEnd()
  if (from === null || !isOrderableLineCode(code) || from === code) return
  setLocalOrder(reorderLines(orderedCodes.value, orderIndex(from), orderIndex(code)), from)
}
function onDragEnd() {
  dragCode.value = null
  dragOverCode.value = null
}

async function loadLineOrder() {
  try {
    const eff = await configApi.getEffective()
    savedLineOrder.value = parseLineOrder(eff.knobs.find((k) => k.key === LINE_ORDER_KEY)?.value)
  } catch { savedLineOrder.value = [] }
}
async function persistLineOrder(value: string[], kind: 'save' | 'reset') {
  const reason = await requestChangeReason({
    kind,
    summary: t(kind === 'save' ? 'changeReason.summary.lineOrder' : 'changeReason.summary.lineOrderReset'),
    details: kind === 'save' ? value.map((c) => rowLabel(c)) : undefined,
  })
  if (!reason) return
  orderSaving.value = true
  orderError.value = ''
  try {
    await configApi.setKnob(LINE_ORDER_KEY, value, reason)
    localOrder.value = null
    await Promise.all([loadLineOrder(), fetchPreview()])
    orderSaved.value = true
    setTimeout(() => { orderSaved.value = false }, 3000)
  } catch (e) {
    orderError.value = (e as Error)?.message || t('configuration.firstInvoice.lineOrder.saveFailed')
  } finally {
    orderSaving.value = false
  }
}
function saveLineOrder() { return persistLineOrder(buildLineOrderValue(orderedCodes.value), 'save') }
function resetLineOrder() { return persistLineOrder(resetLineOrderValue(), 'reset') }
const previewTotal = computed(() => (preview.value?.totalMinor ?? 0) + operatorExtraMinor())
// Server-side sim knobs sent on each preview fetch (page counts + monthly charge amounts).
function serverSimParams() {
  const feeQuantities: Record<string, number> = {}
  const feeAmounts: Record<string, number> = {}
  for (const f of inputFees.value) {
    const v = Math.max(0, Number(simInputs[f.code]) || 0)
    if (f.mode === 'quantity') feeQuantities[f.code] = v
    else if (f.mode === 'amount') feeAmounts[f.code] = v
  }
  return { feeQuantities, feeAmounts, termMonths: Math.max(1, Number(termMonths.value) || 12) }
}

function feeLabel(code: string): string {
  // Prefer the localized glossary for known codes so labels follow the UI language even when the
  // catalog only carries one locale; fall back to the catalog's own translations for other codes.
  const key = `configuration.firstInvoice.feeNames.${code}`
  const glossary = t(key)
  if (glossary !== key) return glossary
  const f = catalog.value.find((c) => c.code === code)
  const tr = f?.translations || {}
  return tr[String(locale.value)] || tr.en || Object.values(tr)[0] || code
}
function feeDesc(code: string): string {
  const key = `configuration.firstInvoice.feeDescriptions.${code}`
  const d = t(key)
  return d === key ? '' : d
}
// Only the selected (country-default) fees show by default; the rest are off and hidden behind "Add fee".
const showOptional = ref(false)
const includedFees = computed(() => catalog.value.filter((f) => selectedFees.value.has(f.code)))
const addableFees = computed(() => catalog.value.filter((f) => !selectedFees.value.has(f.code) && feeApplicableHere(f.code)))
function toggleFee(code: string) {
  const s = new Set(selectedFees.value)
  if (s.has(code)) s.delete(code)
  else s.add(code)
  selectedFees.value = s
  schedulePreview()
}
function step(field: 'deposit' | 'advance', delta: number) {
  const r = field === 'deposit' ? deposit : advance
  r.value = Math.max(0, Math.min(12, (Number(r.value) || 0) + delta))
  schedulePreview()
}
function money(minor: number): string {
  const cur = preview.value?.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, cur), cur)
}
// Localize preview lines in the UI's language: the server composes descriptions in a fixed locale, so we
// label by line kind/code here (deposit/advance with their month multiplier, fees via the catalog label).
function lineLabel(l: { kind: string; code: string; quantity: number; description: string }): string {
  const months = Math.max(1, Math.round(Number(l.quantity) || 1))
  const withMonths = (base: string) => `${base} (${months} ${t(months === 1 ? 'configuration.firstInvoice.month' : 'configuration.firstInvoice.months')})`
  if (l.kind === 'deposit') return withMonths(t('configuration.firstInvoice.deposit_line'))
  if (l.kind === 'prepaid_rent') return withMonths(t('configuration.firstInvoice.advance_line'))
  return feeLabel(l.code) || l.description || l.code
}

// ── Live preview: always composed from the EDITOR state (unsaved), so it tracks changes immediately ──
async function fetchPreview() {
  previewLoading.value = true
  try {
    const rent = Number(sampleRent.value)
    const sim = serverSimParams()
    preview.value = await configApi.previewFirstInvoice({
      rent: rent > 0 ? rent : undefined,
      leaseType: leaseType.value,
      compositionChoice: leaseType.value === 'residential' ? track.value : undefined,
      depositMonths: Math.max(0, Number(deposit.value) || 0),
      prepaidMonths: Math.max(0, Number(advance.value) || 0),
      feeCodes: [...selectedFees.value],
      termMonths: sim.termMonths,
      feeQuantities: sim.feeQuantities,
      feeAmounts: sim.feeAmounts,
    })
  } catch {
    preview.value = null
  } finally {
    previewLoading.value = false
  }
}
function schedulePreview() {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(fetchPreview, 300)
}
watch([leaseType, track, termMonths], fetchPreview)

// ── Example billing timeline: next due = first billing period + advance-rent coverage ──
function addMonths(d: Date, n: number): Date { return new Date(d.getFullYear(), d.getMonth() + n, d.getDate()) }
const timeline = computed(() => {
  const now = new Date()
  const start = new Date(now.getFullYear(), now.getMonth(), 15) // illustrative lease start
  const dd = Math.max(1, Math.min(28, Number(cadence.dueDay) || 1))
  let periodStart = new Date(start.getFullYear(), start.getMonth(), dd)
  if (periodStart <= start) periodStart = new Date(start.getFullYear(), start.getMonth() + 1, dd)
  const adv = Math.max(0, Number(advance.value) || 0)
  const nextDue = adv > 0 ? addMonths(periodStart, adv) : periodStart
  return { start, periodStart, nextDue }
})
function fmt(d: Date): string {
  return new Intl.DateTimeFormat(String(locale.value), { day: 'numeric', month: 'short', year: 'numeric' }).format(d)
}

async function loadDefaults() {
  try {
    const eff = await leaseDefaultsApi.getFinancialEffective()
    catalog.value = eff.feeCatalog
    const v = eff.firstPayment.effective
    const o = eff.firstPayment.fieldOrigins || {}
    deposit.value = typeof v.deposit_months === 'number' ? v.deposit_months : 2
    advance.value = typeof v.prepaid_rent_months === 'number' ? v.prepaid_rent_months : 1
    selectedFees.value = new Set(Array.isArray(v.fee_codes) ? (v.fee_codes as string[]) : [])
    origins.deposit = o.deposit_months || 'inherited'
    origins.advance = o.prepaid_rent_months || 'inherited'
    origins.fees = o.fee_codes || 'inherited'
    loadedFp = { deposit: deposit.value, advance: advance.value, fees: [...selectedFees.value] }
    const p = eff.paymentProfile.effective
    cadence.dueDay = typeof p.due_day === 'number' && p.due_day > 0 ? p.due_day : 1
    cadence.frequency = typeof p.frequency === 'string' ? p.frequency : 'monthly'
  } catch { /* fallback defaults already set */ }
}
onMounted(async () => {
  await Promise.all([loadDefaults(), loadLineOrder()])
  loading.value = false
  fetchPreview()
})

async function save() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.leaseDefaults'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await leaseDefaultsApi.updatePaymentProfile({
      firstPayment: {
        depositMonths: Math.max(0, Number(deposit.value) || 0),
        prepaidRentMonths: Math.max(0, Number(advance.value) || 0),
        feeCodes: [...selectedFees.value],
      },
    }, reason)
    await loadDefaults()
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to save'
  } finally {
    saving.value = false
  }
}

async function reset() {
  const reason = await requestChangeReason({
    kind: 'reset',
    summary: t('changeReason.summary.leaseDefaults'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await leaseDefaultsApi.clearPaymentProfileFields([
      'payment_profile.first_payment.deposit_months',
      'payment_profile.first_payment.prepaid_rent_months',
      'payment_profile.first_payment.fee_codes',
    ], reason)
    await loadDefaults()
    await fetchPreview()
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to reset'
  } finally {
    saving.value = false
  }
}
</script>
