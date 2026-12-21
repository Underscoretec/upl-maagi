/**
 * Unit Tests for useScheduleForm Composable
 * Tests form validation, cron expression builder, and form state management
 */

import { describe, it, expect, beforeEach } from 'vitest'
import { useScheduleForm, CRON_PRESETS } from '../useScheduleForm'
import type { ScheduleDefinition } from '@/types/scheduling/schedule.types'

describe('useScheduleForm', () => {
  let mockDefinition: ScheduleDefinition

  beforeEach(() => {
    mockDefinition = {
      id: 'def-123',
      schedule_type: 'rent_reminder',
      name: 'Rent Reminder',
      description: 'Send rent reminders to tenants',
      category: 'notification',
      event_type: 'notification.rent.reminder',
      event_stream: 'notification-events',
      is_active: true,
      default_timezone: 'America/New_York',
      available_channels: ['email', 'sms'],
      required_fields: [
        {
          name: 'recipient_email',
          type: 'string',
          required: true,
          description: 'Recipient email address',
        },
      ],
      optional_fields: [
        {
          name: 'days_before',
          type: 'number',
          required: false,
          description: 'Days before rent due date',
          default_value: '5',
        },
      ],
      created_at: '2025-01-01T00:00:00Z',
      updated_at: '2025-01-01T00:00:00Z',
    }
  })

  describe('Initialization', () => {
    it('should initialize with default state', () => {
      const { formData, isValid, isDirty, validationErrors } = useScheduleForm()

      expect(formData.value.name).toBe('')
      expect(formData.value.description).toBe('')
      expect(formData.value.cron_expression).toBe('')
      expect(formData.value.config).toEqual({})
      expect(isValid.value).toBe(false)
      expect(isDirty.value).toBe(false)
      expect(validationErrors.value).toEqual([])
    })

    it('should initialize with definition if provided', () => {
      const { formData, availableChannels, requiredFields } = useScheduleForm(mockDefinition)

      expect(formData.value.definition_id).toBe('def-123')
      expect(availableChannels.value).toEqual(['email', 'sms'])
      expect(requiredFields.value).toHaveLength(1)
      expect(requiredFields.value[0].name).toBe('recipient_email')
    })
  })

  describe('Validation', () => {
    it('should validate cron expression format', () => {
      const { validateCronExpression } = useScheduleForm()

      // Valid expressions
      expect(validateCronExpression('0 9 * * *')).toBe(true)
      expect(validateCronExpression('*/5 * * * *')).toBe(true)
      expect(validateCronExpression('0 0,12 * * *')).toBe(true)
      expect(validateCronExpression('0 9-17 * * 1-5')).toBe(true)

      // Invalid expressions
      expect(validateCronExpression('')).toBe(false)
      expect(validateCronExpression('0 9')).toBe(false)
      expect(validateCronExpression('invalid cron')).toBe(false)
      expect(validateCronExpression('0 9 * * * *')).toBe(true) // 6-field is also valid
    })

    it('should validate required fields', () => {
      const { formData, validateForm, validationErrors } = useScheduleForm(mockDefinition)

      // Empty form should fail validation
      const isValid = validateForm()

      expect(isValid).toBe(false)
      expect(validationErrors.value.length).toBeGreaterThan(0)
      expect(validationErrors.value.some(e => e.field === 'name')).toBe(true)
      expect(validationErrors.value.some(e => e.field === 'cron_expression')).toBe(true)
    })

    it('should validate successfully with all required fields', () => {
      const { formData, validateForm, setConfigValue, validationErrors } =
        useScheduleForm(mockDefinition)

      // Set all required fields
      formData.value.name = 'Test Schedule'
      formData.value.cron_expression = '0 9 * * *'
      formData.value.timezone = 'America/New_York'
      setConfigValue('recipient_email', 'test@example.com')

      const isValid = validateForm()

      expect(isValid).toBe(true)
      expect(validationErrors.value).toEqual([])
    })

    it('should validate date range', () => {
      const { formData, validateForm, validationErrors } = useScheduleForm()

      formData.value.name = 'Test Schedule'
      formData.value.cron_expression = '0 9 * * *'
      formData.value.start_date = new Date('2025-12-31')
      formData.value.end_date = new Date('2025-01-01')

      const isValid = validateForm()

      expect(isValid).toBe(false)
      expect(validationErrors.value.some(e => e.field === 'end_date')).toBe(true)
    })

    it('should get field-specific errors', () => {
      const { formData, validateForm, getFieldError } = useScheduleForm()

      formData.value.start_date = new Date('2025-12-31')
      formData.value.end_date = new Date('2025-01-01')

      validateForm()

      const endDateError = getFieldError('end_date')
      expect(endDateError).toBeTruthy()
      expect(endDateError).toContain('after start date')
    })

    it('should clear field-specific errors', () => {
      const { validateForm, clearFieldError, validationErrors } = useScheduleForm()

      validateForm() // Creates validation errors

      const initialErrorCount = validationErrors.value.length

      clearFieldError('name')

      expect(validationErrors.value.length).toBeLessThan(initialErrorCount)
      expect(validationErrors.value.some(e => e.field === 'name')).toBe(false)
    })
  })

  describe('Cron Expression Builder', () => {
    it('should select cron preset', () => {
      const { formData, selectPreset, selectedPreset, useCustomCron } = useScheduleForm()

      const dailyPreset = CRON_PRESETS.find(p => p.label === 'Every Day at 9:00 AM')!

      selectPreset(dailyPreset.value)

      expect(selectedPreset.value).toBe(dailyPreset.value)
      expect(formData.value.cron_expression).toBe('0 9 * * *')
      expect(useCustomCron.value).toBe(false)
    })

    it('should enable custom cron input', () => {
      const { formData, selectPreset, updateCustomCron, useCustomCron } = useScheduleForm()

      // Select custom preset
      selectPreset('')

      expect(useCustomCron.value).toBe(true)

      // Update custom expression
      updateCustomCron('0 */2 * * *')

      expect(formData.value.cron_expression).toBe('0 */2 * * *')
    })

    it('should generate cron description', () => {
      const { getCronDescription } = useScheduleForm()

      expect(getCronDescription('0 9 * * *')).toContain('Daily')
      expect(getCronDescription('0 9 1 * *')).toContain('Monthly')
      expect(getCronDescription('0 9 * * 1')).toContain('Weekly')
      // Known preset returns its own description
      expect(getCronDescription('*/30 * * * *')).toBe('Twice per hour')
      expect(getCronDescription('*/7 * * * *')).toBe('Custom schedule')
    })
  })

  describe('Form Actions', () => {
    it('should reset form to initial state', () => {
      const { formData, resetForm, isDirty } = useScheduleForm(mockDefinition)

      // Modify form
      formData.value.name = 'Test Schedule'
      formData.value.cron_expression = '0 9 * * *'

      // Reset
      resetForm()

      expect(formData.value.name).toBe('')
      expect(formData.value.cron_expression).toBe('')
      expect(isDirty.value).toBe(false)
    })

    it('should load existing schedule data', () => {
      const { formData, loadSchedule, selectedPreset } = useScheduleForm(mockDefinition)

      const existingSchedule = {
        schedule_definition_id: 'def-123',
        name: 'Existing Schedule',
        description: 'Existing description',
        cron_expression: '0 9 * * *',
        timezone: 'America/Chicago',
        config: { recipient_email: 'test@example.com' },
        start_date: '2025-01-01T00:00:00Z',
      }

      loadSchedule(existingSchedule)

      expect(formData.value.name).toBe('Existing Schedule')
      expect(formData.value.description).toBe('Existing description')
      expect(formData.value.cron_expression).toBe('0 9 * * *')
      expect(formData.value.timezone).toBe('America/Chicago')
      expect(formData.value.config.recipient_email).toBe('test@example.com')
      expect(selectedPreset.value).toBe('0 9 * * *')
    })

    it('should convert to create request', () => {
      const { formData, toCreateRequest } = useScheduleForm(mockDefinition)

      formData.value.name = 'Test Schedule'
      formData.value.description = 'Test description'
      formData.value.cron_expression = '0 9 * * *'
      formData.value.timezone = 'America/New_York'
      formData.value.config = { channel: 'email' }

      const request = toCreateRequest()

      expect(request.definition_id).toBe('def-123')
      expect(request.name).toBe('Test Schedule')
      expect(request.description).toBe('Test description')
      expect(request.cron_expression).toBe('0 9 * * *')
      expect(request.config).toEqual({ channel: 'email' })
    })

    it('should convert to update request', () => {
      const { formData, toUpdateRequest } = useScheduleForm(mockDefinition)

      formData.value.name = 'Updated Schedule'
      formData.value.cron_expression = '0 10 * * *'

      const request = toUpdateRequest()

      expect(request.name).toBe('Updated Schedule')
      expect(request.cron_expression).toBe('0 10 * * *')
      expect(request.definition_id).toBeUndefined() // Not in update request
    })
  })

  describe('Configuration Field Helpers', () => {
    it('should set configuration field value', () => {
      const { formData, setConfigValue, getConfigValue } = useScheduleForm()

      setConfigValue('recipient_email', 'test@example.com')

      expect(formData.value.config.recipient_email).toBe('test@example.com')
      expect(getConfigValue('recipient_email')).toBe('test@example.com')
    })

    it('should remove configuration field', () => {
      const { formData, setConfigValue, removeConfigField } = useScheduleForm()

      setConfigValue('recipient_email', 'test@example.com')
      expect(formData.value.config.recipient_email).toBe('test@example.com')

      removeConfigField('recipient_email')
      expect(formData.value.config.recipient_email).toBeUndefined()
    })

    it('should mark form as dirty when config changes', () => {
      const { setConfigValue, isDirty } = useScheduleForm()

      expect(isDirty.value).toBe(false)

      setConfigValue('recipient_email', 'test@example.com')

      expect(isDirty.value).toBe(true)
    })
  })

  describe('Form State Management', () => {
    it('should track dirty state', () => {
      const { formData, isDirty, markAsDirty } = useScheduleForm()

      expect(isDirty.value).toBe(false)

      markAsDirty()

      expect(isDirty.value).toBe(true)
    })

    it('should compute isValid correctly', () => {
      const { formData, isValid, setConfigValue } = useScheduleForm(mockDefinition)

      expect(isValid.value).toBe(false)

      formData.value.name = 'Test Schedule'
      formData.value.cron_expression = '0 9 * * *'
      setConfigValue('recipient_email', 'test@example.com')

      expect(isValid.value).toBe(true)
    })
  })
})
