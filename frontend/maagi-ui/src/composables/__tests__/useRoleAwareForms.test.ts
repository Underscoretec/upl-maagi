/**
 * useRoleAwareForms Composable Tests
 * 
 * Comprehensive test suite for the role-aware forms composable
 * covering field adaptation, validation, and role-based behavior.
 */

import { describe, it, expect, beforeEach, vi, type MockedFunction } from 'vitest'
import { ref, nextTick } from 'vue'
import { useRoleAwareForms, type RoleAwareFormConfig } from '../useRoleAwareForms'
import { UIProfile, RoleCategory } from '@/types/roles'

// Mock composables
const mockUserContext = {
  userContext: ref({
    user: {
      id: 'user1',
      email: 'test@example.com'
    },
    primaryRole: {
      id: 'admin',
      name: 'Admin',
      slug: 'admin',
      category: RoleCategory.SYSTEM,
      uiProfile: UIProfile.ADMIN_DASHBOARD
    },
    organizationContext: {
      organizationId: 'org1',
      organizationName: 'Test Organization'
    }
  }),
  primaryRole: ref({
    id: 'admin',
    name: 'Admin',
    slug: 'admin',
    category: RoleCategory.SYSTEM,
    uiProfile: UIProfile.ADMIN_DASHBOARD
  }),
  uiProfile: ref(UIProfile.ADMIN_DASHBOARD),
  deviceType: ref('desktop')
}

const mockRolePermissions = {
  hasPermission: vi.fn(),
  hasRole: vi.fn(),
  effectivePermissions: ref({
    properties: ['read', 'create'],
    users: ['read']
  })
}

const mockRoleAwareI18n = {
  tr: vi.fn((key: string, params?: any) => {
    if (params) {
      return `${key} ${JSON.stringify(params)}`
    }
    return key
  })
}

// Mock modules
vi.mock('../useUserContext', () => ({
  useUserContext: () => mockUserContext
}))

vi.mock('../useRolePermissions', () => ({
  useRolePermissions: () => mockRolePermissions
}))

vi.mock('../useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => mockRoleAwareI18n
}))

describe('useRoleAwareForms', () => {
  let basicFormConfig: RoleAwareFormConfig

  beforeEach(() => {
    vi.clearAllMocks()
    
    // Setup default mock returns
    mockRolePermissions.hasPermission.mockReturnValue(true)
    mockRolePermissions.hasRole.mockReturnValue(true)
    
    // Basic form configuration for testing
    basicFormConfig = {
      formId: 'test-form',
      fields: [
        {
          name: 'title',
          type: 'text',
          labelKey: 'fields.title',
          required: true
        },
        {
          name: 'description',
          type: 'textarea',
          labelKey: 'fields.description',
          required: false
        },
        {
          name: 'adminOnly',
          type: 'text',
          labelKey: 'fields.adminOnly',
          requiresPermission: 'admin:read'
        }
      ]
    }
  })

  describe('Basic Form Initialization', () => {
    it('initializes form with basic configuration', () => {
      const form = useRoleAwareForms(basicFormConfig)
      
      expect(form.formValues).toBeDefined()
      expect(form.formErrors).toBeDefined()
      expect(form.adaptedFields).toBeDefined()
      expect(form.formRoleContext).toBeDefined()
    })

    it('creates proper form role context', () => {
      const form = useRoleAwareForms(basicFormConfig)
      
      const context = form.formRoleContext.value
      expect(context.user.id).toBe('user1')
      expect(context.primaryRole.slug).toBe('admin')
      expect(context.uiProfile).toBe(UIProfile.ADMIN_DASHBOARD)
      expect(context.organizationContext.organizationId).toBe('org1')
      expect(context.deviceType).toBe('desktop')
    })

    it('initializes form values with default values', () => {
      const configWithDefaults: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'title',
            type: 'text',
            labelKey: 'fields.title',
            defaultValue: 'Default Title'
          },
          {
            name: 'category',
            type: 'select',
            labelKey: 'fields.category',
            defaultValue: (context) => context.primaryRole.category
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithDefaults)
      
      expect(form.formValues.value.title).toBe('Default Title')
      expect(form.formValues.value.category).toBe(RoleCategory.SYSTEM)
    })
  })

  describe('Field Visibility and Access Control', () => {
    it('filters fields based on permissions', () => {
      mockRolePermissions.hasPermission.mockImplementation((resource, action) => {
        return resource !== 'admin' || action !== 'read'
      })
      
      const form = useRoleAwareForms(basicFormConfig)
      
      expect(form.adaptedFields.value).toHaveLength(2) // adminOnly field should be filtered out
      expect(form.adaptedFields.value.find(f => f.name === 'adminOnly')).toBeUndefined()
    })

    it('filters fields based on roles', () => {
      const configWithRoles: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          ...basicFormConfig.fields,
          {
            name: 'managerField',
            type: 'text',
            labelKey: 'fields.managerField',
            requiresRole: 'manager'
          }
        ]
      }
      
      mockRolePermissions.hasRole.mockImplementation(role => role !== 'manager')
      
      const form = useRoleAwareForms(configWithRoles)
      
      expect(form.adaptedFields.value.find(f => f.name === 'managerField')).toBeUndefined()
    })

    it('evaluates dynamic visibility functions', () => {
      const visibilityFn = vi.fn().mockReturnValue(false)
      
      const configWithVisibility: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'conditionalField',
            type: 'text',
            labelKey: 'fields.conditional',
            visible: visibilityFn
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithVisibility)
      
      expect(form.adaptedFields.value.find(f => f.name === 'conditionalField')).toBeUndefined()
      expect(visibilityFn).toHaveBeenCalledWith(
        expect.objectContaining({
          uiProfile: UIProfile.ADMIN_DASHBOARD
        })
      )
    })

    it('filters options based on permissions', () => {
      const configWithOptions: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'category',
            type: 'select',
            labelKey: 'fields.category',
            options: [
              { value: 'basic', labelKey: 'options.basic' },
              { value: 'admin', labelKey: 'options.admin', requiresPermission: 'admin:read' }
            ]
          }
        ]
      }
      
      mockRolePermissions.hasPermission.mockImplementation((resource, action) => {
        return resource !== 'admin' || action !== 'read'
      })
      
      const form = useRoleAwareForms(configWithOptions)
      const categoryField = form.adaptedFields.value.find(f => f.name === 'category')
      
      expect(categoryField?.options).toHaveLength(1)
      expect(categoryField?.options?.[0].value).toBe('basic')
    })
  })

  describe('Role-Based Field Adaptation', () => {
    it('applies role-specific field configurations', () => {
      const configWithRoleConfig: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'title',
            type: 'text',
            labelKey: 'fields.title',
            required: false,
            roleConfig: {
              [UIProfile.ADMIN_DASHBOARD]: {
                required: true,
                placeholder: 'Admin placeholder'
              },
              [UIProfile.OWNER_PORTAL]: {
                readonly: true
              }
            }
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithRoleConfig)
      const titleField = form.adaptedFields.value.find(f => f.name === 'title')
      
      expect(titleField?.required).toBe(true)
      expect(titleField?.placeholder).toBe('Admin placeholder')
    })

    it('evaluates dynamic field properties', () => {
      const requiredFn = vi.fn().mockReturnValue(true)
      const disabledFn = vi.fn().mockReturnValue(false)
      
      const configWithDynamic: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'dynamicField',
            type: 'text',
            labelKey: 'fields.dynamic',
            required: requiredFn,
            disabled: disabledFn
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithDynamic)
      const dynamicField = form.adaptedFields.value.find(f => f.name === 'dynamicField')
      
      expect(dynamicField?.required).toBe(true)
      expect(dynamicField?.disabled).toBe(false)
      expect(requiredFn).toHaveBeenCalledWith(
        expect.objectContaining({
          uiProfile: UIProfile.ADMIN_DASHBOARD
        })
      )
      expect(disabledFn).toHaveBeenCalledWith(
        expect.objectContaining({
          uiProfile: UIProfile.ADMIN_DASHBOARD
        })
      )
    })

    it('applies form-level role modifications', () => {
      const configWithModifications: RoleAwareFormConfig = {
        ...basicFormConfig,
        roleModifications: {
          [UIProfile.ADMIN_DASHBOARD]: {
            layout: 'two-column',
            requiredFields: ['description'],
            readonlyFields: ['title'],
            hiddenFields: []
          }
        }
      }
      
      const form = useRoleAwareForms(configWithModifications)
      
      expect(form.adaptedFormConfig.value.layout).toBe('two-column')
      
      const titleField = form.adaptedFields.value.find(f => f.name === 'title')
      const descriptionField = form.adaptedFields.value.find(f => f.name === 'description')
      
      expect(titleField?.readonly).toBe(true)
      expect(descriptionField?.required).toBe(true)
    })

    it('adds additional fields for specific roles', () => {
      const configWithAdditionalFields: RoleAwareFormConfig = {
        ...basicFormConfig,
        roleModifications: {
          [UIProfile.ADMIN_DASHBOARD]: {
            additionalFields: [
              {
                name: 'adminNote',
                type: 'textarea',
                labelKey: 'fields.adminNote'
              }
            ]
          }
        }
      }
      
      const form = useRoleAwareForms(configWithAdditionalFields)
      
      expect(form.adaptedFields.value).toHaveLength(4) // 3 original + 1 additional
      expect(form.adaptedFields.value.find(f => f.name === 'adminNote')).toBeDefined()
    })
  })

  describe('Form Validation', () => {
    it('validates required fields', async () => {
      const form = useRoleAwareForms(basicFormConfig)
      
      const isValid = await form.validateField('title')
      expect(isValid).toBe(false)
      expect(form.formErrors.value.title).toContain('validation.required')
    })

    it('validates field patterns', async () => {
      const configWithValidation: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'email',
            type: 'email',
            labelKey: 'fields.email',
            validation: {
              pattern: /^[^\s@]+@[^\s@]+\.[^\s@]+$/
            }
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithValidation)
      form.updateField('email', 'invalid-email')
      
      const isValid = await form.validateField('email')
      expect(isValid).toBe(false)
      expect(form.formErrors.value.email).toContain('validation.pattern')
    })

    it('validates field length constraints', async () => {
      const configWithLength: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'title',
            type: 'text',
            labelKey: 'fields.title',
            validation: {
              min: 3,
              max: 10
            }
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithLength)
      
      // Test minimum length
      form.updateField('title', 'ab')
      let isValid = await form.validateField('title')
      expect(isValid).toBe(false)
      expect(form.formErrors.value.title).toContain('validation.minLength')
      
      // Test maximum length
      form.updateField('title', 'this is too long')
      isValid = await form.validateField('title')
      expect(isValid).toBe(false)
      expect(form.formErrors.value.title).toContain('validation.maxLength')
      
      // Test valid length
      form.updateField('title', 'valid')
      isValid = await form.validateField('title')
      expect(isValid).toBe(true)
      expect(form.formErrors.value.title).toBeUndefined()
    })

    it('runs custom validation functions', async () => {
      const customValidator = vi.fn().mockReturnValue('Custom error')
      
      const configWithCustom: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'customField',
            type: 'text',
            labelKey: 'fields.custom',
            validation: {
              custom: customValidator
            }
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithCustom)
      form.updateField('customField', 'test value')
      
      const isValid = await form.validateField('customField')
      expect(isValid).toBe(false)
      expect(form.formErrors.value.customField).toBe('Custom error')
      expect(customValidator).toHaveBeenCalledWith(
        'test value',
        expect.objectContaining({
          uiProfile: UIProfile.ADMIN_DASHBOARD
        })
      )
    })

    it('validates entire form', async () => {
      const form = useRoleAwareForms(basicFormConfig)
      
      // Form is invalid initially (required field is empty)
      expect(form.isFormValid.value).toBe(false)
      
      // Fill required field
      form.updateField('title', 'Test Title')
      
      const isValid = await form.validateForm()
      expect(isValid).toBe(true)
      expect(form.isFormValid.value).toBe(true)
    })

    it('validates on change when configured', () => {
      const configWithValidateOnChange: RoleAwareFormConfig = {
        ...basicFormConfig,
        validateOnChange: true
      }
      
      const form = useRoleAwareForms(configWithValidateOnChange)
      const validateFieldSpy = vi.spyOn(form, 'validateField')
      
      form.updateField('title', 'Test Title')
      
      expect(validateFieldSpy).toHaveBeenCalledWith('title')
    })
  })

  describe('Form Submission', () => {
    it('prevents submission when user lacks permission', () => {
      const configWithSubmitPermission: RoleAwareFormConfig = {
        ...basicFormConfig,
        submitPermission: 'admin:create'
      }
      
      mockRolePermissions.hasPermission.mockImplementation((resource, action) => {
        return !(resource === 'admin' && action === 'create')
      })
      
      const form = useRoleAwareForms(configWithSubmitPermission)
      
      expect(form.canSubmitForm.value).toBe(false)
    })

    it('prevents submission when user lacks required role', () => {
      const configWithSubmitRole: RoleAwareFormConfig = {
        ...basicFormConfig,
        submitRoles: ['manager']
      }
      
      mockRolePermissions.hasRole.mockImplementation(role => role !== 'manager')
      
      const form = useRoleAwareForms(configWithSubmitRole)
      
      expect(form.canSubmitForm.value).toBe(false)
    })

    it('submits form with custom handler', async () => {
      const customHandler = vi.fn().mockResolvedValue({ success: true })
      
      const form = useRoleAwareForms(basicFormConfig)
      form.updateField('title', 'Test Title')
      
      const result = await form.submitForm(customHandler)
      
      expect(customHandler).toHaveBeenCalledWith({
        title: 'Test Title',
        description: undefined,
        adminOnly: undefined
      })
      expect(result).toEqual({
        title: 'Test Title',
        description: undefined,
        adminOnly: undefined
      })
    })

    it('prevents submission when form is invalid', async () => {
      const customHandler = vi.fn()
      
      const form = useRoleAwareForms(basicFormConfig)
      // Don't fill required field
      
      const result = await form.submitForm(customHandler)
      
      expect(customHandler).not.toHaveBeenCalled()
      expect(result).toBeUndefined()
    })

    it('handles submission errors', async () => {
      const customHandler = vi.fn().mockRejectedValue(new Error('Submission failed'))
      
      const form = useRoleAwareForms(basicFormConfig)
      form.updateField('title', 'Test Title')
      
      await expect(form.submitForm(customHandler)).rejects.toThrow('Submission failed')
      expect(form.isSubmitting.value).toBe(false)
    })
  })

  describe('Field Groups', () => {
    it('creates field groups when configured', () => {
      const configWithGroups: RoleAwareFormConfig = {
        ...basicFormConfig,
        groupFields: [
          {
            title: 'Basic Information',
            fields: ['title', 'description']
          },
          {
            title: 'Advanced Settings',
            fields: ['adminOnly'],
            requiresPermission: 'admin:read'
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithGroups)
      const groups = form.fieldGroups.value
      
      expect(groups).toHaveLength(2)
      expect(groups?.[0].title).toBe('Basic Information')
      expect(groups?.[0].fields).toHaveLength(2)
      expect(groups?.[1].title).toBe('Advanced Settings')
      expect(groups?.[1].fields).toHaveLength(1)
    })

    it('filters field groups based on permissions', () => {
      const configWithRestrictedGroup: RoleAwareFormConfig = {
        ...basicFormConfig,
        groupFields: [
          {
            title: 'Public Fields',
            fields: ['title']
          },
          {
            title: 'Admin Fields',
            fields: ['adminOnly'],
            requiresPermission: 'admin:create'
          }
        ]
      }
      
      mockRolePermissions.hasPermission.mockImplementation((resource, action) => {
        return !(resource === 'admin' && action === 'create')
      })
      
      const form = useRoleAwareForms(configWithRestrictedGroup)
      const groups = form.fieldGroups.value
      
      expect(groups).toHaveLength(1)
      expect(groups?.[0].title).toBe('Public Fields')
    })
  })

  describe('Form Reset', () => {
    it('resets form to initial state', () => {
      const form = useRoleAwareForms(basicFormConfig)
      
      // Make changes
      form.updateField('title', 'Changed Title')
      form.formErrors.value.title = 'Some error'
      form.formTouched.value.title = true
      
      // Reset form
      form.resetForm()
      
      expect(form.formValues.value.title).toBeUndefined()
      expect(form.formErrors.value.title).toBeUndefined()
      expect(form.formTouched.value.title).toBeUndefined()
    })

    it('resets to default values', () => {
      const configWithDefaults: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'title',
            type: 'text',
            labelKey: 'fields.title',
            defaultValue: 'Default Title'
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithDefaults)
      
      // Change value
      form.updateField('title', 'Changed Title')
      
      // Reset should restore default
      form.resetForm()
      
      expect(form.formValues.value.title).toBe('Default Title')
    })

    it('resets form when role context changes', async () => {
      const form = useRoleAwareForms(basicFormConfig)
      form.updateField('title', 'Test Title')
      
      expect(form.formValues.value.title).toBe('Test Title')
      
      // Change UI profile
      mockUserContext.uiProfile.value = UIProfile.OWNER_PORTAL
      mockUserContext.primaryRole.value = {
        id: 'owner',
        name: 'Owner',
        slug: 'owner',
        category: RoleCategory.EXTERNAL,
        uiProfile: UIProfile.OWNER_PORTAL
      }
      
      await nextTick()
      
      // Form should be reset
      expect(form.formValues.value.title).toBeUndefined()
    })
  })

  describe('Performance and Reactivity', () => {
    it('only re-evaluates fields when role context changes', () => {
      const visibilityFn = vi.fn().mockReturnValue(true)
      
      const configWithFunction: RoleAwareFormConfig = {
        ...basicFormConfig,
        fields: [
          {
            name: 'dynamicField',
            type: 'text',
            labelKey: 'fields.dynamic',
            visible: visibilityFn
          }
        ]
      }
      
      const form = useRoleAwareForms(configWithFunction)
      
      // Initial evaluation
      expect(form.adaptedFields.value).toHaveLength(4)
      expect(visibilityFn).toHaveBeenCalledTimes(1)
      
      // Access again - should use cached result
      expect(form.adaptedFields.value).toHaveLength(4)
      expect(visibilityFn).toHaveBeenCalledTimes(1)
    })

    it('handles large numbers of fields efficiently', () => {
      const manyFields = Array.from({ length: 100 }, (_, i) => ({
        name: `field${i}`,
        type: 'text' as const,
        labelKey: `fields.field${i}`,
        required: i % 10 === 0 // Every 10th field is required
      }))
      
      const configWithManyFields: RoleAwareFormConfig = {
        formId: 'large-form',
        fields: manyFields
      }
      
      const start = performance.now()
      const form = useRoleAwareForms(configWithManyFields)
      const end = performance.now()
      
      expect(form.adaptedFields.value).toHaveLength(100)
      expect(end - start).toBeLessThan(100) // Should complete in less than 100ms
    })
  })
})