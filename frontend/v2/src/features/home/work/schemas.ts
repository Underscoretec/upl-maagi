import { z } from 'zod'

import { PRIORITIES, TASK_CATEGORIES, type NewTask } from './types'

export const TITLE_MAX = 200
export const DESCRIPTION_MAX = 2000
export const MINUTES_MAX = 24 * 60 * 31

export const taskSchema = z.object({
  title: z
    .string()
    .trim()
    .min(1, 'myWork.validation.title')
    .max(TITLE_MAX, 'myWork.validation.titleLong'),
  category: z.enum(TASK_CATEGORIES),
  priority: z.enum(PRIORITIES),
  assignee: z.string(),
  due: z.string(),
  description: z.string().max(DESCRIPTION_MAX, 'myWork.validation.descriptionLong'),
})

export type TaskFormValues = z.input<typeof taskSchema>

export const emptyTaskForm = (assignee: string): TaskFormValues => ({
  title: '',
  category: 'general',
  priority: 'medium',
  assignee,
  due: '',
  description: '',
})

export function toNewTask(v: TaskFormValues): NewTask {
  return {
    title: v.title.trim(),
    category: v.category,
    priority: v.priority,
    assignee_user_id: v.assignee || undefined,
    due_at: v.due ? `${v.due}T00:00:00Z` : undefined,
    description: v.description.trim() || undefined,
  }
}

/** "45", "1h30", "1:30" or "2h" as minutes; null when it is none of these. */
export function parseMinutes(raw: string): number | null {
  const text = raw.trim().toLowerCase().replace(/\s+/g, '')
  if (/^\d+$/.test(text)) return Number(text)
  const parts = /^(\d+)(?:h|:)(\d{0,2})(?:min|m)?$/.exec(text)
  if (!parts) return null
  const minutes = Number(parts[2] || 0)
  return minutes < 60 ? Number(parts[1]) * 60 + minutes : null
}

export const timeSchema = z.object({
  time: z.string().refine((v) => {
    const minutes = parseMinutes(v)
    return minutes !== null && minutes <= MINUTES_MAX
  }, 'myWork.validation.time'),
})

/** `current`: who has it now, who cannot be chosen again. */
export const assignSchema = (current: string) =>
  z.object({
    assignee: z
      .string()
      .min(1, 'myWork.validation.assignee')
      .refine((v) => v !== current, 'myWork.validation.sameAssignee'),
  })
