import * as yup from 'yup'

// Common validation schemas
export const emailSchema = yup.string().email('Invalid email address').required('Email is required')

export const phoneSchema = yup
  .string()
  .required('Phone number is required')
  .matches(/^\+?[1-9]\d{9,14}$/, 'Invalid phone number format')

export const requiredStringSchema = (fieldName: string) =>
  yup.string().required(`${fieldName} is required`).trim()

export const optionalStringSchema = yup.string().optional()

export const numberSchema = (fieldName: string, min?: number, max?: number) => {
  let schema = yup.number().typeError(`${fieldName} must be a number`)
  if (min !== undefined) schema = schema.min(min, `${fieldName} must be at least ${min}`)
  if (max !== undefined) schema = schema.max(max, `${fieldName} must be at most ${max}`)
  return schema
}

export const positiveNumberSchema = (fieldName: string) =>
  yup.number().typeError(`${fieldName} must be a number`).positive(`${fieldName} must be positive`)

export const dateSchema = (fieldName: string, minDate?: Date) => {
  let schema = yup.date().typeError(`${fieldName} must be a valid date`)
  if (minDate) {
    schema = schema.min(minDate, `${fieldName} must be after ${minDate.toLocaleDateString()}`)
  }
  return schema
}

// Maintenance Request Validation Schema
// Note: requestor_id and requestor_type are set automatically based on the authenticated user
export const maintenanceRequestSchema = yup.object({
  property_id: yup.string().required('Property is required'),
  requestor_id: yup.string().optional(), // Set automatically from auth store
  requestor_type: yup.string().optional(), // Set automatically based on user role
  title: yup
    .string()
    .required('Title is required')
    .trim()
    .min(3, 'Title must be at least 3 characters'),
  description: yup
    .string()
    .required('Description is required')
    .trim()
    .min(10, 'Description must be at least 10 characters'),
  category: yup
    .string()
    .oneOf(
      [
        'plumbing',
        'electrical',
        'hvac',
        'carpentry',
        'painting',
        'flooring',
        'roofing',
        'landscaping',
        'appliance',
        'security',
        'cleaning',
        'general',
        'emergency',
      ],
      'Invalid category',
    )
    .required('Category is required'),
  priority: yup
    .string()
    .oneOf(['low', 'medium', 'high', 'emergency'], 'Invalid priority')
    .required('Priority is required'),
  requested_date: yup.string().optional(),
  estimated_cost: yup.number().optional().positive('Estimated cost must be positive'),
  notes: yup.string().optional(),
})

// Prospect Validation Schema
export const prospectSchema = yup.object({
  first_name: yup
    .string()
    .required('First name is required')
    .trim()
    .min(2, 'First name must be at least 2 characters'),
  last_name: yup
    .string()
    .required('Last name is required')
    .trim()
    .min(2, 'Last name must be at least 2 characters'),
  email: emailSchema,
  phone_number: phoneSchema,
  interested_properties: yup.array().of(yup.string().uuid('Invalid property ID')).optional(),
  desired_move_date: yup.string().optional(),
  budget_range: yup
    .object({
      min: yup
        .object({
          amount: yup.number().positive('Amount must be positive').optional(),
          currency: yup.string().optional(),
        })
        .optional()
        .nullable(),
      max: yup
        .object({
          amount: yup.number().positive('Amount must be positive').optional(),
          currency: yup.string().optional(),
        })
        .optional()
        .nullable(),
      currency: yup.string().optional(),
    })
    .optional()
    .nullable(),
  source: yup
    .string()
    .oneOf(['website', 'agent', 'referral', 'walk_in', 'social_media', 'advertisement', 'unknown'])
    .optional(),
  source_details: yup.object().optional(),
  referrer_id: yup
    .string()
    .nullable()
    .transform((value) => (value === '' || value === null ? undefined : value))
    .optional()
    .test('is-uuid-or-empty', 'Invalid referrer ID', function (value) {
      // If value is undefined/null/empty, it's valid (optional field)
      if (!value || value.trim() === '') {
        return true
      }
      // If value exists, validate it's a UUID
      const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
      return uuidRegex.test(value)
    }),
  notes: yup.string().optional(),
  tags: yup.array().of(yup.string()).optional(),
})

// Owner Validation Schema
export const ownerSchema = yup.object({
  first_name: yup.string().when('owner_type', {
    is: (val: string) => val === 'individual',
    then: (schema) => schema.required('First name is required'),
    otherwise: (schema) => schema.optional(),
  }),
  last_name: yup.string().when('owner_type', {
    is: (val: string) => val === 'individual',
    then: (schema) => schema.required('Last name is required'),
    otherwise: (schema) => schema.optional(),
  }),
  company_name: yup.string().when('owner_type', {
    is: (val: string) => val !== 'individual',
    then: (schema) => schema.required('Company name is required'),
    otherwise: (schema) => schema.optional(),
  }),
  email: emailSchema,
  phone: phoneSchema,
  owner_type: yup
    .string()
    .oneOf(['individual', 'company', 'trust', 'partnership'], 'Invalid owner type')
    .required('Owner type is required'),
})

// Renter Validation Schema
export const renterSchema = yup.object({
  first_name: yup.string().required('First name is required').trim(),
  last_name: yup.string().required('Last name is required').trim(),
  email: emailSchema,
  phone: phoneSchema,
  date_of_birth: yup.date().required('Date of birth is required'),
  // Add more fields as needed
})

// Property Validation Schema (simplified - can be expanded)
export const propertySchema = yup.object({
  title: yup
    .string()
    .required('Title is required')
    .trim()
    .min(3, 'Title must be at least 3 characters'),
  description: yup.string().optional(),
  property_type: yup
    .string()
    .oneOf(
      [
        'apartment',
        'house',
        'office',
        'retail',
        'warehouse',
        'land',
        'villa',
        'building',
        'commercial',
        'residential',
      ],
      'Invalid property type',
    )
    .required('Property type is required'),
  address: yup.object({
    street: yup.string().required('Street address is required'),
    city: yup.string().required('City is required'),
    country: yup.string().required('Country is required'),
  }),
})
