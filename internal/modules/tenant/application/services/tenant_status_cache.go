package services

import (
	"context"
	"sync"
	"time"

	"maagi/internal/shared/domain"
)

// TenantStatusChecker provides tenant status lookups with caching.
type TenantStatusChecker interface {
	GetStatus(ctx context.Context, tenantID string) (string, error)
	Invalidate(tenantID string)
}

// TenantStatusReader is the driver-agnostic read port the cache depends on. The
// infrastructure implementation (SqlcTenantRepository.GetStatusByID) scopes the
// read with the tenant GUC so it works pre-RLS — the pgx replacement for the
// retired SuperDB read that bypassed RLS.
type TenantStatusReader interface {
	GetStatusByID(ctx context.Context, tenantID string) (string, error)
}

type cacheItem struct {
	status    string
	expiresAt time.Time
}

// TenantStatusCache is an in-memory cache for tenant status lookups. It runs in
// middleware before the per-request RLS transaction is opened, so it uses a
// dedicated tenant-scoped read (see TenantStatusReader) rather than the request
// unit of work.
type TenantStatusCache struct {
	mu     sync.RWMutex
	items  map[string]cacheItem
	reader TenantStatusReader
	logger domain.Logger
	ttl    time.Duration
}

// NewTenantStatusCache creates a new tenant status cache over a status reader.
func NewTenantStatusCache(reader TenantStatusReader, logger domain.Logger, ttl time.Duration) *TenantStatusCache {
	return &TenantStatusCache{
		items:  make(map[string]cacheItem),
		reader: reader,
		logger: logger,
		ttl:    ttl,
	}
}

// GetStatus returns the tenant's status, using cache when possible.
func (c *TenantStatusCache) GetStatus(ctx context.Context, tenantID string) (string, error) {
	// Check cache first
	c.mu.RLock()
	item, ok := c.items[tenantID]
	c.mu.RUnlock()

	if ok && time.Now().Before(item.expiresAt) {
		return item.status, nil
	}

	// Cache miss — query the database. When the read fails, the last status read
	// (even expired) still answers, so a brief database error does not lock an
	// agency out; with no status ever read the error goes back to the caller.
	status, err := c.reader.GetStatusByID(ctx, tenantID)
	if err != nil {
		if ok {
			if c.logger != nil {
				c.logger.Warn("Tenant status read failed; using the last status read",
					domain.Field{Key: "tenant_id", Value: tenantID}, domain.Field{Key: "error", Value: err.Error()})
			}
			return item.status, nil
		}
		return "", err
	}

	// Store in cache
	c.mu.Lock()
	c.items[tenantID] = cacheItem{
		status:    status,
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()

	return status, nil
}

// Invalidate removes a tenant from the cache, forcing a fresh lookup on next access.
func (c *TenantStatusCache) Invalidate(tenantID string) {
	c.mu.Lock()
	delete(c.items, tenantID)
	c.mu.Unlock()
}
