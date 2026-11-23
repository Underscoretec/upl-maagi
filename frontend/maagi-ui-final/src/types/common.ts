export interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

export interface ErrorResponse {
  success: false
  message: string
  error?: string
  details?: string
  code?: string
  errors?: Array<{
    field: string
    message: string
  }>
}

export interface PaginationParams {
  page?: number
  page_size?: number
  limit?: number
  offset?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface DocumentTemplateResponse {
  id: string
  template_id?: string
  name: string
  document_type: string
  description?: string
  category?: string | null
  is_default?: boolean
  is_active?: boolean
  html_template?: string
  HTMLTemplate?: string
  css_content?: string
  current_version_id?: string | null
  version_number?: number
  is_system_template?: boolean
  based_on_template_id?: string | null
  supported_languages?: string[]
  created_at: string
  updated_at: string
  created_by?: string
  updated_by?: string | null
}

export type AxiosErrorResponse = {
  response?: {
    status?: number
    data?: ErrorResponse | { message?: string; details?: string; error?: string }
  }
  message?: string
}

