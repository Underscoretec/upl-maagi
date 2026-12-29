import { z } from 'zod'

import { PRESETS } from './design/spec'

/* Forms of the Documents tab. Messages are i18n keys. */

const name = z
  .string()
  .trim()
  .min(1, { error: 'templates.validation.nameRequired' })
  .max(120, { error: 'templates.validation.nameTooLong' })

export const templateNameSchema = z.object({ name })
export type TemplateNameValues = z.infer<typeof templateNameSchema>

export const newTemplateSchema = z.object({ name, preset: z.enum(PRESETS) })
export type NewTemplateValues = z.infer<typeof newTemplateSchema>
