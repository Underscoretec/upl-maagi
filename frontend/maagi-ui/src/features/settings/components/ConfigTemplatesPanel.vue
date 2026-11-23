<template>
  <div class="bg-white border border-gray-200 rounded-2xl shadow-sm overflow-hidden" data-testid="cfg-templates-panel">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7">
          <path stroke-linecap="round" stroke-linejoin="round" d="M7 2.5h7l4 4v15H7z" /><path stroke-linecap="round" stroke-linejoin="round" d="M14 2.5v4h4" />
        </svg>
      </span>
      <div>
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.navRows.templates.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('documents.templates.description') }}</p>
      </div>
    </div>

    <div v-if="loading" class="py-10 text-center">
      <div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div>
    </div>

    <div v-else class="overflow-x-auto">
      <table class="w-full text-sm">
        <thead>
          <tr class="text-left text-[11px] uppercase tracking-wide text-gray-400 border-b border-gray-100">
            <th class="px-5 py-2.5 font-semibold">{{ t('configuration.templates.col.document', 'Document') }}</th>
            <th class="px-5 py-2.5 font-semibold">{{ t('configuration.templates.col.template', 'Template') }}</th>
            <th class="px-5 py-2.5 font-semibold">{{ t('configuration.templates.col.status', 'Status') }}</th>
            <th class="px-5 py-2.5"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="tpl in templates" :key="tpl.id" class="border-b border-gray-50 last:border-0">
            <td class="px-5 py-3 font-medium text-gray-900">{{ humanize(tpl.document_type) }}</td>
            <td class="px-5 py-3 text-gray-600">{{ tpl.name }}</td>
            <td class="px-5 py-3">
              <span v-if="tpl.is_default" class="inline-flex items-center rounded-full bg-primary-50 px-2.5 py-0.5 text-xs font-semibold text-primary-700">{{ t('configuration.templates.status.default', 'Default') }}</span>
              <span v-else-if="tpl.is_active" class="inline-flex items-center rounded-full bg-green-50 px-2.5 py-0.5 text-xs font-semibold text-green-700">{{ t('configuration.templates.status.active', 'Active') }}</span>
              <span v-else class="inline-flex items-center rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-semibold text-gray-500">{{ t('configuration.templates.status.inactive', 'Inactive') }}</span>
            </td>
            <td class="px-5 py-3 text-right whitespace-nowrap">
              <button type="button" class="inline-flex items-center gap-1 text-primary-600 hover:text-primary-700 font-medium" @click="openEditor">
                <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M4 20h4L18 10l-4-4L4 16z" /><path stroke-linecap="round" stroke-linejoin="round" d="M13 7l4 4" /></svg>
                {{ t('configuration.templates.edit', 'Edit') }}
              </button>
              <span class="text-gray-300 mx-1.5">·</span>
              <button type="button" class="inline-flex items-center gap-1 text-primary-600 hover:text-primary-700 font-medium" @click="openEditor">
                <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="2.5" /></svg>
                {{ t('configuration.templates.preview', 'Preview') }}
              </button>
            </td>
          </tr>
          <tr v-if="!templates.length">
            <td colspan="4" class="px-5 py-8 text-center text-gray-500">{{ t('documents.templates.noResults', 'No templates yet.') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { documentTemplatesApi, type DocumentTemplate } from '@/services/documentTemplatesApi'

const { t } = useI18n()
const router = useRouter()

const templates = ref<DocumentTemplate[]>([])
const loading = ref(true)

function humanize(docType: string): string {
  const s = (docType || '').replace(/_/g, ' ').trim()
  return s ? s.charAt(0).toUpperCase() + s.slice(1) : docType
}

function openEditor() {
  router.push({ name: 'document-templates' }).catch(() => {})
}

onMounted(async () => {
  try {
    const res = await documentTemplatesApi.listTemplates({ limit: 50 })
    templates.value = res.templates || []
  } catch {
    templates.value = []
  } finally {
    loading.value = false
  }
})
</script>
