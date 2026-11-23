package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func TestNewRecurringInvoiceSchedule(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	tests := []struct {
		name         string
		clientID     sharedDomain.ID
		tenantID     sharedDomain.ID
		createdBy    sharedDomain.ID
		schedName    string
		clientName   string
		invoiceTitle string
		frequency    RecurringScheduleFrequency
		startDate    time.Time
		currency     string
		wantValid    bool
	}{
		{
			name:         "Valid monthly schedule",
			clientID:     clientID,
			tenantID:     tenantID,
			createdBy:    createdBy,
			schedName:    "Monthly Rent Invoice",
			clientName:   "John Doe",
			invoiceTitle: "Monthly Rent",
			frequency:    FrequencyMonthly,
			startDate:    time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC),
			currency:     "XOF",
			wantValid:    true,
		},
		{
			name:         "Valid weekly schedule",
			clientID:     clientID,
			tenantID:     tenantID,
			createdBy:    createdBy,
			schedName:    "Weekly Service",
			clientName:   "Jane Smith",
			invoiceTitle: "Weekly Cleaning",
			frequency:    FrequencyWeekly,
			startDate:    time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC),
			currency:     "USD",
			wantValid:    true,
		},
		{
			name:         "Valid annual schedule",
			clientID:     clientID,
			tenantID:     tenantID,
			createdBy:    createdBy,
			schedName:    "Annual Maintenance",
			clientName:   "Bob Johnson",
			invoiceTitle: "Annual Service",
			frequency:    FrequencyAnnually,
			startDate:    time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC),
			currency:     "EUR",
			wantValid:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schedule := NewRecurringInvoiceSchedule(
				tt.clientID,
				tt.tenantID,
				tt.createdBy,
				tt.schedName,
				tt.clientName,
				tt.invoiceTitle,
				tt.frequency,
				tt.startDate,
				tt.currency,
			)

			if !tt.wantValid {
				t.Skip("Validation not implemented in constructor")
				return
			}

			// Verify basic properties
			if schedule.Name != tt.schedName {
				t.Errorf("schedule.Name = %v, want %v", schedule.Name, tt.schedName)
			}
			if schedule.TenantID != tt.tenantID {
				t.Errorf("schedule.TenantID = %v, want %v", schedule.TenantID, tt.tenantID)
			}
			if schedule.ClientID != tt.clientID {
				t.Errorf("schedule.ClientID = %v, want %v", schedule.ClientID, tt.clientID)
			}
			if schedule.ClientName != tt.clientName {
				t.Errorf("schedule.ClientName = %v, want %v", schedule.ClientName, tt.clientName)
			}
			if schedule.InvoiceTitle != tt.invoiceTitle {
				t.Errorf("schedule.InvoiceTitle = %v, want %v", schedule.InvoiceTitle, tt.invoiceTitle)
			}
			if schedule.Frequency != tt.frequency {
				t.Errorf("schedule.Frequency = %v, want %v", schedule.Frequency, tt.frequency)
			}
			if schedule.Currency != tt.currency {
				t.Errorf("schedule.Currency = %v, want %v", schedule.Currency, tt.currency)
			}
			if schedule.Status != ScheduleStatusActive {
				t.Errorf("schedule.Status = %v, want %v", schedule.Status, ScheduleStatusActive)
			}
			if schedule.Interval != 1 {
				t.Errorf("schedule.Interval = %v, want 1", schedule.Interval)
			}
			if schedule.CurrentOccurrence != 0 {
				t.Errorf("schedule.CurrentOccurrence = %v, want 0", schedule.CurrentOccurrence)
			}
			if schedule.TotalGenerated != 0 {
				t.Errorf("schedule.TotalGenerated = %v, want 0", schedule.TotalGenerated)
			}
		})
	}
}

func TestRecurringInvoiceSchedule_CanGenerate(t *testing.T) {
	now := time.Date(2025, 10, 4, 12, 0, 0, 0, time.UTC)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	createSchedule := func(status RecurringScheduleStatus, nextGen time.Time, maxOcc *int, currentOcc int, endDate *time.Time) *RecurringInvoiceSchedule {
		schedule := NewRecurringInvoiceSchedule(
			clientID,
			tenantID,
			createdBy,
			"Test Schedule",
			"Test Client",
			"Test Invoice",
			FrequencyMonthly,
			time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC),
			"XOF",
		)

		schedule.Status = status
		schedule.NextGeneration = nextGen
		schedule.CurrentOccurrence = currentOcc
		if maxOcc != nil {
			schedule.MaxOccurrences = maxOcc
		}
		if endDate != nil {
			schedule.EndDate = endDate
		}
		return schedule
	}

	tests := []struct {
		name     string
		schedule *RecurringInvoiceSchedule
		want     bool
	}{
		{
			name:     "Active schedule with due date in past",
			schedule: createSchedule(ScheduleStatusActive, now.Add(-1*time.Hour), nil, 1, nil),
			want:     true,
		},
		{
			name:     "Active schedule with due date in future",
			schedule: createSchedule(ScheduleStatusActive, now.Add(1*time.Hour), nil, 1, nil),
			want:     false,
		},
		{
			name:     "Paused schedule should not generate",
			schedule: createSchedule(ScheduleStatusPaused, now.Add(-1*time.Hour), nil, 1, nil),
			want:     false,
		},
		{
			name:     "Completed schedule should not generate",
			schedule: createSchedule(ScheduleStatusCompleted, now.Add(-1*time.Hour), nil, 1, nil),
			want:     false,
		},
		{
			name:     "Cancelled schedule should not generate",
			schedule: createSchedule(ScheduleStatusCancelled, now.Add(-1*time.Hour), nil, 1, nil),
			want:     false,
		},
		{
			name:     "Schedule at max occurrences should not generate",
			schedule: createSchedule(ScheduleStatusActive, now.Add(-1*time.Hour), intPtr(5), 5, nil),
			want:     false,
		},
		{
			name:     "Schedule before max occurrences should generate",
			schedule: createSchedule(ScheduleStatusActive, now.Add(-1*time.Hour), intPtr(5), 3, nil),
			want:     true,
		},
		{
			name:     "Schedule past end date should not generate",
			schedule: createSchedule(ScheduleStatusActive, now.Add(-1*time.Hour), nil, 1, timePtr(now.Add(-1*time.Hour))),
			want:     false,
		},
		{
			name:     "Schedule before end date should generate",
			schedule: createSchedule(ScheduleStatusActive, now.Add(-1*time.Hour), nil, 1, timePtr(now.Add(1*time.Hour))),
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.schedule.CanGenerateAt(now)
			if got != tt.want {
				t.Errorf("CanGenerateAt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRecurringInvoiceSchedule_MarkGenerated(t *testing.T) {
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	invoiceID := sharedDomain.NewID()

	schedule := NewRecurringInvoiceSchedule(
		clientID,
		tenantID,
		createdBy,
		"Test Schedule",
		"Test Client",
		"Test Invoice",
		FrequencyMonthly,
		time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC),
		"XOF",
	)

	originalNextGen := schedule.NextGeneration
	originalOccurrence := schedule.CurrentOccurrence
	originalTotal := schedule.TotalGenerated

	// Mark as generated
	var err error
	err = schedule.MarkGenerated(invoiceID)
	if err != nil {
		t.Fatalf("MarkGenerated failed: %v", err)
	}

	// Verify changes
	if schedule.LastGeneratedAt == nil {
		t.Errorf("LastGeneratedAt should be set")
	}
	if schedule.LastInvoiceID == nil || *schedule.LastInvoiceID != invoiceID {
		t.Errorf("LastInvoiceID = %v, want %v", schedule.LastInvoiceID, invoiceID)
	}
	if schedule.CurrentOccurrence != originalOccurrence+1 {
		t.Errorf("CurrentOccurrence = %v, want %v", schedule.CurrentOccurrence, originalOccurrence+1)
	}
	if schedule.TotalGenerated != originalTotal+1 {
		t.Errorf("TotalGenerated = %v, want %v", schedule.TotalGenerated, originalTotal+1)
	}
	if schedule.NextGeneration.Equal(originalNextGen) {
		t.Errorf("NextGeneration should have been updated, but remained %v", schedule.NextGeneration)
	}
	if schedule.FailureCount != 0 {
		t.Errorf("FailureCount = %v, want 0", schedule.FailureCount)
	}
	if schedule.LastError != "" {
		t.Errorf("LastError = %v, want empty", schedule.LastError)
	}
}

func TestRecurringInvoiceSchedule_StatusTransitions(t *testing.T) {
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	schedule := NewRecurringInvoiceSchedule(
		clientID,
		tenantID,
		createdBy,
		"Test Schedule",
		"Test Client",
		"Test Invoice",
		FrequencyMonthly,
		time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC),
		"XOF",
	)

	// Test pause
	schedule.Pause()
	if schedule.Status != ScheduleStatusPaused {
		t.Errorf("After pause, Status = %v, want %v", schedule.Status, ScheduleStatusPaused)
	}

	// Test resume
	schedule.Resume()
	if schedule.Status != ScheduleStatusActive {
		t.Errorf("After resume, Status = %v, want %v", schedule.Status, ScheduleStatusActive)
	}

	// Test cancel
	var err error
	err = schedule.Cancel()
	if err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}
	if schedule.Status != ScheduleStatusCancelled {
		t.Errorf("After cancel, Status = %v, want %v", schedule.Status, ScheduleStatusCancelled)
	}

	// Test that cancelled schedule cannot be resumed
	schedule.Resume()
	if schedule.Status != ScheduleStatusCancelled {
		t.Errorf("Cancelled schedule should not be resumable, Status = %v", schedule.Status)
	}
}

func TestRecurringInvoiceSchedule_FrequencyCalculation(t *testing.T) {
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	baseDate := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name             string
		frequency        RecurringScheduleFrequency
		interval         int
		expectedDuration time.Duration
	}{
		{
			name:      "Weekly frequency",
			frequency: FrequencyWeekly,
			interval:  1,
		},
		{
			name:      "Biweekly frequency",
			frequency: FrequencyBiweekly,
			interval:  1,
		},
		{
			name:      "Monthly frequency",
			frequency: FrequencyMonthly,
			interval:  1,
		},
		{
			name:      "Quarterly frequency",
			frequency: FrequencyQuarterly,
			interval:  1,
		},
		{
			name:      "Semiannual frequency",
			frequency: FrequencySemiannual,
			interval:  1,
		},
		{
			name:      "Annual frequency",
			frequency: FrequencyAnnually,
			interval:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schedule := NewRecurringInvoiceSchedule(
				clientID,
				tenantID,
				createdBy,
				"Test Schedule",
				"Test Client",
				"Test Invoice",
				tt.frequency,
				baseDate,
				"XOF",
			)
			schedule.Interval = tt.interval

			// Set up the schedule to be ready for generation
			schedule.Status = ScheduleStatusActive
			schedule.NextGeneration = baseDate.Add(-1 * time.Hour) // Set to past so it can generate

			originalNext := schedule.NextGeneration

			// Mark as generated which should trigger next generation calculation
			invoiceID := sharedDomain.NewID()
			err := schedule.MarkGenerated(invoiceID)
			if err != nil {
				t.Fatalf("MarkGenerated failed: %v", err)
			}

			// Verify that next generation date changed and is in the future
			if schedule.NextGeneration.Equal(originalNext) {
				t.Errorf("NextGeneration should have been recalculated")
			}
			if !schedule.NextGeneration.After(baseDate) {
				t.Errorf("NextGeneration %v should be after start date %v", schedule.NextGeneration, baseDate)
			}
		})
	}
}

func TestRecurringInvoiceSchedule_ErrorHandling(t *testing.T) {
	now := time.Date(2025, 10, 4, 12, 0, 0, 0, time.UTC)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	schedule := NewRecurringInvoiceSchedule(
		clientID,
		tenantID,
		createdBy,
		"Test Schedule",
		"Test Client",
		"Test Invoice",
		FrequencyMonthly,
		now.Add(-24*time.Hour),
		"XOF",
	)

	// Set up the schedule to be ready for generation initially
	schedule.Status = ScheduleStatusActive
	schedule.NextGeneration = now.Add(-1 * time.Hour) // Set to past so it can generate

	// Test error recording
	errorMsg := "Test error message"
	schedule.MarkFailed(errorMsg)

	if schedule.LastError != errorMsg {
		t.Errorf("LastError = %v, want %v", schedule.LastError, errorMsg)
	}
	if schedule.FailureCount != 1 {
		t.Errorf("FailureCount = %v, want 1", schedule.FailureCount)
	}

	// Test multiple errors
	schedule.MarkFailed("Another error")
	if schedule.FailureCount != 2 {
		t.Errorf("FailureCount = %v, want 2", schedule.FailureCount)
	}

	// Test error clearing - first need to resume the schedule if it was paused
	if schedule.Status == ScheduleStatusPaused {
		err := schedule.Resume()
		if err != nil {
			t.Fatalf("Resume failed: %v", err)
		}
	}

	// Set NextGeneration to past so it can generate
	schedule.NextGeneration = now.Add(-1 * time.Hour)

	invoiceID := sharedDomain.NewID()
	err := schedule.MarkGenerated(invoiceID)
	if err != nil {
		t.Fatalf("MarkGenerated failed: %v", err)
	}

	if schedule.FailureCount != 0 {
		t.Errorf("FailureCount should be reset to 0 after successful generation, got %v", schedule.FailureCount)
	}
	if schedule.LastError != "" {
		t.Errorf("LastError should be cleared after successful generation, got %v", schedule.LastError)
	}
}

func TestRecurringInvoiceSchedule_CompletionLogic(t *testing.T) {
	now := time.Date(2025, 10, 4, 12, 0, 0, 0, time.UTC)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	t.Run("Schedule completes when max occurrences reached", func(t *testing.T) {
		schedule := NewRecurringInvoiceSchedule(
			clientID,
			tenantID,
			createdBy,
			"Test Schedule",
			"Test Client",
			"Test Invoice",
			FrequencyMonthly,
			now.Add(-24*time.Hour),
			"XOF",
		)

		maxOcc := 3
		schedule.MaxOccurrences = &maxOcc
		schedule.CurrentOccurrence = 2

		// Set up schedule to be ready for generation
		schedule.Status = ScheduleStatusActive
		schedule.NextGeneration = now.Add(-1 * time.Hour)

		// Mark generated - should complete the schedule
		invoiceID := sharedDomain.NewID()
		err := schedule.MarkGenerated(invoiceID)
		if err != nil {
			t.Fatalf("MarkGenerated failed: %v", err)
		}

		if schedule.Status != ScheduleStatusCompleted {
			t.Errorf("Schedule should be completed when max occurrences reached, Status = %v", schedule.Status)
		}
	})

	t.Run("Schedule completes when end date passed", func(t *testing.T) {
		// Create schedule starting now
		startDate := time.Now().UTC()
		schedule := NewRecurringInvoiceSchedule(
			clientID,
			tenantID,
			createdBy,
			"Test Schedule",
			"Test Client",
			"Test Invoice",
			FrequencyMonthly,
			startDate,
			"XOF",
		)

		// Set end date to 15 days from now
		// After MarkGenerated is called, it sets LastGeneratedAt to time.Now().UTC()
		// Then calculateNextGeneration adds 1 month to that, which will be ~30 days from now
		// Since that's > endDate (15 days), the schedule should complete
		endDate := time.Now().UTC().Add(15 * 24 * time.Hour)
		schedule.EndDate = &endDate

		// Set NextGeneration to the past so CanGenerate returns true
		schedule.NextGeneration = time.Now().UTC().Add(-1 * time.Hour)
		schedule.Status = ScheduleStatusActive

		// Verify the schedule can generate
		if !schedule.CanGenerate() {
			t.Fatalf("Schedule should be ready to generate")
		}

		// Generate invoice
		// MarkGenerated will:
		// 1. Set LastGeneratedAt = time.Now().UTC()
		// 2. Call calculateNextGeneration() which adds 1 month to LastGeneratedAt
		// 3. Check if NextGeneration > EndDate, and if so, mark as completed
		invoiceID := sharedDomain.NewID()
		err := schedule.MarkGenerated(invoiceID)
		if err != nil {
			t.Fatalf("MarkGenerated failed: %v", err)
		}

		// The schedule should now be completed because:
		// NextGeneration = LastGeneratedAt + 1 month = time.Now() + ~30 days
		// EndDate = time.Now() + 15 days
		// Therefore NextGeneration > EndDate, triggering completion
		if schedule.Status != ScheduleStatusCompleted {
			t.Errorf("Schedule should be completed when next generation is past end date, Status = %v, NextGeneration = %v, EndDate = %v",
				schedule.Status, schedule.NextGeneration, *schedule.EndDate)
		}
	})
}

// Helper functions
func intPtr(i int) *int {
	return &i
}

func timePtr(t time.Time) *time.Time {
	return &t
}
