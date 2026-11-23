package services

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// SecurityMonitoringService provides real-time security monitoring and alerting
type SecurityMonitoringService struct {
	activityService *UserActivityService
	alertChannels   map[string]AlertChannel
	rules           []SecurityRule
	metrics         *SecurityMetrics
	mu              sync.RWMutex
}

// AlertChannel defines how alerts are delivered
type AlertChannel interface {
	SendAlert(ctx context.Context, alert SecurityAlert) error
	GetChannelType() string
}

// SecurityAlert represents a security alert
type SecurityAlert struct {
	ID          domain.ID                       `json:"id"`
	TenantID    domain.ID                       `json:"tenant_id"`
	AlertType   string                          `json:"alert_type"`
	Severity    AlertSeverity                   `json:"severity"`
	Title       string                          `json:"title"`
	Description string                          `json:"description"`
	Activity    *userDomain.UserActivity        `json:"activity,omitempty"`
	Pattern     *SuspiciousPattern             `json:"pattern,omitempty"`
	Metadata    map[string]interface{}         `json:"metadata"`
	CreatedAt   time.Time                      `json:"created_at"`
	ResolvedAt  *time.Time                     `json:"resolved_at,omitempty"`
	Status      AlertStatus                    `json:"status"`
}

// AlertSeverity represents the severity of an alert
type AlertSeverity string

const (
	AlertSeverityLow      AlertSeverity = "low"
	AlertSeverityMedium   AlertSeverity = "medium"
	AlertSeverityHigh     AlertSeverity = "high"
	AlertSeverityCritical AlertSeverity = "critical"
)

// AlertStatus represents the status of an alert
type AlertStatus string

const (
	AlertStatusOpen       AlertStatus = "open"
	AlertStatusAcknowledged AlertStatus = "acknowledged"
	AlertStatusResolved   AlertStatus = "resolved"
	AlertStatusFalsePositive AlertStatus = "false_positive"
)

// SecurityRule defines conditions that trigger alerts
type SecurityRule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Conditions  []RuleCondition        `json:"conditions"`
	Actions     []RuleAction           `json:"actions"`
	Severity    AlertSeverity          `json:"severity"`
	Enabled     bool                   `json:"enabled"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// RuleCondition defines when a rule should trigger
type RuleCondition struct {
	Field     string      `json:"field"`
	Operator  string      `json:"operator"`
	Value     interface{} `json:"value"`
	TimeWindow *time.Duration `json:"time_window,omitempty"`
}

// RuleAction defines what happens when a rule triggers
type RuleAction struct {
	Type       string                 `json:"type"`
	Parameters map[string]interface{} `json:"parameters"`
}

// SecurityMetrics tracks security-related metrics
type SecurityMetrics struct {
	AlertsGenerated    int64               `json:"alerts_generated"`
	AlertsResolved     int64               `json:"alerts_resolved"`
	FalsePositives     int64               `json:"false_positives"`
	ByTenant          map[string]int64     `json:"by_tenant"`
	BySeverity        map[AlertSeverity]int64 `json:"by_severity"`
	LastUpdated       time.Time           `json:"last_updated"`
	mu                sync.RWMutex
}

// NewSecurityMonitoringService creates a new security monitoring service
func NewSecurityMonitoringService(activityService *UserActivityService) *SecurityMonitoringService {
	service := &SecurityMonitoringService{
		activityService: activityService,
		alertChannels:   make(map[string]AlertChannel),
		rules:           []SecurityRule{},
		metrics: &SecurityMetrics{
			ByTenant:   make(map[string]int64),
			BySeverity: make(map[AlertSeverity]int64),
			LastUpdated: time.Now(),
		},
	}
	
	// Initialize with default security rules
	service.initializeDefaultRules()
	
	return service
}

// RegisterAlertChannel registers an alert delivery channel
func (s *SecurityMonitoringService) RegisterAlertChannel(channel AlertChannel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alertChannels[channel.GetChannelType()] = channel
}

// MonitorActivity analyzes an activity for security threats
func (s *SecurityMonitoringService) MonitorActivity(ctx context.Context, activity *userDomain.UserActivity) error {
	// Check against security rules
	for _, rule := range s.rules {
		if !rule.Enabled {
			continue
		}
		
		if s.evaluateRule(ctx, rule, activity) {
			alert := s.createAlert(rule, activity)
			if err := s.processAlert(ctx, alert); err != nil {
				log.Printf("Failed to process security alert: %v", err)
			}
		}
	}
	
	return nil
}

// DetectAnomalies performs real-time anomaly detection
func (s *SecurityMonitoringService) DetectAnomalies(ctx context.Context, tenantID domain.ID) ([]SecurityAlert, error) {
	var alerts []SecurityAlert
	
	// Get recent activities for analysis
	since := time.Now().Add(-1 * time.Hour)
	activities, err := s.activityService.GetActivitiesByFilters(ctx, userDomain.ActivityFilters{
		StartDate: &since,
	}, tenantID, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get activities: %w", err)
	}
	
	// Analyze patterns
	patterns := s.analyzeActivityPatterns(activities)
	
	// Generate alerts for suspicious patterns
	for _, pattern := range patterns {
		if s.isSuspiciousPattern(pattern) {
			alert := s.createPatternAlert(pattern, tenantID)
			alerts = append(alerts, alert)
		}
	}
	
	return alerts, nil
}

// ProcessRealTimeAlert processes an alert in real-time
func (s *SecurityMonitoringService) ProcessRealTimeAlert(ctx context.Context, alert SecurityAlert) error {
	return s.processAlert(ctx, alert)
}

// GetSecurityMetrics returns current security metrics
func (s *SecurityMonitoringService) GetSecurityMetrics(ctx context.Context, tenantID domain.ID) (*SecurityMetrics, error) {
	s.metrics.mu.RLock()
	defer s.metrics.mu.RUnlock()
	
	// Create a copy to avoid race conditions
	metrics := &SecurityMetrics{
		AlertsGenerated: s.metrics.AlertsGenerated,
		AlertsResolved:  s.metrics.AlertsResolved,
		FalsePositives:  s.metrics.FalsePositives,
		ByTenant:       make(map[string]int64),
		BySeverity:     make(map[AlertSeverity]int64),
		LastUpdated:    s.metrics.LastUpdated,
	}
	
	for k, v := range s.metrics.ByTenant {
		metrics.ByTenant[k] = v
	}
	for k, v := range s.metrics.BySeverity {
		metrics.BySeverity[k] = v
	}
	
	return metrics, nil
}

// UpdateRule updates a security rule
func (s *SecurityMonitoringService) UpdateRule(ctx context.Context, ruleID string, rule SecurityRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for i, r := range s.rules {
		if r.ID == ruleID {
			s.rules[i] = rule
			return nil
		}
	}
	
	return fmt.Errorf("rule not found: %s", ruleID)
}

// GetRules returns all security rules
func (s *SecurityMonitoringService) GetRules(ctx context.Context, tenantID domain.ID) ([]SecurityRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy of rules
	rules := make([]SecurityRule, len(s.rules))
	copy(rules, s.rules)
	return rules, nil
}

// initializeDefaultRules sets up default security rules
func (s *SecurityMonitoringService) initializeDefaultRules() {
	defaultRules := []SecurityRule{
		{
			ID:          "failed-auth-attempts",
			Name:        "Multiple Failed Authentication Attempts",
			Description: "Detects multiple failed authentication attempts from the same user/IP",
			Conditions: []RuleCondition{
				{
					Field:      "action",
					Operator:   "equals",
					Value:      "login",
					TimeWindow: durationPtr(5 * time.Minute),
				},
				{
					Field:     "status",
					Operator:  "equals",
					Value:     "failed",
				},
				{
					Field:     "count",
					Operator:  "greater_than",
					Value:     5,
				},
			},
			Actions: []RuleAction{
				{
					Type: "create_alert",
					Parameters: map[string]interface{}{
						"severity": AlertSeverityHigh,
						"channels": []string{"email", "slack"},
					},
				},
				{
					Type: "block_user",
					Parameters: map[string]interface{}{
						"duration": "1h",
					},
				},
			},
			Severity: AlertSeverityHigh,
			Enabled:  true,
		},
		{
			ID:          "unusual-location",
			Name:        "Access from Unusual Location",
			Description: "Detects access from locations significantly different from user's normal patterns",
			Conditions: []RuleCondition{
				{
					Field:    "ip_location_deviation",
					Operator: "greater_than",
					Value:    1000, // km
				},
			},
			Actions: []RuleAction{
				{
					Type: "create_alert",
					Parameters: map[string]interface{}{
						"severity": AlertSeverityMedium,
						"channels": []string{"email"},
					},
				},
			},
			Severity: AlertSeverityMedium,
			Enabled:  true,
		},
		{
			ID:          "high-risk-transactions",
			Name:        "High Risk Financial Transactions",
			Description: "Detects financial transactions that exceed normal patterns",
			Conditions: []RuleCondition{
				{
					Field:    "category",
					Operator: "equals",
					Value:    "financial",
				},
				{
					Field:    "transaction_amount",
					Operator: "greater_than",
					Value:    10000,
				},
			},
			Actions: []RuleAction{
				{
					Type: "create_alert",
					Parameters: map[string]interface{}{
						"severity": AlertSeverityCritical,
						"channels": []string{"email", "slack", "sms"},
					},
				},
				{
					Type: "require_approval",
					Parameters: map[string]interface{}{
						"approvers": []string{"financial_manager", "ceo"},
					},
				},
			},
			Severity: AlertSeverityCritical,
			Enabled:  true,
		},
		{
			ID:          "data-exfiltration",
			Name:        "Potential Data Exfiltration",
			Description: "Detects unusual data access patterns that might indicate data theft",
			Conditions: []RuleCondition{
				{
					Field:      "action",
					Operator:   "contains",
					Value:      "export",
					TimeWindow: durationPtr(1 * time.Hour),
				},
				{
					Field:     "count",
					Operator:  "greater_than",
					Value:     20,
				},
			},
			Actions: []RuleAction{
				{
					Type: "create_alert",
					Parameters: map[string]interface{}{
						"severity": AlertSeverityCritical,
						"channels": []string{"email", "slack", "security_team"},
					},
				},
				{
					Type: "suspend_user",
					Parameters: map[string]interface{}{
						"immediate": true,
					},
				},
			},
			Severity: AlertSeverityCritical,
			Enabled:  true,
		},
	}
	
	s.rules = append(s.rules, defaultRules...)
}

// evaluateRule checks if a rule's conditions are met by an activity
func (s *SecurityMonitoringService) evaluateRule(ctx context.Context, rule SecurityRule, activity *userDomain.UserActivity) bool {
	for _, condition := range rule.Conditions {
		if !s.evaluateCondition(ctx, condition, activity) {
			return false // ALL conditions must be true
		}
	}
	return true
}

// evaluateCondition checks if a single condition is met
func (s *SecurityMonitoringService) evaluateCondition(ctx context.Context, condition RuleCondition, activity *userDomain.UserActivity) bool {
	var fieldValue interface{}
	
	// Extract field value from activity
	switch condition.Field {
	case "action":
		fieldValue = activity.Action
	case "category":
		fieldValue = string(activity.Category)
	case "severity":
		fieldValue = string(activity.Severity)
	case "status":
		if activity.IsFailed() {
			fieldValue = "failed"
		} else if activity.IsCompleted() {
			fieldValue = "completed"
		} else {
			fieldValue = "in_progress"
		}
	case "risk_score":
		fieldValue = activity.RiskScore
	case "ip_address":
		fieldValue = activity.IPAddress
	default:
		// Check metadata
		if value, exists := activity.Metadata[condition.Field]; exists {
			fieldValue = value
		} else {
			return false
		}
	}
	
	// Evaluate based on operator
	switch condition.Operator {
	case "equals":
		return fieldValue == condition.Value
	case "not_equals":
		return fieldValue != condition.Value
	case "contains":
		if str, ok := fieldValue.(string); ok {
			if searchStr, ok := condition.Value.(string); ok {
				return contains(str, searchStr)
			}
		}
		return false
	case "greater_than":
		return compareNumbers(fieldValue, condition.Value) > 0
	case "less_than":
		return compareNumbers(fieldValue, condition.Value) < 0
	case "in":
		if slice, ok := condition.Value.([]interface{}); ok {
			for _, v := range slice {
				if fieldValue == v {
					return true
				}
			}
		}
		return false
	default:
		return false
	}
}

// createAlert creates a security alert from a rule and activity
func (s *SecurityMonitoringService) createAlert(rule SecurityRule, activity *userDomain.UserActivity) SecurityAlert {
	return SecurityAlert{
		ID:          domain.NewID(),
		TenantID:    activity.TenantID,
		AlertType:   rule.ID,
		Severity:    rule.Severity,
		Title:       rule.Name,
		Description: fmt.Sprintf("%s - User: %s, Action: %s", rule.Description, activity.UserID.String(), activity.Action),
		Activity:    activity,
		Metadata: map[string]interface{}{
			"rule_id":      rule.ID,
			"user_id":      activity.UserID.String(),
			"activity_id":  activity.ID.String(),
			"ip_address":   activity.IPAddress,
			"user_agent":   activity.UserAgent,
		},
		CreatedAt: time.Now(),
		Status:    AlertStatusOpen,
	}
}

// createPatternAlert creates an alert from a suspicious pattern
func (s *SecurityMonitoringService) createPatternAlert(pattern ActivityPattern, tenantID domain.ID) SecurityAlert {
	severity := AlertSeverityMedium
	if pattern.RiskScore > 80 {
		severity = AlertSeverityCritical
	} else if pattern.RiskScore > 60 {
		severity = AlertSeverityHigh
	}
	
	return SecurityAlert{
		ID:          domain.NewID(),
		TenantID:    tenantID,
		AlertType:   "suspicious_pattern",
		Severity:    severity,
		Title:       fmt.Sprintf("Suspicious Activity Pattern: %s", pattern.Type),
		Description: pattern.Description,
		Metadata: map[string]interface{}{
			"pattern_type":  pattern.Type,
			"risk_score":    pattern.RiskScore,
			"event_count":   pattern.EventCount,
			"time_window":   pattern.TimeWindow.String(),
		},
		CreatedAt: time.Now(),
		Status:    AlertStatusOpen,
	}
}

// processAlert handles the processing of a security alert
func (s *SecurityMonitoringService) processAlert(ctx context.Context, alert SecurityAlert) error {
	// Update metrics
	s.updateMetrics(alert)
	
	// Send to all configured alert channels
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	for _, channel := range s.alertChannels {
		if err := channel.SendAlert(ctx, alert); err != nil {
			log.Printf("Failed to send alert via %s: %v", channel.GetChannelType(), err)
		}
	}
	
	return nil
}

// updateMetrics updates security metrics
func (s *SecurityMonitoringService) updateMetrics(alert SecurityAlert) {
	s.metrics.mu.Lock()
	defer s.metrics.mu.Unlock()
	
	s.metrics.AlertsGenerated++
	s.metrics.BySeverity[alert.Severity]++
	s.metrics.ByTenant[alert.TenantID.String()]++
	s.metrics.LastUpdated = time.Now()
}

// analyzeActivityPatterns analyzes activities for patterns
func (s *SecurityMonitoringService) analyzeActivityPatterns(activities []*userDomain.UserActivity) []ActivityPattern {
	var patterns []ActivityPattern
	
	// Group activities by user
	userActivities := make(map[domain.ID][]*userDomain.UserActivity)
	for _, activity := range activities {
		userActivities[activity.UserID] = append(userActivities[activity.UserID], activity)
	}
	
	// Analyze each user's patterns
	for userID, userActList := range userActivities {
		userPatterns := s.analyzeUserPatterns(userID, userActList)
		patterns = append(patterns, userPatterns...)
	}
	
	return patterns
}

// analyzeUserPatterns analyzes patterns for a specific user
func (s *SecurityMonitoringService) analyzeUserPatterns(userID domain.ID, activities []*userDomain.UserActivity) []ActivityPattern {
	var patterns []ActivityPattern
	
	// Check for rapid-fire activities
	if len(activities) > 50 {
		pattern := ActivityPattern{
			Type:        "rapid_fire_activities",
			UserID:      userID,
			Description: fmt.Sprintf("User performed %d activities in short timeframe", len(activities)),
			RiskScore:   calculateRiskScore(len(activities), 50, 100),
			EventCount:  len(activities),
			TimeWindow:  time.Hour,
		}
		patterns = append(patterns, pattern)
	}
	
	// Check for unusual time patterns
	if s.hasUnusualTimePattern(activities) {
		pattern := ActivityPattern{
			Type:        "unusual_time_access",
			UserID:      userID,
			Description: "User accessing system at unusual times",
			RiskScore:   70,
			EventCount:  len(activities),
			TimeWindow:  time.Hour,
		}
		patterns = append(patterns, pattern)
	}
	
	// Check for escalating failures
	failureCount := 0
	for _, activity := range activities {
		if activity.IsFailed() {
			failureCount++
		}
	}
	if failureCount > 10 {
		pattern := ActivityPattern{
			Type:        "escalating_failures",
			UserID:      userID,
			Description: fmt.Sprintf("High number of failed activities: %d", failureCount),
			RiskScore:   calculateRiskScore(failureCount, 10, 25),
			EventCount:  failureCount,
			TimeWindow:  time.Hour,
		}
		patterns = append(patterns, pattern)
	}
	
	return patterns
}

// ActivityPattern represents a detected activity pattern
type ActivityPattern struct {
	Type        string        `json:"type"`
	UserID      domain.ID     `json:"user_id"`
	Description string        `json:"description"`
	RiskScore   float64       `json:"risk_score"`
	EventCount  int           `json:"event_count"`
	TimeWindow  time.Duration `json:"time_window"`
}

// isSuspiciousPattern determines if a pattern is suspicious enough to alert
func (s *SecurityMonitoringService) isSuspiciousPattern(pattern ActivityPattern) bool {
	return pattern.RiskScore > 50
}

// hasUnusualTimePattern checks if activities occur at unusual times
func (s *SecurityMonitoringService) hasUnusualTimePattern(activities []*userDomain.UserActivity) bool {
	nightTimeCount := 0
	for _, activity := range activities {
		hour := activity.StartedAt.Hour()
		if hour < 6 || hour > 22 { // Outside normal business hours
			nightTimeCount++
		}
	}
	return nightTimeCount > len(activities)/2 // More than 50% outside normal hours
}

// Helper functions
func durationPtr(d time.Duration) *time.Duration {
	return &d
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > len(substr) && 
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		 findInString(s, substr))))
}

func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func compareNumbers(a, b interface{}) int {
	aFloat := toFloat64(a)
	bFloat := toFloat64(b)
	if aFloat > bFloat {
		return 1
	} else if aFloat < bFloat {
		return -1
	}
	return 0
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case int32:
		return float64(val)
	default:
		return 0
	}
}

func calculateRiskScore(current, threshold, max int) float64 {
	if current <= threshold {
		return 0
	}
	if current >= max {
		return 100
	}
	return float64(current-threshold) / float64(max-threshold) * 100
}