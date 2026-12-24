/**
 * Prints an HTML document with the browser's print dialog (which can also save
 * it as PDF). The hidden frame may not run scripts: the sandbox has no
 * allow-scripts; allow-same-origin only lets this page call print() on it.
 */
export function printHtml(html: string) {
  const frame = document.createElement('iframe')
  frame.setAttribute('sandbox', 'allow-same-origin allow-modals')
  frame.setAttribute('aria-hidden', 'true')
  frame.tabIndex = -1
  frame.style.cssText = 'position:fixed;width:0;height:0;border:0;visibility:hidden'
  frame.onload = () => {
    frame.contentWindow?.addEventListener('afterprint', () => frame.remove())
    frame.contentWindow?.focus()
    frame.contentWindow?.print()
    // Some browsers never send afterprint.
    setTimeout(() => frame.remove(), 60_000)
  }
  frame.srcdoc = html
  document.body.appendChild(frame)
}
