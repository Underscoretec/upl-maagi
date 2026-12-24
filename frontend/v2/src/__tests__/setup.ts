// jsdom has no ResizeObserver, and the colour sliders measure their thumbs.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
}
