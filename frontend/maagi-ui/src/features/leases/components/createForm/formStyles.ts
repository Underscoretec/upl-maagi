/** Shared Tailwind class strings of the create-lease form sections (compact, per the mockups). */
export const labelCls = 'mb-1 block text-[12px] font-semibold text-slate-800'
export const requiredMark = 'ml-0.5 text-red-500'
const field =
  'h-9 rounded-md border border-slate-300 bg-white text-[13px] text-slate-900 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500'
export const inputCls = `block w-full px-2.5 ${field} disabled:bg-slate-50`
export const selectCls = `block w-full py-0 pl-2.5 pr-8 ${field} disabled:bg-slate-50`
/** Select with a leading icon (pl-8 instead of pl-2.5). */
export const iconSelectCls = `block w-full py-0 pl-8 pr-8 ${field} disabled:bg-slate-50`
export const inputWrap =
  'flex h-9 items-center gap-2 rounded-md border border-slate-300 bg-white px-2.5 shadow-sm focus-within:border-blue-500 focus-within:ring-1 focus-within:ring-blue-500'
export const bareInput =
  'w-full min-w-0 border-0 bg-transparent p-0 text-[13px] text-slate-900 tabular-nums focus:outline-none focus:ring-0'
export const needsBadge =
  'ml-1.5 rounded-full bg-amber-50 px-1.5 py-px align-middle text-[9px] font-bold uppercase tracking-wide text-amber-700'
export const hintCls = 'mt-1 text-[11px] leading-snug text-slate-500'
/** Read-only operand of a "[n] × [base] = [total]" row. */
export const operandCls = 'truncate whitespace-nowrap text-right text-[12px] tabular-nums text-slate-600'
/** Result of a "[n] × [base] = [total]" row. */
export const computedCls =
  'block h-9 whitespace-nowrap rounded-md border border-blue-200 bg-blue-50 px-2 text-right text-[12.5px] font-bold leading-[2.125rem] tabular-nums text-slate-900'
export const opCls = 'text-[12px] text-slate-500'

// Vertical rules between the columns of a section (as in the mockups). Literal strings so Tailwind
// picks them up. Single-row grids rule every column after the first; the 3-column wrapping grids rule
// every column except the first of each row.
export const rowRulesLg =
  'lg:gap-x-0 lg:[&>*]:px-5 lg:[&>*:first-child]:pl-0 lg:[&>*:last-child]:pr-0 lg:[&>*+*]:border-l lg:[&>*+*]:border-slate-200'
export const rowRulesMd =
  'md:gap-x-0 md:[&>*]:px-5 md:[&>*:first-child]:pl-0 md:[&>*:last-child]:pr-0 md:[&>*+*]:border-l md:[&>*+*]:border-slate-200'
export const gridRules3Xl =
  'xl:gap-x-0 xl:[&>*]:px-5 xl:[&>*:nth-child(3n+1)]:pl-0 xl:[&>*:nth-child(3n)]:pr-0 xl:[&>*:not(:nth-child(3n+1))]:border-l xl:[&>*]:border-slate-200'
