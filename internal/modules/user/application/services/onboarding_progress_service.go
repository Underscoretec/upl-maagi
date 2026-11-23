package services

import (
	"context"
	"fmt"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// OnboardingProgressService handles onboarding progress business logic
type OnboardingProgressService struct {
	progressRepo userDomain.OnboardingProgressRepository
}

// NewOnboardingProgressService creates a new onboarding progress service
func NewOnboardingProgressService(progressRepo userDomain.OnboardingProgressRepository) *OnboardingProgressService {
	return &OnboardingProgressService{
		progressRepo: progressRepo,
	}
}

// InitializeOnboarding creates initial onboarding progress for a new user
func (s *OnboardingProgressService) InitializeOnboarding(
	ctx context.Context,
	userID, tenantID domain.ID,
	teamSize userDomain.TeamSize,
	hasMigrationData bool,
) (*userDomain.OnboardingProgress, error) {
	// Check if onboarding already exists
	existing, err := s.progressRepo.GetByUserID(ctx, userID, tenantID)
	if err == nil {
		return existing, nil // Already exists
	}

	// Create new onboarding progress
	progress, err := userDomain.NewOnboardingProgress(userID, tenantID, teamSize, hasMigrationData)
	if err != nil {
		return nil, fmt.Errorf("failed to create onboarding progress: %w", err)
	}

	if err := s.progressRepo.Create(ctx, progress); err != nil {
		return nil, fmt.Errorf("failed to save onboarding progress: %w", err)
	}

	return progress, nil
}

// GetOnboardingProgress retrieves onboarding progress for a user
func (s *OnboardingProgressService) GetOnboardingProgress(ctx context.Context, userID, tenantID domain.ID) (*userDomain.OnboardingProgress, error) {
	progress, err := s.progressRepo.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	return progress, nil
}

// UpdateCurrentStep updates the current onboarding step
func (s *OnboardingProgressService) UpdateCurrentStep(
	ctx context.Context,
	userID, tenantID domain.ID,
	step userDomain.OnboardingStep,
) error {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	if err := progress.UpdateCurrentStep(step); err != nil {
		return fmt.Errorf("failed to update current step: %w", err)
	}

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to save current step: %w", err)
	}

	return nil
}

// UpdateTeamSize updates the team size for a user's onboarding progress
func (s *OnboardingProgressService) UpdateTeamSize(
	ctx context.Context,
	userID, tenantID domain.ID,
	teamSize userDomain.TeamSize,
) error {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	if err := progress.UpdateTeamSize(teamSize); err != nil {
		return fmt.Errorf("failed to update team size: %w", err)
	}

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to save team size: %w", err)
	}

	return nil
}

// MarkMilestoneComplete marks a specific milestone as complete
func (s *OnboardingProgressService) MarkMilestoneComplete(
	ctx context.Context,
	userID, tenantID domain.ID,
	milestone string,
) error {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	if err := progress.MarkMilestoneComplete(milestone); err != nil {
		return fmt.Errorf("failed to mark milestone complete: %w", err)
	}

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to save milestone: %w", err)
	}

	return nil
}

// UpdateMilestones updates multiple milestones at once
func (s *OnboardingProgressService) UpdateMilestones(
	ctx context.Context,
	userID, tenantID domain.ID,
	milestones userDomain.OnboardingMilestones,
) error {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	progress.UpdateMilestones(milestones)

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to save milestones: %w", err)
	}

	return nil
}

// DismissOnboarding dismisses the onboarding UI
func (s *OnboardingProgressService) DismissOnboarding(
	ctx context.Context,
	userID, tenantID domain.ID,
) error {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	progress.Dismiss()

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to save dismissal: %w", err)
	}

	return nil
}

// CompleteOnboarding manually completes the onboarding process
func (s *OnboardingProgressService) CompleteOnboarding(
	ctx context.Context,
	userID, tenantID domain.ID,
) error {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get onboarding progress: %w", err)
	}

	progress.Complete()

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to save completion: %w", err)
	}

	return nil
}

// GetIncompleteByTenant retrieves all incomplete onboarding records for a tenant
func (s *OnboardingProgressService) GetIncompleteByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.OnboardingProgress, error) {
	progressRecords, err := s.progressRepo.GetIncompleteByTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get incomplete onboarding records: %w", err)
	}

	return progressRecords, nil
}

// GetCompletionStats retrieves completion statistics for a tenant
func (s *OnboardingProgressService) GetCompletionStats(ctx context.Context, tenantID domain.ID) (map[string]interface{}, error) {
	stats, err := s.progressRepo.GetCompletionStats(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get completion stats: %w", err)
	}

	return stats, nil
}

// GetOnboardingStatus retrieves enriched onboarding status for a user
// If no progress exists, it auto-initializes with sensible defaults
func (s *OnboardingProgressService) GetOnboardingStatus(ctx context.Context, userID, tenantID domain.ID) (map[string]interface{}, error) {
	progress, err := s.GetOnboardingProgress(ctx, userID, tenantID)
	if err != nil {
		// Auto-initialize with default values if progress doesn't exist
		var initErr error
		progress, initErr = s.InitializeOnboarding(ctx, userID, tenantID, userDomain.TeamSizeSolo, false)
		if initErr != nil {
			return nil, fmt.Errorf("failed to initialize onboarding progress (original error: %v): %w", err, initErr)
		}
	}

	status := map[string]interface{}{
		"user_id":               progress.UserID,
		"completed":             progress.IsCompleted(),
		"dismissed":             progress.IsDismissed(),
		"current_step":          progress.CurrentStep,
		"team_size":             progress.TeamSize,
		"has_migration_data":    progress.HasMigrationData,
		"milestones":            progress.Milestones,
		"completion_percentage": progress.GetCompletionPercentage(),
		"next_recommended_step": progress.GetNextRecommendedStep(),
		"created_at":            progress.CreatedAt,
		"updated_at":            progress.UpdatedAt,
		"completed_at":          progress.CompletedAt,
		"dismissed_at":          progress.DismissedAt,
	}

	return status, nil
}
