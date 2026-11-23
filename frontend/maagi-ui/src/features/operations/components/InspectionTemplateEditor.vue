<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="absolute inset-0 bg-black/30" @click="$emit('close')"></div>
    <div class="relative flex max-h-[90vh] w-full max-w-2xl flex-col rounded-lg bg-white shadow-xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-gray-200 px-5 py-3">
        <div>
          <h2 class="text-sm font-semibold text-gray-900">{{ t('moveEvents.editor.title') }}</h2>
          <p class="text-[11px] text-gray-500">{{ t('moveEvents.editor.subtitle') }}</p>
        </div>
        <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100" @click="$emit('close')"><XMarkIcon class="h-5 w-5" /></button>
      </div>

      <div v-if="loading" class="px-5 py-8 text-center text-sm text-gray-400">{{ t('common.loading') }}</div>

      <template v-else>
        <div class="flex-1 space-y-5 overflow-y-auto px-5 py-4">
          <p class="rounded-md bg-gray-50 px-3 py-2 text-[11px] text-gray-500">{{ t('moveEvents.editor.inheritNote') }}</p>

          <!-- Meters -->
          <section>
            <SectionHeader :title="t('moveEvents.editor.metersSection')" :custom="custom.meters" @toggle="toggleSection('meters')" />
            <div v-if="!custom.meters" class="flex flex-wrap gap-1.5 text-xs text-gray-500">
              <span v-for="m in editor?.effective.meters" :key="m.code" class="rounded-full bg-gray-100 px-2 py-0.5">
                {{ m.label || t(`moveEvents.utilities.${m.code}`, m.code) }}<span v-if="m.unit" class="text-gray-400"> · {{ m.unit }}</span>
              </span>
              <span v-if="!editor?.effective.meters.length" class="text-gray-400">{{ t('moveEvents.none') }}</span>
            </div>
            <div v-else class="space-y-1.5">
              <div v-for="(m, i) in draft.meters" :key="i" class="flex items-center gap-2">
                <input v-model="m.code" :placeholder="t('moveEvents.editor.codePh')" class="w-32 rounded border border-gray-300 px-2 py-1 text-xs" />
                <input v-model="m.unit" :placeholder="t('moveEvents.editor.unitPh')" class="w-20 rounded border border-gray-300 px-2 py-1 text-xs" />
                <input v-model="m.label" :placeholder="t('moveEvents.editor.labelPh')" class="flex-1 rounded border border-gray-300 px-2 py-1 text-xs" />
                <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-500" @click="draft.meters.splice(i, 1)"><TrashIcon class="h-4 w-4" /></button>
              </div>
              <button type="button" class="text-xs font-medium text-primary-600 hover:underline" @click="draft.meters.push({ code: '', unit: '', label: '' })">+ {{ t('moveEvents.editor.addMeter') }}</button>
            </div>
          </section>

          <!-- Condition scale -->
          <section>
            <SectionHeader :title="t('moveEvents.editor.scaleSection')" :custom="custom.scale" @toggle="toggleSection('scale')" />
            <div v-if="!custom.scale" class="flex flex-wrap gap-1.5 text-xs text-gray-500">
              <span v-for="c in editor?.effective.condition_scale" :key="c.code" class="rounded-full bg-gray-100 px-2 py-0.5">{{ c.label || t(`moveEvents.conditions.${c.code}`, c.code) }}</span>
              <span v-if="!editor?.effective.condition_scale.length" class="text-gray-400">{{ t('moveEvents.none') }}</span>
            </div>
            <div v-else class="space-y-1.5">
              <div v-for="(c, i) in draft.scale" :key="i" class="flex items-center gap-2">
                <input v-model="c.code" :placeholder="t('moveEvents.editor.codePh')" class="w-32 rounded border border-gray-300 px-2 py-1 text-xs" />
                <input v-model="c.label" :placeholder="t('moveEvents.editor.labelPh')" class="flex-1 rounded border border-gray-300 px-2 py-1 text-xs" />
                <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-500" @click="draft.scale.splice(i, 1)"><TrashIcon class="h-4 w-4" /></button>
              </div>
              <button type="button" class="text-xs font-medium text-primary-600 hover:underline" @click="draft.scale.push({ code: '', label: '' })">+ {{ t('moveEvents.editor.addScale') }}</button>
            </div>
          </section>

          <!-- Rooms & items -->
          <section>
            <SectionHeader :title="t('moveEvents.editor.roomsSection')" :custom="custom.rooms" @toggle="toggleSection('rooms')" />
            <div v-if="!custom.rooms" class="space-y-1 text-xs text-gray-500">
              <div v-for="r in editor?.effective.rooms" :key="r.key">
                <span class="font-medium text-gray-700">{{ r.label || t(`moveEvents.areas.${r.key}`, r.key) }}:</span>
                {{ r.items.map((it) => it.label || t(`moveEvents.items.${it.key}`, it.key)).join(', ') }}
              </div>
              <span v-if="!editor?.effective.rooms.length" class="text-gray-400">{{ t('moveEvents.none') }}</span>
            </div>
            <div v-else class="space-y-3">
              <div v-for="(r, ri) in draft.rooms" :key="ri" class="rounded-md border border-gray-200 p-2">
                <div class="mb-1.5 flex items-center gap-2">
                  <input v-model="r.key" :placeholder="t('moveEvents.editor.roomCodePh')" class="w-32 rounded border border-gray-300 px-2 py-1 text-xs font-medium" />
                  <input v-model="r.label" :placeholder="t('moveEvents.editor.labelPh')" class="flex-1 rounded border border-gray-300 px-2 py-1 text-xs" />
                  <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-500" :title="t('moveEvents.editor.removeRoom')" @click="draft.rooms.splice(ri, 1)"><TrashIcon class="h-4 w-4" /></button>
                </div>
                <div class="space-y-1 pl-4">
                  <div v-for="(it, ii) in r.items" :key="ii" class="flex items-center gap-2">
                    <input v-model="it.key" :placeholder="t('moveEvents.editor.itemCodePh')" class="w-32 rounded border border-gray-300 px-2 py-0.5 text-xs" />
                    <input v-model="it.label" :placeholder="t('moveEvents.editor.labelPh')" class="flex-1 rounded border border-gray-300 px-2 py-0.5 text-xs" />
                    <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-500" @click="r.items.splice(ii, 1)"><TrashIcon class="h-3.5 w-3.5" /></button>
                  </div>
                  <button type="button" class="text-[11px] font-medium text-primary-600 hover:underline" @click="r.items.push({ key: '', label: '' })">+ {{ t('moveEvents.editor.addItem') }}</button>
                </div>
              </div>
              <button type="button" class="text-xs font-medium text-primary-600 hover:underline" @click="draft.rooms.push({ key: '', label: '', items: [] })">+ {{ t('moveEvents.editor.addRoom') }}</button>
            </div>
          </section>

          <p v-if="error" class="text-xs text-red-600">{{ error }}</p>
        </div>

        <!-- Footer -->
        <div class="flex items-center justify-between border-t border-gray-200 px-5 py-3">
          <button
            v-if="editor?.has_override"
            type="button"
            class="text-xs font-medium text-gray-500 hover:text-red-600"
            :disabled="busy"
            @click="resetAll"
          >{{ t('moveEvents.editor.resetAll') }}</button>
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
import { ref, reactive, onMounted, h, defineComponent } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { moveEventService } from '@/services/moveEventService'
import { requestChangeReason } from '@/composables/useChangeReason'
import type { InspectionTemplateEditor, MoveInspectionTemplate } from '@/types/moveEvent'

const { t } = useI18n()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved', effective: MoveInspectionTemplate): void }>()

// Small inline header with the inherited/custom toggle (keeps the template tidy).
const SectionHeader = defineComponent({
  props: { title: { type: String, required: true }, custom: { type: Boolean, required: true } },
  emits: ['toggle'],
  setup(props, { emit: e }) {
    return () =>
      h('div', { class: 'mb-2 flex items-center justify-between' }, [
        h('h3', { class: 'flex items-center gap-2 text-xs font-medium uppercase tracking-wide text-gray-500' }, [
          props.title,
          h('span', {
            class: props.custom
              ? 'rounded-full bg-primary-100 px-2 py-0.5 text-[10px] font-semibold text-primary-700'
              : 'rounded-full bg-gray-100 px-2 py-0.5 text-[10px] font-medium text-gray-500',
          }, props.custom ? t('moveEvents.editor.custom') : t('moveEvents.editor.inherited')),
        ]),
        h('button', {
          type: 'button',
          class: 'text-[11px] font-medium text-primary-600 hover:underline',
          onClick: () => e('toggle'),
        }, props.custom ? t('moveEvents.editor.resetSection') : t('moveEvents.editor.customize')),
      ])
  },
})

const loading = ref(true)
const busy = ref(false)
const error = ref('')
const editor = ref<InspectionTemplateEditor | null>(null)

const custom = reactive({ meters: false, scale: false, rooms: false })
const draft = reactive<{
  meters: Array<{ code: string; unit: string; label: string }>
  scale: Array<{ code: string; label: string }>
  rooms: Array<{ key: string; label: string; items: Array<{ key: string; label: string }> }>
}>({ meters: [], scale: [], rooms: [] })

function seedDraft(ed: InspectionTemplateEditor): void {
  // A section is "custom" when the raw override carries it; seed each editable
  // list from the override if custom, else from the resolved effective values.
  custom.meters = ed.override.meters.length > 0
  custom.scale = ed.override.condition_scale.length > 0
  custom.rooms = ed.override.rooms.length > 0
  const src = (section: 'meters' | 'scale' | 'rooms') => (custom[section] ? ed.override : ed.effective)
  draft.meters = src('meters').meters.map((m) => ({ code: m.code, unit: m.unit ?? '', label: m.label ?? '' }))
  draft.scale = src('scale').condition_scale.map((c) => ({ code: c.code, label: c.label ?? '' }))
  draft.rooms = src('rooms').rooms.map((r) => ({ key: r.key, label: r.label ?? '', items: (r.items ?? []).map((it) => ({ key: it.key, label: it.label ?? '' })) }))
}

function toggleSection(section: 'meters' | 'scale' | 'rooms'): void {
  custom[section] = !custom[section]
  if (!editor.value) return
  // Re-seed the section's draft from effective when turning customize ON so the
  // agency starts from the current resolved values rather than a blank list.
  if (custom[section]) {
    if (section === 'meters') draft.meters = editor.value.effective.meters.map((m) => ({ code: m.code, unit: m.unit ?? '', label: m.label ?? '' }))
    if (section === 'scale') draft.scale = editor.value.effective.condition_scale.map((c) => ({ code: c.code, label: c.label ?? '' }))
    if (section === 'rooms') draft.rooms = editor.value.effective.rooms.map((r) => ({ key: r.key, label: r.label ?? '', items: (r.items ?? []).map((it) => ({ key: it.key, label: it.label ?? '' })) }))
  }
}

async function load(): Promise<void> {
  loading.value = true
  try {
    const ed = await moveEventService.inspectionTemplateOverride(false)
    editor.value = ed
    seedDraft(ed)
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.editor.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function save(): Promise<void> {
  if (busy.value) return
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.inspectionSave'),
  })
  if (!reason) return
  busy.value = true
  error.value = ''
  // Build the override: only the sections toggled custom are sent; empty
  // sections inherit L1/L0 server-side.
  const tpl: MoveInspectionTemplate = {
    furnished: false,
    meters: custom.meters ? draft.meters.map((m) => ({ code: m.code, unit: m.unit || undefined, label: m.label || undefined })) : [],
    condition_scale: custom.scale ? draft.scale.map((c) => ({ code: c.code, label: c.label || undefined })) : [],
    rooms: custom.rooms ? draft.rooms.map((r) => ({ key: r.key, label: r.label || undefined, items: r.items.map((it) => ({ key: it.key, label: it.label || undefined })) })) : [],
  }
  try {
    const ed = await moveEventService.saveInspectionTemplateOverride(tpl, reason)
    emit('saved', ed.effective)
    emit('close')
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.editor.saveFailed'))
  } finally {
    busy.value = false
  }
}

async function resetAll(): Promise<void> {
  if (busy.value) return
  const reason = await requestChangeReason({
    kind: 'reset',
    summary: t('changeReason.summary.inspectionReset'),
  })
  if (!reason) return
  busy.value = true
  error.value = ''
  try {
    const ed = await moveEventService.resetInspectionTemplateOverride(reason, false)
    emit('saved', ed.effective)
    emit('close')
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.editor.saveFailed'))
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
