import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

const { mockSetupTemplate, mockRollbackTemplate } = vi.hoisted(() => ({
  mockSetupTemplate: vi.fn(),
  mockRollbackTemplate: vi.fn(),
}))

vi.mock('@/services/documentTemplatesApi', () => ({
  documentTemplatesApi: {
    setupTemplate: mockSetupTemplate,
    rollbackTemplate: mockRollbackTemplate,
  },
}))

import TemplateSetupModal from '../TemplateSetupModal.vue'
import TemplateRollbackDialog from '../TemplateRollbackDialog.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      common: {
        cancel: 'Cancel',
        close: 'Close',
      },
      documents: {
        templates: {
          setup: {
            title: 'Setup Template',
            description: 'Upload a Handlebars template file',
            templateFile: 'Template File',
            templateFilePlaceholder: 'Select a .hbs file',
            templateFileHelp: 'Upload a Handlebars (.hbs) template file',
            dragDrop: 'Drag and drop your .hbs file here',
            name: 'Template Name',
            namePlaceholder: 'e.g., Rental Invoice Template',
            documentType: 'Document Type',
            documentTypePlaceholder: 'Select document type',
            description: 'Description',
            descriptionPlaceholder: 'Brief description',
            category: 'Category',
            categoryPlaceholder: 'Select category',
            supportedLanguages: 'Supported Languages',
            supportedLanguagesHelp: 'Comma-separated language codes',
            setDefault: 'Set as default template',
            branding: 'Branding Settings',
            brandingHelp: 'Optional JSON branding configuration',
            submit: 'Setup Template',
            submitting: 'Setting up...',
            success: 'Template setup complete',
            error: 'Failed to setup template',
          },
          rollback: {
            title: 'Rollback Template',
            description: 'Revert to a previous version',
            confirm: 'Are you sure?',
            confirmDescription: 'This will create a new version.',
            targetVersion: 'Target Version',
            targetVersionHelp: 'Leave empty for previous version',
            previousVersion: 'Previous version',
            submit: 'Rollback',
            submitting: 'Rolling back...',
            success: 'Rolled back successfully',
            error: 'Failed to rollback',
          },
          columns: {
            version: 'Version',
          },
          documentTypes: {
            invoice: 'Invoice',
            lease: 'Lease Agreement',
            receipt: 'Receipt',
            notice: 'Notice',
            report: 'Report',
            contract: 'Contract',
            letter: 'Letter',
            statement: 'Statement',
          },
          categories: {
            rental: 'Rental',
            financial: 'Financial',
            legal: 'Legal',
            maintenance: 'Maintenance',
            general: 'General',
          },
        },
      },
    },
  },
})

const mockTemplate = {
  id: 'tmpl-1',
  tenant_id: 'tenant-1',
  document_type: 'invoice',
  name: 'Invoice Template',
  description: 'Test template',
  category: 'financial',
  is_system_template: false,
  is_active: true,
  is_default: false,
  version_count: 2,
  version_number: 2,
  created_at: '2026-02-15T10:00:00Z',
  updated_at: '2026-02-15T10:00:00Z',
  created_by: 'user-1',
}

describe('TemplateSetupModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  function mountSetupModal(props = {}) {
    return mount(TemplateSetupModal, {
      props: {
        show: true,
        ...props,
      },
      global: {
        plugins: [i18n],
      },
    })
  }

  it('should not render when show is false', () => {
    const wrapper = mountSetupModal({ show: false })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('should render form when show is true', () => {
    const wrapper = mountSetupModal({ show: true })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Setup Template')
  })

  it('should have required form fields', () => {
    const wrapper = mountSetupModal()
    expect(wrapper.find('#setup-name').exists()).toBe(true)
    expect(wrapper.find('#setup-doc-type').exists()).toBe(true)
    expect(wrapper.find('#setup-description').exists()).toBe(true)
    expect(wrapper.find('#setup-category').exists()).toBe(true)
    expect(wrapper.find('#setup-languages').exists()).toBe(true)
    expect(wrapper.find('#setup-default').exists()).toBe(true)
  })

  it('should disable submit when form is invalid (no file)', async () => {
    const wrapper = mountSetupModal()
    // Fill in name and doc type but no file
    await wrapper.find('#setup-name').setValue('Test Template')
    await wrapper.find('#setup-doc-type').setValue('invoice')
    await flushPromises()

    const submitBtn = wrapper.find('button[type="submit"]')
    expect(submitBtn.attributes('disabled')).toBeDefined()
  })

  it('should emit close when cancel clicked', async () => {
    const wrapper = mountSetupModal()
    const cancelBtn = wrapper.findAll('button').find((b) => b.text() === 'Cancel')
    await cancelBtn?.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('should emit close when overlay clicked', async () => {
    const wrapper = mountSetupModal()
    const overlay = wrapper.find('[aria-hidden="true"]')
    await overlay.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})

describe('TemplateRollbackDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  const mockVersions = [
    {
      id: 'ver-1',
      template_id: 'tmpl-1',
      version_number: 1,
      html_content: '<p>v1</p>',
      is_published: false,
      created_at: '2026-01-01T00:00:00Z',
    },
  ]

  function mountRollbackDialog(props = {}) {
    return mount(TemplateRollbackDialog, {
      props: {
        show: true,
        template: mockTemplate,
        versions: mockVersions,
        ...props,
      },
      global: {
        plugins: [i18n],
      },
    })
  }

  it('should not render when show is false', () => {
    const wrapper = mountRollbackDialog({ show: false })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('should render dialog when show is true', () => {
    const wrapper = mountRollbackDialog()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Rollback Template')
  })

  it('should display template info', () => {
    const wrapper = mountRollbackDialog()
    expect(wrapper.text()).toContain('Invoice Template')
    expect(wrapper.text()).toContain('v2')
  })

  it('should have target version input', () => {
    const wrapper = mountRollbackDialog()
    const input = wrapper.find('#target-version')
    expect(input.exists()).toBe(true)
    expect(input.element.tagName).toBe('SELECT')
    expect(input.findAll('option')).toHaveLength(mockVersions.length + 1)
  })

  it('should emit close when cancel clicked', async () => {
    const wrapper = mountRollbackDialog()
    const cancelBtn = wrapper.findAll('button').find((b) => b.text() === 'Cancel')
    await cancelBtn?.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('should call API on rollback submit', async () => {
    const rollbackResponse = {
      template_id: 'tmpl-1',
      new_version_id: 'ver-3',
      new_version_number: 3,
      rolled_back_from: 2,
      message: 'Success',
    }
    mockRollbackTemplate.mockResolvedValue(rollbackResponse)

    const wrapper = mountRollbackDialog()

    // Click the rollback button
    const rollbackBtn = wrapper.findAll('button').find((b) => b.text() === 'Rollback')
    await rollbackBtn?.trigger('click')
    await flushPromises()

    expect(mockRollbackTemplate).toHaveBeenCalledWith('tmpl-1', undefined)
    expect(wrapper.emitted('rollback')).toBeTruthy()
    expect(wrapper.emitted('rollback')![0]).toEqual([rollbackResponse])
  })

  it('should call API with target version when specified', async () => {
    const rollbackResponse = {
      template_id: 'tmpl-1',
      new_version_id: 'ver-3',
      new_version_number: 3,
      rolled_back_from: 2,
      message: 'Success',
    }
    mockRollbackTemplate.mockResolvedValue(rollbackResponse)

    const wrapper = mountRollbackDialog()

    // Set target version
    await wrapper.find('#target-version').setValue('ver-1')
    await flushPromises()

    const rollbackBtn = wrapper.findAll('button').find((b) => b.text() === 'Rollback')
    await rollbackBtn?.trigger('click')
    await flushPromises()

    expect(mockRollbackTemplate).toHaveBeenCalledWith('tmpl-1', { target_version_id: 'ver-1' })
  })

  it('should display error on API failure', async () => {
    mockRollbackTemplate.mockRejectedValue(new Error('API error'))

    const wrapper = mountRollbackDialog()

    const rollbackBtn = wrapper.findAll('button').find((b) => b.text() === 'Rollback')
    await rollbackBtn?.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('API error')
  })

  it('should not call API when template is null', async () => {
    const wrapper = mountRollbackDialog({ template: null })

    const rollbackBtn = wrapper.findAll('button').find((b) => b.text() === 'Rollback')
    await rollbackBtn?.trigger('click')
    await flushPromises()

    expect(mockRollbackTemplate).not.toHaveBeenCalled()
  })
})
