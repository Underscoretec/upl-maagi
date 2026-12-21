<template>
  <div class="p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('renter.lifecycle.moveOutProcess') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ $t('renter.lifecycle.moveOutProcessDescription') }}</p>
    </div>

    <div v-if="loading" class="card p-8 text-center text-gray-400">{{ $t('common.loading') }}</div>

    <div v-else-if="!selected" class="card p-6">
      <div class="py-12 text-center">
        <TruckIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('renterMove.none') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('renterMove.noneHint') }}</p>
      </div>
    </div>

    <div v-else class="space-y-5">
      <!-- Context -->
      <div class="card p-4">
        <p class="text-sm text-gray-600">{{ $t('renterMove.property') }}: <span class="font-medium text-gray-900">{{ selected.property_title || '—' }}</span></p>
        <p v-if="selected.scheduled_at" class="text-sm text-gray-600">{{ $t('renterMove.scheduled') }}: <span class="font-medium text-gray-900">{{ formatDate(selected.scheduled_at) }}</span></p>
        <p class="mt-1 text-xs text-gray-400">{{ $t('renterMove.intro') }}</p>
      </div>

      <!-- Exit inspection -->
      <div class="card p-4">
        <div class="mb-3 flex items-center justify-between">
          <h2 class="text-sm font-semibold text-gray-900">{{ $t('renterMove.exitInspection') }}</h2>
          <span v-if="renterSigned" class="inline-flex items-center gap-0.5 rounded-full bg-teal-100 px-2 py-0.5 text-[10px] font-semibold text-teal-800"><CheckBadgeIcon class="h-3 w-3" />{{ $t('renterMove.youSigned') }}</span>
        </div>

        <div class="overflow-hidden rounded-md border border-gray-200">
          <table class="min-w-full text-xs">
            <thead class="bg-gray-50 text-gray-500">
              <tr>
                <th class="px-2 py-1 text-left">{{ $t('moveEvents.area') }}</th>
                <th class="px-2 py-1 text-left">{{ $t('moveEvents.item') }}</th>
                <th class="px-2 py-1 text-left">{{ $t('moveEvents.condition') }}</th>
                <th class="px-2 py-1 text-left">{{ $t('moveEvents.notesCol') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <template v-for="group in inspectionGroups" :key="group.area">
                <tr class="bg-gray-50/70">
                  <td colspan="4" class="px-2 py-1 text-[11px] font-semibold uppercase tracking-wide text-gray-500">{{ $t(`moveEvents.areas.${group.area}`, group.area) }}</td>
                </tr>
                <tr v-for="entry in group.rows" :key="entry.index">
                  <td class="px-2 py-1"></td>
                  <td class="px-2 py-1 text-gray-600">{{ $t(`moveEvents.items.${entry.row.item}`, entry.row.item) }}</td>
                  <td class="px-2 py-1">
                    <select v-model="entry.row.condition" :disabled="locked" class="w-full rounded border border-gray-300 px-1 py-0.5 text-xs">
                      <option value="">—</option>
                      <option v-for="c in conditionScale" :key="c.code" :value="c.code">{{ $t(`moveEvents.conditions.${c.code}`, c.label || c.code) }}</option>
                    </select>
                  </td>
                  <td class="px-2 py-1"><input v-model="entry.row.notes" :disabled="locked" class="w-full rounded border border-gray-300 px-1 py-0.5 text-xs" /></td>
                </tr>
              </template>
              <tr v-if="!inspectionGroups.length"><td colspan="4" class="px-2 py-2 text-center text-gray-400">{{ $t('moveEvents.none') }}</td></tr>
            </tbody>
          </table>
        </div>

        <p v-if="error" class="mt-2 text-xs text-red-600">{{ error }}</p>

        <div v-if="!locked" class="mt-3 flex items-center gap-2">
          <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy" @click="save">{{ $t('common.save') }}</button>
          <button type="button" class="btn-primary px-3 py-1.5 text-sm" :disabled="busy || !exitReport" @click="signAsRenter">{{ $t('renterMove.sign') }}</button>
          <span v-if="!exitReport" class="text-[11px] text-gray-400">{{ $t('renterMove.saveBeforeSign') }}</span>
        </div>
        <p v-else class="mt-2 text-[11px] text-gray-400">{{ $t('renterMove.locked') }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { promptDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { TruckIcon, CheckBadgeIcon } from '@heroicons/vue/24/outline'
import { renterService } from '@/services/renterService'
import { formatCalendarDate } from '@/utils/date'
import type { MoveEvent, MoveEventDetail, MoveInspectionTemplate, InspectionConditionOption } from '@/types/moveEvent'

const { t } = useI18n()

const loading = ref(true)
const busy = ref(false)
const error = ref('')
const selected = ref<MoveEvent | null>(null)
const detail = ref<MoveEventDetail | null>(null)
const template = ref<MoveInspectionTemplate | null>(null)
const rows = ref<Array<{ area: string; item: string; condition: string; notes: string }>>([])

const conditionScale = computed<InspectionConditionOption[]>(() => template.value?.condition_scale ?? [])
const templateRows = computed(() => (template.value?.rooms ?? []).flatMap((rm) => (rm.items ?? []).map((it) => ({ area: rm.key, item: it.key }))))
const exitReport = computed(() => detail.value?.condition_reports.find((r) => r.kind === 'exit') ?? null)
const renterSigned = computed(() => !!exitReport.value?.signatures?.some((s) => s.role === 'renter'))
// Once the renter has signed, the form is read-only.
const locked = computed(() => renterSigned.value)

const inspectionGroups = computed(() => {
  const groups: Array<{ area: string; rows: Array<{ row: typeof rows.value[number]; index: number }> }> = []
  rows.value.forEach((row, index) => {
    let g = groups.find((x) => x.area === row.area)
    if (!g) { g = { area: row.area, rows: [] }; groups.push(g) }
    g.rows.push({ row, index })
  })
  return groups
})

function formatDate(s?: string): string { return s ? formatCalendarDate(s) : '' }

function rebuildRows(): void {
  const saved = exitReport.value
  rows.value = templateRows.value.map((tpl) => {
    const hit = saved?.items.find((it) => it.area === tpl.area && it.item === tpl.item)
    return { area: tpl.area, item: tpl.item, condition: hit?.condition ?? '', notes: hit?.notes ?? '' }
  })
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const [list, tpl] = await Promise.all([
      renterService.getMyMoveEvents({ direction: 'move_out', limit: 5 }),
      renterService.getMyInspectionTemplate(false),
    ])
    template.value = tpl
    // Prefer an active (not completed/cancelled) move-out, else the most recent.
    const active = list.items.find((e) => e.status !== 'completed' && e.status !== 'cancelled')
    selected.value = active || list.items[0] || null
    if (selected.value) {
      detail.value = await renterService.getMyMoveEvent(selected.value.id)
    }
    rebuildRows()
  } catch (err: unknown) {
    error.value = errMsg(err, t('renterMove.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function save(): Promise<void> {
  if (!selected.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    const items = rows.value.filter((r) => r.condition || r.notes).map((r) => ({ area: r.area, item: r.item, condition: r.condition, notes: r.notes }))
    await renterService.saveMyConditionReport(selected.value.id, { kind: 'exit', items })
    detail.value = await renterService.getMyMoveEvent(selected.value.id)
    rebuildRows()
  } catch (err: unknown) {
    error.value = errMsg(err, t('renterMove.saveFailed'))
  } finally {
    busy.value = false
  }
}

async function signAsRenter(): Promise<void> {
  if (!selected.value || !exitReport.value || busy.value) return
  const name = await promptDialog({ message: t('renterMove.signPrompt'), confirmLabel: t('common.confirmDialog.sign') })
  if (name == null || !name.trim()) return
  busy.value = true
  error.value = ''
  try {
    await renterService.signMyConditionReport(selected.value.id, { kind: 'exit', role: 'renter', method: 'typed', signatory_name: name.trim() })
    detail.value = await renterService.getMyMoveEvent(selected.value.id)
    rebuildRows()
  } catch (err: unknown) {
    error.value = errMsg(err, t('renterMove.saveFailed'))
  } finally {
    busy.value = false
  }
}

function errMsg(err: unknown, fallback: string): string {
  const e = err as { response?: { data?: { message?: string } }; message?: string }
  return e?.response?.data?.message || e?.message || fallback
}

onMounted(load)
</script>
