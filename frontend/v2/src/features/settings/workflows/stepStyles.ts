import type { StageKind } from './rules'

/** How each kind of step looks, in the process line and in its key. */
export const STEP_STYLE: Record<StageKind, string> = {
  milestone: 'border-transparent bg-foreground text-background',
  optional: 'border-primary/30 bg-primary/10 text-primary-accent',
  state: 'border-border bg-background text-muted-foreground',
}

export const STEP_OFF_STYLE = 'border-dashed bg-transparent text-muted-foreground line-through'
