import { nextTick, shallowRef, type ShallowRef } from 'vue'

import { createExpenseSchema } from '../schemas'

export const EXPENSE_STEPS = ['category', 'bearer', 'details', 'receipts'] as const
export type ExpenseStep = (typeof EXPENSE_STEPS)[number]
const LAST = EXPENSE_STEPS.length - 1

/** The fields each step checks before it is left. */
const FIELDS: Record<string, number> = {
  category: 0,
  subcategory: 0,
  bearer_type: 1,
  owner_id: 1,
  lease_id: 1,
  renter_id: 1,
  property_id: 1,
  unit_id: 1,
}
/** Everything not listed is on the details step. */
export const stepOfField = (path: string) => FIELDS[path] ?? 2

/**
 * Where the new-expense form is. Every field stays mounted, so going back keeps
 * what was typed; going forward first checks the steps being left.
 */
export function useExpenseWizard(
  form: {
    values: unknown
    validateField: (path: never) => Promise<unknown>
  },
  panel: Readonly<ShallowRef<HTMLElement | null>>,
) {
  const step = shallowRef(0)
  /** The furthest step reached: the stepper can jump back and forth up to it. */
  const reached = shallowRef(0)

  async function show(target: number) {
    step.value = target
    reached.value = Math.max(reached.value, target)
    await nextTick()
    panel.value?.focus()
  }

  async function goTo(target: number) {
    const to = Math.min(Math.max(target, 0), LAST)
    if (to <= step.value) return show(to)
    const result = createExpenseSchema.safeParse(form.values)
    const wrong = (result.error?.issues ?? [])
      .map((issue) => issue.path.join('.'))
      .filter((path) => stepOfField(path) >= step.value && stepOfField(path) < to)
    if (!wrong.length) return show(to)
    // Stop at the first step that has something to fix, and say what.
    const first = Math.min(...wrong.map(stepOfField))
    if (first !== step.value) await show(first)
    await Promise.all(
      wrong
        .filter((path) => stepOfField(path) === first)
        .map((path) => form.validateField(path as never)),
    )
  }

  return { step, reached, last: LAST, goTo, show }
}
