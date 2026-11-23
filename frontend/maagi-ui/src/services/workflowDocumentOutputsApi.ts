import { createApiClient, handleApiResponse } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'

export interface DocumentOutput {
  document_type: string
  template_id?: string
  enabled: boolean
  auto_send?: boolean
}

export interface StageWithOutputs {
  stage_id: string
  stage_label: string
  required: boolean
  document_outputs: DocumentOutput[]
}

class WorkflowDocumentOutputsApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 15000 })
  }

  async getWorkflowOutputs(workflowType: string): Promise<StageWithOutputs[]> {
    try {
      const response = await this.client.get<ApiResponse<StageWithOutputs[]>>(
        `/documents/workflow-outputs/${workflowType}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Get workflow outputs API call failed:', error.message)
      throw error
    }
  }

  async updateStageOutputs(
    workflowType: string,
    stageId: string,
    outputs: DocumentOutput[]
  ): Promise<void> {
    try {
      const response = await this.client.put<ApiResponse<void>>(
        `/documents/workflow-outputs/${workflowType}/stages/${stageId}`,
        { document_outputs: outputs }
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.error('Update stage outputs API call failed:', error.message)
      throw error
    }
  }
}

export const workflowDocumentOutputsApi = new WorkflowDocumentOutputsApiService()
