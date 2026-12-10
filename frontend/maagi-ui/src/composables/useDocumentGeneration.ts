import { ref } from 'vue'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import type { GenerateDocumentPayload, GenerateDocumentResponse } from '@/services/documentTemplatesApi'
import { useToast } from '@/composables/useToast'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { DocumentStillPreparingError, documentErrorMessage } from '@/services/documentRender'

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
  /** The PDF needs more than a moment: the screen shows "Preparing the PDF…". */
  const isPreparing = ref(false)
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
      const result = await documentTemplatesApi.generateDocument(payload, {
        onPreparing: () => {
          isPreparing.value = true
          toast.info(t('documents.rendering.preparing'))
        }
      })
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
      if (err instanceof DocumentStillPreparingError) {
        // Not an error: a toast tells the user when the PDF is ready.
        toast.info(t('documents.rendering.stillPreparing'))
        throw err
      }
      const message = documentErrorMessage(err, t, 'documents.templates.generate.error')
      error.value = message
      toast.error(message, t('documents.templates.generate.error'))
      throw err
    } finally {
      isGenerating.value = false
      isPreparing.value = false
    }
  }

  return {
    showModal,
    modalProps,
    openGenerateDocument,
    closeModal,
    generateDocument,
    isGenerating,
    isPreparing,
    lastResult,
    error
  }
}
