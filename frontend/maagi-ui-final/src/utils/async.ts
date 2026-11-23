/**
 * Async Utilities
 *
 * Helper functions for async operations, promises, reminders, and event-driven async patterns
 */

/**
 * Create a cancellable promise wrapper
 */
export class CancellablePromise<T> {
  private cancelled = false
  private promise: Promise<T>

  constructor(
    executor: (
      resolve: (value: T | PromiseLike<T>) => void,
      reject: (reason?: any) => void,
      isCancelled: () => boolean,
    ) => void,
  ) {
    this.promise = new Promise<T>((resolve, reject) => {
      executor(
        (value) => {
          if (!this.cancelled) resolve(value)
        },
        (reason) => {
          if (!this.cancelled) reject(reason)
        },
        () => this.cancelled,
      )
    })
  }

  cancel(): void {
    this.cancelled = true
  }

  then<TResult1 = T, TResult2 = never>(
    onfulfilled?: ((value: T) => TResult1 | PromiseLike<TResult1>) | null,
    onrejected?: ((reason: any) => TResult2 | PromiseLike<TResult2>) | null,
  ): Promise<TResult1 | TResult2> {
    return this.promise.then(onfulfilled, onrejected)
  }

  catch<TResult = never>(
    onrejected?: ((reason: any) => TResult | PromiseLike<TResult>) | null,
  ): Promise<T | TResult> {
    return this.promise.catch(onrejected)
  }

  finally(onfinally?: (() => void) | null): Promise<T> {
    return this.promise.finally(onfinally)
  }

  static from<T>(promise: Promise<T>): CancellablePromise<T> {
    return new CancellablePromise((resolve, reject) => {
      promise.then(resolve, reject)
    })
  }
}

/**
 * Retry a function with exponential backoff
 */
export async function retryWithBackoff<T>(
  fn: () => Promise<T>,
  options: {
    maxRetries?: number
    initialDelay?: number
    maxDelay?: number
    backoffFactor?: number
    onRetry?: (error: Error, attempt: number) => void
  } = {},
): Promise<T> {
  const {
    maxRetries = 3,
    initialDelay = 1000,
    maxDelay = 30000,
    backoffFactor = 2,
    onRetry,
  } = options

  let lastError: Error
  let delay = initialDelay

  for (let attempt = 0; attempt <= maxRetries; attempt++) {
    try {
      return await fn()
    } catch (error) {
      lastError = error as Error
      if (attempt < maxRetries) {
        if (onRetry) onRetry(lastError, attempt + 1)
        await sleep(delay)
        delay = Math.min(delay * backoffFactor, maxDelay)
      }
    }
  }

  throw lastError!
}

/**
 * Sleep/delay utility
 */
export function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

/**
 * Create a debounced function
 */
export function debounce<T extends (...args: any[]) => any>(
  fn: T,
  delay: number,
): (...args: Parameters<T>) => Promise<ReturnType<T>> {
  let timeoutId: NodeJS.Timeout | null = null
  let lastResolve: ((value: ReturnType<T>) => void) | null = null
  let lastReject: ((reason?: any) => void) | null = null

  return function debounced(...args: Parameters<T>): Promise<ReturnType<T>> {
    return new Promise((resolve, reject) => {
      if (timeoutId) {
        clearTimeout(timeoutId)
        if (lastReject) lastReject(new Error('Debounced function cancelled'))
      }

      lastResolve = resolve
      lastReject = reject

      timeoutId = setTimeout(async () => {
        try {
          const result = await fn(...args)
          if (lastResolve) lastResolve(result)
        } catch (error) {
          if (lastReject) lastReject(error)
        } finally {
          lastResolve = null
          lastReject = null
          timeoutId = null
        }
      }, delay)
    })
  }
}

/**
 * Create a throttled function
 */
export function throttle<T extends (...args: any[]) => any>(
  fn: T,
  limit: number,
): (...args: Parameters<T>) => Promise<ReturnType<T>> {
  let lastRun: number | null = null
  let lastResult: Promise<ReturnType<T>> | null = null

  return async function throttled(...args: Parameters<T>): Promise<ReturnType<T>> {
    const now = Date.now()

    if (!lastRun || now - lastRun >= limit) {
      lastRun = now
      lastResult = Promise.resolve(fn(...args))
      return lastResult
    }

    return lastResult!
  }
}

/**
 * Run promises in parallel with concurrency limit
 */
export async function pLimit<T>(tasks: (() => Promise<T>)[], limit: number): Promise<T[]> {
  const results: T[] = []
  const executing: Promise<void>[] = []

  for (const task of tasks) {
    const promise = task().then((result) => {
      results.push(result)
      executing.splice(executing.indexOf(promise), 1)
    })

    executing.push(promise)

    if (executing.length >= limit) {
      await Promise.race(executing)
    }
  }

  await Promise.all(executing)
  return results
}

/**
 * Create a timeout wrapper for promises
 */
export function withTimeout<T>(
  promise: Promise<T>,
  timeoutMs: number,
  timeoutMessage?: string,
): Promise<T> {
  return Promise.race([
    promise,
    new Promise<T>((_, reject) => {
      setTimeout(
        () => reject(new Error(timeoutMessage || `Operation timed out after ${timeoutMs}ms`)),
        timeoutMs,
      )
    }),
  ])
}

/**
 * Batch async operations
 */
export async function batch<T, R>(
  items: T[],
  processor: (item: T) => Promise<R>,
  batchSize: number = 10,
): Promise<R[]> {
  const results: R[] = []

  for (let i = 0; i < items.length; i += batchSize) {
    const batch = items.slice(i, i + batchSize)
    const batchResults = await Promise.all(batch.map(processor))
    results.push(...batchResults)
  }

  return results
}

/**
 * Create a promise queue
 */
export class PromiseQueue {
  private queue: Array<() => Promise<any>> = []
  private running = false
  private concurrency: number

  constructor(concurrency: number = 1) {
    this.concurrency = concurrency
  }

  async add<T>(fn: () => Promise<T>): Promise<T> {
    return new Promise<T>((resolve, reject) => {
      this.queue.push(async () => {
        try {
          const result = await fn()
          resolve(result)
        } catch (error) {
          reject(error)
        }
      })

      this.process()
    })
  }

  private async process(): Promise<void> {
    if (this.running || this.queue.length === 0) return

    this.running = true

    while (this.queue.length > 0) {
      const tasks = this.queue.splice(0, this.concurrency)
      await Promise.all(tasks.map((task) => task()))
    }

    this.running = false
  }

  clear(): void {
    this.queue = []
  }

  get length(): number {
    return this.queue.length
  }
}
