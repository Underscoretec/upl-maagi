import { describe, expect, it } from 'vitest'
import type { Task } from '@/services/tasksApi'
import { isSourcedTask, taskClosesWhen, taskRecordLink, taskTitle, taxTaskKind } from '../taskDisplay'

const t = (key: string, params?: Record<string, unknown>) => `${key}${params ? JSON.stringify(params) : ''}`

const base: Task = {
  id: 't1', created_at: '', updated_at: '', created_by: '', tenant_id: '', version: 1,
  category: 'tax', title: 'Attach the account statement file: Owner A', status: 'open', priority: 'medium'
}

describe('taskDisplay', () => {
  it('words a tax task by its kind, in the viewer language', () => {
    const task: Task = { ...base, source: 'tax', source_params: { kind: 'statement_difference', owner_name: 'Owner A', fiscal_year: 2024, position: 3 } }
    expect(taxTaskKind(task)).toBe('statement_difference')
    expect(taskTitle(task, t)).toBe('home.myWork.taxTasks.statement_difference.title{"owner":"Owner A","year":"2024","position":"3","post":"—","count":""}')
    expect(taskClosesWhen(task, t)).toBe('home.myWork.taxTasks.statement_difference.closesWhen')
    expect(isSourcedTask(task)).toBe(true)
  })

  it('names the owner with their title, as everywhere else', () => {
    const tr = (key: string, params?: Record<string, unknown>) =>
      key === 'salutation.short.mrs' ? 'Mme' : `${key}${params ? JSON.stringify(params) : ''}`
    const task: Task = { ...base, source: 'tax', source_params: { kind: 'statement_file_missing', owner_name: 'Affoué Kouamé', owner_salutation: 'mrs' } }
    expect(taskTitle(task, tr)).toContain('"owner":"Mme Affoué Kouamé"')
    const company: Task = { ...base, source: 'tax', source_params: { kind: 'statement_file_missing', owner_name: 'SCI Kncig', owner_salutation: '' } }
    expect(taskTitle(company, tr)).toContain('"owner":"SCI Kncig"')
  })

  it('keeps the title of a task people created, or of an unknown kind', () => {
    expect(taskTitle({ ...base, category: 'general', title: 'Call the owner' }, t)).toBe('Call the owner')
    expect(taskTitle({ ...base, source: 'tax', source_params: { kind: 'something_new' } }, t)).toBe(base.title)
    expect(taskClosesWhen({ ...base, category: 'general' }, t)).toBe('')
  })

  it('links a task to its record', () => {
    expect(taskRecordLink({ ...base, related_entity_type: 'tax_account_statement', related_entity_id: 's1' })).toEqual({ name: 'property-tax-statement', params: { id: 's1' } })
    expect(taskRecordLink({ ...base, related_entity_type: 'disbursement', related_entity_id: 'd1' })).toEqual({ name: 'payment-center', query: { d: 'd1' } })
    expect(taskRecordLink({ ...base, related_entity_type: 'tax_file', related_entity_id: 'f1' })).toEqual({ name: 'property-tax-file', params: { id: 'f1' } })
    expect(taskRecordLink({ ...base, related_entity_type: 'tax_taxpayer', related_entity_id: 'p1' })).toEqual({ name: 'property-tax-taxpayer-documents', params: { id: 'p1' } })
    expect(taskRecordLink({ ...base, related_entity_type: 'tax_accounting_post', source_params: { accounting_post: '908' } })).toEqual({ name: 'property-tax-office-visit', query: { post: '908' } })
    expect(taskRecordLink({ ...base, related_entity_type: 'lease', related_entity_id: 'l1' })).toBeNull()
  })
})
