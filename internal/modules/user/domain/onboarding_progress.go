package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// OnboardingProgress tracks user onboarding state and milestones for personalized dashboard
type OnboardingProgress struct {
	domain.AggregateRoot
	UserID           domain.ID            `json:"user_id"`
	Completed        bool                 `json:"completed"`
	CurrentStep      OnboardingStep       `json:"current_step"`
	TeamSize         TeamSize             `json:"team_size"`
	HasMigrationData bool                 `json:"has_migration_data"`
	Milestones       OnboardingMilestones `json:"milestones"`
	DismissedAt      *time.Time           `json:"dismissed_at,omitempty"`
	CompletedAt      *time.Time           `json:"completed_at,omitempty"`
}

// OnboardingStep represents the current step in the onboarding process
type OnboardingStep string

const (
	OnboardingStepTeamBuilding OnboardingStep = "team_building"
	OnboardingStepDataImport   OnboardingStep = "data_import"
	OnboardingStepManualEntry  OnboardingStep = "manual_entry"
	OnboardingStepComplete     OnboardingStep = "complete"
)

// TeamSize represents the team size selected during setup
type TeamSize string

const (
	TeamSizeSolo  TeamSize = "solo"
	TeamSizeSmall TeamSize = "2-10"
	TeamSizeLarge TeamSize = "10+"
)

// OnboardingMilestones tracks completion of key onboarding milestones
type OnboardingMilestones struct {
	TeamInvited        bool `json:"team_invited"`
	FirstOwnerAdded    bool `json:"first_owner_added"`
	FirstPropertyAdded bool `json:"first_property_added"`
	FirstLeaseCreated  bool `json:"first_lease_created"`
	DataImported       bool `json:"data_imported"`
}

// Value implements driver.Valuer interface for GORM to serialize to JSONB
func (m OnboardingMilestones) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// Scan implements sql.Scanner interface for GORM to deserialize from JSONB
func (m *OnboardingMilestones) Scan(value interface{}) error {
	if value == nil {
		*m = OnboardingMilestones{}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, m)
	case string:
		return json.Unmarshal([]byte(v), m)
	default:
		return fmt.Errorf("cannot scan %T into OnboardingMilestones", value)
	}
}

// NewOnboardingProgress creates a new onboarding progress record
func NewOnboardingProgress(userID, tenantID domain.ID, teamSize TeamSize, hasMigrationData bool) (*OnboardingProgress, error) {
	if !isValidTeamSize(teamSize) {
		return nil, domain.NewValidationError("team_size", "invalid team size")
	}

	// Determine initial step based on team size and migration data
	initialStep := OnboardingStepTeamBuilding
	if hasMigrationData {
		initialStep = OnboardingStepDataImport
	} else if teamSize == TeamSizeSolo {
		initialStep = OnboardingStepManualEntry
	}

	progress := &OnboardingProgress{
		AggregateRoot:    domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		UserID:           userID,
		Completed:        false,
		CurrentStep:      initialStep,
		TeamSize:         teamSize,
		HasMigrationData: hasMigrationData,
		Milestones: OnboardingMilestones{
			TeamInvited:        false,
			FirstOwnerAdded:    false,
			FirstPropertyAdded: false,
			FirstLeaseCreated:  false,
			DataImported:       false,
		},
	}

	return progress, nil
}

// UpdateCurrentStep updates the current onboarding step
func (o *OnboardingProgress) UpdateCurrentStep(step OnboardingStep) error {
	if !isValidOnboardingStep(step) {
		return domain.NewValidationError("current_step", "invalid onboarding step")
	}

	o.CurrentStep = step
	o.IncrementVersion()

	return nil
}

// UpdateTeamSize updates the team size and adjusts current step if needed
func (o *OnboardingProgress) UpdateTeamSize(teamSize TeamSize) error {
	if !isValidTeamSize(teamSize) {
		return domain.NewValidationError("team_size", "invalid team size")
	}

	// Update team size
	o.TeamSize = teamSize

	// Adjust current step based on new team size
	if teamSize == TeamSizeSolo && o.CurrentStep == OnboardingStepTeamBuilding {
		o.CurrentStep = OnboardingStepManualEntry
	} else if teamSize != TeamSizeSolo && o.CurrentStep == OnboardingStepManualEntry && !o.Milestones.TeamInvited {
		o.CurrentStep = OnboardingStepTeamBuilding
	}

	o.IncrementVersion()

	// Recalculate completion based on new team size
	o.checkCompletion()

	return nil
}

// UpdateMilestones updates specific milestone flags
func (o *OnboardingProgress) UpdateMilestones(milestones OnboardingMilestones) {
	// Update only non-zero values to prevent accidental resets
	if milestones.TeamInvited {
		o.Milestones.TeamInvited = true
	}
	if milestones.FirstOwnerAdded {
		o.Milestones.FirstOwnerAdded = true
	}
	if milestones.FirstPropertyAdded {
		o.Milestones.FirstPropertyAdded = true
	}
	if milestones.FirstLeaseCreated {
		o.Milestones.FirstLeaseCreated = true
	}
	if milestones.DataImported {
		o.Milestones.DataImported = true
	}

	o.IncrementVersion()

	// Check if all relevant milestones are completed
	o.checkCompletion()
}

// MarkMilestoneComplete marks a specific milestone as complete
func (o *OnboardingProgress) MarkMilestoneComplete(milestone string) error {
	switch milestone {
	case "team_invited":
		o.Milestones.TeamInvited = true
	case "first_owner_added":
		o.Milestones.FirstOwnerAdded = true
	case "first_property_added":
		o.Milestones.FirstPropertyAdded = true
	case "first_lease_created":
		o.Milestones.FirstLeaseCreated = true
	case "data_imported":
		o.Milestones.DataImported = true
	default:
		return domain.NewValidationError("milestone", "invalid milestone name")
	}

	o.IncrementVersion()
	o.checkCompletion()

	return nil
}

// Dismiss dismisses the onboarding UI (user can still complete milestones)
func (o *OnboardingProgress) Dismiss() {
	now := time.Now().UTC()
	o.DismissedAt = &now
	o.IncrementVersion()
}

// Complete marks the onboarding as fully completed
func (o *OnboardingProgress) Complete() {
	if o.Completed {
		return // Already completed
	}

	now := time.Now().UTC()
	o.Completed = true
	o.CurrentStep = OnboardingStepComplete
	o.CompletedAt = &now
	o.IncrementVersion()
}

// checkCompletion checks if all relevant milestones are completed and auto-completes if so
func (o *OnboardingProgress) checkCompletion() {
	if o.Completed {
		return
	}

	// Determine required milestones based on team size
	requiredMilestones := o.getRequiredMilestones()

	// Check if all required milestones are completed
	allCompleted := true
	for _, required := range requiredMilestones {
		switch required {
		case "team_invited":
			if !o.Milestones.TeamInvited {
				allCompleted = false
			}
		case "first_owner_added":
			if !o.Milestones.FirstOwnerAdded {
				allCompleted = false
			}
		case "first_property_added":
			if !o.Milestones.FirstPropertyAdded {
				allCompleted = false
			}
		case "first_lease_created":
			if !o.Milestones.FirstLeaseCreated {
				allCompleted = false
			}
		case "data_imported":
			if !o.Milestones.DataImported {
				allCompleted = false
			}
		}
	}

	if allCompleted {
		o.Complete()
	}
}

// getRequiredMilestones returns the list of required milestones based on team size and migration data
func (o *OnboardingProgress) getRequiredMilestones() []string {
	milestones := []string{}

	// Data import is required if user has migration data
	if o.HasMigrationData {
		milestones = append(milestones, "data_imported")
		return milestones // Data import is the primary path
	}

	// For teams, invite is required
	if o.TeamSize != TeamSizeSolo {
		milestones = append(milestones, "team_invited")
	}

	// Manual entry path requires these milestones
	milestones = append(milestones,
		"first_owner_added",
		"first_property_added",
		"first_lease_created",
	)

	return milestones
}

// IsCompleted returns true if onboarding is completed
func (o *OnboardingProgress) IsCompleted() bool {
	return o.Completed
}

// IsDismissed returns true if onboarding UI was dismissed
func (o *OnboardingProgress) IsDismissed() bool {
	return o.DismissedAt != nil
}

// GetCompletionPercentage calculates the completion percentage based on milestones
func (o *OnboardingProgress) GetCompletionPercentage() int {
	requiredMilestones := o.getRequiredMilestones()
	if len(requiredMilestones) == 0 {
		return 100
	}

	completed := 0
	for _, milestone := range requiredMilestones {
		switch milestone {
		case "team_invited":
			if o.Milestones.TeamInvited {
				completed++
			}
		case "first_owner_added":
			if o.Milestones.FirstOwnerAdded {
				completed++
			}
		case "first_property_added":
			if o.Milestones.FirstPropertyAdded {
				completed++
			}
		case "first_lease_created":
			if o.Milestones.FirstLeaseCreated {
				completed++
			}
		case "data_imported":
			if o.Milestones.DataImported {
				completed++
			}
		}
	}

	return (completed * 100) / len(requiredMilestones)
}

// GetNextRecommendedStep returns the next recommended step based on current progress
func (o *OnboardingProgress) GetNextRecommendedStep() OnboardingStep {
	if o.Completed {
		return OnboardingStepComplete
	}

	// Data import path
	if o.HasMigrationData && !o.Milestones.DataImported {
		return OnboardingStepDataImport
	}

	// Team building path
	if o.TeamSize != TeamSizeSolo && !o.Milestones.TeamInvited {
		return OnboardingStepTeamBuilding
	}

	// Manual entry path
	return OnboardingStepManualEntry
}

// TableName returns the table name for GORM
func (OnboardingProgress) TableName() string {
	return "identity.onboarding_progress"
}

// Validation helpers

func isValidTeamSize(size TeamSize) bool {
	switch size {
	case TeamSizeSolo, TeamSizeSmall, TeamSizeLarge:
		return true
	default:
		return false
	}
}

func isValidOnboardingStep(step OnboardingStep) bool {
	switch step {
	case OnboardingStepTeamBuilding, OnboardingStepDataImport, OnboardingStepManualEntry, OnboardingStepComplete:
		return true
	default:
		return false
	}
}
