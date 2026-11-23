/**
 * Role-Aware Forms Composable
 * 
 * Provides intelligent form adaptation based on user roles, permissions,
 * and organizational context. Automatically adjusts field visibility,
 * validation rules, and form behavior.
 */

import { computed, ref, reactive, watch, type Ref } from 'vue'
import { useUserContext } from './useUserContext'
import { useRolePermissions } from './useRolePermissions'
import { useRoleAwareI18n } from './useRoleAwareI18n'
import type { UIProfile, RoleCategory, PermissionScope } from '@/types/roles'

// Form field configuration
export interface RoleAwareFieldConfig {
  name: string
  type: 'text' | 'email' | 'number' | 'select' | 'multiselect' | 'textarea' | 'checkbox' | 'radio' | 'date' | 'file'
  labelKey: string
  required?: boolean | ((context: FormRoleContext) => boolean)
  visible?: boolean | ((context: FormRoleContext) => boolean)
  disabled?: boolean | ((context: FormRoleContext) => boolean)
  readonly?: boolean | ((context: FormRoleContext) => boolean)
  
  // Role-specific configurations
  roleConfig?: {
    [key in UIProfile | RoleCategory | string]?: Partial<RoleAwareFieldConfig>
  }
  
  // Permission-based visibility
  requiresPermission?: string
  requiresRole?: string | string[]
  
  // Validation rules
  validation?: {
    min?: number
    max?: number
    pattern?: RegExp
    custom?: (value: any, context: FormRoleContext) => string | null
  }
  
  // Field options for select/radio
  options?: Array<{ value: any; labelKey: string; requiresPermission?: string }>
  
  // Help text and descriptions
  helpKey?: string
  descriptionKey?: string
  
  // Conditional logic
  dependsOn?: string
  showWhen?: (values: Record<string, any>, context: FormRoleContext) => boolean
  
  // Advanced features
  autocomplete?: string
  placeholder?: string
  defaultValue?: any | ((context: FormRoleContext) => any)
}

export interface FormRoleContext {
  user: any
  primaryRole: any
  uiProfile: UIProfile
  organizationContext: any
  permissions: Record<string, string[]>
  deviceType: 'mobile' | 'tablet' | 'desktop'
}

export interface RoleAwareFormConfig {
  formId: string
  fields: RoleAwareFieldConfig[]
  submitPermission?: string
  submitRoles?: string[]
  
  // Form behavior
  autoSave?: boolean
  validateOnChange?: boolean
  showProgress?: boolean
  
  // Layout configuration
  layout?: 'single-column' | 'two-column' | 'grid' | 'tabs' | 'accordion'
  groupFields?: Array<{
    title: string
    fields: string[]
    collapsible?: boolean
    requiresPermission?: string
  }>
  
  // Role-specific form modifications
  roleModifications?: {
    [key in UIProfile | RoleCategory | string]?: {
      title?: string
      layout?: string
      additionalFields?: RoleAwareFieldConfig[]
      hiddenFields?: string[]
      requiredFields?: string[]
      readonlyFields?: string[]
    }
  }
}

/**
 * Main role-aware forms composable
 */
export function useRoleAwareForms(config: RoleAwareFormConfig) {
  // Composables
  const userContext = useUserContext()
  const rolePermissions = useRolePermissions()
  const { tr } = useRoleAwareI18n()

  // Form state
  const formValues = ref<Record<string, any>>({})
  const formErrors = ref<Record<string, string>>({})
  const formTouched = ref<Record<string, boolean>>({})
  const isSubmitting = ref(false)
  const isValidating = ref(false)

  // Computed: Form role context
  const formRoleContext = computed((): FormRoleContext => ({
    user: userContext.userContext.value.user,
    primaryRole: userContext.primaryRole.value,
    uiProfile: userContext.uiProfile.value,
    organizationContext: userContext.userContext.value.organizationContext,
    permissions: rolePermissions.effectivePermissions.value,
    deviceType: userContext.deviceType.value as 'mobile' | 'tablet' | 'desktop'
  }))

  // Computed: Adapted form configuration
  const adaptedFormConfig = computed(() => {
    const context = formRoleContext.value
    const currentProfile = context.uiProfile
    const primaryRole = context.primaryRole
    
    const adaptedConfig = { ...config }
    
    // Apply role modifications
    const roleModification = 
      config.roleModifications?.[currentProfile] ||
      config.roleModifications?.[primaryRole?.category] ||
      config.roleModifications?.[primaryRole?.slug]
      
    if (roleModification) {
      // Modify layout
      if (roleModification.layout) {
        adaptedConfig.layout = roleModification.layout as any
      }
      
      // Add additional fields
      if (roleModification.additionalFields) {
        adaptedConfig.fields = [...adaptedConfig.fields, ...roleModification.additionalFields]
      }
      
      // Apply field modifications
      adaptedConfig.fields = adaptedConfig.fields.map(field => {
        if (roleModification.hiddenFields?.includes(field.name)) {
          return { ...field, visible: false }
        }
        if (roleModification.readonlyFields?.includes(field.name)) {
          return { ...field, readonly: true }
        }
        if (roleModification.requiredFields?.includes(field.name)) {
          return { ...field, required: true }
        }
        return field
      })
    }
    
    return adaptedConfig
  })

  // Computed: Visible and accessible fields
  const accessibleFields = computed(() => {
    const context = formRoleContext.value
    
    return adaptedFormConfig.value.fields.filter(field => {
      // Check permission requirements
      if (field.requiresPermission) {
        const [resource, action] = field.requiresPermission.split(':')
        if (!rolePermissions.hasPermission(resource, action)) {
          return false
        }
      }
      
      // Check role requirements
      if (field.requiresRole) {
        const roles = Array.isArray(field.requiresRole) ? field.requiresRole : [field.requiresRole]
        if (!roles.some(role => rolePermissions.hasRole(role))) {
          return false
        }
      }
      
      // Check visibility function
      if (typeof field.visible === 'function') {
        return field.visible(context)
      }
      
      return field.visible !== false
    })
  })

  // Computed: Field configurations with role adaptations
  const adaptedFields = computed(() => {
    const context = formRoleContext.value
    
    return accessibleFields.value.map(field => {
      let adaptedField = { ...field }
      
      // Apply role-specific configuration
      const roleSpecificConfig = 
        field.roleConfig?.[context.uiProfile] ||
        field.roleConfig?.[context.primaryRole?.category] ||
        field.roleConfig?.[context.primaryRole?.slug]
        
      if (roleSpecificConfig) {
        adaptedField = { ...adaptedField, ...roleSpecificConfig }
      }
      
      // Evaluate dynamic properties
      const evaluateProperty = (prop: any) => {
        if (typeof prop === 'function') {
          return prop(context)
        }
        return prop
      }
      
      adaptedField.required = evaluateProperty(adaptedField.required)
      adaptedField.disabled = evaluateProperty(adaptedField.disabled)
      adaptedField.readonly = evaluateProperty(adaptedField.readonly)
      
      // Set default value
      if (adaptedField.defaultValue !== undefined && formValues.value[field.name] === undefined) {
        const defaultValue = evaluateProperty(adaptedField.defaultValue)
        formValues.value[field.name] = defaultValue
      }
      
      // Filter options based on permissions
      if (adaptedField.options) {
        adaptedField.options = adaptedField.options.filter(option => {
          if (option.requiresPermission) {
            const [resource, action] = option.requiresPermission.split(':')
            return rolePermissions.hasPermission(resource, action)
          }
          return true
        })
      }
      
      return adaptedField
    })
  })

  // Computed: Form validation state
  const isFormValid = computed(() => {
    return Object.keys(formErrors.value).length === 0 && 
           adaptedFields.value.every(field => {
             if (field.required && !formValues.value[field.name]) {
               return false
             }
             return true
           })
  })

  // Computed: Can submit form
  const canSubmitForm = computed(() => {
    // Check submit permissions
    if (config.submitPermission) {
      const [resource, action] = config.submitPermission.split(':')
      if (!rolePermissions.hasPermission(resource, action)) {
        return false
      }
    }
    
    // Check submit roles
    if (config.submitRoles) {
      if (!config.submitRoles.some(role => rolePermissions.hasRole(role))) {
        return false
      }
    }
    
    return isFormValid.value && !isSubmitting.value
  })

  // Methods: Form operations
  const validateField = async (fieldName: string): Promise<boolean> => {
    const field = adaptedFields.value.find(f => f.name === fieldName)
    if (!field) return true
    
    const value = formValues.value[fieldName]
    let error: string | null = null
    
    // Required validation
    if (field.required && (!value || value === '')) {
      error = tr('validation.required', { field: tr(field.labelKey) })
    }
    
    // Type-specific validation
    if (value && field.validation) {
      const validation = field.validation
      
      if (validation.min !== undefined && value.length < validation.min) {
        error = tr('validation.minLength', { field: tr(field.labelKey), min: validation.min })
      }
      
      if (validation.max !== undefined && value.length > validation.max) {
        error = tr('validation.maxLength', { field: tr(field.labelKey), max: validation.max })
      }
      
      if (validation.pattern && !validation.pattern.test(value)) {
        error = tr('validation.pattern', { field: tr(field.labelKey) })
      }
      
      if (validation.custom) {
        error = validation.custom(value, formRoleContext.value)
      }
    }
    
    // Update error state
    if (error) {
      formErrors.value[fieldName] = error
    } else {
      delete formErrors.value[fieldName]
    }
    
    return !error
  }

  const validateForm = async (): Promise<boolean> => {
    isValidating.value = true
    
    const validationPromises = adaptedFields.value.map(field => 
      validateField(field.name)
    )
    
    const results = await Promise.all(validationPromises)
    const isValid = results.every(result => result)
    
    isValidating.value = false
    return isValid
  }

  const updateField = (fieldName: string, value: any) => {
    formValues.value[fieldName] = value
    formTouched.value[fieldName] = true
    
    if (config.validateOnChange) {
      validateField(fieldName)
    }
  }

  const resetForm = () => {
    formValues.value = {}
    formErrors.value = {}
    formTouched.value = {}
    
    // Set default values
    adaptedFields.value.forEach(field => {
      if (field.defaultValue !== undefined) {
        const context = formRoleContext.value
        const defaultValue = typeof field.defaultValue === 'function' 
          ? field.defaultValue(context)
          : field.defaultValue
        formValues.value[field.name] = defaultValue
      }
    })
  }

  const submitForm = async (customHandler?: (values: Record<string, any>) => Promise<any>) => {
    if (!canSubmitForm.value) return
    
    const isValid = await validateForm()
    if (!isValid) return
    
    isSubmitting.value = true
    
    try {
      if (customHandler) {
        await customHandler(formValues.value)
      }
      
      // Success handling
      return formValues.value
    } catch (error) {
      throw error
    } finally {
      isSubmitting.value = false
    }
  }

  // Computed: Field groups (if configured)
  const fieldGroups = computed(() => {
    if (!adaptedFormConfig.value.groupFields) return null
    
    const context = formRoleContext.value
    
    return adaptedFormConfig.value.groupFields
      .filter(group => {
        if (group.requiresPermission) {
          const [resource, action] = group.requiresPermission.split(':')
          return rolePermissions.hasPermission(resource, action)
        }
        return true
      })
      .map(group => ({
        ...group,
        fields: adaptedFields.value.filter(field => group.fields.includes(field.name))
      }))
  })

  // Initialize form
  resetForm()

  // Watch for role changes to re-evaluate form
  watch([() => formRoleContext.value.uiProfile, () => formRoleContext.value.primaryRole], () => {
    resetForm()
  }, { deep: true })

  return {
    // Form state
    formValues: readonly(formValues),
    formErrors: readonly(formErrors),
    formTouched: readonly(formTouched),
    isSubmitting: readonly(isSubmitting),
    isValidating: readonly(isValidating),
    isFormValid: readonly(isFormValid),
    canSubmitForm: readonly(canSubmitForm),
    
    // Form configuration
    adaptedFormConfig: readonly(adaptedFormConfig),
    adaptedFields: readonly(adaptedFields),
    fieldGroups: readonly(fieldGroups),
    formRoleContext: readonly(formRoleContext),
    
    // Form methods
    updateField,
    validateField,
    validateForm,
    submitForm,
    resetForm
  }
}