/**
 * Intelligent Role Cache System
 * 
 * High-performance caching system optimized for role-based operations
 * with automatic invalidation, memory management, and performance monitoring.
 */

import type { 
  CacheOptions, 
  CacheEntry, 
  CacheStats,
  CacheInvalidationEvent,
  PerformanceMetrics
} from '@/types/smartRoleWrapper'

export class RoleCache {
  private cache = new Map<string, CacheEntry<any>>()
  private eventListeners = new Map<string, Set<string>>() // event -> cache keys
  private hitCount = 0
  private missCount = 0
  private evictionCount = 0
  private totalAccessTime = 0
  private maxSize: number
  private memoryUsage = 0
  private compressionEnabled: boolean
  private cleanupInterval?: NodeJS.Timeout

  // Performance thresholds
  private readonly MAX_MEMORY_MB = 50 // 50MB max cache size
  private readonly CLEANUP_INTERVAL_MS = 60000 // 1 minute
  private readonly HIGH_PRIORITY_TTL_MULTIPLIER = 2
  private readonly CRITICAL_PRIORITY_TTL_MULTIPLIER = 4

  constructor(
    maxSize = 1000, 
    compressionEnabled = true,
    enableAutoCleanup = true
  ) {
    this.maxSize = maxSize
    this.compressionEnabled = compressionEnabled
    
    if (enableAutoCleanup) {
      this.setupCleanupInterval()
    }
  }

  /**
   * Get value from cache or compute using factory function
   */
  get<T>(
    key: string,
    factory: () => T,
    options: CacheOptions = {}
  ): T {
    const startTime = performance.now()
    const entry = this.cache.get(key)
    const now = Date.now()

    // Check if entry exists and is still valid
    if (entry && this.isValidEntry(entry, now)) {
      entry.accessCount++
      entry.lastAccessed = now
      this.hitCount++
      this.recordAccessTime(performance.now() - startTime)
      return entry.value as T
    }

    // Cache miss - generate new value
    this.missCount++
    const value = factory()
    
    // Calculate estimated size
    const estimatedSize = this.estimateSize(value)
    
    // Store in cache
    const cacheEntry: CacheEntry<T> = {
      value,
      timestamp: now,
      ttl: this.calculateTTL(options),
      invalidateOn: options.invalidateOn || [],
      accessCount: 1,
      lastAccessed: now,
      priority: options.priority || 'medium',
      size: estimatedSize
    }

    this.cache.set(key, cacheEntry)
    this.memoryUsage += estimatedSize

    // Register event listeners for invalidation
    if (options.invalidateOn) {
      options.invalidateOn.forEach(event => {
        if (!this.eventListeners.has(event)) {
          this.eventListeners.set(event, new Set())
        }
        this.eventListeners.get(event)!.add(key)
      })
    }

    // Ensure cache doesn't exceed limits
    this.enforceMemoryLimits()
    
    this.recordAccessTime(performance.now() - startTime)
    return value
  }

  /**
   * Batch get multiple values for performance
   */
  getBatch<T>(
    requests: Array<{
      key: string
      factory: () => T
      options?: CacheOptions
    }>
  ): Record<string, T> {
    const result: Record<string, T> = {}
    
    // Process all requests in batch
    requests.forEach(({ key, factory, options }) => {
      result[key] = this.get(key, factory, options)
    })

    return result
  }

  /**
   * Set value directly in cache
   */
  set<T>(key: string, value: T, options: CacheOptions = {}): void {
    const now = Date.now()
    const estimatedSize = this.estimateSize(value)
    
    const entry: CacheEntry<T> = {
      value,
      timestamp: now,
      ttl: this.calculateTTL(options),
      invalidateOn: options.invalidateOn || [],
      accessCount: 0,
      lastAccessed: now,
      priority: options.priority || 'medium',
      size: estimatedSize
    }

    // Remove old entry if exists
    const oldEntry = this.cache.get(key)
    if (oldEntry) {
      this.memoryUsage -= oldEntry.size
    }

    this.cache.set(key, entry)
    this.memoryUsage += estimatedSize

    // Register event listeners
    if (options.invalidateOn) {
      options.invalidateOn.forEach(event => {
        if (!this.eventListeners.has(event)) {
          this.eventListeners.set(event, new Set())
        }
        this.eventListeners.get(event)!.add(key)
      })
    }

    this.enforceMemoryLimits()
  }

  /**
   * Check if key exists in cache
   */
  has(key: string): boolean {
    const entry = this.cache.get(key)
    return entry ? this.isValidEntry(entry, Date.now()) : false
  }

  /**
   * Remove specific key from cache
   */
  invalidate(key: string): boolean {
    const entry = this.cache.get(key)
    if (!entry) return false

    this.cache.delete(key)
    this.memoryUsage -= entry.size

    // Remove from event listeners
    this.eventListeners.forEach(keys => keys.delete(key))

    return true
  }

  /**
   * Remove keys matching pattern
   */
  invalidatePattern(pattern: RegExp): number {
    let count = 0
    const keysToDelete: string[] = []

    for (const key of this.cache.keys()) {
      if (pattern.test(key)) {
        keysToDelete.push(key)
      }
    }

    keysToDelete.forEach(key => {
      if (this.invalidate(key)) {
        count++
      }
    })

    return count
  }

  /**
   * Remove all cache entries for a specific event
   */
  invalidateByEvent(event: CacheInvalidationEvent): number {
    const keys = this.eventListeners.get(event)
    if (!keys || keys.size === 0) return 0

    let count = 0
    keys.forEach(key => {
      if (this.invalidate(key)) {
        count++
      }
    })

    keys.clear()
    return count
  }

  /**
   * Clear entire cache
   */
  invalidateAll(): void {
    this.cache.clear()
    this.eventListeners.clear()
    this.memoryUsage = 0
    this.hitCount = 0
    this.missCount = 0
    this.evictionCount = 0
    this.totalAccessTime = 0
  }

  /**
   * Get cache hit rate percentage
   */
  getHitRate(): number {
    const total = this.hitCount + this.missCount
    return total === 0 ? 0 : (this.hitCount / total) * 100
  }

  /**
   * Get comprehensive cache statistics
   */
  getStats(): CacheStats {
    return {
      size: this.cache.size,
      hitCount: this.hitCount,
      missCount: this.missCount,
      hitRate: this.getHitRate(),
      eventListeners: this.eventListeners.size,
      memoryUsage: this.memoryUsage,
      averageAccessTime: this.totalAccessTime / Math.max(this.hitCount + this.missCount, 1),
      totalEvictions: this.evictionCount
    }
  }

  /**
   * Get performance metrics
   */
  getPerformanceMetrics(): PerformanceMetrics {
    const stats = this.getStats()
    const total = this.hitCount + this.missCount
    
    return {
      totalChecks: total,
      averageCheckTime: stats.averageAccessTime,
      cacheHitRate: stats.hitRate,
      memoryUsage: stats.memoryUsage,
      errorRate: 0, // TODO: Implement error tracking
      adaptationTime: 0, // TODO: Implement adaptation time tracking
      renderTime: 0 // TODO: Implement render time tracking
    }
  }

  /**
   * Export cache data for debugging
   */
  export(): Record<string, any> {
    const data: Record<string, any> = {}
    
    for (const [key, entry] of this.cache.entries()) {
      data[key] = {
        value: entry.value,
        timestamp: entry.timestamp,
        ttl: entry.ttl,
        accessCount: entry.accessCount,
        lastAccessed: entry.lastAccessed,
        priority: entry.priority,
        size: entry.size,
        age: Date.now() - entry.timestamp,
        valid: this.isValidEntry(entry, Date.now())
      }
    }

    return {
      cache: data,
      stats: this.getStats(),
      eventListeners: Object.fromEntries(
        Array.from(this.eventListeners.entries()).map(([event, keys]) => [
          event,
          Array.from(keys)
        ])
      )
    }
  }

  /**
   * Cleanup resources
   */
  cleanup(): void {
    this.invalidateAll()
    
    if (this.cleanupInterval) {
      clearInterval(this.cleanupInterval)
      this.cleanupInterval = undefined
    }
  }

  /**
   * Preload cache with common values
   */
  preload<T>(preloadMap: Record<string, { factory: () => T, options?: CacheOptions }>): Promise<void> {
    return Promise.resolve().then(() => {
      Object.entries(preloadMap).forEach(([key, { factory, options }]) => {
        this.get(key, factory, options)
      })
    })
  }

  // Private methods

  private isValidEntry(entry: CacheEntry<any>, now: number): boolean {
    return (now - entry.timestamp) < entry.ttl
  }

  private calculateTTL(options: CacheOptions): number {
    const baseTTL = options.ttl || 300000 // Default 5 minutes

    // Adjust TTL based on priority
    switch (options.priority) {
      case 'critical':
        return baseTTL * this.CRITICAL_PRIORITY_TTL_MULTIPLIER
      case 'high':
        return baseTTL * this.HIGH_PRIORITY_TTL_MULTIPLIER
      case 'medium':
        return baseTTL
      case 'low':
        return Math.max(baseTTL * 0.5, 60000) // Min 1 minute
      default:
        return baseTTL
    }
  }

  private estimateSize(value: any): number {
    try {
      if (this.compressionEnabled) {
        // Rough estimation with compression consideration
        const jsonSize = JSON.stringify(value).length * 2 // UTF-16 bytes
        return Math.floor(jsonSize * 0.7) // Assume 30% compression
      } else {
        return JSON.stringify(value).length * 2
      }
    } catch {
      return 1000 // Fallback estimate
    }
  }

  private enforceMemoryLimits(): void {
    const maxMemoryBytes = this.MAX_MEMORY_MB * 1024 * 1024

    // Check both size and memory limits
    while (
      (this.cache.size > this.maxSize || this.memoryUsage > maxMemoryBytes) &&
      this.cache.size > 0
    ) {
      this.evictLeastUsed()
    }
  }

  private evictLeastUsed(): void {
    let leastUsedKey = ''
    let lowestScore = Infinity
    const now = Date.now()

    for (const [key, entry] of this.cache.entries()) {
      // Scoring algorithm: lower is more likely to be evicted
      // Factors: access frequency, recency, priority, size
      const accessFrequency = entry.accessCount
      const recency = now - entry.lastAccessed
      const priorityWeight = this.getPriorityWeight(entry.priority)
      const sizeWeight = entry.size / 1000 // Size in KB
      
      const score = (accessFrequency * priorityWeight) / (recency * sizeWeight + 1)
      
      if (score < lowestScore) {
        lowestScore = score
        leastUsedKey = key
      }
    }

    if (leastUsedKey) {
      this.invalidate(leastUsedKey)
      this.evictionCount++
    }
  }

  private getPriorityWeight(priority: CacheEntry<any>['priority']): number {
    switch (priority) {
      case 'critical': return 10
      case 'high': return 5
      case 'medium': return 2
      case 'low': return 1
      default: return 2
    }
  }

  private recordAccessTime(time: number): void {
    this.totalAccessTime += time
  }

  private setupCleanupInterval(): void {
    this.cleanupInterval = setInterval(() => {
      this.performCleanup()
    }, this.CLEANUP_INTERVAL_MS)
  }

  private performCleanup(): void {
    const now = Date.now()
    const keysToDelete: string[] = []

    // Remove expired entries
    for (const [key, entry] of this.cache.entries()) {
      if (!this.isValidEntry(entry, now)) {
        keysToDelete.push(key)
      }
    }

    keysToDelete.forEach(key => this.invalidate(key))

    // Log performance if needed
    if (process.env.NODE_ENV === 'development') {
      const stats = this.getStats()
      if (stats.hitRate < 85 && stats.size > 100) {
        console.warn('RoleCache: Low hit rate detected', stats)
      }
    }
  }
}