import { ref } from 'vue'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import type { GenerateDocumentPayload, GenerateDocumentResponse } from '@/services/documentTemplatesApi'
import { useToast } from '@/composables/useToast'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'

export interface DocumentGenerationOptions {
  entityType: 'lease' | 'owner' | 'invoice'
  entityId: string
  entityLabel: string
}

export interface DocumentGenerationModalProps {
  visible: boolean
  entityType: 'lease' | 'owner' | 'invoice'
  entityId: string
  entityLabel: string
}

export function useDocumentGeneration() {
  const { t } = useRoleAwareI18n()
  const toast = useToast()

  const showModal = ref(false)
  const modalProps = ref<DocumentGenerationModalProps>({
    visible: false,
    entityType: 'lease',
    entityId: '',
    entityLabel: ''
  })
  const isGenerating = ref(false)
  const lastResult = ref<GenerateDocumentResponse | null>(null)
  const error = ref<string | null>(null)

  const openGenerateDocument = (options: DocumentGenerationOptions) => {
    modalProps.value = {
      visible: true,
      entityType: options.entityType,
      entityId: options.entityId,
      entityLabel: options.entityLabel
    }
    showModal.value = true
  }

  const closeModal = () => {
    showModal.value = false
    modalProps.value.visible = false
  }

  const generateDocument = async (payload: GenerateDocumentPayload): Promise<GenerateDocumentResponse> => {
    isGenerating.value = true
    error.value = null

    try {
      const result = await documentTemplatesApi.generateDocument(payload)
      lastResult.value = result
      toast.success(
        t('documents.templates.generate.success'),
        t('documents.templates.generate.downloadReady'),
        {
          action: {
            label: t('documents.templates.generate.successDownload'),
            onClick: () => {
              window.open(result.download_url, '_blank')
            }
          }
        }
      )
      return result
    } catch (err: unknown) {
      const axiosErr = err as { response?: { data?: { error?: { message?: string } } }; message?: string }
      const message = axiosErr?.response?.data?.error?.message || axiosErr?.message || t('documents.templates.generate.error')
      error.value = message
      toast.error(message, t('documents.templates.generate.error'))
      throw err
    } finally {
      isGenerating.value = false
    }
  }

  return {
    showModal,
    modalProps,
    openGenerateDocument,
    closeModal,
    generateDocument,
    isGenerating,
    lastResult,
    error
  }
}
