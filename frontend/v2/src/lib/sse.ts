/** A line never ends, or an event never does: give the connection up. */
const MAX_BUFFER = 64 * 1024

/**
 * Reads a server-sent event stream far enough to know that an event of which
 * name arrived. The data itself is not kept: an event only means "look again".
 */
export function createEventParser(onEvent: (name: string) => void) {
  let buffer = ''
  let name = ''
  let hasData = false

  return (chunk: string) => {
    buffer += chunk
    // A trailing "\r" may be the first half of "\r\n": wait for the next chunk.
    const lines = buffer.split(/\r\n|\n|\r(?!$)/)
    buffer = lines.pop() ?? ''
    if (buffer.length > MAX_BUFFER) throw new Error('Event stream line too long')

    for (const line of lines) {
      if (line === '') {
        if (hasData) onEvent(name || 'message')
        name = ''
        hasData = false
      } else if (line.startsWith('data:')) {
        hasData = true
      } else if (line.startsWith('event:')) {
        name = line.slice('event:'.length).trim()
      }
      // Comments (":"), ids and retry hints are not needed.
    }
  }
}
