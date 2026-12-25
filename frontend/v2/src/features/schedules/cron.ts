/** Five-field cron: minute, hour, day of month, month, day of week. */

export const CRON_PRESETS = [
  { id: 'hourly', value: '0 * * * *' },
  { id: 'daily', value: '0 9 * * *' },
  { id: 'weekly', value: '0 9 * * 1' },
  { id: 'monthly', value: '0 9 1 * *' },
  { id: 'weekdays', value: '0 9 * * 1-5' },
  { id: 'every15min', value: '*/15 * * * *' },
] as const

export const CUSTOM_PRESET = 'custom'

export const presetOf = (cron: string) =>
  CRON_PRESETS.find((preset) => preset.value === cron.trim())?.id

const RANGES = [
  [0, 59],
  [0, 23],
  [1, 31],
  [1, 12],
  [0, 6],
] as const

function isField(field: string, min: number, max: number): boolean {
  return field.split(',').every((part) => {
    const match = /^(\*|(\d+)(?:-(\d+))?)(?:\/(\d+))?$/.exec(part)
    if (!match) return false
    const [, , from, to, step] = match
    if (step !== undefined && Number(step) < 1) return false
    const numbers = [from, to].filter((n): n is string => n !== undefined).map(Number)
    if (numbers.some((n) => n < min || n > max)) return false
    return numbers.length < 2 || numbers[0]! <= numbers[1]!
  })
}

/** The server answers 500 to a bad expression, so every range is checked here. */
export function isValidCron(expression: string): boolean {
  const fields = expression.trim().split(/\s+/)
  return fields.length === 5 && fields.every((f, i) => isField(f, RANGES[i]![0], RANGES[i]![1]))
}
