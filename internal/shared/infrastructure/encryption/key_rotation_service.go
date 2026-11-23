package encryption

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// KeyRotationConfig holds configuration for automatic key rotation
type KeyRotationConfig struct {
	// RotationInterval is how often to automatically rotate keys (default: 90 days)
	RotationInterval time.Duration `json:"rotation_interval"`

	// WarningThreshold is when to start warning about upcoming rotation (default: 7 days before)
	WarningThreshold time.Duration `json:"warning_threshold"`

	// ReEncryptionBatchSize is how many records to re-encrypt per batch
	ReEncryptionBatchSize int `json:"re_encryption_batch_size"`

	// ReEncryptionConcurrency is how many concurrent re-encryption workers to run
	ReEncryptionConcurrency int `json:"re_encryption_concurrency"`

	// MaxReEncryptionTime is the maximum time to spend re-encrypting per run
	MaxReEncryptionTime time.Duration `json:"max_re_encryption_time"`

	// EnableAutoRotation enables automatic key rotation
	EnableAutoRotation bool `json:"enable_auto_rotation"`

	// EnableAutoReEncryption enables automatic re-encryption after rotation
	EnableAutoReEncryption bool `json:"enable_auto_re_encryption"`
}

// DefaultKeyRotationConfig returns sensible defaults
func DefaultKeyRotationConfig() KeyRotationConfig {
	return KeyRotationConfig{
		RotationInterval:        90 * 24 * time.Hour, // 90 days
		WarningThreshold:        7 * 24 * time.Hour,  // 7 days
		ReEncryptionBatchSize:   100,
		ReEncryptionConcurrency: 4,
		MaxReEncryptionTime:     time.Hour,
		EnableAutoRotation:      false, // Disabled by default for safety
		EnableAutoReEncryption:  false,
	}
}

// KeyRotationStatus represents the current state of key rotation
type KeyRotationStatus struct {
	CurrentKeyVersion      int       `json:"current_key_version"`
	KeyCreatedAt           time.Time `json:"key_created_at"`
	NextRotationDue        time.Time `json:"next_rotation_due"`
	DaysUntilRotation      int       `json:"days_until_rotation"`
	RotationWarning        bool      `json:"rotation_warning"`
	LastRotationAt         time.Time `json:"last_rotation_at,omitempty"`
	RecordsNeedingUpdate   int64     `json:"records_needing_update"`
	ReEncryptionInProgress bool      `json:"re_encryption_in_progress"`
}

// ReEncryptionProgress tracks progress of re-encryption operations
type ReEncryptionProgress struct {
	TotalRecords     int64     `json:"total_records"`
	ProcessedRecords int64     `json:"processed_records"`
	FailedRecords    int64     `json:"failed_records"`
	StartedAt        time.Time `json:"started_at"`
	EstimatedEnd     time.Time `json:"estimated_end,omitempty"`
	CurrentPhase     string    `json:"current_phase"`
	IsComplete       bool      `json:"is_complete"`
}

// ReEncryptionTarget defines a target for re-encryption
type ReEncryptionTarget interface {
	// GetRecordsNeedingReEncryption returns IDs of records needing re-encryption
	GetRecordsNeedingReEncryption(ctx context.Context, keyVersion int, limit int) ([]string, error)

	// ReEncryptRecord re-encrypts a single record
	ReEncryptRecord(ctx context.Context, recordID string, newKeyVersion int) error

	// GetTotalRecordsCount returns total records using old key versions
	GetTotalRecordsCount(ctx context.Context, maxKeyVersion int) (int64, error)

	// GetTargetName returns a human-readable name for the target
	GetTargetName() string
}

// KeyRotationService manages automatic key rotation and re-encryption
type KeyRotationService struct {
	keyProvider     KeyProvider
	config          KeyRotationConfig
	logger          Logger
	targets         []ReEncryptionTarget
	mu              sync.RWMutex
	stopCh          chan struct{}
	running         bool
	lastRotation    time.Time
	reEncryptionMu  sync.Mutex
	reEncryptionProgress *ReEncryptionProgress
}

// NewKeyRotationService creates a new key rotation service
func NewKeyRotationService(
	keyProvider KeyProvider,
	config KeyRotationConfig,
	logger Logger,
) *KeyRotationService {
	return &KeyRotationService{
		keyProvider:  keyProvider,
		config:       config,
		logger:       logger,
		targets:      make([]ReEncryptionTarget, 0),
		stopCh:       make(chan struct{}),
	}
}

// RegisterTarget registers a re-encryption target
func (s *KeyRotationService) RegisterTarget(target ReEncryptionTarget) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.targets = append(s.targets, target)
}

// Start begins the automatic key rotation scheduler
func (s *KeyRotationService) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("key rotation service already running")
	}
	s.running = true
	s.stopCh = make(chan struct{})
	s.mu.Unlock()

	s.logger.Info("Key rotation service started",
		LogField{Key: "auto_rotation", Value: s.config.EnableAutoRotation},
		LogField{Key: "rotation_interval_days", Value: int(s.config.RotationInterval.Hours() / 24)})

	// Check rotation status periodically
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.stopCh:
			s.logger.Info("Key rotation service stopped")
			return nil
		case <-ticker.C:
			s.checkRotationStatus(ctx)
		}
	}
}

// Stop stops the key rotation service
func (s *KeyRotationService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		close(s.stopCh)
		s.running = false
	}
}

// GetStatus returns current key rotation status
func (s *KeyRotationService) GetStatus(ctx context.Context) (*KeyRotationStatus, error) {
	_, currentVersion, err := s.keyProvider.GetCurrentKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get current key: %w", err)
	}

	meta, err := s.keyProvider.GetKeyMetadata(currentVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get key metadata: %w", err)
	}

	nextRotation := meta.CreatedAt.Add(s.config.RotationInterval)
	daysUntil := int(time.Until(nextRotation).Hours() / 24)
	warning := time.Until(nextRotation) <= s.config.WarningThreshold

	// Count records needing re-encryption
	var totalNeedingUpdate int64
	for _, target := range s.targets {
		count, err := target.GetTotalRecordsCount(ctx, currentVersion-1)
		if err != nil {
			s.logger.Warn("Failed to get re-encryption count",
				LogField{Key: "target", Value: target.GetTargetName()},
				LogField{Key: "error", Value: err.Error()})
			continue
		}
		totalNeedingUpdate += count
	}

	s.reEncryptionMu.Lock()
	inProgress := s.reEncryptionProgress != nil && !s.reEncryptionProgress.IsComplete
	s.reEncryptionMu.Unlock()

	return &KeyRotationStatus{
		CurrentKeyVersion:      currentVersion,
		KeyCreatedAt:           meta.CreatedAt,
		NextRotationDue:        nextRotation,
		DaysUntilRotation:      daysUntil,
		RotationWarning:        warning,
		LastRotationAt:         s.lastRotation,
		RecordsNeedingUpdate:   totalNeedingUpdate,
		ReEncryptionInProgress: inProgress,
	}, nil
}

// RotateKey performs a manual key rotation
func (s *KeyRotationService) RotateKey(ctx context.Context) (int, error) {
	s.logger.Info("Starting key rotation")

	newVersion, err := s.keyProvider.RotateKey(ctx)
	if err != nil {
		s.logger.Error("Key rotation failed", LogField{Key: "error", Value: err.Error()})
		return 0, fmt.Errorf("key rotation failed: %w", err)
	}

	s.mu.Lock()
	s.lastRotation = time.Now()
	s.mu.Unlock()

	s.logger.Info("Key rotation completed",
		LogField{Key: "new_version", Value: newVersion},
		LogField{Key: "timestamp", Value: time.Now()})

	// Optionally trigger re-encryption
	if s.config.EnableAutoReEncryption {
		go func() {
			reEncryptCtx, cancel := context.WithTimeout(context.Background(), s.config.MaxReEncryptionTime)
			defer cancel()
			if err := s.StartReEncryption(reEncryptCtx, newVersion); err != nil {
				s.logger.Error("Auto re-encryption failed",
					LogField{Key: "error", Value: err.Error()},
					LogField{Key: "key_version", Value: newVersion})
			}
		}()
	}

	return newVersion, nil
}

// StartReEncryption begins the re-encryption process for old records
func (s *KeyRotationService) StartReEncryption(ctx context.Context, targetKeyVersion int) error {
	s.reEncryptionMu.Lock()
	if s.reEncryptionProgress != nil && !s.reEncryptionProgress.IsComplete {
		s.reEncryptionMu.Unlock()
		return fmt.Errorf("re-encryption already in progress")
	}

	// Initialize progress
	s.reEncryptionProgress = &ReEncryptionProgress{
		StartedAt:    time.Now(),
		CurrentPhase: "initializing",
	}
	s.reEncryptionMu.Unlock()

	s.logger.Info("Starting re-encryption process",
		LogField{Key: "target_version", Value: targetKeyVersion})

	var totalProcessed, totalFailed int64

	for _, target := range s.targets {
		select {
		case <-ctx.Done():
			s.setReEncryptionComplete(totalProcessed, totalFailed, "cancelled")
			return ctx.Err()
		default:
		}

		processed, failed := s.reEncryptTarget(ctx, target, targetKeyVersion)
		totalProcessed += processed
		totalFailed += failed
	}

	s.setReEncryptionComplete(totalProcessed, totalFailed, "completed")

	s.logger.Info("Re-encryption completed",
		LogField{Key: "processed", Value: totalProcessed},
		LogField{Key: "failed", Value: totalFailed})

	return nil
}

// GetReEncryptionProgress returns current re-encryption progress
func (s *KeyRotationService) GetReEncryptionProgress() *ReEncryptionProgress {
	s.reEncryptionMu.Lock()
	defer s.reEncryptionMu.Unlock()
	if s.reEncryptionProgress == nil {
		return nil
	}
	// Return a copy
	progress := *s.reEncryptionProgress
	return &progress
}

// reEncryptTarget re-encrypts records for a single target
func (s *KeyRotationService) reEncryptTarget(ctx context.Context, target ReEncryptionTarget, targetKeyVersion int) (int64, int64) {
	var processed, failed int64

	s.updateReEncryptionPhase(fmt.Sprintf("processing %s", target.GetTargetName()))

	for {
		select {
		case <-ctx.Done():
			return processed, failed
		default:
		}

		// Get batch of records
		recordIDs, err := target.GetRecordsNeedingReEncryption(ctx, targetKeyVersion-1, s.config.ReEncryptionBatchSize)
		if err != nil {
			s.logger.Error("Failed to get records for re-encryption",
				LogField{Key: "target", Value: target.GetTargetName()},
				LogField{Key: "error", Value: err.Error()})
			break
		}

		if len(recordIDs) == 0 {
			break // No more records
		}

		// Process batch with concurrency control
		sem := make(chan struct{}, s.config.ReEncryptionConcurrency)
		var wg sync.WaitGroup
		var batchFailed int64
		var mu sync.Mutex

		for _, recordID := range recordIDs {
			wg.Add(1)
			sem <- struct{}{}
			go func(id string) {
				defer wg.Done()
				defer func() { <-sem }()

				if err := target.ReEncryptRecord(ctx, id, targetKeyVersion); err != nil {
					s.logger.Warn("Failed to re-encrypt record",
						LogField{Key: "target", Value: target.GetTargetName()},
						LogField{Key: "record_id", Value: id},
						LogField{Key: "error", Value: err.Error()})
					mu.Lock()
					batchFailed++
					mu.Unlock()
				}
			}(recordID)
		}
		wg.Wait()

		processed += int64(len(recordIDs))
		failed += batchFailed

		s.updateReEncryptionProgress(processed, failed)
	}

	return processed, failed
}

// checkRotationStatus checks if rotation is needed and performs it if auto-rotation is enabled
func (s *KeyRotationService) checkRotationStatus(ctx context.Context) {
	status, err := s.GetStatus(ctx)
	if err != nil {
		s.logger.Error("Failed to get rotation status", LogField{Key: "error", Value: err.Error()})
		return
	}

	// Log warning if approaching rotation
	if status.RotationWarning {
		s.logger.Warn("Encryption key rotation approaching",
			LogField{Key: "days_until_rotation", Value: status.DaysUntilRotation},
			LogField{Key: "current_version", Value: status.CurrentKeyVersion})
	}

	// Auto-rotate if enabled and due
	if s.config.EnableAutoRotation && status.DaysUntilRotation <= 0 {
		s.logger.Info("Auto-rotating encryption key")
		if _, err := s.RotateKey(ctx); err != nil {
			s.logger.Error("Auto key rotation failed", LogField{Key: "error", Value: err.Error()})
		}
	}
}

// updateReEncryptionPhase updates the current phase of re-encryption
func (s *KeyRotationService) updateReEncryptionPhase(phase string) {
	s.reEncryptionMu.Lock()
	defer s.reEncryptionMu.Unlock()
	if s.reEncryptionProgress != nil {
		s.reEncryptionProgress.CurrentPhase = phase
	}
}

// updateReEncryptionProgress updates the progress counters
func (s *KeyRotationService) updateReEncryptionProgress(processed, failed int64) {
	s.reEncryptionMu.Lock()
	defer s.reEncryptionMu.Unlock()
	if s.reEncryptionProgress != nil {
		s.reEncryptionProgress.ProcessedRecords = processed
		s.reEncryptionProgress.FailedRecords = failed
	}
}

// setReEncryptionComplete marks re-encryption as complete
func (s *KeyRotationService) setReEncryptionComplete(processed, failed int64, phase string) {
	s.reEncryptionMu.Lock()
	defer s.reEncryptionMu.Unlock()
	if s.reEncryptionProgress != nil {
		s.reEncryptionProgress.ProcessedRecords = processed
		s.reEncryptionProgress.FailedRecords = failed
		s.reEncryptionProgress.CurrentPhase = phase
		s.reEncryptionProgress.IsComplete = true
	}
}

// ScheduleRotation schedules a rotation for a specific time
func (s *KeyRotationService) ScheduleRotation(ctx context.Context, at time.Time) error {
	duration := time.Until(at)
	if duration < 0 {
		return fmt.Errorf("cannot schedule rotation in the past")
	}

	s.logger.Info("Key rotation scheduled",
		LogField{Key: "scheduled_at", Value: at},
		LogField{Key: "in_duration", Value: duration.String()})

	go func() {
		timer := time.NewTimer(duration)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if _, err := s.RotateKey(context.Background()); err != nil {
				s.logger.Error("Scheduled key rotation failed", LogField{Key: "error", Value: err.Error()})
			}
		}
	}()

	return nil
}

// GetKeyRotationHistory returns the history of key rotations
func (s *KeyRotationService) GetKeyRotationHistory(ctx context.Context) ([]KeyMetadata, error) {
	return s.keyProvider.ListKeyVersions(ctx)
}

// ValidateKeyIntegrity performs integrity checks on the key provider
func (s *KeyRotationService) ValidateKeyIntegrity(ctx context.Context) error {
	// Check we have an active key
	key, version, err := s.keyProvider.GetCurrentKey()
	if err != nil {
		return fmt.Errorf("no active key available: %w", err)
	}

	if len(key) != 32 {
		return fmt.Errorf("invalid key length: expected 32 bytes, got %d", len(key))
	}

	// Verify key metadata exists
	meta, err := s.keyProvider.GetKeyMetadata(version)
	if err != nil {
		return fmt.Errorf("key metadata not found: %w", err)
	}

	if meta.Status != KeyStatusActive {
		return fmt.Errorf("current key is not active: status=%s", meta.Status)
	}

	s.logger.Info("Key integrity validated",
		LogField{Key: "version", Value: version},
		LogField{Key: "algorithm", Value: meta.Algorithm})

	return nil
}
