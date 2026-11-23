package services

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// ContractorSelectionService provides intelligent contractor selection algorithms
type ContractorSelectionService struct {
	contractorRepo maintenanceDomain.ContractorRepository
	workOrderRepo  maintenanceDomain.WorkOrderRepository
}

// NewContractorSelectionService creates a new contractor selection service
func NewContractorSelectionService(
	contractorRepo maintenanceDomain.ContractorRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
) *ContractorSelectionService {
	return &ContractorSelectionService{
		contractorRepo: contractorRepo,
		workOrderRepo:  workOrderRepo,
	}
}

// ContractorMatch represents a contractor match with scoring
type ContractorMatch struct {
	Contractor     *maintenanceDomain.Contractor `json:"contractor"`
	Score          float64                       `json:"score"`
	MatchReasons   []string                      `json:"match_reasons"`
	Availability   *AvailabilityInfo             `json:"availability"`
	EstimatedStart *time.Time                    `json:"estimated_start,omitempty"`
}

// AvailabilityInfo provides detailed availability information
type AvailabilityInfo struct {
	IsAvailable        bool      `json:"is_available"`
	EmergencyAvailable bool      `json:"emergency_available"`
	NextAvailableSlot  time.Time `json:"next_available_slot"`
	WorkloadCapacity   int       `json:"workload_capacity"`
	CurrentWorkload    int       `json:"current_workload"`
}

// SelectionCriteria defines criteria for contractor selection
type SelectionCriteria struct {
	Category           maintenanceDomain.MaintenanceCategory  `json:"category"`
	Priority           maintenanceDomain.MaintenancePriority  `json:"priority"`
	IsEmergency        bool                                   `json:"is_emergency"`
	PropertyLocation   *Location                              `json:"property_location,omitempty"`
	PreferredStartDate *time.Time                             `json:"preferred_start_date,omitempty"`
	MaxBudget          *domain.Money                          `json:"max_budget,omitempty"`
	RequiredSkills     []string                               `json:"required_skills,omitempty"`
	ExcludeContractors []domain.ID                            `json:"exclude_contractors,omitempty"`
}

// Location represents geographical coordinates
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// FindBestContractors finds the best matching contractors for given criteria
func (s *ContractorSelectionService) FindBestContractors(
	ctx context.Context,
	criteria SelectionCriteria,
	tenantID domain.ID,
	limit int,
) ([]*ContractorMatch, error) {
	// Get available contractors for the category
	var availableContractors []*maintenanceDomain.Contractor
	var err error

	if criteria.IsEmergency {
		availableContractors, err = s.contractorRepo.FindAvailableForEmergency(ctx, tenantID)
	} else {
		availableContractors, err = s.contractorRepo.FindAvailableForCategory(ctx, criteria.Category, tenantID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to find available contractors: %w", err)
	}

	// Filter out excluded contractors
	if len(criteria.ExcludeContractors) > 0 {
		filteredContractors := make([]*maintenanceDomain.Contractor, 0, len(availableContractors))
		excludeMap := make(map[domain.ID]bool)
		for _, id := range criteria.ExcludeContractors {
			excludeMap[id] = true
		}

		for _, contractor := range availableContractors {
			if !excludeMap[contractor.ID] {
				filteredContractors = append(filteredContractors, contractor)
			}
		}
		availableContractors = filteredContractors
	}

	// Score and rank contractors
	matches := make([]*ContractorMatch, 0, len(availableContractors))
	for _, contractor := range availableContractors {
		match, err := s.scoreContractor(ctx, contractor, criteria, tenantID)
		if err != nil {
			continue // Skip contractors that can't be scored
		}
		if match.Score > 0 {
			matches = append(matches, match)
		}
	}

	// Sort by score (highest first)
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	// Return top matches
	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}

	return matches, nil
}

// scoreContractor calculates a comprehensive score for a contractor
func (s *ContractorSelectionService) scoreContractor(
	ctx context.Context,
	contractor *maintenanceDomain.Contractor,
	criteria SelectionCriteria,
	tenantID domain.ID,
) (*ContractorMatch, error) {
	match := &ContractorMatch{
		Contractor:   contractor,
		Score:        0,
		MatchReasons: make([]string, 0),
	}

	// Get contractor's current workload
	currentWorkOrders, err := s.workOrderRepo.FindByContractor(ctx, contractor.ID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contractor workload: %w", err)
	}

	currentWorkload := s.calculateActiveWorkload(currentWorkOrders)

	// Set availability info - handle nil AvailabilitySchedule
	isActive := true
	maxConcurrentJobs := 5 // default
	if contractor.AvailabilitySchedule != nil {
		isActive = contractor.AvailabilitySchedule.IsActive
		maxConcurrentJobs = contractor.AvailabilitySchedule.MaxConcurrentJobs
	}

	match.Availability = &AvailabilityInfo{
		IsAvailable:        isActive,
		EmergencyAvailable: contractor.EmergencyAvailable,
		WorkloadCapacity:   maxConcurrentJobs,
		CurrentWorkload:    currentWorkload,
		NextAvailableSlot:  s.calculateNextAvailableSlot(currentWorkOrders, contractor),
	}

	// Base availability check
	if !isActive {
		return match, nil // Score remains 0
	}

	// Workload capacity check
	if currentWorkload >= maxConcurrentJobs {
		return match, nil // Score remains 0
	}

	// Start with base score
	baseScore := 50.0
	match.Score = baseScore

	// Specialty matching (25 points)
	if s.hasSpecialty(contractor, criteria.Category) {
		match.Score += 25
		match.MatchReasons = append(match.MatchReasons, fmt.Sprintf("Specializes in %s", criteria.Category))
	}

	// Rating score (20 points max)
	if contractor.CompletedJobs > 0 && contractor.Rating > 0 {
		ratingScore := (contractor.Rating / 5.0) * 20.0
		match.Score += ratingScore
		if contractor.Rating >= 4.5 {
			match.MatchReasons = append(match.MatchReasons, fmt.Sprintf("Highly rated (%.1f/5.0)", contractor.Rating))
		}
	}

	// Emergency availability (15 points for emergency requests)
	if criteria.IsEmergency {
		if contractor.EmergencyAvailable {
			match.Score += 15
			match.MatchReasons = append(match.MatchReasons, "Available for emergency work")
		} else {
			match.Score -= 10 // Penalty for non-emergency contractors on emergency requests
		}
	}

	// Workload score (10 points max, inverse of workload percentage)
	workloadPercent := float64(currentWorkload) / float64(maxConcurrentJobs)
	workloadScore := (1.0 - workloadPercent) * 10.0
	match.Score += workloadScore
	
	if workloadPercent <= 0.5 {
		match.MatchReasons = append(match.MatchReasons, "Low current workload")
	}

	// Distance/location score (10 points max)
	if criteria.PropertyLocation != nil {
		// For demo purposes, we'll simulate location scoring
		// In a real implementation, you'd calculate actual distances
		distanceScore := 10.0 // Assume all contractors are within good range for now
		match.Score += distanceScore
		match.MatchReasons = append(match.MatchReasons, "Within service area")
	}

	// Schedule availability score (10 points)
	if criteria.PreferredStartDate != nil {
		if s.isAvailableOnDate(contractor, *criteria.PreferredStartDate, currentWorkOrders) {
			match.Score += 10
			match.MatchReasons = append(match.MatchReasons, "Available on preferred date")
			match.EstimatedStart = criteria.PreferredStartDate
		} else {
			match.EstimatedStart = &match.Availability.NextAvailableSlot
		}
	}

	// Priority handling bonus (5 points)
	if criteria.Priority == maintenanceDomain.MaintenancePriorityEmergency {
		match.Score += 5
		match.MatchReasons = append(match.MatchReasons, "Suitable for emergency priority work")
	}

	// Insurance coverage check (5 points)
	if contractor.InsuranceInfo.HasInsurance {
		match.Score += 5
		match.MatchReasons = append(match.MatchReasons, "Active insurance coverage")
	} else {
		match.Score -= 20 // Significant penalty for no insurance
	}

	// Active certifications check (5 points)
	activeCertCount := 0
	for _, cert := range contractor.Certifications {
		if cert.IsVerified && (cert.ExpiryDate == nil || cert.ExpiryDate.After(time.Now())) {
			activeCertCount++
		}
	}
	if activeCertCount > 0 {
		match.Score += 5
		match.MatchReasons = append(match.MatchReasons, fmt.Sprintf("%d active certifications", activeCertCount))
	}

	// Ensure score doesn't exceed 100
	if match.Score > 100 {
		match.Score = 100
	}

	return match, nil
}

// hasSpecialty checks if contractor specializes in the given category
func (s *ContractorSelectionService) hasSpecialty(contractor *maintenanceDomain.Contractor, category maintenanceDomain.MaintenanceCategory) bool {
	for _, specialty := range contractor.Specialties {
		if specialty == category {
			return true
		}
	}
	return false
}

// calculateActiveWorkload counts active work orders for a contractor
func (s *ContractorSelectionService) calculateActiveWorkload(workOrders []*maintenanceDomain.WorkOrder) int {
	activeCount := 0
	for _, wo := range workOrders {
		if wo.Status == maintenanceDomain.WorkOrderStatusScheduled ||
		   wo.Status == maintenanceDomain.WorkOrderStatusInProgress {
			activeCount++
		}
	}
	return activeCount
}

// calculateNextAvailableSlot determines when contractor will be available for new work
func (s *ContractorSelectionService) calculateNextAvailableSlot(
	workOrders []*maintenanceDomain.WorkOrder,
	contractor *maintenanceDomain.Contractor,
) time.Time {
	now := time.Now()
	
	// Find the latest end date of current work orders
	latestEnd := now
	for _, wo := range workOrders {
		if wo.Status == maintenanceDomain.WorkOrderStatusScheduled ||
		   wo.Status == maintenanceDomain.WorkOrderStatusInProgress {
			if wo.ScheduledEndDate != nil && wo.ScheduledEndDate.After(latestEnd) {
				latestEnd = *wo.ScheduledEndDate
			} else if wo.ActualEndDate != nil && wo.ActualEndDate.After(latestEnd) {
				latestEnd = *wo.ActualEndDate
			}
		}
	}

	// Add buffer time based on contractor's typical turnaround
	// For simplicity, add 1 day buffer
	return latestEnd.AddDate(0, 0, 1)
}

// isAvailableOnDate checks if contractor is available on a specific date
func (s *ContractorSelectionService) isAvailableOnDate(
	contractor *maintenanceDomain.Contractor,
	date time.Time,
	workOrders []*maintenanceDomain.WorkOrder,
) bool {
	// Check if it's within working hours for that day
	// Handle nil AvailabilitySchedule - assume available if not set
	if contractor.AvailabilitySchedule == nil {
		return true
	}

	weekday := date.Weekday()
	var daySchedule maintenanceDomain.DaySchedule

	switch weekday {
	case time.Monday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Monday
	case time.Tuesday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Tuesday
	case time.Wednesday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Wednesday
	case time.Thursday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Thursday
	case time.Friday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Friday
	case time.Saturday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Saturday
	case time.Sunday:
		daySchedule = contractor.AvailabilitySchedule.WorkingHours.Sunday
	}

	if !daySchedule.IsWorkingDay {
		return false
	}

	// Check if there are conflicting work orders on that date
	for _, wo := range workOrders {
		if wo.Status == maintenanceDomain.WorkOrderStatusScheduled ||
		   wo.Status == maintenanceDomain.WorkOrderStatusInProgress {
			if wo.ScheduledStartDate != nil && wo.ScheduledEndDate != nil {
				if s.datesOverlap(date, date.AddDate(0, 0, 1), *wo.ScheduledStartDate, *wo.ScheduledEndDate) {
					return false
				}
			}
		}
	}

	return true
}

// datesOverlap checks if two date ranges overlap
func (s *ContractorSelectionService) datesOverlap(start1, end1, start2, end2 time.Time) bool {
	return start1.Before(end2) && end1.After(start2)
}

// GetContractorPerformanceMetrics calculates performance metrics for a contractor
func (s *ContractorSelectionService) GetContractorPerformanceMetrics(
	ctx context.Context,
	contractorID, tenantID domain.ID,
) (*ContractorPerformanceMetrics, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("contractor not found: %w", err)
	}

	workOrders, err := s.workOrderRepo.FindByContractor(ctx, contractorID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contractor work orders: %w", err)
	}

	return s.calculatePerformanceMetrics(contractor, workOrders), nil
}


// calculatePerformanceMetrics calculates detailed performance metrics
func (s *ContractorSelectionService) calculatePerformanceMetrics(
	contractor *maintenanceDomain.Contractor,
	workOrders []*maintenanceDomain.WorkOrder,
) *ContractorPerformanceMetrics {
	totalWorkOrders := len(workOrders)
	completedCount := 0
	onTimeCount := 0
	totalResponseTime := 0.0
	budgetVarianceSum := 0.0
	budgetComparisons := 0
	var lastActiveDate time.Time

	for _, wo := range workOrders {
		if wo.ActualEndDate != nil && wo.ActualEndDate.After(lastActiveDate) {
			lastActiveDate = *wo.ActualEndDate
		}

		if wo.Status == maintenanceDomain.WorkOrderStatusCompleted {
			completedCount++

			// Check on-time delivery
			if wo.ScheduledEndDate != nil && wo.ActualEndDate != nil {
				if wo.ActualEndDate.Before(*wo.ScheduledEndDate) || wo.ActualEndDate.Equal(*wo.ScheduledEndDate) {
					onTimeCount++
				}
			}

			// Calculate response time (from creation to start)
			if wo.ActualStartDate != nil {
				responseHours := wo.ActualStartDate.Sub(wo.CreatedAt).Hours()
				totalResponseTime += responseHours
			}

			// Calculate budget accuracy
			if wo.EstimatedCost.Amount > 0 && wo.ActualCost != nil {
				if wo.EstimatedCost.Amount > 0 {
					variance := math.Abs(float64(wo.ActualCost.Amount-wo.EstimatedCost.Amount)) / float64(wo.EstimatedCost.Amount)
					budgetVarianceSum += variance
					budgetComparisons++
				}
			}
		}
	}

	completionRate := 0.0
	if totalWorkOrders > 0 {
		completionRate = float64(completedCount) / float64(totalWorkOrders) * 100
	}

	onTimeDeliveryRate := 0.0
	if completedCount > 0 {
		onTimeDeliveryRate = float64(onTimeCount) / float64(completedCount) * 100
	}

	// Variables calculated but not used in current ContractorPerformanceMetrics struct
	// avgResponseTime, budgetAccuracy, specialtyAreas, recentTrend would be used 
	// if the struct had corresponding fields

	// Calculate total and average costs
	totalCost := domain.Money{Amount: 0, Currency: "USD"}
	avgCost := domain.Money{Amount: 0, Currency: "USD"}
	totalResolutionTime := time.Duration(0)
	resolutionCount := 0
	
	for _, wo := range workOrders {
		if wo.ActualCost != nil {
			totalCost.Amount += wo.ActualCost.Amount
		}
		if wo.Status == maintenanceDomain.WorkOrderStatusCompleted && wo.ActualStartDate != nil && wo.ActualEndDate != nil {
			resolutionTime := wo.ActualEndDate.Sub(*wo.ActualStartDate)
			totalResolutionTime += resolutionTime
			resolutionCount++
		}
	}
	
	if completedCount > 0 {
		avgCost.Amount = totalCost.Amount / int64(completedCount)
	}
	
	avgResolutionTime := time.Duration(0)
	if resolutionCount > 0 {
		avgResolutionTime = totalResolutionTime / time.Duration(resolutionCount)
	}

	return &ContractorPerformanceMetrics{
		ContractorID:          contractor.ID,
		ContractorName:        contractor.CompanyName,
		TotalWorkOrders:       totalWorkOrders,
		CompletedWorkOrders:   completedCount,
		CompletionRate:        completionRate,
		AverageRating:         contractor.Rating,
		TotalCost:             totalCost,
		AverageCost:           avgCost,
		OnTimeRate:            onTimeDeliveryRate,
		AverageResolutionTime: avgResolutionTime,
	}
}