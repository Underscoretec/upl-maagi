import { z } from 'zod'

import { configError, toConfig, toFormValue, type ConfigInput, type ConfigValue } from './config'
import { CUSTOM_PRESET, CRON_PRESETS, isValidCron, presetOf } from './cron'
import { browserTimeZone, joinMoment, splitMoment } from './dates'
import type {
  ApiSchedule,
  ApiScheduleDefinition,
  CreateSchedulePayload,
  UpdateSchedulePayload,
} from './types'

const MAX_NAME = 200
const MAX_DESCRIPTION = 1000

export interface ScheduleFormValues {
  definition_id: string
  occurrence: 'recurring' | 'one_time'
  name: string
  description: string
  preset: string
  cron: string
  timezone: string
  start_day: string
  start_time: string
  end_day: string
  end_time: string
  config: Record<string, ConfigValue>
}

export function emptyScheduleForm(): ScheduleFormValues {
  return {
    definition_id: '',
    occurrence: 'recurring',
    name: '',
    description: '',
    preset: 'daily',
    cron: CRON_PRESETS[1].value,
    timezone: browserTimeZone(),
    start_day: '',
    start_time: '',
    end_day: '',
    end_time: '',
    config: {},
  }
}

export const defaultConfig = (inputs: ConfigInput[]) =>
  Object.fromEntries(inputs.map((i) => [i.name, i.defaultValue]))

/** What choosing a type fills in: its usual frequency and default settings. */
export function definitionDefaults(
  definition: ApiScheduleDefinition | undefined,
  inputs: ConfigInput[],
) {
  const cron = definition?.default_schedule
  const usable = cron && isValidCron(cron) ? cron : CRON_PRESETS[1].value
  return { cron: usable, preset: presetOf(usable) ?? CUSTOM_PRESET, config: defaultConfig(inputs) }
}

export function scheduleToForm(schedule: ApiSchedule, inputs: ConfigInput[]): ScheduleFormValues {
  const start = splitMoment(schedule.start_date)
  const end = splitMoment(schedule.end_date)
  const oneTime = !schedule.cron_expression
  // A one-time schedule's moment is only given back as its next run.
  const at = oneTime ? splitMoment(schedule.next_run_at) : start
  return {
    definition_id: schedule.schedule_definition_id,
    occurrence: oneTime ? 'one_time' : 'recurring',
    name: schedule.name,
    description: schedule.description ?? '',
    preset: presetOf(schedule.cron_expression) ?? CUSTOM_PRESET,
    cron: schedule.cron_expression,
    timezone: schedule.timezone,
    start_day: at.day,
    start_time: at.time,
    end_day: end.day,
    end_time: end.time,
    config: Object.fromEntries(
      inputs.map((i) => [i.name, toFormValue(i, schedule.config?.[i.name])]),
    ),
  }
}

/**
 * The form's rules. Messages are keys under schedules.validation. `saved` is
 * the schedule being edited: the API cannot remove its start or end date.
 */
export function scheduleSchema(inputs: ConfigInput[], saved?: ScheduleFormValues) {
  return z
    .object({
      definition_id: z.string(),
      occurrence: z.enum(['recurring', 'one_time']),
      name: z.string(),
      description: z.string(),
      preset: z.string(),
      cron: z.string(),
      timezone: z.string(),
      start_day: z.string(),
      start_time: z.string(),
      end_day: z.string(),
      end_time: z.string(),
      config: z.record(z.string(), z.union([z.string(), z.boolean(), z.array(z.string())])),
    })
    .superRefine((v, ctx) => {
      const fail = (path: string[], key: string) =>
        ctx.addIssue({ code: 'custom', path, message: `schedules.validation.${key}` })

      if (!v.definition_id) fail(['definition_id'], 'required')
      if (!v.name.trim()) fail(['name'], 'required')
      else if (v.name.trim().length > MAX_NAME) fail(['name'], 'tooLong')
      if (v.description.length > MAX_DESCRIPTION) fail(['description'], 'tooLong')

      // A saved one-time schedule keeps its moment and time zone.
      if (saved?.occurrence !== 'one_time') {
        if (!v.timezone) fail(['timezone'], 'required')
        // Only a newly typed expression is checked, for a clear message. A saved
        // one is the server's: it may use forms this check does not know.
        if (v.occurrence === 'recurring' && v.cron !== saved?.cron && !isValidCron(v.cron)) {
          fail(['cron'], 'cron')
        }
        if (v.occurrence === 'one_time' && !v.start_day) fail(['start_day'], 'required')
        if (saved?.start_day && !v.start_day) fail(['start_day'], 'cannotClear')
        if (saved?.end_day && !v.end_day) fail(['end_day'], 'cannotClear')
        const start = joinMoment(v.start_day, v.start_time)
        const end = joinMoment(v.end_day, v.end_time)
        if (start && end && end <= start) fail(['end_day'], 'endBeforeStart')
      }

      for (const input of inputs) {
        const key = configError(input, v.config[input.name])
        if (key) fail(['config', input.name], key)
      }
    })
}

export function toCreatePayload(
  v: ScheduleFormValues,
  inputs: ConfigInput[],
): CreateSchedulePayload {
  const start = joinMoment(v.start_day, v.start_time) || undefined
  const end = joinMoment(v.end_day, v.end_time) || undefined
  const config = toConfig(inputs, v.config)
  const oneTime = v.occurrence === 'one_time'
  return {
    definition_id: v.definition_id,
    name: v.name.trim(),
    description: v.description.trim() || undefined,
    occurrence_type: v.occurrence,
    cron_expression: oneTime ? undefined : v.cron.trim(),
    timezone: v.timezone,
    config: Object.keys(config).length ? config : undefined,
    start_date: start,
    end_date: end,
    ...(oneTime ? { event_start_time: start, event_end_time: end } : {}),
  }
}

/**
 * Only what changed. A one-time schedule never sends its frequency or time
 * zone: the server cannot work out a next run for it and fails.
 */
export function toUpdatePayload(
  v: ScheduleFormValues,
  saved: ScheduleFormValues,
  inputs: ConfigInput[],
  originalConfig: Record<string, unknown> = {},
): UpdateSchedulePayload {
  const payload: UpdateSchedulePayload = {}
  if (v.name.trim() !== saved.name) payload.name = v.name.trim()
  if (v.description.trim() !== saved.description) payload.description = v.description.trim()
  if (saved.occurrence === 'recurring') {
    if (v.cron.trim() !== saved.cron) payload.cron_expression = v.cron.trim()
    if (v.timezone !== saved.timezone) payload.timezone = v.timezone
    if (v.start_day !== saved.start_day || v.start_time !== saved.start_time) {
      payload.start_date = joinMoment(v.start_day, v.start_time) || undefined
    }
    if (v.end_day !== saved.end_day || v.end_time !== saved.end_time) {
      payload.end_date = joinMoment(v.end_day, v.end_time) || undefined
    }
  }
  if (
    inputs.some((i) => JSON.stringify(v.config[i.name]) !== JSON.stringify(saved.config[i.name]))
  ) {
    payload.config = toConfig(inputs, v.config, originalConfig)
  }
  return payload
}
