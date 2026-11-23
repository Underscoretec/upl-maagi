/**
 * Default Document Template (backend-backed)
 * Uses the documents API: GET /documents/templates/default/:documentType and
 * POST /documents/templates/:id/set-default. Defaults are per document type
 * and shared for all users in the tenant.
 */

import { defineStore } from 'pinia'
import { ref } from 'vue'
import { documentApi, type DocumentTemplate } from '@/services/documentApi'

export const useDefaultDocumentTemplateStore = defineStore('defaultDocumentTemplate', () => {
  const _cacheByType = ref<Record<string, DocumentTemplate | null>>({})

  async function getDefaultForType(documentType: string): Promise<DocumentTemplate | null> {
    if (_cacheByType.value[documentType] !== undefined) {
      return _cacheByType.value[documentType]
    }
    const template = await documentApi.getDefaultTemplate(documentType)
    _cacheByType.value[documentType] = template
    return template
  }

  async function setDefault(templateId: string): Promise<void> {
    await documentApi.setDefaultTemplate(templateId)
    // Invalidate cache so next fetch gets fresh default
    _cacheByType.value = {}
  }

  function invalidateCache() {
    _cacheByType.value = {}
  }

  return {
    getDefaultForType,
    setDefault,
    invalidateCache,
  }
})
