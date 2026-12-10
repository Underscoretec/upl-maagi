/**
 * Loads every page of a paginated list. List endpoints cap page_size (100), so a
 * picker that needs the whole list (an agency's properties or owners) pages
 * through until it has `total` items. `maxPages` bounds the loop.
 */
export async function fetchAllPages<T>(
  fetchPage: (page: number, pageSize: number) => Promise<{ items: T[]; total: number }>,
  pageSize = 100,
  maxPages = 50
): Promise<T[]> {
  const all: T[] = []
  for (let page = 1; page <= maxPages; page++) {
    const { items, total } = await fetchPage(page, pageSize)
    all.push(...items)
    if (items.length === 0 || all.length >= total) break
  }
  return all
}
