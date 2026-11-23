/**
 * RoleCache Tests
 * 
 * Comprehensive test suite for the RoleCache utility class
 * covering caching, performance monitoring, and memory management.
 */

import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { RoleCache } from '../RoleCache'
import type { CacheOptions, CacheInvalidationEvent } from '@/types/smartRoleWrapper'

// Mock performance.now
const mockPerformanceNow = vi.fn(() => Date.now())
Object.defineProperty(global, 'performance', {
  value: {
    now: mockPerformanceNow
  }
})

// Mock NodeJS timeout
const mockSetTimeout = vi.fn((callback, delay) => {
  return setTimeout(callback, delay)
})
const mockClearTimeout = vi.fn(clearTimeout)
const mockSetInterval = vi.fn((callback, delay) => {
  return setInterval(callback, delay)
})
const mockClearInterval = vi.fn(clearInterval)

Object.defineProperty(global, 'setTimeout', { value: mockSetTimeout })
Object.defineProperty(global, 'clearTimeout', { value: mockClearTimeout })
Object.defineProperty(global, 'setInterval', { value: mockSetInterval })
Object.defineProperty(global, 'clearInterval', { value: mockClearInterval })

describe('RoleCache', () => {
  let cache: RoleCache
  let consoleSpy: any

  beforeEach(() => {
    vi.clearAllMocks()
    mockPerformanceNow.mockReturnValue(1000)
    consoleSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    
    // Create cache without auto-cleanup for deterministic testing
    cache = new RoleCache(1000, true, false)
  })

  afterEach(() => {
    cache.cleanup()
    consoleSpy.mockRestore()
  })

  describe('Basic Cache Operations', () => {
    it('stores and retrieves values correctly', () => {
      const factory = vi.fn(() => 'test-value')
      
      const result1 = cache.get('test-key', factory)
      const result2 = cache.get('test-key', factory)
      
      expect(result1).toBe('test-value')
      expect(result2).toBe('test-value')
      expect(factory).toHaveBeenCalledTimes(1) // Only called once due to caching
    })

    it('uses factory function when key not in cache', () => {
      const factory = vi.fn(() => ({ data: 'complex-object' }))
      
      const result = cache.get('complex-key', factory)
      
      expect(result).toEqual({ data: 'complex-object' })
      expect(factory).toHaveBeenCalledTimes(1)
    })

    it('returns cached value without calling factory', () => {
      const factory1 = vi.fn(() => 'value1')
      const factory2 = vi.fn(() => 'value2')
      
      cache.get('key', factory1)
      const result = cache.get('key', factory2)
      
      expect(result).toBe('value1')
      expect(factory1).toHaveBeenCalledTimes(1)
      expect(factory2).not.toHaveBeenCalled()
    })

    it('handles undefined and null values correctly', () => {
      const undefinedFactory = vi.fn(() => undefined)
      const nullFactory = vi.fn(() => null)
      
      const undefinedResult = cache.get('undefined-key', undefinedFactory)
      const nullResult = cache.get('null-key', nullFactory)
      
      expect(undefinedResult).toBeUndefined()
      expect(nullResult).toBeNull()
    })
  })

  describe('Cache Options', () => {
    it('respects custom TTL', () => {
      const factory = vi.fn(() => 'value')
      const shortTTL = 1000 // 1 second
      
      cache.get('ttl-key', factory, { ttl: shortTTL })
      
      // Simulate time passing beyond TTL
      mockPerformanceNow.mockReturnValue(3000) // 2 seconds later
      const mockDateNow = vi.spyOn(Date, 'now').mockReturnValue(3000)
      
      const result = cache.get('ttl-key', factory, { ttl: shortTTL })
      
      expect(factory).toHaveBeenCalledTimes(2) // Called again due to expiration
      
      mockDateNow.mockRestore()
    })

    it('handles priority levels correctly', () => {
      const options: CacheOptions[] = [
        { priority: 'critical' },
        { priority: 'high' },
        { priority: 'medium' },
        { priority: 'low' }
      ]

      options.forEach((option, index) => {
        cache.get(`priority-${index}`, () => `value-${index}`, option)
      })

      const stats = cache.getStats()
      expect(stats.size).toBe(4)
    })

    it('registers invalidation events', () => {
      const events: CacheInvalidationEvent[] = [
        'user_roles_updated',
        'permissions_changed',
        'theme_changed'
      ]

      cache.get('event-key', () => 'value', {
        invalidateOn: events
      })

      // Test that events were registered
      const invalidatedCount = cache.invalidateByEvent('user_roles_updated')
      expect(invalidatedCount).toBe(1)
    })
  })

  describe('Cache Management', () => {
    it('checks if key exists', () => {
      cache.get('existing-key', () => 'value')
      
      expect(cache.has('existing-key')).toBe(true)
      expect(cache.has('non-existing-key')).toBe(false)
    })

    it('invalidates specific keys', () => {
      cache.get('key1', () => 'value1')
      cache.get('key2', () => 'value2')
      
      const result = cache.invalidate('key1')
      
      expect(result).toBe(true)
      expect(cache.has('key1')).toBe(false)
      expect(cache.has('key2')).toBe(true)
    })

    it('invalidates keys by pattern', () => {
      cache.get('user:1:profile', () => 'profile1')
      cache.get('user:2:profile', () => 'profile2')
      cache.get('system:config', () => 'config')
      
      const count = cache.invalidatePattern(/^user:/)
      
      expect(count).toBe(2)
      expect(cache.has('user:1:profile')).toBe(false)
      expect(cache.has('user:2:profile')).toBe(false)
      expect(cache.has('system:config')).toBe(true)
    })

    it('invalidates keys by event', () => {
      cache.get('key1', () => 'value1', {
        invalidateOn: ['user_roles_updated']
      })
      cache.get('key2', () => 'value2', {
        invalidateOn: ['theme_changed']
      })
      cache.get('key3', () => 'value3', {
        invalidateOn: ['user_roles_updated', 'theme_changed']
      })
      
      const count = cache.invalidateByEvent('user_roles_updated')
      
      expect(count).toBe(2) // key1 and key3
      expect(cache.has('key1')).toBe(false)
      expect(cache.has('key2')).toBe(true)
      expect(cache.has('key3')).toBe(false)
    })

    it('clears all cache entries', () => {
      cache.get('key1', () => 'value1')
      cache.get('key2', () => 'value2')
      cache.get('key3', () => 'value3')
      
      expect(cache.getStats().size).toBe(3)
      
      cache.invalidateAll()
      
      const stats = cache.getStats()
      expect(stats.size).toBe(0)
      expect(stats.hitCount).toBe(0)
      expect(stats.missCount).toBe(0)
    })
  })

  describe('Batch Operations', () => {
    it('processes batch requests correctly', () => {
      const requests = [
        {
          key: 'batch1',
          factory: () => 'value1',
          options: { priority: 'high' as const }
        },
        {
          key: 'batch2',
          factory: () => 'value2',
          options: { priority: 'medium' as const }
        },
        {
          key: 'batch3',
          factory: () => 'value3'
        }
      ]

      const results = cache.getBatch(requests)

      expect(results).toEqual({
        batch1: 'value1',
        batch2: 'value2',
        batch3: 'value3'
      })
      expect(cache.getStats().size).toBe(3)
    })

    it('handles empty batch requests', () => {
      const results = cache.getBatch([])
      expect(results).toEqual({})
    })
  })

  describe('Direct Set Operations', () => {
    it('sets values directly', () => {
      cache.set('direct-key', 'direct-value', {
        ttl: 5000,
        priority: 'high',
        invalidateOn: ['test_event']
      })

      const factory = vi.fn(() => 'factory-value')
      const result = cache.get('direct-key', factory)

      expect(result).toBe('direct-value')
      expect(factory).not.toHaveBeenCalled()
    })

    it('overwrites existing values when set directly', () => {
      cache.get('overwrite-key', () => 'original-value')
      cache.set('overwrite-key', 'new-value')

      const factory = vi.fn(() => 'factory-value')
      const result = cache.get('overwrite-key', factory)

      expect(result).toBe('new-value')
      expect(factory).not.toHaveBeenCalled()
    })

    it('updates memory usage when overwriting', () => {
      const smallValue = 'small'
      const largeValue = 'a'.repeat(1000)

      cache.set('size-key', smallValue)
      const stats1 = cache.getStats()

      cache.set('size-key', largeValue)
      const stats2 = cache.getStats()

      expect(stats2.memoryUsage).toBeGreaterThan(stats1.memoryUsage)
    })
  })

  describe('Performance Metrics', () => {
    it('tracks hit and miss counts', () => {
      const factory = vi.fn(() => 'value')

      // First call - miss
      cache.get('perf-key', factory)
      
      // Second call - hit
      cache.get('perf-key', factory)
      
      // Third call - hit
      cache.get('perf-key', factory)

      const stats = cache.getStats()
      expect(stats.hitCount).toBe(2)
      expect(stats.missCount).toBe(1)
      expect(stats.hitRate).toBe((2 / 3) * 100)
    })

    it('tracks memory usage', () => {
      const largeObject = {
        data: 'a'.repeat(1000),
        nested: {
          moreData: 'b'.repeat(500)
        }
      }

      cache.get('memory-key', () => largeObject)

      const stats = cache.getStats()
      expect(stats.memoryUsage).toBeGreaterThan(0)
    })

    it('tracks access time', () => {
      let callCount = 0
      mockPerformanceNow.mockImplementation(() => {
        callCount++
        return callCount * 100 // Simulate time progression
      })

      cache.get('time-key', () => 'value')

      const stats = cache.getStats()
      expect(stats.averageAccessTime).toBeGreaterThan(0)
    })

    it('provides comprehensive performance metrics', () => {
      // Add some cache entries with different priorities
      cache.get('key1', () => 'value1', { priority: 'high' })
      cache.get('key2', () => 'value2', { priority: 'medium' })
      cache.get('key3', () => 'value3', { priority: 'low' })

      const metrics = cache.getPerformanceMetrics()

      expect(metrics).toHaveProperty('totalChecks')
      expect(metrics).toHaveProperty('averageCheckTime')
      expect(metrics).toHaveProperty('cacheHitRate')
      expect(metrics).toHaveProperty('memoryUsage')
      expect(metrics).toHaveProperty('errorRate')
      expect(metrics).toHaveProperty('adaptationTime')
      expect(metrics).toHaveProperty('renderTime')

      expect(metrics.totalChecks).toBe(3)
      expect(typeof metrics.averageCheckTime).toBe('number')
      expect(typeof metrics.cacheHitRate).toBe('number')
      expect(typeof metrics.memoryUsage).toBe('number')
    })
  })

  describe('Memory Management', () => {
    it('enforces size limits', () => {
      const smallCache = new RoleCache(3, false, false) // Max 3 entries

      smallCache.get('key1', () => 'value1')
      smallCache.get('key2', () => 'value2')
      smallCache.get('key3', () => 'value3')
      
      expect(smallCache.getStats().size).toBe(3)

      // Adding 4th entry should evict least used
      smallCache.get('key4', () => 'value4')
      
      expect(smallCache.getStats().size).toBe(3)
      expect(smallCache.getStats().totalEvictions).toBeGreaterThan(0)

      smallCache.cleanup()
    })

    it('evicts least recently used entries', () => {
      const smallCache = new RoleCache(2, false, false) // Max 2 entries

      smallCache.get('key1', () => 'value1')
      smallCache.get('key2', () => 'value2')

      // Access key1 to make it more recently used
      smallCache.get('key1', () => 'value1')

      // Add key3 - should evict key2 (least recently used)
      smallCache.get('key3', () => 'value3')

      expect(smallCache.has('key1')).toBe(true)
      expect(smallCache.has('key2')).toBe(false)
      expect(smallCache.has('key3')).toBe(true)

      smallCache.cleanup()
    })

    it('considers priority in eviction', () => {
      const smallCache = new RoleCache(2, false, false) // Max 2 entries

      smallCache.get('low-priority', () => 'value1', { priority: 'low' })
      smallCache.get('high-priority', () => 'value2', { priority: 'critical' })

      // Add another entry - should evict low priority first
      smallCache.get('medium-priority', () => 'value3', { priority: 'medium' })

      expect(smallCache.has('low-priority')).toBe(false)
      expect(smallCache.has('high-priority')).toBe(true)
      expect(smallCache.has('medium-priority')).toBe(true)

      smallCache.cleanup()
    })

    it('estimates memory size accurately', () => {
      const smallValue = 'small'
      const largeValue = 'a'.repeat(10000)

      cache.set('small-key', smallValue)
      const stats1 = cache.getStats()

      cache.set('large-key', largeValue)
      const stats2 = cache.getStats()

      expect(stats2.memoryUsage).toBeGreaterThan(stats1.memoryUsage)
      
      // Large value should contribute significantly more to memory usage
      const sizeDifference = stats2.memoryUsage - stats1.memoryUsage
      expect(sizeDifference).toBeGreaterThan(1000)
    })
  })

  describe('Data Export and Debugging', () => {
    it('exports cache data for debugging', () => {
      cache.get('debug-key1', () => ({ data: 'test1' }), {
        priority: 'high',
        invalidateOn: ['test_event']
      })
      cache.get('debug-key2', () => 'test2', {
        priority: 'low',
        ttl: 10000
      })

      const exportData = cache.export()

      expect(exportData).toHaveProperty('cache')
      expect(exportData).toHaveProperty('stats')
      expect(exportData).toHaveProperty('eventListeners')

      expect(exportData.cache['debug-key1']).toMatchObject({
        value: { data: 'test1' },
        priority: 'high',
        valid: true
      })

      expect(exportData.stats).toMatchObject({
        size: 2,
        hitCount: expect.any(Number),
        missCount: expect.any(Number)
      })

      expect(exportData.eventListeners).toHaveProperty('test_event')
      expect(exportData.eventListeners.test_event).toContain('debug-key1')
    })

    it('includes cache entry metadata in export', () => {
      cache.get('meta-key', () => 'value', {
        priority: 'critical',
        ttl: 5000,
        invalidateOn: ['meta_event']
      })

      const exportData = cache.export()
      const entry = exportData.cache['meta-key']

      expect(entry).toMatchObject({
        value: 'value',
        priority: 'critical',
        ttl: 5000,
        accessCount: 1,
        size: expect.any(Number),
        age: expect.any(Number),
        valid: true
      })
    })
  })

  describe('Preloading', () => {
    it('preloads cache with values', async () => {
      const preloadMap = {
        'preload-key1': {
          factory: () => 'preload-value1',
          options: { priority: 'high' as const }
        },
        'preload-key2': {
          factory: () => 'preload-value2',
          options: { priority: 'medium' as const }
        }
      }

      await cache.preload(preloadMap)

      expect(cache.has('preload-key1')).toBe(true)
      expect(cache.has('preload-key2')).toBe(true)
      expect(cache.getStats().size).toBe(2)

      // Verify values are cached (factory not called again)
      const factory1 = vi.fn(() => 'new-value1')
      const factory2 = vi.fn(() => 'new-value2')

      const result1 = cache.get('preload-key1', factory1)
      const result2 = cache.get('preload-key2', factory2)

      expect(result1).toBe('preload-value1')
      expect(result2).toBe('preload-value2')
      expect(factory1).not.toHaveBeenCalled()
      expect(factory2).not.toHaveBeenCalled()
    })

    it('handles empty preload map', async () => {
      await cache.preload({})
      expect(cache.getStats().size).toBe(0)
    })
  })

  describe('TTL and Expiration', () => {
    it('expires entries after TTL', () => {
      const mockDateNow = vi.spyOn(Date, 'now')
      mockDateNow.mockReturnValue(1000)

      cache.get('ttl-key', () => 'initial-value', { ttl: 5000 })

      // Simulate time passing beyond TTL
      mockDateNow.mockReturnValue(7000) // 6 seconds later

      const factory = vi.fn(() => 'new-value')
      const result = cache.get('ttl-key', factory)

      expect(result).toBe('new-value')
      expect(factory).toHaveBeenCalled()

      mockDateNow.mockRestore()
    })

    it('adjusts TTL based on priority', () => {
      const baseTTL = 1000
      
      cache.get('critical-key', () => 'value', { 
        priority: 'critical', 
        ttl: baseTTL 
      })
      cache.get('low-key', () => 'value', { 
        priority: 'low', 
        ttl: baseTTL 
      })

      const exportData = cache.export()
      
      const criticalTTL = exportData.cache['critical-key'].ttl
      const lowTTL = exportData.cache['low-key'].ttl

      // Critical should have longer TTL than low priority
      expect(criticalTTL).toBeGreaterThan(lowTTL)
      expect(criticalTTL).toBe(baseTTL * 4) // CRITICAL_PRIORITY_TTL_MULTIPLIER = 4
      expect(lowTTL).toBe(Math.max(baseTTL * 0.5, 60000)) // Min 1 minute
    })
  })

  describe('Error Handling', () => {
    it('handles factory function errors gracefully', () => {
      const errorFactory = vi.fn(() => {
        throw new Error('Factory error')
      })

      expect(() => {
        cache.get('error-key', errorFactory)
      }).toThrow('Factory error')
    })

    it('handles size estimation errors', () => {
      // Create circular reference that can't be JSON.stringify'd
      const circularObject: any = { data: 'test' }
      circularObject.self = circularObject

      cache.set('circular-key', circularObject)

      // Should fallback to default size estimate
      const stats = cache.getStats()
      expect(stats.memoryUsage).toBeGreaterThan(0)
    })
  })

  describe('Cleanup and Lifecycle', () => {
    it('cleans up resources on cleanup', () => {
      cache.get('cleanup-key', () => 'value')
      expect(cache.getStats().size).toBe(1)

      cache.cleanup()

      const stats = cache.getStats()
      expect(stats.size).toBe(0)
      expect(stats.hitCount).toBe(0)
      expect(stats.missCount).toBe(0)
    })

    it('sets up automatic cleanup when enabled', () => {
      const autoCleanupCache = new RoleCache(1000, true, true)
      
      // Verify that setInterval was called for cleanup
      expect(mockSetInterval).toHaveBeenCalled()
      
      autoCleanupCache.cleanup()
      
      // Verify cleanup clears the interval
      expect(mockClearInterval).toHaveBeenCalled()
    })
  })

  describe('Edge Cases', () => {
    it('handles zero maxSize', () => {
      const zeroCache = new RoleCache(0, false, false)
      
      zeroCache.get('key', () => 'value')
      
      // Should immediately evict due to size limit
      expect(zeroCache.getStats().size).toBe(0)
      
      zeroCache.cleanup()
    })

    it('handles very large TTL values', () => {
      const largeTTL = Number.MAX_SAFE_INTEGER
      
      cache.get('large-ttl-key', () => 'value', { ttl: largeTTL })
      
      expect(cache.has('large-ttl-key')).toBe(true)
    })

    it('handles concurrent operations', () => {
      const factory = vi.fn(() => Math.random())
      
      // Simulate concurrent access
      const results = Promise.all([
        Promise.resolve(cache.get('concurrent-key', factory)),
        Promise.resolve(cache.get('concurrent-key', factory)),
        Promise.resolve(cache.get('concurrent-key', factory))
      ])
      
      return results.then(([result1, result2, result3]) => {
        // All results should be the same (from cache)
        expect(result1).toBe(result2)
        expect(result2).toBe(result3)
        expect(factory).toHaveBeenCalledTimes(1)
      })
    })
  })
})