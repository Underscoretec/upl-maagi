/** Whether a file matches an HTML `accept` list (".pdf", "image/*", "application/pdf"). An empty list accepts everything. */
export function fileMatchesAccept(file: File, accept: string): boolean {
  const tokens = accept.split(',').map((s) => s.trim().toLowerCase()).filter(Boolean)
  if (tokens.length === 0) return true
  const name = file.name.toLowerCase()
  const type = (file.type || '').toLowerCase()
  return tokens.some((tok) => {
    if (tok.startsWith('.')) return name.endsWith(tok)
    if (tok.endsWith('/*')) return type.startsWith(tok.slice(0, -1))
    return type === tok
  })
}

export function filterFilesByAccept(files: File[], accept: string): File[] {
  return files.filter((f) => fileMatchesAccept(f, accept))
}
