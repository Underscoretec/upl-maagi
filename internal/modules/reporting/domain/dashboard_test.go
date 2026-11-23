package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestDashboard_CanBeViewedBy(t *testing.T) {
	userID := domain.NewID()
	otherUserID := domain.NewID()

	tests := []struct {
		name      string
		dashboard *Dashboard
		userID    domain.ID
		userRole  string
		expected  bool
	}{
		{
			name: "owner can view",
			dashboard: &Dashboard{
				CreatedBy: userID,
				IsPublic:  false,
			},
			userID:   userID,
			userRole: "user",
			expected: true,
		},
		{
			name: "public dashboard can be viewed by anyone",
			dashboard: &Dashboard{
				CreatedBy: otherUserID,
				IsPublic:  true,
			},
			userID:   userID,
			userRole: "user",
			expected: true,
		},
		{
			name: "private dashboard can be viewed by admin",
			dashboard: &Dashboard{
				CreatedBy: otherUserID,
				IsPublic:  false,
			},
			userID:   userID,
			userRole: "admin",
			expected: true,
		},
		{
			name: "private dashboard cannot be viewed by regular user",
			dashboard: &Dashboard{
				CreatedBy: otherUserID,
				IsPublic:  false,
			},
			userID:   userID,
			userRole: "user",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.dashboard.CanBeViewedBy(tt.userID, tt.userRole)
			if result != tt.expected {
				t.Errorf("CanBeViewedBy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDashboard_IncrementViewCount(t *testing.T) {
	dashboard := &Dashboard{
		ViewCount: 5,
	}

	dashboard.IncrementViewCount()

	if dashboard.ViewCount != 6 {
		t.Errorf("ViewCount = %v, want %v", dashboard.ViewCount, 6)
	}

	if dashboard.LastViewedAt == nil {
		t.Error("LastViewedAt should not be nil")
	}

	timeDiff := time.Since(*dashboard.LastViewedAt)
	if timeDiff > time.Second {
		t.Error("LastViewedAt should be very recent")
	}
}

func TestDashboard_RefreshInterval(t *testing.T) {
	dashboard := &Dashboard{
		RefreshInterval: 300, // 5 minutes in seconds
	}

	duration := dashboard.GetRefreshInterval()
	expected := 5 * time.Minute

	if duration != expected {
		t.Errorf("GetRefreshInterval() = %v, want %v", duration, expected)
	}

	newDuration := 10 * time.Minute
	dashboard.SetRefreshInterval(newDuration)

	if dashboard.RefreshInterval != 600 {
		t.Errorf("RefreshInterval = %v, want %v", dashboard.RefreshInterval, 600)
	}
}

func TestDashboardWidget_NeedsRefresh(t *testing.T) {
	now := time.Now()
	oneHourAgo := now.Add(-1 * time.Hour)
	fiveMinutesAgo := now.Add(-5 * time.Minute)

	tests := []struct {
		name     string
		widget   *DashboardWidget
		expected bool
	}{
		{
			name: "needs refresh when cache disabled",
			widget: &DashboardWidget{
				CacheEnabled: false,
			},
			expected: true,
		},
		{
			name: "needs refresh when never refreshed",
			widget: &DashboardWidget{
				CacheEnabled:  true,
				CacheDuration: 300, // 5 minutes
				LastRefresh:   nil,
			},
			expected: true,
		},
		{
			name: "needs refresh when cache expired",
			widget: &DashboardWidget{
				CacheEnabled:  true,
				CacheDuration: 300, // 5 minutes
				LastRefresh:   &oneHourAgo,
			},
			expected: true,
		},
		{
			name: "does not need refresh when cache valid",
			widget: &DashboardWidget{
				CacheEnabled:  true,
				CacheDuration: 600, // 10 minutes
				LastRefresh:   &fiveMinutesAgo,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.widget.NeedsRefresh()
			if result != tt.expected {
				t.Errorf("NeedsRefresh() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDashboardWidget_MarkAsRefreshed(t *testing.T) {
	widget := &DashboardWidget{}

	widget.MarkAsRefreshed()

	if widget.LastRefresh == nil {
		t.Error("LastRefresh should not be nil")
	}

	timeDiff := time.Since(*widget.LastRefresh)
	if timeDiff > time.Second {
		t.Error("LastRefresh should be very recent")
	}
}

func TestDashboardWidget_CacheDuration(t *testing.T) {
	widget := &DashboardWidget{
		CacheDuration: 300, // 5 minutes in seconds
	}

	duration := widget.GetCacheDuration()
	expected := 5 * time.Minute

	if duration != expected {
		t.Errorf("GetCacheDuration() = %v, want %v", duration, expected)
	}

	newDuration := 10 * time.Minute
	widget.SetCacheDuration(newDuration)

	if widget.CacheDuration != 600 {
		t.Errorf("CacheDuration = %v, want %v", widget.CacheDuration, 600)
	}
}

func TestDashboardWidget_Position(t *testing.T) {
	widget := &DashboardWidget{}

	position := WidgetPosition{X: 10, Y: 20}
	err := widget.SetPosition(position)
	if err != nil {
		t.Fatalf("SetPosition() error = %v", err)
	}

	retrievedPosition := widget.GetPosition()
	if retrievedPosition.X != position.X || retrievedPosition.Y != position.Y {
		t.Errorf("GetPosition() = %v, want %v", retrievedPosition, position)
	}

	if !widget.IsValidPosition() {
		t.Error("IsValidPosition() should return true for positive coordinates")
	}
}

func TestDashboardWidget_Size(t *testing.T) {
	widget := &DashboardWidget{}

	size := WidgetSize{Width: 100, Height: 200}
	err := widget.SetSize(size)
	if err != nil {
		t.Fatalf("SetSize() error = %v", err)
	}

	retrievedSize := widget.GetSize()
	if retrievedSize.Width != size.Width || retrievedSize.Height != size.Height {
		t.Errorf("GetSize() = %v, want %v", retrievedSize, size)
	}

	if !widget.IsValidSize() {
		t.Error("IsValidSize() should return true for positive dimensions")
	}
}

func TestDashboardWidget_ChartConfig(t *testing.T) {
	widget := &DashboardWidget{}

	config := ChartConfiguration{
		ChartType:  ChartTypeLine,
		ShowLegend: true,
		Colors:     []string{"#FF0000", "#00FF00"},
	}

	err := widget.SetChartConfig(config)
	if err != nil {
		t.Fatalf("SetChartConfig() error = %v", err)
	}

	retrievedConfig := widget.GetChartConfig()
	if retrievedConfig.ChartType != config.ChartType {
		t.Errorf("ChartType = %v, want %v", retrievedConfig.ChartType, config.ChartType)
	}
	if retrievedConfig.ShowLegend != config.ShowLegend {
		t.Errorf("ShowLegend = %v, want %v", retrievedConfig.ShowLegend, config.ShowLegend)
	}
}

func TestDashboardWidget_DisplayOptions(t *testing.T) {
	widget := &DashboardWidget{}

	options := DisplayOptions{
		Title:           "Test Widget",
		ShowTitle:       true,
		BackgroundColor: "#FFFFFF",
		FontSize:        14,
	}

	err := widget.SetDisplayOptions(options)
	if err != nil {
		t.Fatalf("SetDisplayOptions() error = %v", err)
	}

	retrievedOptions := widget.GetDisplayOptions()
	if retrievedOptions.Title != options.Title {
		t.Errorf("Title = %v, want %v", retrievedOptions.Title, options.Title)
	}
	if retrievedOptions.ShowTitle != options.ShowTitle {
		t.Errorf("ShowTitle = %v, want %v", retrievedOptions.ShowTitle, options.ShowTitle)
	}
}

func TestDashboardWidget_InvalidPosition(t *testing.T) {
	widget := &DashboardWidget{}

	// Set negative position
	negativePosition := WidgetPosition{X: -10, Y: 20}
	err := widget.SetPosition(negativePosition)
	if err != nil {
		t.Fatalf("SetPosition() error = %v", err)
	}

	if widget.IsValidPosition() {
		t.Error("IsValidPosition() should return false for negative coordinates")
	}
}

func TestDashboardWidget_InvalidSize(t *testing.T) {
	widget := &DashboardWidget{}

	// Set zero/negative size
	invalidSize := WidgetSize{Width: 0, Height: 200}
	err := widget.SetSize(invalidSize)
	if err != nil {
		t.Fatalf("SetSize() error = %v", err)
	}

	if widget.IsValidSize() {
		t.Error("IsValidSize() should return false for zero/negative dimensions")
	}
}

func TestValidateWidgetType(t *testing.T) {
	tests := []struct {
		name       string
		widgetType WidgetType
		expected   bool
	}{
		{"valid metric", WidgetTypeMetric, true},
		{"valid chart", WidgetTypeChart, true},
		{"valid table", WidgetTypeTable, true},
		{"valid map", WidgetTypeMap, true},
		{"valid progress", WidgetTypeProgress, true},
		{"valid gauge", WidgetTypeGauge, true},
		{"valid list", WidgetTypeList, true},
		{"valid calendar", WidgetTypeCalendar, true},
		{"invalid type", WidgetType("invalid"), false},
		{"empty type", WidgetType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateWidgetType(tt.widgetType)
			if result != tt.expected {
				t.Errorf("ValidateWidgetType(%v) = %v, want %v", tt.widgetType, result, tt.expected)
			}
		})
	}
}

func TestValidateChartType(t *testing.T) {
	tests := []struct {
		name      string
		chartType ChartType
		expected  bool
	}{
		{"valid line", ChartTypeLine, true},
		{"valid bar", ChartTypeBar, true},
		{"valid pie", ChartTypePie, true},
		{"valid donut", ChartTypeDonut, true},
		{"valid area", ChartTypeArea, true},
		{"valid scatter", ChartTypeScatter, true},
		{"valid histogram", ChartTypeHistogram, true},
		{"invalid type", ChartType("invalid"), false},
		{"empty type", ChartType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateChartType(tt.chartType)
			if result != tt.expected {
				t.Errorf("ValidateChartType(%v) = %v, want %v", tt.chartType, result, tt.expected)
			}
		})
	}
}

func TestDashboard_TableName(t *testing.T) {
	dashboard := Dashboard{}
	// TableName returns schema-qualified name for proper multi-schema database organization
	expected := "reporting.dashboards"
	if dashboard.TableName() != expected {
		t.Errorf("TableName() = %v, want %v", dashboard.TableName(), expected)
	}
}

func TestDashboardWidget_TableName(t *testing.T) {
	widget := DashboardWidget{}
	// TableName returns schema-qualified name for proper multi-schema database organization
	expected := "reporting.dashboard_widgets"
	if widget.TableName() != expected {
		t.Errorf("TableName() = %v, want %v", widget.TableName(), expected)
	}
}

func TestDashboardWidget_EmptyJSONFields(t *testing.T) {
	widget := &DashboardWidget{}

	// Test empty JSON fields return zero values
	position := widget.GetPosition()
	if position.X != 0 || position.Y != 0 {
		t.Errorf("Empty position should return zero values, got %v", position)
	}

	size := widget.GetSize()
	if size.Width != 0 || size.Height != 0 {
		t.Errorf("Empty size should return zero values, got %v", size)
	}

	config := widget.GetChartConfig()
	if config.ChartType != "" {
		t.Errorf("Empty chart config should return zero values, got %v", config)
	}

	options := widget.GetDisplayOptions()
	if options.Title != "" {
		t.Errorf("Empty display options should return zero values, got %v", options)
	}
}