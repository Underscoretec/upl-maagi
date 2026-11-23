package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lib/pq"

	"maagi/internal/shared/domain"
)

// OutboxListener listens for PostgreSQL notifications on outbox events
// Implements push-based event processing via LISTEN/NOTIFY
type OutboxListener struct {
	listener     *pq.Listener
	processor    *OutboxProcessor
	logger       domain.Logger
	dsn          string
	channelName  string
	stopChan     chan struct{}
	stoppedChan  chan struct{}
	fallbackTick *time.Ticker
}

// NewOutboxListener creates a PostgreSQL LISTEN-based outbox listener. It drives
// everything off the DSN (pq.Listener) + the processor, so it needs no DB handle.
func NewOutboxListener(
	processor *OutboxProcessor,
	logger domain.Logger,
	dsn string,
) *OutboxListener {
	return &OutboxListener{
		processor:   processor,
		logger:      logger,
		dsn:         dsn,
		channelName: "outbox_events", // Must match the trigger in 20251025000001_outbox_listen_notify.sql
		stopChan:    make(chan struct{}),
		stoppedChan: make(chan struct{}),
	}
}

// Start begins listening for PostgreSQL notifications
func (l *OutboxListener) Start(ctx context.Context) error {
	l.logger.Info("Starting PostgreSQL LISTEN for outbox events...")

	// Validate DSN
	if l.dsn == "" {
		return fmt.Errorf("DSN is required for PostgreSQL LISTEN/NOTIFY")
	}

	// Create PostgreSQL listener with automatic reconnection.
	//
	// pq event taxonomy (from github.com/lib/pq):
	//   0 Connected               — initial connection succeeded
	//   1 Disconnected            — connection lost; pq will auto-reconnect
	//   2 Reconnected             — reconnection succeeded
	//   3 ConnectionAttemptFailed — a reconnect attempt failed; pq will keep retrying
	//
	// Events 1 and 3 are recoverable — Postgres restarts, idle-timeout drops,
	// brief network blips all surface as one of these. pq retries with the
	// (10s min, 60s max) backoff configured below. Log them at WARN so the
	// noise doesn't blur the genuine errors.
	reportProblem := func(ev pq.ListenerEventType, err error) {
		msg := fmt.Sprintf("PostgreSQL listener event: %v", ev)
		if err != nil {
			msg = fmt.Sprintf("%s, error: %v", msg, err)
		}
		switch ev {
		case pq.ListenerEventConnected, pq.ListenerEventReconnected:
			l.logger.Info(msg)
		case pq.ListenerEventDisconnected, pq.ListenerEventConnectionAttemptFailed:
			// Recoverable: pq will retry per (10s, 60s) backoff. WARN keeps these
			// visible without crying wolf — escalate to alerts upstream if the
			// underlying outage persists past the retry window.
			l.logger.Warn(msg)
		default:
			if err != nil {
				l.logger.Error(msg)
			} else {
				l.logger.Debug(msg)
			}
		}
	}

	l.listener = pq.NewListener(
		l.dsn,
		10*time.Second,  // Min reconnect interval
		time.Minute,     // Max reconnect interval
		reportProblem,
	)

	// Subscribe to outbox_events channel
	if err := l.listener.Listen(l.channelName); err != nil {
		return fmt.Errorf("failed to LISTEN on channel %s: %w", l.channelName, err)
	}

	l.logger.Info(fmt.Sprintf("Successfully subscribed to PostgreSQL channel: %s", l.channelName))

	// Initialize fallback ticker (safety net for missed notifications)
	l.fallbackTick = time.NewTicker(l.processor.config.FallbackPollInterval)

	// Start listening loop in goroutine
	go l.listenLoop(ctx)

	return nil
}

// Stop gracefully stops the listener
func (l *OutboxListener) Stop(ctx context.Context) error {
	l.logger.Info("Stopping PostgreSQL listener...")

	close(l.stopChan)

	// Stop fallback ticker
	if l.fallbackTick != nil {
		l.fallbackTick.Stop()
	}

	// Unlisten from channel
	if l.listener != nil {
		if err := l.listener.Unlisten(l.channelName); err != nil {
			l.logger.Warn(fmt.Sprintf("Error unlistening from channel: %v", err))
		}
		if err := l.listener.Close(); err != nil {
			l.logger.Warn(fmt.Sprintf("Error closing listener: %v", err))
		}
	}

	// Wait for listener to stop with timeout
	select {
	case <-l.stoppedChan:
		l.logger.Info("PostgreSQL listener stopped successfully")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("timeout waiting for listener to stop: %w", ctx.Err())
	}
}

// listenLoop continuously processes PostgreSQL notifications
func (l *OutboxListener) listenLoop(ctx context.Context) {
	defer close(l.stoppedChan)

	l.logger.Debug("Listener loop started")

	for {
		select {
		case <-l.stopChan:
			l.logger.Info("Listener received stop signal")
			return

		case <-ctx.Done():
			l.logger.Info("Listener context cancelled")
			return

		case notification := <-l.listener.Notify:
			if notification != nil {
				l.handleNotification(ctx, notification)
			}

		case <-l.fallbackTick.C:
			// Fallback poll to catch any missed notifications
			// This ensures reliability even if NOTIFY mechanism has issues
			l.logger.Debug("Fallback poll triggered (safety net)")
			if err := l.processor.processBatch(ctx); err != nil {
				l.logger.Error(fmt.Sprintf("Fallback poll error: %v", err))
			}

		case <-time.After(90 * time.Second):
			// Periodic ping to check connection health
			go func() {
				if err := l.listener.Ping(); err != nil {
					l.logger.Warn(fmt.Sprintf("Listener ping failed: %v", err))
				}
			}()
		}
	}
}

// handleNotification processes a PostgreSQL notification
func (l *OutboxListener) handleNotification(ctx context.Context, notification *pq.Notification) {
	l.logger.Debug(fmt.Sprintf("Received notification from channel '%s': %s",
		notification.Channel, notification.Extra))

	// Parse notification payload (optional - just for logging/metrics)
	// Note: Payload structure must match the trigger in:
	// migrations/20251025000001_outbox_listen_notify.sql
	var payload struct {
		EventID       string `json:"event_id"`
		EventType     string `json:"event_type"`
		AggregateType string `json:"aggregate_type"`
		TenantID      string `json:"tenant_id"`
		CreatedAt     string `json:"created_at"`
	}

	if err := json.Unmarshal([]byte(notification.Extra), &payload); err != nil {
		l.logger.Warn(fmt.Sprintf("Failed to parse notification payload: %v (will still process batch)", err))
	} else {
		l.logger.Debug(fmt.Sprintf("Event notification: type=%s, aggregate=%s, tenant=%s",
			payload.EventType, payload.AggregateType, payload.TenantID))
	}

	// Immediately process the batch
	// This is the key advantage of LISTEN/NOTIFY - instant processing (< 100ms latency)
	if err := l.processor.processBatch(ctx); err != nil {
		l.logger.Error(fmt.Sprintf("Error processing batch after notification: %v", err))
	}
}


// GetMetrics returns listener-specific metrics
func (l *OutboxListener) GetMetrics(ctx context.Context) ListenerMetrics {
	return ListenerMetrics{
		ChannelName:    l.channelName,
		IsListening:    l.listener != nil,
		LastPingTime:   time.Now(), // Could be tracked more accurately
		FallbackTicker: l.fallbackTick != nil,
	}
}

// ListenerMetrics contains listener health metrics
type ListenerMetrics struct {
	ChannelName    string
	IsListening    bool
	LastPingTime   time.Time
	FallbackTicker bool
}
