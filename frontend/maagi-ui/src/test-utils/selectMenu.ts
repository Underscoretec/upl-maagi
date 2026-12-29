/**
 * Helpers for tests that drive a SelectMenu: its list is teleported to the body, so it is read from the
 * document rather than from the mounted wrapper.
 */
import { nextTick } from 'vue'

const trigger = (testid: string) => document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)

/** Opens the menu of the trigger with this data-testid. */
export async function openSelectMenu(testid: string): Promise<void> {
  if (trigger(testid)?.getAttribute('aria-expanded') !== 'true') trigger(testid)?.click()
  await nextTick()
}

/** The values of the options of an open menu, in order. */
export function selectMenuValues(testid: string): string[] {
  const prefix = `${testid}-option-`
  return [...document.querySelectorAll<HTMLElement>(`[role="option"][data-testid^="${prefix}"]`)].map((o) => o.getAttribute('data-testid')!.slice(prefix.length))
}

/** Opens the menu, reads its option values and closes it. */
export async function readSelectMenuValues(testid: string): Promise<string[]> {
  await openSelectMenu(testid)
  const values = selectMenuValues(testid)
  trigger(testid)?.click()
  await nextTick()
  return values
}

/** Opens the menu and clicks the option with this value. */
export async function chooseSelectOption(testid: string, value: string): Promise<void> {
  await openSelectMenu(testid)
  document.querySelector<HTMLElement>(`[data-testid="${testid}-option-${value}"]`)?.click()
  await nextTick()
}
