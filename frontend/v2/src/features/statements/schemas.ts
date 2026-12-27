import { z } from 'zod'

/**
 * The reason a statement goes back to review or is amended: required by the
 * backend (any text), kept with the statement's history.
 */
export const statementReasonSchema = z.object({
  reason: z
    .string()
    .trim()
    .min(1, 'statements.reason.validation.required')
    .max(500, 'statements.reason.validation.tooLong'),
})
export type StatementReasonValues = z.infer<typeof statementReasonSchema>
