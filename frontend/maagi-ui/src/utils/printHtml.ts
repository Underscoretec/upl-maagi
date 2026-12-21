/**
 * Prints an HTML document (a document preview) with the browser's own print
 * dialog, where the user can also choose "Save as PDF". Nothing is rendered on
 * the server.
 *
 * The HTML goes into a hidden iframe that may not run scripts (sandbox without
 * allow-scripts); allow-same-origin lets this page call print() on it and
 * allow-modals lets the print dialog open. The iframe is removed once printing
 * is done, or after a minute at the latest.
 */
export function printHtml(html: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const frame = document.createElement('iframe')
    frame.setAttribute('sandbox', 'allow-same-origin allow-modals')
    frame.setAttribute('aria-hidden', 'true')
    frame.tabIndex = -1
    frame.style.cssText = 'position:fixed;right:0;bottom:0;width:0;height:0;border:0;visibility:hidden'

    let done = false
    const cleanup = () => {
      if (done) return
      done = true
      frame.remove()
      resolve()
    }

    frame.onload = () => {
      const win = frame.contentWindow
      if (!win) {
        frame.remove()
        reject(new Error('print frame unavailable'))
        return
      }
      win.addEventListener('afterprint', cleanup)
      window.setTimeout(cleanup, 60_000)
      win.focus()
      win.print()
    }
    frame.srcdoc = html
    document.body.appendChild(frame)
  })
}
