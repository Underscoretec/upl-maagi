export interface TemplateField {
  name: string
  type: 'array' | 'object' | string
  group?: string
  label: string
  props?: string[] // For object type - list of property names
  itemProps?: string[] // For array type - list of item property names
  required?: boolean
  validation?: {
    min?: number
    max?: number
    pattern?: string
    minLength?: number
    maxLength?: number
  }
}

export interface TemplateWithFields {
  fields?: TemplateField[]
}
