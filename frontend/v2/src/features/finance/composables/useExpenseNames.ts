import { inject, provide, reactive, type InjectionKey } from 'vue'

/**
 * The names behind the ids chosen in the new-expense form (lease, property,
 * vendor), so the fields and the review step show the same words. The pickers
 * write them when something is chosen.
 */
const KEY: InjectionKey<Record<string, string>> = Symbol('expense-names')

export function provideExpenseNames() {
  const names = reactive<Record<string, string>>({})
  provide(KEY, names)
  return names
}

export const useExpenseNames = () => inject(KEY, () => reactive<Record<string, string>>({}), true)
