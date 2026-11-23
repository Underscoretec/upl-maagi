import { useForm, useField } from 'vee-validate'
import type { FormContext } from 'vee-validate'
import type { AnyObjectSchema } from 'yup'

/**
 * Composable for form validation using vee-validate
 */
export function useFormValidation<T extends Record<string, any>>(
  schema: AnyObjectSchema,
  initialValues?: Partial<T>,
) {
  const form = useForm<T>({
    validationSchema: schema,
    initialValues: (initialValues || {}) as any,
  })

  const { handleSubmit, resetForm, setFieldValue, setValues, values } = form

  return {
    form,
    handleSubmit,
    resetForm,
    setFieldValue,
    setValues,
    values,
  }
}

/**
 * Composable for individual field validation
 */
export function useFieldValidation<T = any>(name: string, formContext?: FormContext) {
  const { value, errorMessage, handleChange, handleBlur } = useField<T>(name, undefined, {
    form: formContext,
  })

  return {
    value,
    errorMessage,
    handleChange,
    handleBlur,
  }
}

