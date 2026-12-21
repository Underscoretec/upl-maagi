<!--
  Move-ins / Move-outs operations workspace ("Entrées / sorties" in FR).
  Queue + KPIs + a case drawer that runs the handover lifecycle
  (scheduled → in progress → inspection done → completed) and captures a
  predefined condition checklist (état des lieux), meter readings, key custody,
  and — on a completed move-out — an agent-initiated deposit settlement.
  Backend: /api/v1/move-events.
-->
<template>
  <PermissionGuard requires-permission="move:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ t('moveEvents.title') }}</h1>
            <p class="mt-1 text-sm text-gray-500">{{ t('moveEvents.subtitle') }}</p>
          </div>
          <div class="flex items-center gap-2">
            <PermissionGuard requires-permission="move:configure">
              <button type="button" class="inline-flex items-center gap-1 rounded-md border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="editingTemplate = true"><Cog6ToothIcon class="h-4 w-4" />{{ t('moveEvents.editor.configureBtn') }}</button>
            </PermissionGuard>
            <PermissionGuard requires-permission="move:configure">
              <button type="button" class="inline-flex items-center gap-1 rounded-md border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="editingCharges = true"><CurrencyDollarIcon class="h-4 w-4" />{{ t('moveEvents.bareme.configureBtn') }}</button>
            </PermissionGuard>
            <PermissionGuard requires-permission="move:manage">
              <button type="button" class="btn-primary" data-testid="new-move" @click="openCreate">{{ t('moveEvents.schedule') }}</button>
            </PermissionGuard>
          </div>
        </div>

        <!-- KPI cards -->
        <div class="mb-6 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
          <div v-for="k in kpiCards" :key="k.key" class="rounded-lg border border-gray-200 bg-white p-3 shadow-sm">
            <p class="text-xs text-gray-500">{{ t(k.label) }}</p>
            <p class="mt-0.5 text-2xl font-bold" :class="k.color">{{ k.value }}</p>
          </div>
        </div>

        <!-- Filters -->
        <div class="mb-4 flex flex-wrap items-center gap-2">
          <div class="inline-flex rounded-md border border-gray-200 bg-white p-0.5">
            <button
              v-for="opt in directionTabs"
              :key="opt.value"
              type="button"
              class="rounded px-3 py-1.5 text-sm font-medium"
              :class="direction === opt.value ? 'bg-primary-600 text-white' : 'text-gray-600 hover:bg-gray-50'"
              @click="setDirection(opt.value)"
            >{{ t(opt.label) }}</button>
          </div>
          <select v-model="status" class="rounded-md border border-gray-300 px-3 py-1.5 text-sm" @change="applyFilters">
            <option value="">{{ t('moveEvents.allStatuses') }}</option>
            <option v-for="s in statuses" :key="s" :value="s">{{ t(`moveEvents.status.${s}`) }}</option>
          </select>
        </div>

        <div class="rounded-lg border border-gray-200 bg-white shadow-sm">
          <div v-if="loading" class="p-8 text-center text-gray-500">{{ t('common.loading') }}</div>
          <div v-else-if="error" class="p-8 text-center text-red-600">{{ error }}</div>
          <div v-else-if="items.length === 0" class="p-10 text-center"><p class="text-gray-600">{{ t('moveEvents.empty') }}</p></div>
          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200" data-testid="move-table">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.columns.direction') }}</th>
                  <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.columns.renter') }}</th>
                  <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.columns.property') }}</th>
                  <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.columns.scheduled') }}</th>
                  <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.columns.status') }}</th>
                  <th class="px-3 py-3 text-right text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.columns.action') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100">
                <tr
                  v-for="m in items"
                  :key="m.id"
                  class="cursor-pointer hover:bg-gray-50"
                  :class="{ 'bg-primary-50': selected && selected.id === m.id }"
                  data-testid="move-row"
                  @click="selectEvent(m)"
                >
                  <td class="whitespace-nowrap px-3 py-3 text-sm">
                    <span class="inline-flex items-center gap-1 font-medium" :class="m.direction === 'move_in' ? 'text-teal-700' : 'text-amber-700'">
                      <component :is="m.direction === 'move_in' ? ArrowRightOnRectangleIcon : ArrowLeftOnRectangleIcon" class="h-4 w-4" />
                      {{ t(`moveEvents.direction.${m.direction}`) }}
                    </span>
                  </td>
                  <td class="px-3 py-3 text-sm font-medium text-gray-900"><div class="max-w-[180px] truncate" :title="m.renter_name">{{ titledName(m.renter_name, m.renter_salutation, t) || t('moveEvents.unknownRenter') }}</div></td>
                  <td class="px-3 py-3 text-sm text-gray-600"><div class="max-w-[200px] truncate" :title="m.property_title">{{ m.property_title || '—' }}</div></td>
                  <td class="whitespace-nowrap px-3 py-3 text-sm text-gray-600">{{ m.scheduled_at ? formatCalendarDate(m.scheduled_at) : '—' }}</td>
                  <td class="whitespace-nowrap px-3 py-3 text-sm"><span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium" :class="statusClass(m.status)">{{ t(`moveEvents.status.${m.status}`) }}</span></td>
                  <td class="whitespace-nowrap px-3 py-3 text-right">
                    <button type="button" class="rounded-md p-1.5 text-gray-500 hover:bg-gray-100 hover:text-primary-600" :aria-label="t('common.view')" @click.stop="selectEvent(m)"><EyeIcon class="h-5 w-5" /></button>
                  </td>
                </tr>
              </tbody>
            </table>
            <div v-if="totalPages > 1" class="flex items-center justify-between border-t border-gray-200 px-4 py-3">
              <p class="text-sm text-gray-700">{{ t('common.showing') }} <span class="font-medium">{{ rangeStart }}</span>–<span class="font-medium">{{ rangeEnd }}</span> {{ t('common.of') }} <span class="font-medium">{{ total }}</span></p>
              <div class="flex items-center gap-2">
                <button class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="page === 1" @click="goToPage(page - 1)">{{ t('common.previous') }}</button>
                <button class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="page >= totalPages" @click="goToPage(page + 1)">{{ t('common.next') }}</button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Case drawer -->
      <div v-if="selected" class="fixed inset-0 z-40" data-testid="move-detail">
        <div class="absolute inset-0 bg-black/30" @click="closeDrawer"></div>
        <aside class="absolute right-0 top-0 flex h-full w-full max-w-xl flex-col overflow-y-auto bg-white shadow-xl">
          <div class="flex items-start justify-between gap-2 border-b border-gray-100 p-5">
            <div>
              <h2 class="text-sm font-semibold text-gray-900">{{ t(`moveEvents.direction.${selected.direction}`) }} · {{ titledName(selected.renter_name, selected.renter_salutation, t) || t('moveEvents.unknownRenter') }}</h2>
              <p class="mt-0.5 text-xs text-gray-500">{{ selected.property_title || '—' }}</p>
            </div>
            <button type="button" class="text-gray-400 hover:text-gray-600" :aria-label="t('common.close')" @click="closeDrawer"><XMarkIcon class="h-5 w-5" /></button>
          </div>

          <div class="flex-1 space-y-5 p-5">
            <!-- Lifecycle stepper -->
            <div>
              <ol class="flex items-center text-[11px] font-medium">
                <li v-for="(step, i) in lifecycleSteps" :key="step" class="flex flex-1 items-center">
                  <span class="flex h-5 w-5 items-center justify-center rounded-full text-[10px]" :class="stepReached(i) ? 'bg-primary-600 text-white' : 'bg-gray-200 text-gray-500'">{{ i + 1 }}</span>
                  <span class="ml-1 truncate" :class="stepReached(i) ? 'text-gray-900' : 'text-gray-400'">{{ t(`moveEvents.status.${step}`) }}</span>
                  <span v-if="i < lifecycleSteps.length - 1" class="mx-1 h-px flex-1" :class="stepReached(i + 1) ? 'bg-primary-500' : 'bg-gray-200'"></span>
                </li>
              </ol>
              <p v-if="detailStatus === 'cancelled'" class="mt-1 text-xs font-medium text-gray-500">{{ t('moveEvents.status.cancelled') }}</p>
              <PermissionGuard requires-permission="move:manage">
                <div class="mt-3 flex flex-wrap gap-2">
                  <button v-if="detailStatus === 'scheduled'" type="button" class="btn-primary px-3 py-1.5 text-sm" @click="act('start')">{{ t('moveEvents.actions.start') }}</button>
                  <button v-if="detailStatus === 'in_progress'" type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="act('complete_inspection')">{{ t('moveEvents.actions.completeInspection') }}</button>
                  <button v-if="detailStatus === 'in_progress' || detailStatus === 'inspection_done'" type="button" class="btn-primary px-3 py-1.5 text-sm" @click="act('complete')">{{ t('moveEvents.actions.complete') }}</button>
                  <button v-if="!isTerminal" type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-500 hover:bg-gray-50" @click="act('cancel')">{{ t('common.cancel') }}</button>
                </div>
              </PermissionGuard>
            </div>

            <div v-if="detailLoading" class="py-2 text-sm text-gray-400">{{ t('common.loading') }}</div>
            <template v-else-if="detail">
              <!-- Condition checklist (état des lieux) -->
              <section>
                <div class="mb-2 flex items-center justify-between">
                  <h3 class="flex items-center gap-2 text-xs font-medium uppercase tracking-wide text-gray-500">
                    {{ t('moveEvents.conditionReport') }}
                    <span v-if="fullySigned" class="inline-flex items-center gap-0.5 rounded-full bg-teal-100 px-2 py-0.5 text-[10px] font-semibold text-teal-800"><CheckBadgeIcon class="h-3 w-3" />{{ t('moveEvents.signed') }}</span>
                    <span v-else-if="currentSignatures.length" class="inline-flex items-center gap-0.5 rounded-full bg-amber-100 px-2 py-0.5 text-[10px] font-semibold text-amber-800">{{ t('moveEvents.partiallySigned') }}</span>
                  </h3>
                  <div class="inline-flex rounded-md border border-gray-200 bg-white p-0.5">
                    <button v-for="k in ['entry','exit']" :key="k" type="button" class="rounded px-2 py-0.5 text-[11px] font-medium" :class="inspectionKind === k ? 'bg-primary-600 text-white' : 'text-gray-600'" @click="inspectionKind = k as 'entry' | 'exit'">{{ t(`moveEvents.reportKind.${k}`) }}</button>
                  </div>
                </div>
                <div class="overflow-hidden rounded-md border border-gray-200">
                  <table class="min-w-full text-xs">
                    <thead class="bg-gray-50 text-gray-500">
                      <tr><th class="px-2 py-1 text-left">{{ t('moveEvents.area') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.item') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.condition') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.notesCol') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.photos') }}</th></tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                      <template v-for="group in inspectionGroups" :key="group.area">
                        <tr class="bg-gray-50/70">
                          <td colspan="5" class="px-2 py-1 text-[11px] font-semibold uppercase tracking-wide text-gray-500">{{ t(`moveEvents.areas.${group.area}`, group.area) }}</td>
                        </tr>
                        <tr v-for="entry in group.rows" :key="entry.index">
                          <td class="px-2 py-1"></td>
                          <td class="px-2 py-1 text-gray-600">{{ t(`moveEvents.items.${entry.row.item}`, entry.row.item) }}</td>
                          <td class="px-2 py-1">
                            <select v-model="entry.row.condition" :disabled="!canEditInspection" class="w-full rounded border border-gray-300 px-1 py-0.5 text-xs" :class="conditionColor(entry.row.condition)">
                              <option value="">—</option>
                              <option v-for="c in conditionScale" :key="c.code" :value="c.code">{{ conditionLabel(c) }}</option>
                            </select>
                          </td>
                          <td class="px-2 py-1"><input v-model="entry.row.notes" :disabled="!canEditInspection" class="w-full rounded border border-gray-300 px-1 py-0.5 text-xs" /></td>
                          <td class="px-2 py-1">
                            <div class="flex items-center gap-1">
                              <a v-for="pid in entry.row.photo_file_ids" :key="pid" :href="photoUrls[pid]" target="_blank" rel="noopener">
                                <img v-if="photoUrls[pid]" :src="photoUrls[pid]" class="h-6 w-6 rounded border border-gray-200 object-cover" alt="" />
                                <span v-else class="inline-flex h-6 w-6 items-center justify-center rounded border border-gray-200 text-[9px] text-gray-400"><PhotoIcon class="h-3 w-3" /></span>
                              </a>
                              <label v-if="canEditInspection" class="cursor-pointer rounded border border-dashed border-gray-300 px-1.5 py-0.5 text-[11px] text-gray-500 hover:bg-gray-50" :title="t('moveEvents.addPhoto')">
                                +<input type="file" accept="image/*" class="hidden" @change="(e) => uploadPhoto(entry.index, e)" />
                              </label>
                            </div>
                          </td>
                        </tr>
                      </template>
                      <tr v-if="!inspectionGroups.length"><td colspan="5" class="px-2 py-2 text-center text-gray-400">{{ t('moveEvents.none') }}</td></tr>
                    </tbody>
                  </table>
                </div>
                <PermissionGuard v-if="canEditInspection" requires-permission="move:manage">
                  <div class="mt-2 flex items-center gap-2">
                    <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy" @click="saveInspection(false)">{{ t('moveEvents.saveInspection') }}</button>
                  </div>
                </PermissionGuard>
                <p v-else class="mt-1 text-[11px] text-gray-400">{{ t('moveEvents.inspectionLocked') }}</p>

                <!-- Two-party signatures (renter + agency) -->
                <div class="mt-3 rounded-md border border-gray-200 bg-gray-50 p-2">
                  <p class="mb-1.5 text-[11px] font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.signatures') }}</p>
                  <div class="grid grid-cols-2 gap-2">
                    <div v-for="role in (['renter','agency'] as const)" :key="role" class="rounded border border-gray-200 bg-white p-2">
                      <p class="text-[11px] text-gray-500">{{ t(`moveEvents.signatureRole.${role}`) }}</p>
                      <template v-if="signatureFor(role)">
                        <p class="text-xs font-medium text-gray-800">{{ signatureFor(role)!.signatory_name }}</p>
                        <p class="text-[10px] text-teal-700">{{ t('moveEvents.signedOn', { date: formatDate(signatureFor(role)!.signed_at) }) }}</p>
                      </template>
                      <PermissionGuard v-else requires-permission="move:manage">
                        <button type="button" class="mt-0.5 rounded border border-gray-300 bg-white px-2 py-1 text-[11px] font-medium text-gray-700 hover:bg-gray-50" :disabled="busy || !currentReport" @click="signAs(role)">{{ t('moveEvents.signAs') }}</button>
                      </PermissionGuard>
                      <p v-if="!signatureFor(role) && !currentReport" class="text-[10px] text-gray-400">{{ t('moveEvents.saveBeforeSign') }}</p>
                    </div>
                  </div>
                </div>
              </section>

              <!-- Move-in vs move-out comparison -->
              <section v-if="showComparison">
                <h3 class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">
                  {{ t('moveEvents.comparison') }}
                  <span v-if="moveInEntry?.signed_at" class="ml-1 text-[10px] font-normal text-teal-700">· {{ t('moveEvents.moveInSigned') }}</span>
                  <span v-else class="ml-1 text-[10px] font-normal text-amber-600">· {{ t('moveEvents.moveInUnsigned') }}</span>
                </h3>
                <div class="overflow-hidden rounded-md border border-gray-200">
                  <table class="min-w-full text-xs">
                    <thead class="bg-gray-50 text-gray-500">
                      <tr><th class="px-2 py-1 text-left">{{ t('moveEvents.area') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.item') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.reportKind.entry') }}</th><th class="px-2 py-1 text-left">{{ t('moveEvents.reportKind.exit') }}</th></tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                      <tr v-for="(row, i) in comparisonRows" :key="i" :class="{ 'bg-red-50': row.changed }">
                        <td class="px-2 py-1 text-gray-700">{{ t(`moveEvents.areas.${row.area}`, row.area) }}</td>
                        <td class="px-2 py-1 text-gray-600">{{ t(`moveEvents.items.${row.item}`, row.item) }}</td>
                        <td class="px-2 py-1" :class="conditionColor(row.entry)">{{ row.entry ? t(`moveEvents.conditions.${row.entry}`) : '—' }}</td>
                        <td class="px-2 py-1" :class="conditionColor(row.exit)">{{ row.exit ? t(`moveEvents.conditions.${row.exit}`) : '—' }}</td>
                      </tr>
                      <tr v-if="!comparisonRows.length"><td colspan="4" class="px-2 py-2 text-center text-gray-400">{{ t('moveEvents.none') }}</td></tr>
                    </tbody>
                  </table>
                </div>
              </section>

              <!-- Comparison document (move-out) -->
              <section v-if="selected && selected.direction === 'move_out'">
                <h3 class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.comparisonDocument') }}</h3>
                <PermissionGuard requires-permission="move:manage">
                  <button type="button" class="inline-flex items-center gap-1 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="generatingDoc" @click="generateComparisonDoc">
                    <DocumentArrowDownIcon class="h-4 w-4" />{{ preparingDoc ? t('documents.rendering.preparing') : generatingDoc ? t('moveEvents.generatingDoc') : t('moveEvents.generateComparisonDoc') }}
                  </button>
                </PermissionGuard>
                <p class="mt-1 text-[11px] text-gray-400">{{ t('moveEvents.comparisonDocNote') }}</p>
                <p v-if="comparisonDocError" class="mt-1 text-xs text-amber-700">{{ comparisonDocError }}</p>
              </section>

              <!-- Meters -->
              <section>
                <h3 class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.meterReadings') }}</h3>
                <ul class="space-y-0.5 text-xs text-gray-600">
                  <li v-for="mr in detail.meter_readings" :key="mr.id">· {{ mr.utility }}: {{ mr.value }} {{ mr.unit }}</li>
                  <li v-if="!detail.meter_readings.length" class="text-gray-400">{{ t('moveEvents.none') }}</li>
                </ul>
                <PermissionGuard requires-permission="move:manage">
                  <form class="mt-1 flex items-center gap-2 rounded-md bg-gray-50 p-2" @submit.prevent="addMeter">
                    <select v-model="meterForm.utility" class="w-28 rounded border border-gray-300 px-2 py-1 text-sm">
                      <option value="">{{ t('moveEvents.utility') }}</option>
                      <option v-for="m in meters" :key="m.code" :value="m.code">{{ meterLabel(m) }}</option>
                    </select>
                    <input v-model.number="meterForm.value" type="number" step="any" :placeholder="t('moveEvents.value')" class="w-24 rounded border border-gray-300 px-2 py-1 text-sm" />
                    <input v-model="meterForm.unit" :placeholder="t('moveEvents.unit')" class="w-20 rounded border border-gray-300 px-2 py-1 text-sm" />
                    <button type="submit" class="rounded-md border border-gray-300 bg-white px-3 py-1 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy">{{ t('moveEvents.addItem') }}</button>
                  </form>
                </PermissionGuard>
              </section>

              <!-- Keys -->
              <section>
                <h3 class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('moveEvents.keyCustody') }}</h3>
                <ul class="space-y-0.5 text-xs text-gray-600">
                  <li v-for="k in detail.key_custody" :key="k.id">· {{ k.label }} ×{{ k.count }} <span class="text-gray-400">({{ t(`moveEvents.keyAction.${k.action}`) }})</span></li>
                  <li v-if="!detail.key_custody.length" class="text-gray-400">{{ t('moveEvents.none') }}</li>
                </ul>
                <PermissionGuard requires-permission="move:manage">
                  <form class="mt-1 flex items-center gap-2 rounded-md bg-gray-50 p-2" @submit.prevent="addKey">
                    <input v-model="keyForm.label" :placeholder="t('moveEvents.keyLabel')" class="flex-1 rounded border border-gray-300 px-2 py-1 text-sm" />
                    <input v-model.number="keyForm.count" type="number" min="1" class="w-16 rounded border border-gray-300 px-2 py-1 text-sm" />
                    <select v-model="keyForm.action" class="rounded border border-gray-300 px-2 py-1 text-sm">
                      <option value="handed_over">{{ t('moveEvents.keyAction.handed_over') }}</option>
                      <option value="returned">{{ t('moveEvents.keyAction.returned') }}</option>
                    </select>
                    <button type="submit" class="rounded-md border border-gray-300 bg-white px-3 py-1 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy">{{ t('moveEvents.addItem') }}</button>
                  </form>
                </PermissionGuard>
              </section>

              <!-- Final settlement (solde de tout compte) — move-out -->
              <MoveSettlementPanel v-if="selected.direction === 'move_out'" :move-event-id="selected.id" />
            </template>
          </div>
        </aside>
      </div>

      <!-- Schedule modal with lease picker -->
      <div v-if="creating" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/30" @click="creating = false"></div>
        <div class="relative w-full max-w-md rounded-lg bg-white p-5 shadow-xl">
          <h2 class="mb-3 text-sm font-semibold text-gray-900">{{ t('moveEvents.schedule') }}</h2>
          <form class="space-y-3" @submit.prevent="submitCreate">
            <div class="relative">
              <span class="text-xs text-gray-500">{{ t('moveEvents.lease') }}</span>
              <input
                v-model="leaseQuery"
                :placeholder="t('moveEvents.leaseSearchPlaceholder')"
                class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1.5 text-sm"
                @input="onLeaseSearch"
                @focus="leasePickerOpen = true"
              />
              <ul v-if="leasePickerOpen && leaseResults.length" class="absolute z-10 mt-1 max-h-48 w-full overflow-y-auto rounded-md border border-gray-200 bg-white shadow-lg">
                <li
                  v-for="l in leaseResults"
                  :key="l.id"
                  class="cursor-pointer px-3 py-1.5 text-sm hover:bg-primary-50"
                  @click="selectLease(l)"
                >
                  <span class="font-medium text-gray-900">{{ titledName(l.renterName, l.renterSalutation, t) || t('moveEvents.unknownRenter') }}</span>
                  <span class="text-gray-500"> — {{ l.propertyName || l.leaseNumber || l.id.slice(-6) }}</span>
                </li>
              </ul>
              <p v-if="leaseSearching" class="mt-0.5 text-[11px] text-gray-400">{{ t('common.loading') }}</p>
            </div>
            <label class="block">
              <span class="text-xs text-gray-500">{{ t('moveEvents.columns.direction') }}</span>
              <select v-model="createForm.direction" class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1.5 text-sm">
                <option value="move_in">{{ t('moveEvents.direction.move_in') }}</option>
                <option value="move_out">{{ t('moveEvents.direction.move_out') }}</option>
              </select>
            </label>
            <label class="block">
              <span class="text-xs text-gray-500">{{ t('moveEvents.columns.scheduled') }}</span>
              <input v-model="createForm.scheduled_at" type="date" class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1.5 text-sm" />
            </label>
            <p v-if="createError" class="text-xs text-red-600">{{ createError }}</p>
            <div class="flex justify-end gap-2">
              <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700" @click="creating = false">{{ t('common.cancel') }}</button>
              <button type="submit" class="btn-primary px-3 py-1.5 text-sm" :disabled="busy || !createForm.lease_id">{{ t('moveEvents.schedule') }}</button>
            </div>
          </form>
        </div>
      </div>

      <!-- Configurable inspection template editor -->
      <InspectionTemplateEditor v-if="editingTemplate" @close="editingTemplate = false" @saved="onTemplateSaved" />

      <!-- Charge schedule (barème) editor -->
      <ChargeScheduleEditor v-if="editingCharges" @close="editingCharges = false" @saved="editingCharges = false" />

      <!-- Signature capture (typed / drawn / uploaded) -->
      <SignatureCaptureModal
        v-if="signingRole && selected"
        :move-event-id="selected.id"
        :role="signingRole"
        :default-name="signingDefaultName"
        @close="signingRole = null"
        @signed="onSignatureCaptured"
      />
    </div>

    <template #fallback>
      <div class="flex min-h-screen items-center justify-center bg-gray-50 px-4"><p class="text-gray-600">{{ t('errors.accessDenied', 'Access denied') }}</p></div>
    </template>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { XMarkIcon, EyeIcon, ArrowRightOnRectangleIcon, ArrowLeftOnRectangleIcon, CheckBadgeIcon, PhotoIcon, Cog6ToothIcon, DocumentArrowDownIcon, CurrencyDollarIcon } from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import InspectionTemplateEditor from '@/features/operations/components/InspectionTemplateEditor.vue'
import ChargeScheduleEditor from '@/features/operations/components/ChargeScheduleEditor.vue'
import MoveSettlementPanel from '@/features/operations/components/MoveSettlementPanel.vue'
import SignatureCaptureModal from '@/features/operations/components/SignatureCaptureModal.vue'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import { documentErrorMessage, openGeneratedPdf } from '@/services/documentRender'
import { moveEventService } from '@/services/moveEventService'
import { leaseApi } from '@/services/leaseApi'
import { formatCalendarDate } from '@/utils/date'
import type { MoveEvent, MoveEventDetail, MoveStatus, MoveDirection, MoveEventSummary, ConditionReport, MoveInspectionTemplate, InspectionConditionOption, InspectionMeter } from '@/types/moveEvent'

const { t } = useI18n()

// Inspection template (checklist rooms/items, condition scale, meters) is resolved
// on the backend (GET /move-events/inspection-template) so the checklist is a
// configuration, not hardcoded client-side. Labels are localized via
// moveEvents.areas.* / items.* / conditions.* / utilities.*, falling back to any
// backend-provided label and then the raw code.
const template = ref<MoveInspectionTemplate | null>(null)
const editingTemplate = ref(false)
const editingCharges = ref(false)
// When the agency saves/resets its template override, adopt the new effective
// template so the inspection grid reflects it without a reload.
function onTemplateSaved(effective: MoveInspectionTemplate): void {
  template.value = effective
}
// Flat, ordered (room → item) list driving the inspection grid, comparison and save.
const templateRows = computed<Array<{ area: string; item: string }>>(() =>
  (template.value?.rooms ?? []).flatMap((room) => (room.items ?? []).map((it) => ({ area: room.key, item: it.key }))),
)
const conditionScale = computed<InspectionConditionOption[]>(() => template.value?.condition_scale ?? [])
const meters = computed<InspectionMeter[]>(() => template.value?.meters ?? [])

function conditionLabel(opt: InspectionConditionOption): string {
  return t(`moveEvents.conditions.${opt.code}`, opt.label || opt.code)
}
function meterLabel(m: InspectionMeter): string {
  return t(`moveEvents.utilities.${m.code}`, m.label || m.code)
}

const items = ref<MoveEvent[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const error = ref('')
const direction = ref('')
const status = ref('')
const summary = ref<MoveEventSummary | null>(null)

const selected = ref<MoveEvent | null>(null)
const detail = ref<MoveEventDetail | null>(null)
const detailLoading = ref(false)
const busy = ref(false)

const inspectionKind = ref<'entry' | 'exit'>('entry')
const inspectionRows = ref<Array<{ area: string; item: string; condition: string; notes: string; photo_file_ids: string[] }>>([])
const photoUrls = ref<Record<string, string>>({}) // file id → display URL


// Move-in entry report (for the move-out comparison).
const moveInEntry = ref<ConditionReport | null>(null)

const creating = ref(false)
const createError = ref('')
const createForm = reactive<{ lease_id: string; direction: MoveDirection; scheduled_at: string }>({ lease_id: '', direction: 'move_in', scheduled_at: '' })
const leaseQuery = ref('')
const leaseResults = ref<Array<{ id: string; renterName?: string; renterSalutation?: string; propertyName?: string; leaseNumber?: string }>>([])
const leasePickerOpen = ref(false)
const leaseSearching = ref(false)
let leaseSearchTimer: ReturnType<typeof setTimeout> | null = null

const meterForm = reactive<{ utility: string; value: number | null; unit: string }>({ utility: '', value: null, unit: '' })
const keyForm = reactive<{ label: string; count: number; action: 'handed_over' | 'returned' }>({ label: '', count: 1, action: 'handed_over' })

const statuses: MoveStatus[] = ['scheduled', 'in_progress', 'inspection_done', 'completed', 'cancelled']
const lifecycleSteps: MoveStatus[] = ['scheduled', 'in_progress', 'inspection_done', 'completed']
const directionTabs = [
  { value: '', label: 'moveEvents.allDirections' },
  { value: 'move_in', label: 'moveEvents.direction.move_in' },
  { value: 'move_out', label: 'moveEvents.direction.move_out' },
]

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const rangeStart = computed(() => (total.value === 0 ? 0 : (page.value - 1) * pageSize + 1))
const rangeEnd = computed(() => Math.min(page.value * pageSize, total.value))
const detailStatus = computed<MoveStatus>(() => (detail.value?.status ?? selected.value?.status ?? 'scheduled') as MoveStatus)
const isTerminal = computed(() => detailStatus.value === 'completed' || detailStatus.value === 'cancelled')
const canEditInspection = computed(() => detailStatus.value === 'in_progress' || detailStatus.value === 'inspection_done')

// Signed status of the report currently being viewed/edited.
const currentReport = computed(() => detail.value?.condition_reports.find((r) => r.kind === inspectionKind.value) ?? null)
const currentSignatures = computed(() => currentReport.value?.signatures ?? [])
function signatureFor(role: 'renter' | 'agency') { return currentSignatures.value.find((s) => s.role === role) ?? null }
const fullySigned = computed(() => !!signatureFor('renter') && !!signatureFor('agency'))
function formatDate(s?: string): string { return s ? formatCalendarDate(s) : '' }

// Move-out comparison: template rows with the move-in (entry) vs this move-out (exit) condition.
const showComparison = computed(() => selected.value?.direction === 'move_out' && !!moveInEntry.value)
const comparisonRows = computed(() => {
  const exit = detail.value?.condition_reports.find((r) => r.kind === 'exit')
  return templateRows.value.map((tpl) => {
    const entryHit = moveInEntry.value?.items.find((it) => it.area === tpl.area && it.item === tpl.item)
    const exitHit = exit?.items.find((it) => it.area === tpl.area && it.item === tpl.item)
    return { area: tpl.area, item: tpl.item, entry: entryHit?.condition ?? '', exit: exitHit?.condition ?? '', changed: !!entryHit?.condition && !!exitHit?.condition && entryHit.condition !== exitHit.condition }
  }).filter((r) => r.entry || r.exit)
})

const kpiCards = computed(() => {
  const s = summary.value
  return [
    { key: 'mi', label: 'moveEvents.kpis.scheduledMoveIns', value: s?.scheduled_move_ins ?? 0, color: 'text-teal-700' },
    { key: 'mo', label: 'moveEvents.kpis.scheduledMoveOuts', value: s?.scheduled_move_outs ?? 0, color: 'text-amber-700' },
    { key: 'ip', label: 'moveEvents.kpis.inProgress', value: s?.in_progress ?? 0, color: 'text-blue-700' },
    { key: 'ov', label: 'moveEvents.kpis.overdue', value: s?.overdue ?? 0, color: 'text-red-600' },
    { key: 'cr', label: 'moveEvents.kpis.completedRecent', value: s?.completed_recent ?? 0, color: 'text-gray-900' },
  ]
})

function statusClass(s: string): string {
  switch (s) {
    case 'completed': return 'bg-teal-100 text-teal-800'
    case 'cancelled': return 'bg-gray-100 text-gray-500'
    case 'in_progress': return 'bg-blue-50 text-blue-700'
    case 'inspection_done': return 'bg-amber-100 text-amber-800'
    default: return 'bg-yellow-50 text-yellow-700'
  }
}
function conditionColor(c: string): string {
  switch (c) {
    // 4-level scale (new/good/worn/bad) + legacy codes (fair/poor/damaged).
    case 'new': return 'text-teal-700'
    case 'good': return 'text-teal-700'
    case 'fair': return 'text-gray-700'
    case 'worn': return 'text-amber-700'
    case 'poor': return 'text-amber-700'
    case 'bad': return 'text-red-600'
    case 'damaged': return 'text-red-600'
    default: return 'text-gray-500'
  }
}
function stepReached(i: number): boolean {
  const order = lifecycleSteps.indexOf(detailStatus.value as MoveStatus)
  return order >= 0 && i <= order
}

async function loadSummary(): Promise<void> {
  try { summary.value = await moveEventService.summary() } catch { summary.value = null }
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const resp = await moveEventService.list({ direction: direction.value || undefined, status: status.value || undefined, page: page.value, pageSize })
    items.value = resp.items
    total.value = resp.total
    page.value = resp.page
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string } }; message?: string }
    error.value = e?.response?.data?.message || e?.message || t('moveEvents.loadFailed')
  } finally {
    loading.value = false
  }
}

function setDirection(v: string): void { direction.value = v; applyFilters() }
function applyFilters(): void { page.value = 1; selected.value = null; load() }
function goToPage(p: number): void { if (p >= 1 && p <= totalPages.value) { page.value = p; selected.value = null; load() } }

// Build the inspection grid from the predefined template, pre-filled from the
// saved report of the current kind (match by area+item).
function rebuildInspectionRows(): void {
  const saved = detail.value?.condition_reports.find((r) => r.kind === inspectionKind.value)
  inspectionRows.value = templateRows.value.map((tpl) => {
    const hit = saved?.items.find((it) => it.area === tpl.area && it.item === tpl.item)
    return { area: tpl.area, item: tpl.item, condition: hit?.condition ?? '', notes: hit?.notes ?? '', photo_file_ids: hit?.photo_file_ids ?? [] }
  })
}
watch([detail, inspectionKind, templateRows], () => { rebuildInspectionRows(); resolvePhotoUrls() })

// Room-grouped view of the (flat) inspection rows for rendering; each entry keeps
// the flat index so photo uploads/edits bind back to the saved row.
const inspectionGroups = computed(() => {
  const groups: Array<{ area: string; rows: Array<{ row: typeof inspectionRows.value[number]; index: number }> }> = []
  inspectionRows.value.forEach((row, index) => {
    let g = groups.find((x) => x.area === row.area)
    if (!g) { g = { area: row.area, rows: [] }; groups.push(g) }
    g.rows.push({ row, index })
  })
  return groups
})

async function loadTemplate(furnished = false): Promise<void> {
  try { template.value = await moveEventService.inspectionTemplate(furnished) } catch { template.value = null }
}

// Resolve display URLs for any photo ids we don't have cached yet (inspection + comparison).
async function resolvePhotoUrls(): Promise<void> {
  const ids = new Set<string>()
  inspectionRows.value.forEach((r) => r.photo_file_ids.forEach((id) => ids.add(id)))
  detail.value?.condition_reports.forEach((rep) => rep.items.forEach((it) => (it.photo_file_ids ?? []).forEach((id) => ids.add(id))))
  moveInEntry.value?.items.forEach((it) => (it.photo_file_ids ?? []).forEach((id) => ids.add(id)))
  for (const id of ids) {
    if (photoUrls.value[id]) continue
    try { const url = await moveEventService.photoUrl(id); if (url) photoUrls.value[id] = url } catch { /* skip */ }
  }
}

async function uploadPhoto(rowIdx: number, e: Event): Promise<void> {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !selected.value || busy.value) return
  busy.value = true
  try {
    const { id, url } = await moveEventService.uploadConditionPhoto(selected.value.id, file)
    if (id) {
      inspectionRows.value[rowIdx].photo_file_ids.push(id)
      if (url) photoUrls.value[id] = url
      else { const u = await moveEventService.photoUrl(id); if (u) photoUrls.value[id] = u }
      await saveInspection(false) // persist the photo link
    }
  } catch (err: unknown) {
    const ex = err as { response?: { data?: { message?: string } } }
    error.value = ex?.response?.data?.message || t('moveEvents.photoUploadFailed')
  } finally {
    busy.value = false
    input.value = ''
  }
}

async function selectEvent(m: MoveEvent): Promise<void> {
  selected.value = m
  detail.value = null
  moveInEntry.value = null
  inspectionKind.value = m.direction === 'move_out' ? 'exit' : 'entry'
  detailLoading.value = true
  try { detail.value = await moveEventService.get(m.id) } catch { detail.value = null } finally { detailLoading.value = false }
  if (m.direction === 'move_out') fetchMoveInEntry(m.lease_id)
}
function closeDrawer(): void { selected.value = null; detail.value = null; moveInEntry.value = null }

// For a move-out, load the lease's move-in entry report so the agent can compare.
async function fetchMoveInEntry(leaseId: string): Promise<void> {
  try {
    const resp = await moveEventService.list({ leaseId, direction: 'move_in', pageSize: 5 })
    // Prefer the most recent completed move-in.
    const moveIn = resp.items.find((e) => e.status === 'completed') || resp.items[0]
    if (!moveIn) return
    const d = await moveEventService.get(moveIn.id)
    moveInEntry.value = d.condition_reports.find((r) => r.kind === 'entry') ?? null
  } catch { moveInEntry.value = null }
}

async function refreshDetail(): Promise<void> {
  if (!selected.value) return
  detail.value = await moveEventService.get(selected.value.id)
  const idx = items.value.findIndex((i) => i.id === selected.value!.id)
  if (idx >= 0 && detail.value) items.value[idx].status = detail.value.status
}

async function act(action: string): Promise<void> {
  if (!selected.value || busy.value) return
  busy.value = true
  try { await moveEventService.update(selected.value.id, { action }); await refreshDetail(); await loadSummary() }
  catch (err: unknown) { const e = err as { response?: { data?: { message?: string } } }; error.value = e?.response?.data?.message || t('moveEvents.actionFailed') }
  finally { busy.value = false }
}

// Open the signature capture modal for a party (typed / drawn / uploaded).
const signingRole = ref<'renter' | 'agency' | null>(null)
const signingDefaultName = computed(() => (signingRole.value === 'renter' ? (selected.value?.renter_name || '') : ''))
function signAs(role: 'renter' | 'agency'): void {
  if (!selected.value || !currentReport.value || busy.value) return
  signingRole.value = role
}

async function onSignatureCaptured(payload: { method: string; signatory_name: string; signature_file_id?: string }): Promise<void> {
  const role = signingRole.value
  signingRole.value = null
  if (!selected.value || !role) return
  busy.value = true
  try {
    await moveEventService.signConditionReport(selected.value.id, {
      kind: inspectionKind.value,
      role,
      method: payload.method as 'typed' | 'drawn' | 'uploaded_pdf',
      signatory_name: payload.signatory_name,
      signature_file_id: payload.signature_file_id,
    })
    await refreshDetail()
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string } } }
    error.value = e?.response?.data?.message || t('moveEvents.actionFailed')
  } finally {
    busy.value = false
  }
}

async function saveInspection(sign = false): Promise<void> {
  if (!selected.value || busy.value) return
  busy.value = true
  try {
    const rows = inspectionRows.value.filter((r) => r.condition || r.notes || r.photo_file_ids.length)
    await moveEventService.saveConditionReport(selected.value.id, { kind: inspectionKind.value, sign, items: rows })
    await refreshDetail()
  } finally { busy.value = false }
}

async function addMeter(): Promise<void> {
  if (!selected.value || busy.value || !meterForm.utility || meterForm.value == null) return
  busy.value = true
  try { await moveEventService.addMeterReading(selected.value.id, { utility: meterForm.utility, value: meterForm.value, unit: meterForm.unit }); meterForm.utility = ''; meterForm.value = null; meterForm.unit = ''; await refreshDetail() }
  finally { busy.value = false }
}
async function addKey(): Promise<void> {
  if (!selected.value || busy.value || !keyForm.label) return
  busy.value = true
  try { await moveEventService.addKeyCustody(selected.value.id, { label: keyForm.label, count: keyForm.count || 1, action: keyForm.action }); keyForm.label = ''; keyForm.count = 1; await refreshDetail() }
  finally { busy.value = false }
}

const generatingDoc = ref(false)
const preparingDoc = ref(false)
const comparisonDocError = ref('')
// Generate the signed move-out condition report (état des lieux de sortie,
// move_condition_report) for the selected move-out's lease and open the download URL.
async function generateComparisonDoc(): Promise<void> {
  if (!selected.value || generatingDoc.value) return
  generatingDoc.value = true
  comparisonDocError.value = ''
  let waited = false
  try {
    // Language follows the tenant locale (resolved server-side) — not passed here.
    const resp = await documentTemplatesApi.generateDocument({
      document_type: 'move_condition_report',
      title: t('moveEvents.comparisonDocument'),
      entity_ref: `move_inspection:${selected.value.lease_id}`,
    }, { onPreparing: () => { waited = true; preparingDoc.value = true } })
    if (resp?.download_url) openGeneratedPdf(resp.download_url, { afterWait: waited, name: resp.document_number })
    else comparisonDocError.value = t('moveEvents.comparisonDocFailed')
  } catch (err: unknown) {
    comparisonDocError.value = documentErrorMessage(err, t, 'moveEvents.comparisonDocFailed')
  } finally {
    generatingDoc.value = false
    preparingDoc.value = false
  }
}


// Lease picker
function onLeaseSearch(): void {
  leasePickerOpen.value = true
  if (leaseSearchTimer) clearTimeout(leaseSearchTimer)
  leaseSearchTimer = setTimeout(doLeaseSearch, 250)
}
async function doLeaseSearch(): Promise<void> {
  const q = leaseQuery.value.trim()
  leaseSearching.value = true
  try {
    const resp = await leaseApi.getLeases({ search: q || undefined, limit: 8 } as never)
    const list = (resp as { leases?: unknown[]; items?: unknown[] }).leases || (resp as { items?: unknown[] }).items || []
    leaseResults.value = (list as Array<{ id: string; renterName?: string; renterSalutation?: string; propertyName?: string; leaseNumber?: string }>).map((l) => ({ id: l.id, renterName: l.renterName, renterSalutation: l.renterSalutation, propertyName: l.propertyName, leaseNumber: l.leaseNumber }))
  } catch { leaseResults.value = [] }
  finally { leaseSearching.value = false }
}
function selectLease(l: { id: string; renterName?: string; renterSalutation?: string; propertyName?: string; leaseNumber?: string }): void {
  createForm.lease_id = l.id
  leaseQuery.value = `${titledName(l.renterName, l.renterSalutation, t) || t('moveEvents.unknownRenter')} — ${l.propertyName || l.leaseNumber || l.id.slice(-6)}`
  leasePickerOpen.value = false
}

function openCreate(): void {
  createForm.lease_id = ''; createForm.direction = 'move_in'; createForm.scheduled_at = ''
  leaseQuery.value = ''; leaseResults.value = []; leasePickerOpen.value = false; createError.value = ''
  creating.value = true
  doLeaseSearch()
}
async function submitCreate(): Promise<void> {
  if (busy.value || !createForm.lease_id) return
  busy.value = true; createError.value = ''
  try {
    await moveEventService.create({ lease_id: createForm.lease_id, direction: createForm.direction, scheduled_at: createForm.scheduled_at || undefined })
    creating.value = false; page.value = 1; await load(); await loadSummary()
  } catch (err: unknown) { const e = err as { response?: { data?: { message?: string } } }; createError.value = e?.response?.data?.message || t('moveEvents.saveFailed') }
  finally { busy.value = false }
}

// Prefill the meter unit from the selected meter's configured unit (editable).
watch(() => meterForm.utility, (code) => {
  const m = meters.value.find((x) => x.code === code)
  if (m?.unit && !meterForm.unit) meterForm.unit = m.unit
})

onMounted(() => { load(); loadSummary(); loadTemplate() })
</script>
