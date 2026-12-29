/**
 * Property tax paid through owner expenses, linked to the owners' tax files (property tax redesign P0.4e):
 * GET/POST /tax/expense-links, PATCH /tax/expense-links/{id}. Amounts in minor units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export interface ExpenseTaxFile {
  dossier_id: string
  fiscal_year: number
  asset_label: string
}

/** What an expense paid: a tax file, or an earlier year covered by the DGI account statement (no tax file). */
export interface ExpenseLink extends Partial<ExpenseTaxFile> {
  id: string
  kind: 'tax_file' | 'earlier_year'
  origin: 'manual' | 'suggested'
  applied: number
  pending: number
}

export interface TaxExpense {
  expense_id: string
  owner_id: string
  owner_name: string
  owner_salutation: string
  description: string
  amount: number
  currency: string
  paid_on: string
  /** An advance to the owner funded the payment (recovered from rent on its own). */
  paid_with_advance: boolean
  link?: ExpenseLink
  suggested?: ExpenseTaxFile
  suggest_reason?: 'single_file' | 'single_property' | 'no_tax_file' | 'choose'
  /** The years the expense can pay: its statement's year and the year before. */
  years: number[]
  choices: ExpenseTaxFile[]
}

export interface TaxExpenseAudit {
  expenses: TaxExpense[]
  count: number
  earlier_year_count: number
  earlier_year_amount: number
  unlinked_count: number
  unlinked_amount: number
  linked_amount: number
  pending_amount: number
  currency: string
  legacy_instalments_without_file: number
}

export interface LinkExpenseResult {
  expense_id: string
  link_id?: string
  dossier_id?: string
  applied: number
  pending: number
  error?: string
}

export async function getTaxExpenseAudit(ownerId?: string): Promise<TaxExpenseAudit> {
  const response = await apiClient.get<ApiResponse<TaxExpenseAudit>>('/tax/expense-links', { params: ownerId ? { owner_id: ownerId } : {} })
  const a = handleApiResponse(response)
  return { ...a, expenses: (a.expenses ?? []).map((e) => ({ ...e, choices: e.choices ?? [], years: e.years ?? [] })) }
}

export async function linkTaxExpenses(links: { expense_id: string; dossier_id?: string; earlier_year?: boolean }[]): Promise<LinkExpenseResult[]> {
  const response = await apiClient.post<ApiResponse<LinkExpenseResult[]>>('/tax/expense-links', { links })
  return handleApiResponse(response) ?? []
}

export async function unlinkTaxExpense(linkId: string): Promise<void> {
  const response = await apiClient.patch<ApiResponse<unknown>>(`/tax/expense-links/${linkId}`, { action: 'unlink' })
  handleApiResponse(response)
}
