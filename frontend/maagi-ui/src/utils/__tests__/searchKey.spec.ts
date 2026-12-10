import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

import { matchesAnySearch, matchesSearch, searchKey } from '../searchKey'

// The same cases the database function app.search_key is tested against.
const cases = JSON.parse(
  readFileSync(resolve(__dirname, '../../../../../internal/shared/searchsql/testdata/search_key_cases.json'), 'utf-8'),
) as {
  keys: Array<{ input: string; key: string }>
  matches: Array<{ text: string; query: string; match: boolean }>
}

describe('searchKey', () => {
  it.each(cases.keys)('$input → $key', ({ input, key }) => {
    expect(searchKey(input)).toBe(key)
  })

  it('handles decomposed input', () => {
    expect(searchKey('Kouamé')).toBe('kouame')
  })

  it('handles empty values', () => {
    expect(searchKey(null)).toBe('')
    expect(searchKey(undefined)).toBe('')
  })
})

describe('matchesSearch', () => {
  it.each(cases.matches)('"$text" contains "$query": $match', ({ text, query, match }) => {
    expect(matchesSearch(text, query)).toBe(match)
  })

  it('matches any of several texts', () => {
    expect(matchesAnySearch(['Abidjan', 'Kouamé'], 'kouame')).toBe(true)
    expect(matchesAnySearch([null, 'Abidjan'], 'kouame')).toBe(false)
  })
})
