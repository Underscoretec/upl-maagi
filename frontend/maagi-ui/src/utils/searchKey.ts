// Search form of a text, the same rule as the database's app.search_key (see
// internal/shared/searchsql; both are tested against
// internal/shared/searchsql/testdata/search_key_cases.json):
//   1. accents removed (é→e, ç→c, ẹ→e), ligatures spelled out (œ→oe, æ→ae, ß→ss);
//   2. lower case;
//   3. apostrophes removed (N'Guessan, N’Guessan → nguessan);
//   4. hyphens and whitespace (including non-breaking spaces) → one space;
//   5. trimmed.
// So "kouame" finds "Kouamé" and "jean marc" finds "Jean-Marc".

const LETTERS: Record<string, string> = {
  œ: 'oe', Œ: 'oe', æ: 'ae', Æ: 'ae', ß: 'ss', ẞ: 'ss',
  ø: 'o', Ø: 'o', đ: 'd', Đ: 'd', ł: 'l', Ł: 'l', ħ: 'h', Ħ: 'h', ı: 'i',
}

export function searchKey(text: string | null | undefined): string {
  if (!text) return ''
  return text
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[œŒæÆßẞøØđĐłŁħĦı]/g, c => LETTERS[c])
    .toLowerCase()
    .replace(/['’‘ʼ`´]/g, '')
    .replace(/[-‐‑‒–—\s  ]+/g, ' ')
    .trim()
}

// True when text contains query, both compared in their search form. An empty
// query matches everything.
export function matchesSearch(text: string | null | undefined, query: string | null | undefined): boolean {
  const q = searchKey(query)
  if (!q) return true
  return searchKey(text).includes(q)
}

// True when any of the texts matches the query.
export function matchesAnySearch(texts: Array<string | null | undefined>, query: string | null | undefined): boolean {
  const q = searchKey(query)
  if (!q) return true
  return texts.some(t => searchKey(t).includes(q))
}
