<!--
  Documents whose PDF could not be rendered. Shown to agency admins only, and
  only when there is at least one. Retry queues the render again; the row stays
  (marked as queued) until the render succeeds, then it disappears on reload.
-->
<template>
  <section
    v-if="failures.length"
    class="mb-6 rounded-lg border border-amber-200 bg-amber-50"
    data-testid="render-failures"
    aria-labelledby="render-failures-title"
  >
    <header class="flex flex-wrap items-start justify-between gap-3 px-4 py-3">
      <div>
        <h2 id="render-failures-title" class="text-sm font-semibold text-amber-900">
          {{ failures.length === 1 ? t('documents.renderFailures.titleOne') : t('documents.renderFailures.titleOther', { count: failures.length }) }}
        </h2>
        <p class="mt-0.5 text-sm text-amber-800">{{ t('documents.renderFailures.description') }}</p>
      </div>
      <button
        type="button"
        class="inline-flex h-9 items-center rounded-md border border-amber-300 bg-white px-3 text-sm font-medium text-amber-900 hover:bg-amber-100 disabled:opacity-50"
        :disabled="loading"
        data-testid="render-failures-reload"
        @click="load"
      >
        {{ t('documents.renderFailures.reload') }}
      </button>
    </header>

    <p v-if="error" class="px-4 pb-2 text-sm text-red-700" role="alert">{{ error }}</p>

    <div class="overflow-x-auto">
      <table class="min-w-full divide-y divide-amber-200 text-sm">
        <thead>
          <tr class="text-left text-xs font-medium uppercase tracking-wide text-amber-900/70">
            <th scope="col" class="px-4 py-2">{{ t('documents.renderFailures.columns.document') }}</th>
            <th scope="col" class="px-4 py-2">{{ t('documents.renderFailures.columns.reason') }}</th>
            <th scope="col" class="px-4 py-2">{{ t('documents.renderFailures.columns.failedAt') }}</th>
            <th scope="col" class="px-4 py-2"><span class="sr-only">{{ t('documents.renderFailures.retry') }}</span></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-amber-100 bg-white">
          <tr v-for="f in failures" :key="f.id" :data-testid="`render-failure-${f.id}`">
            <td class="px-4 py-2">
              <div class="font-medium text-gray-900">{{ f.label || t('documents.renderFailures.noLabel') }}</div>
              <div class="text-xs text-gray-500">{{ kindLabel(f.kind) }}</div>
            </td>
            <td class="px-4 py-2 text-gray-700">{{ reasonLabel(f.error_code) }}</td>
            <td class="px-4 py-2 tabular-nums text-gray-700">{{ formatDateTime(f.failed_at, locale) }}</td>
            <td class="px-4 py-2 text-right">
              <span v-if="isQueued(f)" class="text-xs text-gray-500" :data-testid="`render-failure-queued-${f.id}`">
                {{ t('documents.renderFailures.queued') }}
              </span>
              <button
                v-else
                type="button"
                class="inline-flex h-8 items-center rounded-md border border-gray-300 bg-white px-3 text-sm font-medium text-gray-800 hover:bg-gray-50 disabled:opacity-50"
                :disabled="retrying === f.id"
                :data-testid="`render-failure-retry-${f.id}`"
                @click="retry(f)"
              >
                {{ t('documents.renderFailures.retry') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { renderFailuresApi, type RenderFailure } from '@/services/renderFailuresApi'
import { formatDateTime } from '@/utils/date'

const { t, te, locale } = useI18n()
const failures = ref<RenderFailure[]>([])
const loading = ref(false)
const retrying = ref<string | null>(null)
const error = ref('')

function kindLabel(kind: string): string {
  const key = `documents.renderFailures.kinds.${kind}`
  return te(key) ? t(key) : t('documents.renderFailures.kinds.other')
}

function reasonLabel(code: string): string {
  const key = `documents.renderFailures.reasons.${code}`
  return te(key) ? t(key) : t('documents.renderFailures.reasons.render_failed')
}

// A retry was queued after the last failure: the job has not failed again yet.
function isQueued(f: RenderFailure): boolean {
  return !!f.retried_at && f.retried_at >= f.failed_at
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    failures.value = await renderFailuresApi.list()
  } catch {
    error.value = t('documents.renderFailures.loadFailed')
  } finally {
    loading.value = false
  }
}

async function retry(f: RenderFailure) {
  retrying.value = f.id
  error.value = ''
  try {
    const updated = await renderFailuresApi.retry(f.id)
    failures.value = failures.value.map((x) => (x.id === f.id ? updated : x))
  } catch {
    error.value = t('documents.renderFailures.retryFailed')
  } finally {
    retrying.value = null
  }
}

onMounted(load)
defineExpose({ load })
</script>
