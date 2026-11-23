package hub

import (
	"sync"
	"time"
)

// RateLimiter implements a simple sliding window rate limiter
type RateLimiter struct {
	requests map[string][]time.Time
	limit    int
	window   time.Duration
	mu       sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

// Allow checks if a request is allowed under the rate limit
func (rl *RateLimiter) Allow(clientID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	windowStart := now.Add(-rl.window)
	
	// Get or initialize request timestamps for this client
	timestamps, exists := rl.requests[clientID]
	if !exists {
		rl.requests[clientID] = []time.Time{now}
		return true
	}
	
	// Remove timestamps outside the current window
	validTimestamps := []time.Time{}
	for _, ts := range timestamps {
		if ts.After(windowStart) {
			validTimestamps = append(validTimestamps, ts)
		}
	}
	
	// Check if we're under the limit
	if len(validTimestamps) < rl.limit {
		validTimestamps = append(validTimestamps, now)
		rl.requests[clientID] = validTimestamps
		return true
	}
	
	// Update the timestamps even if request is denied
	rl.requests[clientID] = validTimestamps
	return false
}

// Reset clears the rate limiter for a specific client
func (rl *RateLimiter) Reset(clientID string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.requests, clientID)
}

// CleanupOldEntries removes entries for clients that haven't made requests recently
func (rl *RateLimiter) CleanupOldEntries() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	windowStart := now.Add(-rl.window)
	
	for clientID, timestamps := range rl.requests {
		hasRecentRequest := false
		for _, ts := range timestamps {
			if ts.After(windowStart) {
				hasRecentRequest = true
				break
			}
		}
		
		if !hasRecentRequest {
			delete(rl.requests, clientID)
		}
	}
}

// StartCleanupRoutine starts a background goroutine to clean up old entries
func (rl *RateLimiter) StartCleanupRoutine(interval time.Duration) chan struct{} {
	stop := make(chan struct{})
	
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				rl.CleanupOldEntries()
			case <-stop:
				return
			}
		}
	}()
	
	return stop
}