/**
 * CSV Parser Utility
 * Handles CSV file parsing for import operations
 */

export interface CSVParseResult {
  headers: string[]
  sampleRows: Record<string, string>[]
  totalRows: number
}

/**
 * Parse CSV file headers and extract sample rows for preview
 * @param file - The CSV file to parse
 * @param sampleSize - Number of sample rows to extract (default: 3)
 */
export async function parseCSVHeaders(
  file: File,
  sampleSize: number = 3
): Promise<CSVParseResult> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()

    reader.onload = (event) => {
      try {
        const text = event.target?.result as string
        if (!text) {
          reject(new Error('Failed to read file contents'))
          return
        }

        const result = parseCSVText(text, sampleSize)
        resolve(result)
      } catch (error) {
        reject(error)
      }
    }

    reader.onerror = () => {
      reject(new Error('Failed to read file'))
    }

    reader.readAsText(file)
  })
}

/**
 * Parse CSV text content
 * @param text - CSV text content
 * @param sampleSize - Number of sample rows to extract
 */
export function parseCSVText(text: string, sampleSize: number = 3): CSVParseResult {
  const lines = text.split(/\r?\n/).filter((line) => line.trim())

  if (lines.length === 0) {
    throw new Error('CSV file is empty')
  }

  // Parse headers from first line
  const headers = parseCSVLine(lines[0])

  if (headers.length === 0) {
    throw new Error('No headers found in CSV file')
  }

  // Parse sample rows
  const sampleRows: Record<string, string>[] = []
  const dataLines = lines.slice(1, 1 + sampleSize)

  for (const line of dataLines) {
    const values = parseCSVLine(line)
    const row: Record<string, string> = {}

    headers.forEach((header, index) => {
      row[header] = values[index] || ''
    })

    sampleRows.push(row)
  }

  return {
    headers,
    sampleRows,
    totalRows: lines.length - 1 // Exclude header row
  }
}

/**
 * Parse a single CSV line, handling quoted values
 * @param line - CSV line to parse
 */
export function parseCSVLine(line: string): string[] {
  const result: string[] = []
  let current = ''
  let inQuotes = false
  let i = 0

  while (i < line.length) {
    const char = line[i]

    if (char === '"') {
      if (inQuotes && line[i + 1] === '"') {
        // Escaped quote
        current += '"'
        i += 2
        continue
      }
      inQuotes = !inQuotes
      i++
      continue
    }

    if ((char === ',' || char === ';') && !inQuotes) {
      result.push(current.trim())
      current = ''
      i++
      continue
    }

    current += char
    i++
  }

  // Don't forget the last field
  result.push(current.trim())

  return result
}

/**
 * Apply field mapping to transform source rows to target structure
 * @param rows - Source rows with original headers
 * @param mapping - Mapping from source headers to target fields
 */
export function applyFieldMapping(
  rows: Record<string, string>[],
  mapping: Record<string, string>
): Record<string, string>[] {
  return rows.map((row) => {
    const mappedRow: Record<string, string> = {}

    Object.entries(mapping).forEach(([sourceHeader, targetField]) => {
      if (targetField && row[sourceHeader] !== undefined) {
        mappedRow[targetField] = row[sourceHeader]
      }
    })

    return mappedRow
  })
}

/**
 * Get preview of mapped data for display
 * @param sampleRows - Sample rows from CSV
 * @param mapping - Field mapping configuration
 * @param targetFields - List of target field definitions
 */
export function getMappedPreview(
  sampleRows: Record<string, string>[],
  mapping: Record<string, string>,
  targetFields: { name: string; label: string }[]
): { field: string; label: string; values: string[] }[] {
  const preview: { field: string; label: string; values: string[] }[] = []

  // Find which source columns map to each target field
  const reverseMapping: Record<string, string> = {}
  Object.entries(mapping).forEach(([source, target]) => {
    if (target) {
      reverseMapping[target] = source
    }
  })

  // Build preview for each target field
  targetFields.forEach((field) => {
    const sourceColumn = reverseMapping[field.name]
    const values = sampleRows.map((row) =>
      sourceColumn && row[sourceColumn] ? row[sourceColumn] : '—'
    )

    preview.push({
      field: field.name,
      label: field.label,
      values
    })
  })

  return preview
}

/**
 * Check if a file is a valid CSV
 * @param file - File to check
 */
export function isValidCSVFile(file: File): boolean {
  const validMimeTypes = [
    'text/csv',
    'text/plain',
    'application/csv',
    'application/vnd.ms-excel'
  ]

  const validExtensions = ['.csv', '.txt']

  const hasValidMime = validMimeTypes.includes(file.type) || file.type === ''
  const hasValidExtension = validExtensions.some((ext) =>
    file.name.toLowerCase().endsWith(ext)
  )

  return hasValidMime && hasValidExtension
}
