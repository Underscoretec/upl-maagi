import { nextTick } from 'vue'

/** After a refused submit: put the cursor in the first field marked invalid. */
export async function focusFirstError(within: ParentNode | null | undefined) {
  await nextTick()
  const invalid = within?.querySelector<HTMLElement>('[aria-invalid="true"]')
  // A composite field (the email chips) is marked on its box: focus what is typed in.
  const field = invalid?.querySelector<HTMLElement>('input, textarea, select') ?? invalid
  field?.focus()
}
