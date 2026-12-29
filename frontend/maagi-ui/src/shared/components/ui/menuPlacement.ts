/**
 * Where a dropdown menu opens relative to its trigger: below by default, above when the space below cannot
 * hold the menu and there is more room above. Pure, so it is unit-tested with plain numbers.
 */
export interface TriggerRect {
  top: number
  bottom: number
  left: number
  width: number
}

export interface MenuPlacement {
  placement: 'below' | 'above'
  /** Fixed-position offsets from the viewport. */
  top: number | null
  bottom: number | null
  left: number
  width: number
  /** The most height the menu may take (px), capped at `cap`. */
  maxHeight: number
}

export const MENU_MAX_HEIGHT = 360
const GAP = 4
const MARGIN = 8

export function computeMenuPlacement(
  rect: TriggerRect,
  viewportHeight: number,
  contentHeight: number,
  cap: number = MENU_MAX_HEIGHT,
): MenuPlacement {
  const spaceBelow = viewportHeight - rect.bottom - GAP - MARGIN
  const spaceAbove = rect.top - GAP - MARGIN
  const wanted = Math.min(contentHeight, cap)
  const above = wanted > spaceBelow && spaceAbove > spaceBelow
  const room = above ? spaceAbove : spaceBelow
  const maxHeight = Math.max(120, Math.min(cap, room))
  return above
    ? { placement: 'above', top: null, bottom: viewportHeight - rect.top + GAP, left: rect.left, width: rect.width, maxHeight }
    : { placement: 'below', top: rect.bottom + GAP, bottom: null, left: rect.left, width: rect.width, maxHeight }
}
