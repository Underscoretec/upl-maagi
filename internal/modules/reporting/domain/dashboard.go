package domain

import (
	"encoding/json"
	"time"

	"maagi/internal/shared/domain"
)

// Dashboard represents a business intelligence dashboard
type Dashboard struct {
	domain.AggregateRoot
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Layout      json.RawMessage `json:"layout"`

	// Configuration
	RefreshInterval int64 `json:"refresh_interval"` // seconds
	IsPublic        bool  `json:"is_public"`

	// Access Control
	CreatedBy  domain.ID       `json:"created_by"`
	SharedWith json.RawMessage `json:"shared_with"`

	// Metadata
	LastViewedAt *time.Time `json:"last_viewed_at,omitempty"`
	ViewCount    int64      `json:"view_count"`

	// Relationships
	Widgets []DashboardWidget `json:"widgets,omitempty"`
}

// DashboardWidget represents a widget within a dashboard
type DashboardWidget struct {
	domain.Entity
	DashboardID domain.ID `json:"dashboard_id"`

	// Widget Configuration
	Name     string          `json:"name"`
	Type     WidgetType      `json:"type"`
	Position json.RawMessage `json:"position"`
	Size     json.RawMessage `json:"size"`

	// Data Configuration
	DataSource string          `json:"data_source"`
	Query      json.RawMessage `json:"query"`
	Filters    json.RawMessage `json:"filters"`

	// Display Configuration
	ChartConfig    json.RawMessage `json:"chart_config"`
	DisplayOptions json.RawMessage `json:"display_options"`

	// Caching
	CacheEnabled  bool       `json:"cache_enabled"`
	CacheDuration int64      `json:"cache_duration"` // seconds
	LastRefresh   *time.Time `json:"last_refresh,omitempty"`

	// Relationships
	Dashboard Dashboard `json:"dashboard"`
}

// WidgetType defines the type of dashboard widget
type WidgetType string

const (
	WidgetTypeMetric   WidgetType = "metric"
	WidgetTypeChart    WidgetType = "chart"
	WidgetTypeTable    WidgetType = "table"
	WidgetTypeMap      WidgetType = "map"
	WidgetTypeProgress WidgetType = "progress"
	WidgetTypeGauge    WidgetType = "gauge"
	WidgetTypeList     WidgetType = "list"
	WidgetTypeCalendar WidgetType = "calendar"
)

// DashboardLayout represents the layout configuration for a dashboard
type DashboardLayout struct {
	Columns int  `json:"columns"`
	Rows    int  `json:"rows"`
	Grid    bool `json:"grid"`
	Spacing int  `json:"spacing"`
}

// WidgetPosition represents the position of a widget in the dashboard
type WidgetPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// WidgetSize represents the size of a widget
type WidgetSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ChartConfiguration represents chart-specific configuration
type ChartConfiguration struct {
	ChartType      ChartType             `json:"chart_type"`
	XAxis          AxisConfiguration     `json:"x_axis"`
	YAxis          AxisConfiguration     `json:"y_axis"`
	Series         []SeriesConfiguration `json:"series"`
	Colors         []string              `json:"colors"`
	ShowLegend     bool                  `json:"show_legend"`
	ShowDataLabels bool                  `json:"show_data_labels"`
}

// ChartType defines the type of chart
type ChartType string

const (
	ChartTypeLine      ChartType = "line"
	ChartTypeBar       ChartType = "bar"
	ChartTypePie       ChartType = "pie"
	ChartTypeDonut     ChartType = "donut"
	ChartTypeArea      ChartType = "area"
	ChartTypeScatter   ChartType = "scatter"
	ChartTypeHistogram ChartType = "histogram"
)

// AxisConfiguration represents axis configuration for charts
type AxisConfiguration struct {
	Label    string   `json:"label"`
	Format   string   `json:"format"`
	ShowGrid bool     `json:"show_grid"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
}

// SeriesConfiguration represents a data series in a chart
type SeriesConfiguration struct {
	Name      string `json:"name"`
	DataField string `json:"data_field"`
	Color     string `json:"color"`
	Type      string `json:"type"`
}

// DisplayOptions represents general display options for widgets
type DisplayOptions struct {
	Title           string                 `json:"title"`
	ShowTitle       bool                   `json:"show_title"`
	BackgroundColor string                 `json:"background_color"`
	TextColor       string                 `json:"text_color"`
	FontSize        int                    `json:"font_size"`
	Border          bool                   `json:"border"`
	Shadow          bool                   `json:"shadow"`
	CustomCSS       string                 `json:"custom_css"`
	Formatting      map[string]interface{} `json:"formatting"`
}

// TableName returns the table name for GORM
func (Dashboard) TableName() string {
	return "reporting.dashboards"
}

// TableName returns the table name for GORM
func (DashboardWidget) TableName() string {
	return "reporting.dashboard_widgets"
}

// Business Methods

// CanBeViewedBy checks if a user can view this dashboard
func (d *Dashboard) CanBeViewedBy(userID domain.ID, userRole string) bool {
	// Owner can always view
	if d.CreatedBy == userID {
		return true
	}

	// Public dashboards can be viewed by anyone
	if d.IsPublic {
		return true
	}

	// Check if shared with user (simplified check)
	// In a real implementation, you'd parse the SharedWith JSON
	return userRole == "admin"
}

// IncrementViewCount increments the view count and updates last viewed time
func (d *Dashboard) IncrementViewCount() {
	d.ViewCount++
	now := time.Now()
	d.LastViewedAt = &now
}

// GetRefreshInterval returns the refresh interval as time.Duration
func (d *Dashboard) GetRefreshInterval() time.Duration {
	return time.Duration(d.RefreshInterval) * time.Second
}

// SetRefreshInterval sets the refresh interval from time.Duration
func (d *Dashboard) SetRefreshInterval(duration time.Duration) {
	d.RefreshInterval = int64(duration.Seconds())
}

// NeedsRefresh checks if the widget data needs to be refreshed
func (w *DashboardWidget) NeedsRefresh() bool {
	if !w.CacheEnabled {
		return true
	}

	if w.LastRefresh == nil {
		return true
	}

	cacheDuration := time.Duration(w.CacheDuration) * time.Second
	return time.Since(*w.LastRefresh) > cacheDuration
}

// MarkAsRefreshed updates the last refresh timestamp
func (w *DashboardWidget) MarkAsRefreshed() {
	now := time.Now()
	w.LastRefresh = &now
}

// GetCacheDuration returns the cache duration as time.Duration
func (w *DashboardWidget) GetCacheDuration() time.Duration {
	return time.Duration(w.CacheDuration) * time.Second
}

// SetCacheDuration sets the cache duration from time.Duration
func (w *DashboardWidget) SetCacheDuration(duration time.Duration) {
	w.CacheDuration = int64(duration.Seconds())
}

// IsValidPosition checks if the widget position is valid
func (w *DashboardWidget) IsValidPosition() bool {
	// Basic validation - position should be non-negative
	pos := w.GetPosition()
	return pos.X >= 0 && pos.Y >= 0
}

// IsValidSize checks if the widget size is valid
func (w *DashboardWidget) IsValidSize() bool {
	// Basic validation - size should be positive
	size := w.GetSize()
	return size.Width > 0 && size.Height > 0
}

// GetPosition returns the widget position
func (w *DashboardWidget) GetPosition() WidgetPosition {
	var pos WidgetPosition
	if w.Position != nil {
		json.Unmarshal(w.Position, &pos)
	}
	return pos
}

// SetPosition sets the widget position
func (w *DashboardWidget) SetPosition(pos WidgetPosition) error {
	jsonData, err := json.Marshal(pos)
	if err != nil {
		return err
	}
	w.Position = json.RawMessage(jsonData)
	return nil
}

// GetSize returns the widget size
func (w *DashboardWidget) GetSize() WidgetSize {
	var size WidgetSize
	if w.Size != nil {
		json.Unmarshal(w.Size, &size)
	}
	return size
}

// SetSize sets the widget size
func (w *DashboardWidget) SetSize(size WidgetSize) error {
	jsonData, err := json.Marshal(size)
	if err != nil {
		return err
	}
	w.Size = json.RawMessage(jsonData)
	return nil
}

// GetChartConfig returns the chart configuration
func (w *DashboardWidget) GetChartConfig() ChartConfiguration {
	var config ChartConfiguration
	if w.ChartConfig != nil {
		json.Unmarshal(w.ChartConfig, &config)
	}
	return config
}

// SetChartConfig sets the chart configuration
func (w *DashboardWidget) SetChartConfig(config ChartConfiguration) error {
	jsonData, err := json.Marshal(config)
	if err != nil {
		return err
	}
	w.ChartConfig = json.RawMessage(jsonData)
	return nil
}

// GetDisplayOptions returns the display options
func (w *DashboardWidget) GetDisplayOptions() DisplayOptions {
	var options DisplayOptions
	if w.DisplayOptions != nil {
		json.Unmarshal(w.DisplayOptions, &options)
	}
	return options
}

// SetDisplayOptions sets the display options
func (w *DashboardWidget) SetDisplayOptions(options DisplayOptions) error {
	jsonData, err := json.Marshal(options)
	if err != nil {
		return err
	}
	w.DisplayOptions = json.RawMessage(jsonData)
	return nil
}

// Validation

// ValidateWidgetType checks if the widget type is valid
func ValidateWidgetType(widgetType WidgetType) bool {
	switch widgetType {
	case WidgetTypeMetric, WidgetTypeChart, WidgetTypeTable, WidgetTypeMap, WidgetTypeProgress, WidgetTypeGauge, WidgetTypeList, WidgetTypeCalendar:
		return true
	default:
		return false
	}
}

// ValidateChartType checks if the chart type is valid
func ValidateChartType(chartType ChartType) bool {
	switch chartType {
	case ChartTypeLine, ChartTypeBar, ChartTypePie, ChartTypeDonut, ChartTypeArea, ChartTypeScatter, ChartTypeHistogram:
		return true
	default:
		return false
	}
}
