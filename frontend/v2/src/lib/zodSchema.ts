import type { TypedSchema, TypedSchemaError } from 'vee-validate'
import type { z } from 'zod'

/**
 * Use a zod 4 schema as a vee-validate form schema.
 *
 * The official @vee-validate/zod adapter only supports zod 3. vee-validate 5
 * accepts zod 4 directly (Standard Schema); once it is stable, delete this file
 * and pass schemas to useForm as they are.
 */
export function toTypedSchema<TSchema extends z.ZodType>(
  schema: TSchema,
): TypedSchema<z.input<TSchema>, z.output<TSchema>> {
  return {
    __type: 'VVTypedSchema',
    async parse(values) {
      const result = await schema.safeParseAsync(values)
      if (result.success) return { value: result.data, errors: [] }

      // Group issues by field path, in vee-validate's format: items[0].name
      const byPath = new Map<string, string[]>()
      for (const issue of result.error.issues) {
        const path = issue.path
          .map((key, i) =>
            typeof key === 'number' ? `[${key}]` : i === 0 ? String(key) : `.${String(key)}`,
          )
          .join('')
        byPath.set(path, [...(byPath.get(path) ?? []), issue.message])
      }

      const errors: TypedSchemaError[] = [...byPath].map(([path, messages]) => ({
        path,
        errors: messages,
      }))
      return { errors }
    },
  }
}
