<template>
  <section class="bg-white shadow rounded-lg px-4 py-5 sm:p-6">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h3 class="text-lg font-medium text-gray-900">Settings history</h3>
        <p class="mt-1 text-sm text-gray-500 max-w-3xl">
          Every configuration change is recorded. Roll back to restore a prior
          version — this appends a new entry and never erases history.
        </p>
      </div>
      <button
        type="button"
        class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
        :disabled="loading"
        @click="load"
      >Refresh</button>
    </div>

    <div v-if="loading" class="mt-6 text-sm text-gray-500">Loading…</div>
    <div v-else-if="loadError" class="mt-6 rounded-md bg-red-50 p-3 text-sm text-red-700">
      {{ loadError }}
    </div>
    <div v-else-if="versions.length === 0" class="mt-6 text-sm text-gray-500">No history yet.</div>

    <ul v-else role="list" class="mt-5 divide-y divide-gray-100 border-t border-gray-100">
      <li
        v-for="(v, i) in versions"
        :key="v.id"
        class="flex items-center justify-between gap-4 py-3"
      >
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <span class="text-sm font-medium text-gray-900">v{{ v.version }}</span>
            <span :class="kindClass(v.changeKind)">{{ v.changeKind }}</span>
            <span v-if="i === 0" class="inline-flex items-center rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700">current</span>
          </div>
          <p class="mt-0.5 truncate text-sm text-gray-600">
            {{ v.reason || '—' }}
            <span v-if="v.rolledBackFrom" class="text-gray-400">(from v{{ v.rolledBackFrom }})</span>
          </p>
          <p class="mt-0.5 text-xs text-gray-400">
            {{ formatDateTime(v.createdAt, locale) }}
            <span v-if="v.changedBy" :title="v.changedBy">· {{ t('changeReason.history.by', { user: v.changedBy }) }}</span>
          </p>
        </div>
        <button
          type="button"
          class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
          :disabled="i === 0 || rollingBack !== null"
          :title="i === 0 ? 'Already the current version' : 'Roll back to this version'"
          @click="confirmRollback(v.version)"
        >{{ rollingBack === v.version ? 'Rolling back…' : 'Roll back' }}</button>
      </li>
    </ul>

    <p v-if="actionError" class="mt-4 text-sm text-red-700">{{ actionError }}</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { configApi, type SettingsVersion, type ChangeKind } from '@/services/configApi'
import { formatDateTime } from '@/utils/date'
import { requestChangeReason } from '@/composables/useChangeReason'

const emit = defineEmits<{ (e: 'rolled-back', toVersion: number): void }>()

const { t, locale } = useI18n()

const loading = ref(true)
const loadError = ref('')
const versions = ref<SettingsVersion[]>([])

const rollingBack = ref<number | null>(null)
const actionError = ref('')

function kindClass(kind: ChangeKind): string {
  const map: Record<ChangeKind, string> = {
    set: 'bg-blue-100 text-blue-700',
    rollback: 'bg-amber-100 text-amber-700',
    backfill: 'bg-gray-100 text-gray-600',
  }
  return [
    'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium',
    map[kind] || 'bg-gray-100 text-gray-600',
  ].join(' ')
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    versions.value = await configApi.getHistory()
  } catch (err) {
    loadError.value = (err as Error).message || 'Failed to load history'
  } finally {
    loading.value = false
  }
}

async function confirmRollback(version: number) {
  actionError.value = ''
  const reason = await requestChangeReason({
    kind: 'rollback',
    summary: t('changeReason.summary.rollback', { version }),
  })
  if (!reason) return
  await doRollback(version, reason)
}

async function doRollback(version: number, reason: string) {
  rollingBack.value = version
  actionError.value = ''
  try {
    await configApi.rollback(version, reason)
    await load()
    emit('rolled-back', version)
  } catch (err) {
    actionError.value = (err as Error).message || 'Rollback failed'
  } finally {
    rollingBack.value = null
  }
}

onMounted(load)
</script>
