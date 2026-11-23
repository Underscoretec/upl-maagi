package migration

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// MigrationState tracks the overall migration progress
type MigrationState struct {
	mu sync.RWMutex

	StartedAt      time.Time            `json:"started_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
	CompletedAt    *time.Time           `json:"completed_at,omitempty"`
	TotalFiles     int                  `json:"total_files"`
	ProcessedFiles int                  `json:"processed_files"`
	SuccessFiles   int                  `json:"success_files"`
	FailedFiles    int                  `json:"failed_files"`
	SkippedFiles   int                  `json:"skipped_files"`
	TotalBytes     int64                `json:"total_bytes"`
	ProcessedBytes int64                `json:"processed_bytes"`
	Files          map[string]*FileInfo `json:"files"` // Key: source path
	Config         Config               `json:"config"`
}

// NewMigrationState creates a new migration state
func NewMigrationState(files []*FileInfo, config Config) *MigrationState {
	state := &MigrationState{
		StartedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		TotalFiles: len(files),
		Files:      make(map[string]*FileInfo),
		Config:     config,
	}

	for _, f := range files {
		state.Files[f.SourcePath] = f
		state.TotalBytes += f.Size
	}

	return state
}

// LoadState loads migration state from file
func LoadState(filePath string) (*MigrationState, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var state MigrationState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	return &state, nil
}

// Save saves the migration state to file
func (s *MigrationState) Save(filePath string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	s.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

// UpdateFileStatus updates the status of a file
func (s *MigrationState) UpdateFileStatus(sourcePath, status string, errorMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if file, exists := s.Files[sourcePath]; exists {
		file.MigrationStatus = status
		file.ErrorMessage = errorMsg
		file.AttemptCount++

		if status == StatusCompleted {
			file.MigratedAt = time.Now()
			s.SuccessFiles++
			s.ProcessedBytes += file.Size
		} else if status == StatusFailed {
			s.FailedFiles++
		} else if status == StatusSkipped {
			s.SkippedFiles++
		}

		s.ProcessedFiles++
		s.UpdatedAt = time.Now()
	}
}

// MarkCompleted marks the migration as completed
func (s *MigrationState) MarkCompleted() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.CompletedAt = &now
	s.UpdatedAt = now
}

// GetPendingFiles returns all files that haven't been processed yet
func (s *MigrationState) GetPendingFiles() []*FileInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var pending []*FileInfo
	for _, file := range s.Files {
		if file.MigrationStatus == StatusPending || file.MigrationStatus == StatusFailed {
			// Reset failed files to pending for retry
			if file.MigrationStatus == StatusFailed && file.AttemptCount < 3 {
				file.MigrationStatus = StatusPending
				pending = append(pending, file)
			} else if file.MigrationStatus == StatusPending {
				pending = append(pending, file)
			}
		}
	}

	return pending
}

// GetProgress returns current progress percentage
func (s *MigrationState) GetProgress() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.TotalFiles == 0 {
		return 0
	}

	return float64(s.ProcessedFiles) / float64(s.TotalFiles) * 100
}

// GetBytesProgress returns bytes progress percentage
func (s *MigrationState) GetBytesProgress() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.TotalBytes == 0 {
		return 0
	}

	return float64(s.ProcessedBytes) / float64(s.TotalBytes) * 100
}

// GetDuration returns the duration of the migration
func (s *MigrationState) GetDuration() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.CompletedAt != nil {
		return s.CompletedAt.Sub(s.StartedAt)
	}

	return time.Since(s.StartedAt)
}

// GetEstimatedTimeRemaining estimates time remaining based on current progress
func (s *MigrationState) GetEstimatedTimeRemaining() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.ProcessedFiles == 0 {
		return 0
	}

	elapsed := time.Since(s.StartedAt)
	avgTimePerFile := elapsed / time.Duration(s.ProcessedFiles)
	remainingFiles := s.TotalFiles - s.ProcessedFiles

	return avgTimePerFile * time.Duration(remainingFiles)
}

// Summary returns a human-readable summary of the migration state
func (s *MigrationState) Summary() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status := "In Progress"
	if s.CompletedAt != nil {
		status = "Completed"
	}

	summary := fmt.Sprintf(`Migration Status: %s
  Progress: %.1f%% (%d/%d files)
  Bytes Progress: %.1f%% (%.2f MB / %.2f MB)
  Success: %d files
  Failed: %d files
  Skipped: %d files
  Duration: %s
`,
		status,
		s.GetProgress(), s.ProcessedFiles, s.TotalFiles,
		s.GetBytesProgress(),
		float64(s.ProcessedBytes)/1024/1024,
		float64(s.TotalBytes)/1024/1024,
		s.SuccessFiles,
		s.FailedFiles,
		s.SkippedFiles,
		s.GetDuration().Round(time.Second),
	)

	if s.CompletedAt == nil && s.ProcessedFiles > 0 {
		eta := s.GetEstimatedTimeRemaining()
		summary += fmt.Sprintf("  Estimated Time Remaining: %s\n", eta.Round(time.Second))
	}

	return summary
}

// IsCompleted returns true if migration is completed
func (s *MigrationState) IsCompleted() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.CompletedAt != nil
}

// HasErrors returns true if any files failed
func (s *MigrationState) HasErrors() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.FailedFiles > 0
}

// GetFailedFiles returns all files that failed migration
func (s *MigrationState) GetFailedFiles() []*FileInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var failed []*FileInfo
	for _, file := range s.Files {
		if file.MigrationStatus == StatusFailed {
			failed = append(failed, file)
		}
	}

	return failed
}
