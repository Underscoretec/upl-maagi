# MAAGI Reporting Module - Architecture & API Documentation

## Table of Contents

1. [Overview](#overview)
2. [System Architecture](#system-architecture)
3. [Domain Model](#domain-model)
4. [API Design](#api-design)
5. [Technical Implementation](#technical-implementation)
6. [Data Sources & Aggregation](#data-sources--aggregation)
7. [Security & Access Control](#security--access-control)
8. [Caching & Performance](#caching--performance)
9. [Testing Strategy](#testing-strategy)
10. [Deployment & Monitoring](#deployment--monitoring)

## Overview

The MAAGI Reporting Module provides comprehensive business intelligence and analytics capabilities for real estate agencies. It aggregates data from all modules to generate insights, KPIs, and reports that help agencies make data-driven decisions.

### Key Features

- **Financial Reports**: Revenue, expenses, commission tracking, profit/loss analysis
- **Property Analytics**: Property performance, market trends, portfolio analysis
- **Listing Performance**: Sales velocity, listing effectiveness, conversion rates
- **Rental Analytics**: Occupancy rates, rent collection, tenant satisfaction
- **Maintenance Reports**: Work order analytics, contractor performance, cost analysis
- **User Activity**: Agent performance, client engagement, productivity metrics
- **Custom Reports**: User-defined reports with flexible parameters
- **Scheduled Reports**: Automated report generation and delivery
- **Data Export**: PDF, Excel, CSV export capabilities
- **Dashboard Widgets**: Real-time metrics for executive dashboards

### Business Value

- **Data-Driven Decisions**: Actionable insights from comprehensive analytics
- **Performance Monitoring**: Track KPIs across all business operations
- **Compliance Reporting**: Generate reports for regulatory requirements
- **Client Communications**: Professional reports for property owners and investors
- **Operational Efficiency**: Identify bottlenecks and optimization opportunities

## System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Presentation Layer                           │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Report Handler  │  │ Dashboard API   │  │ Export Handler  │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                    Application Layer                            │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Report Service  │  │ Dashboard Svc   │  │ Scheduler Svc   │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                     Domain Layer                                │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Report Models   │  │ Dashboard Models│  │ Export Models   │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                  Infrastructure Layer                           │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Report Repo     │  │ Data Aggregator │  │ Export Engine   │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### Module Structure

```
internal/modules/reporting/
├── application/
│   └── services/
│       ├── report_service.go           # Core reporting business logic
│       ├── dashboard_service.go        # Dashboard and widgets
│       ├── scheduler_service.go        # Automated report scheduling
│       └── export_service.go           # Report export functionality
├── domain/
│   ├── report.go                       # Report domain models
│   ├── dashboard.go                    # Dashboard domain models
│   ├── repository.go                   # Repository interfaces
│   ├── aggregation.go                  # Data aggregation models
│   └── export.go                       # Export-related models
├── infrastructure/
│   ├── repositories/
│   │   ├── postgres_report_repository.go    # PostgreSQL implementation
│   │   └── redis_cache_repository.go        # Caching layer
│   ├── aggregators/
│   │   ├── property_aggregator.go           # Property data aggregation
│   │   ├── financial_aggregator.go          # Financial data aggregation
│   │   ├── listing_aggregator.go            # Listing data aggregation
│   │   ├── rental_aggregator.go             # Rental data aggregation
│   │   └── maintenance_aggregator.go        # Maintenance data aggregation
│   └── exporters/
│       ├── pdf_exporter.go                  # PDF generation
│       ├── excel_exporter.go               # Excel generation
│       └── csv_exporter.go                 # CSV generation
├── presentation/
│   ├── handlers/
│   │   ├── report_handler.go               # HTTP handlers for reports
│   │   ├── dashboard_handler.go            # Dashboard API handlers
│   │   └── export_handler.go               # Export endpoint handlers
│   └── routes/
│       └── reporting_routes.go             # Route definitions
├── tests/
│   ├── unit/                               # Unit tests
│   ├── integration/                        # Integration tests
│   └── fixtures/                           # Test data and mocks
└── module.go                               # Module initialization
```

## Domain Model

### Core Entities

#### Report

```go
type Report struct {
    shared.AggregateRoot
    Name          string                 `json:"name" gorm:"not null"`
    Description   string                 `json:"description"`
    Type          ReportType            `json:"type" gorm:"not null"`
    Category      ReportCategory        `json:"category" gorm:"not null"`

    // Report Configuration
    Parameters    datatypes.JSON        `json:"parameters" gorm:"type:jsonb"`
    Filters       datatypes.JSON        `json:"filters" gorm:"type:jsonb"`
    Columns       datatypes.JSON        `json:"columns" gorm:"type:jsonb"`
    Sorting       datatypes.JSON        `json:"sorting" gorm:"type:jsonb"`

    // Data Sources
    DataSources   []string              `json:"data_sources" gorm:"type:jsonb"`

    // Scheduling
    IsScheduled   bool                  `json:"is_scheduled" gorm:"default:false"`
    Schedule      *ScheduleConfig       `json:"schedule,omitempty" gorm:"type:jsonb"`

    // Access Control
    Visibility    ReportVisibility      `json:"visibility" gorm:"default:'private'"`
    SharedWith    datatypes.JSON        `json:"shared_with" gorm:"type:jsonb"`

    // Metadata
    CreatedBy     shared.ID             `json:"created_by" gorm:"type:uuid;not null"`
    LastRunAt     *time.Time            `json:"last_run_at,omitempty"`
    NextRunAt     *time.Time            `json:"next_run_at,omitempty"`

    // Relationships
    Executions    []ReportExecution     `json:"executions,omitempty" gorm:"foreignKey:ReportID"`
}

type ReportType string
const (
    ReportTypeTabular    ReportType = "tabular"
    ReportTypeChart      ReportType = "chart"
    ReportTypeDashboard  ReportType = "dashboard"
    ReportTypeSummary    ReportType = "summary"
    ReportTypeCustom     ReportType = "custom"
)

type ReportCategory string
const (
    CategoryFinancial    ReportCategory = "financial"
    CategoryProperty     ReportCategory = "property"
    CategoryListing      ReportCategory = "listing"
    CategoryRental       ReportCategory = "rental"
    CategoryMaintenance  ReportCategory = "maintenance"
    CategoryUser         ReportCategory = "user"
    CategoryAnalytics    ReportCategory = "analytics"
    CategoryCompliance   ReportCategory = "compliance"
)

type ReportVisibility string
const (
    VisibilityPrivate    ReportVisibility = "private"
    VisibilityShared     ReportVisibility = "shared"
    VisibilityPublic     ReportVisibility = "public"
    VisibilityTenant     ReportVisibility = "tenant"
)
```

#### ReportExecution

```go
type ReportExecution struct {
    shared.Entity
    ReportID      shared.ID             `json:"report_id" gorm:"type:uuid;not null;index"`
    ExecutedBy    shared.ID             `json:"executed_by" gorm:"type:uuid;not null"`

    // Execution Details
    Status        ExecutionStatus       `json:"status" gorm:"default:'pending'"`
    StartedAt     time.Time            `json:"started_at" gorm:"autoCreateTime"`
    CompletedAt   *time.Time           `json:"completed_at,omitempty"`
    Duration      time.Duration        `json:"duration"`

    // Parameters used for this execution
    Parameters    datatypes.JSON       `json:"parameters" gorm:"type:jsonb"`
    Filters       datatypes.JSON       `json:"filters" gorm:"type:jsonb"`

    // Results
    ResultData    datatypes.JSON       `json:"result_data" gorm:"type:jsonb"`
    ResultCount   int64                `json:"result_count"`
    ResultSize    int64                `json:"result_size"` // in bytes

    // Output
    OutputFormat  ExportFormat         `json:"output_format"`
    OutputPath    string               `json:"output_path,omitempty"`
    OutputURL     string               `json:"output_url,omitempty"`

    // Error Handling
    ErrorMessage  string               `json:"error_message,omitempty"`
    ErrorDetails  datatypes.JSON       `json:"error_details,omitempty" gorm:"type:jsonb"`

    // Performance Metrics
    QueryTime     time.Duration        `json:"query_time"`
    ProcessTime   time.Duration        `json:"process_time"`
    ExportTime    time.Duration        `json:"export_time"`

    // Relationships
    Report        Report               `json:"report" gorm:"foreignKey:ReportID"`
}

type ExecutionStatus string
const (
    StatusPending     ExecutionStatus = "pending"
    StatusRunning     ExecutionStatus = "running"
    StatusCompleted   ExecutionStatus = "completed"
    StatusFailed      ExecutionStatus = "failed"
    StatusCancelled   ExecutionStatus = "cancelled"
)
```

#### Dashboard

```go
type Dashboard struct {
    shared.AggregateRoot
    Name          string                `json:"name" gorm:"not null"`
    Description   string                `json:"description"`
    Layout        DashboardLayout       `json:"layout" gorm:"type:jsonb"`

    // Widgets
    Widgets       []DashboardWidget     `json:"widgets" gorm:"foreignKey:DashboardID"`

    // Configuration
    RefreshInterval time.Duration       `json:"refresh_interval" gorm:"default:300000000000"` // 5 minutes
    IsPublic      bool                  `json:"is_public" gorm:"default:false"`

    // Access Control
    CreatedBy     shared.ID             `json:"created_by" gorm:"type:uuid;not null"`
    SharedWith    datatypes.JSON        `json:"shared_with" gorm:"type:jsonb"`

    // Metadata
    LastViewedAt  *time.Time            `json:"last_viewed_at,omitempty"`
    ViewCount     int64                 `json:"view_count" gorm:"default:0"`
}

type DashboardWidget struct {
    shared.Entity
    DashboardID   shared.ID             `json:"dashboard_id" gorm:"type:uuid;not null;index"`

    // Widget Configuration
    Name          string                `json:"name" gorm:"not null"`
    Type          WidgetType            `json:"type" gorm:"not null"`
    Position      WidgetPosition        `json:"position" gorm:"type:jsonb"`
    Size          WidgetSize            `json:"size" gorm:"type:jsonb"`

    // Data Configuration
    DataSource    string                `json:"data_source" gorm:"not null"`
    Query         datatypes.JSON        `json:"query" gorm:"type:jsonb"`
    Filters       datatypes.JSON        `json:"filters" gorm:"type:jsonb"`

    // Display Configuration
    ChartConfig   datatypes.JSON        `json:"chart_config" gorm:"type:jsonb"`
    DisplayOptions datatypes.JSON       `json:"display_options" gorm:"type:jsonb"`

    // Caching
    CacheEnabled  bool                  `json:"cache_enabled" gorm:"default:true"`
    CacheDuration time.Duration         `json:"cache_duration" gorm:"default:300000000000"`
    LastRefresh   *time.Time            `json:"last_refresh,omitempty"`

    // Relationships
    Dashboard     Dashboard             `json:"dashboard" gorm:"foreignKey:DashboardID"`
}

type WidgetType string
const (
    WidgetTypeMetric     WidgetType = "metric"
    WidgetTypeChart      WidgetType = "chart"
    WidgetTypeTable      WidgetType = "table"
    WidgetTypeMap        WidgetType = "map"
    WidgetTypeProgress   WidgetType = "progress"
    WidgetTypeGauge      WidgetType = "gauge"
    WidgetTypeList       WidgetType = "list"
    WidgetTypeCalendar   WidgetType = "calendar"
)
```

#### ReportTemplate

```go
type ReportTemplate struct {
    shared.AggregateRoot
    Name          string                `json:"name" gorm:"not null"`
    Description   string                `json:"description"`
    Category      ReportCategory        `json:"category" gorm:"not null"`

    // Template Configuration
    Template      datatypes.JSON        `json:"template" gorm:"type:jsonb"`
    DefaultParams datatypes.JSON        `json:"default_params" gorm:"type:jsonb"`

    // Metadata
    IsPublic      bool                  `json:"is_public" gorm:"default:false"`
    UsageCount    int64                 `json:"usage_count" gorm:"default:0"`
    CreatedBy     shared.ID             `json:"created_by" gorm:"type:uuid;not null"`

    // Validation
    Schema        datatypes.JSON        `json:"schema" gorm:"type:jsonb"`
    RequiredFields []string             `json:"required_fields" gorm:"type:jsonb"`
}
```

### Value Objects

#### ScheduleConfig

```go
type ScheduleConfig struct {
    Frequency     ScheduleFrequency     `json:"frequency"`
    Interval      int                   `json:"interval"`         // Every N units
    DaysOfWeek    []time.Weekday        `json:"days_of_week"`     // For weekly schedules
    DayOfMonth    int                   `json:"day_of_month"`     // For monthly schedules
    Time          string                `json:"time"`             // HH:MM format
    Timezone      string                `json:"timezone"`
    StartDate     *time.Time            `json:"start_date,omitempty"`
    EndDate       *time.Time            `json:"end_date,omitempty"`
}

type ScheduleFrequency string
const (
    FrequencyDaily    ScheduleFrequency = "daily"
    FrequencyWeekly   ScheduleFrequency = "weekly"
    FrequencyMonthly  ScheduleFrequency = "monthly"
    FrequencyQuarterly ScheduleFrequency = "quarterly"
    FrequencyYearly   ScheduleFrequency = "yearly"
)
```

#### DataAggregation

```go
type DataAggregation struct {
    Source        string                `json:"source"`           // table/view name
    Fields        []AggregationField    `json:"fields"`
    GroupBy       []string              `json:"group_by"`
    Filters       []AggregationFilter   `json:"filters"`
    Sorting       []SortCriteria        `json:"sorting"`
    Limit         int                   `json:"limit"`
    DateRange     *DateRange            `json:"date_range,omitempty"`
}

type AggregationField struct {
    Field         string                `json:"field"`
    Function      AggregationFunction   `json:"function"`
    Alias         string                `json:"alias"`
}

type AggregationFunction string
const (
    FunctionSum       AggregationFunction = "sum"
    FunctionCount     AggregationFunction = "count"
    FunctionAvg       AggregationFunction = "avg"
    FunctionMin       AggregationFunction = "min"
    FunctionMax       AggregationFunction = "max"
    FunctionCountDistinct AggregationFunction = "count_distinct"
)
```

## API Design

### REST Endpoints

#### Report Management

```http
GET    /api/v1/reports                    # List all reports
POST   /api/v1/reports                    # Create new report
GET    /api/v1/reports/{id}               # Get report details
PUT    /api/v1/reports/{id}               # Update report
DELETE /api/v1/reports/{id}               # Delete report
POST   /api/v1/reports/{id}/execute       # Execute report
GET    /api/v1/reports/{id}/executions    # Get execution history
GET    /api/v1/reports/{id}/executions/{execution_id}  # Get execution details

# Report Templates
GET    /api/v1/reports/templates          # List report templates
POST   /api/v1/reports/templates          # Create template
GET    /api/v1/reports/templates/{id}     # Get template
POST   /api/v1/reports/templates/{id}/use # Create report from template

# Scheduled Reports
GET    /api/v1/reports/scheduled          # List scheduled reports
POST   /api/v1/reports/{id}/schedule      # Schedule report
PUT    /api/v1/reports/{id}/schedule      # Update schedule
DELETE /api/v1/reports/{id}/schedule      # Remove schedule
```

#### Dashboard Management

```http
GET    /api/v1/dashboards                 # List dashboards
POST   /api/v1/dashboards                 # Create dashboard
GET    /api/v1/dashboards/{id}            # Get dashboard
PUT    /api/v1/dashboards/{id}            # Update dashboard
DELETE /api/v1/dashboards/{id}            # Delete dashboard

# Dashboard Widgets
GET    /api/v1/dashboards/{id}/widgets    # List widgets
POST   /api/v1/dashboards/{id}/widgets    # Add widget
PUT    /api/v1/dashboards/{id}/widgets/{widget_id}    # Update widget
DELETE /api/v1/dashboards/{id}/widgets/{widget_id}    # Remove widget
GET    /api/v1/dashboards/{id}/widgets/{widget_id}/data # Get widget data
```

#### Analytics & Data

```http
# Pre-built Analytics
GET    /api/v1/analytics/financial        # Financial analytics
GET    /api/v1/analytics/properties       # Property analytics
GET    /api/v1/analytics/listings         # Listing analytics
GET    /api/v1/analytics/rentals          # Rental analytics
GET    /api/v1/analytics/maintenance      # Maintenance analytics
GET    /api/v1/analytics/users            # User analytics

# Custom Analytics
POST   /api/v1/analytics/query            # Execute custom query
POST   /api/v1/analytics/aggregate        # Data aggregation
GET    /api/v1/analytics/sources          # Available data sources
GET    /api/v1/analytics/fields/{source}  # Available fields for source
```

#### Export & Download

```http
POST   /api/v1/reports/{id}/export        # Export report
GET    /api/v1/reports/{id}/export/{format} # Export in specific format
GET    /api/v1/reports/executions/{id}/download # Download execution result
GET    /api/v1/dashboards/{id}/export     # Export dashboard
```

### Request/Response Examples

#### Create Report Request

```json
{
  "name": "Monthly Property Revenue Report",
  "description": "Revenue analysis by property for monthly review",
  "type": "tabular",
  "category": "financial",
  "data_sources": ["properties", "financial_transactions", "listings"],
  "parameters": {
    "date_range": {
      "start_date": "2024-01-01",
      "end_date": "2024-01-31"
    },
    "property_types": ["apartment", "house"],
    "include_expenses": true
  },
  "filters": [
    {
      "field": "property.status",
      "operator": "eq",
      "value": "active"
    },
    {
      "field": "transaction.type",
      "operator": "in",
      "value": ["rent", "sale", "commission"]
    }
  ],
  "columns": [
    {
      "field": "property.title",
      "label": "Property Name",
      "type": "string"
    },
    {
      "field": "total_revenue",
      "label": "Total Revenue",
      "type": "currency",
      "aggregation": "sum"
    },
    {
      "field": "total_expenses",
      "label": "Total Expenses",
      "type": "currency",
      "aggregation": "sum"
    },
    {
      "field": "net_profit",
      "label": "Net Profit",
      "type": "currency",
      "calculated": "total_revenue - total_expenses"
    }
  ],
  "sorting": [
    {
      "field": "total_revenue",
      "direction": "desc"
    }
  ],
  "is_scheduled": false,
  "visibility": "shared",
  "shared_with": ["role:agent", "user:uuid-here"]
}
```

#### Execute Report Request

```json
{
  "parameters": {
    "date_range": {
      "start_date": "2024-02-01",
      "end_date": "2024-02-29"
    },
    "property_ids": ["uuid1", "uuid2"],
    "currency": "USD"
  },
  "output_format": "pdf",
  "delivery_method": "download"
}
```

#### Dashboard Widget Configuration

```json
{
  "name": "Total Revenue",
  "type": "metric",
  "position": { "x": 0, "y": 0 },
  "size": { "width": 4, "height": 2 },
  "data_source": "financial_analytics",
  "query": {
    "metric": "total_revenue",
    "date_range": "last_30_days",
    "filters": {
      "transaction_type": "revenue"
    }
  },
  "display_options": {
    "format": "currency",
    "show_change": true,
    "change_period": "previous_month",
    "color_scheme": "green"
  },
  "cache_enabled": true,
  "cache_duration": "5m"
}
```

## Technical Implementation

### Data Sources & Integration

#### Property Data Aggregation

```go
type PropertyAggregator struct {
    propertyRepo   property.Repository
    listingRepo    listing.Repository
    db            *gorm.DB
    logger        shared.Logger
}

func (a *PropertyAggregator) GetPropertyMetrics(ctx context.Context, filters PropertyFilters) (*PropertyMetrics, error) {
    // Aggregate property data with optimized queries
    query := a.buildPropertyQuery(filters)

    var metrics PropertyMetrics
    err := query.Select(`
        COUNT(*) as total_properties,
        AVG(total_area) as avg_area,
        AVG(CASE WHEN status = 'sold' THEN sale_price END) as avg_sale_price,
        SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END) as active_count,
        SUM(CASE WHEN status = 'sold' THEN 1 ELSE 0 END) as sold_count,
        SUM(CASE WHEN status = 'rented' THEN 1 ELSE 0 END) as rented_count
    `).Scan(&metrics).Error

    return &metrics, err
}
```

#### Financial Data Aggregation

```go
type FinancialAggregator struct {
    invoiceRepo    financial.InvoiceRepository
    paymentRepo    financial.PaymentRepository
    db            *gorm.DB
    logger        shared.Logger
}

func (a *FinancialAggregator) GetRevenueMetrics(ctx context.Context, dateRange DateRange) (*RevenueMetrics, error) {
    var metrics RevenueMetrics

    // Complex revenue aggregation query
    err := a.db.Raw(`
        SELECT
            SUM(CASE WHEN i.type = 'commission' THEN i.total_amount ELSE 0 END) as commission_revenue,
            SUM(CASE WHEN i.type = 'rent' THEN i.total_amount ELSE 0 END) as rental_revenue,
            SUM(CASE WHEN i.type = 'maintenance' THEN i.total_amount ELSE 0 END) as maintenance_revenue,
            SUM(i.total_amount) as total_revenue,
            COUNT(DISTINCT i.id) as invoice_count,
            AVG(i.total_amount) as avg_invoice_amount
        FROM invoices i
        WHERE i.created_at BETWEEN ? AND ?
        AND i.status = 'paid'
        AND i.tenant_id = ?
    `, dateRange.StartDate, dateRange.EndDate, filters.TenantID).Scan(&metrics).Error

    return &metrics, err
}
```

### Report Engine

#### SQL Query Builder

```go
type QueryBuilder struct {
    db     *gorm.DB
    logger shared.Logger
}

func (qb *QueryBuilder) BuildReportQuery(report *Report, params ReportParameters) (*gorm.DB, error) {
    // Start with base query
    query := qb.db.Table(report.PrimaryDataSource())

    // Apply joins based on data sources
    for _, source := range report.DataSources {
        query = qb.applyJoins(query, source)
    }

    // Apply filters
    for _, filter := range report.Filters {
        query = qb.applyFilter(query, filter, params)
    }

    // Apply date range filters
    if params.DateRange != nil {
        query = query.Where("created_at BETWEEN ? AND ?",
            params.DateRange.StartDate, params.DateRange.EndDate)
    }

    // Apply sorting
    for _, sort := range report.Sorting {
        query = query.Order(fmt.Sprintf("%s %s", sort.Field, sort.Direction))
    }

    return query, nil
}
```

#### Report Execution Engine

```go
type ReportExecutor struct {
    queryBuilder *QueryBuilder
    exporter     ExportService
    cacheRepo    CacheRepository
    logger       shared.Logger
}

func (re *ReportExecutor) ExecuteReport(ctx context.Context, report *Report, params ReportParameters) (*ReportExecution, error) {
    execution := &ReportExecution{
        ReportID:     report.ID,
        ExecutedBy:   params.UserID,
        Status:       StatusRunning,
        Parameters:   params,
        StartedAt:    time.Now(),
    }

    // Check cache first
    if params.UseCache {
        if cached := re.getCachedResult(report, params); cached != nil {
            return re.returnCachedResult(execution, cached)
        }
    }

    // Build and execute query
    query, err := re.queryBuilder.BuildReportQuery(report, params)
    if err != nil {
        return re.failExecution(execution, err)
    }

    // Execute query with timeout
    ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
    defer cancel()

    var results []map[string]interface{}
    queryStart := time.Now()
    err = query.WithContext(ctx).Find(&results).Error
    execution.QueryTime = time.Since(queryStart)

    if err != nil {
        return re.failExecution(execution, err)
    }

    // Process results
    processStart := time.Now()
    processedResults := re.processResults(results, report)
    execution.ProcessTime = time.Since(processStart)

    // Cache results if enabled
    if params.UseCache {
        re.cacheResults(report, params, processedResults)
    }

    execution.ResultData = processedResults
    execution.ResultCount = int64(len(results))
    execution.Status = StatusCompleted
    execution.CompletedAt = &time.Now()

    return execution, nil
}
```

### Export System

#### PDF Exporter

```go
type PDFExporter struct {
    templatePath string
    logger       shared.Logger
}

func (pe *PDFExporter) ExportReport(execution *ReportExecution, options ExportOptions) (string, error) {
    // Create PDF using a templating engine (e.g., go-pdf or html2pdf)
    pdf := pdf.New()

    // Add header with company branding
    pe.addHeader(pdf, execution.Report)

    // Add report title and metadata
    pe.addReportInfo(pdf, execution)

    // Add data table
    pe.addDataTable(pdf, execution.ResultData, execution.Report.Columns)

    // Add footer with generation info
    pe.addFooter(pdf, execution)

    // Save to file
    outputPath := fmt.Sprintf("reports/%s_%s.pdf",
        execution.ReportID, execution.ID)

    err := pdf.OutputFileAndClose(outputPath)
    return outputPath, err
}
```

#### Excel Exporter

```go
type ExcelExporter struct {
    logger shared.Logger
}

func (ee *ExcelExporter) ExportReport(execution *ReportExecution, options ExportOptions) (string, error) {
    file := excelize.NewFile()

    // Create worksheet
    sheetName := "Report Data"
    file.NewSheet(sheetName)

    // Add headers
    for i, column := range execution.Report.Columns {
        cell := fmt.Sprintf("%s1", ee.numberToLetters(i+1))
        file.SetCellValue(sheetName, cell, column.Label)
    }

    // Add data rows
    for rowIndex, row := range execution.ResultData {
        for colIndex, column := range execution.Report.Columns {
            cell := fmt.Sprintf("%s%d", ee.numberToLetters(colIndex+1), rowIndex+2)
            value := row[column.Field]
            file.SetCellValue(sheetName, cell, value)
        }
    }

    // Apply formatting
    ee.applyFormatting(file, sheetName, execution.Report.Columns)

    // Save file
    outputPath := fmt.Sprintf("reports/%s_%s.xlsx",
        execution.ReportID, execution.ID)

    err := file.SaveAs(outputPath)
    return outputPath, err
}
```

## Security & Access Control

### Role-Based Access

```go
type ReportAuthService struct {
    userRepo   user.Repository
    logger     shared.Logger
}

func (ras *ReportAuthService) CanAccessReport(ctx context.Context, userID shared.ID, report *Report) bool {
    // Check ownership
    if report.CreatedBy == userID {
        return true
    }

    // Check shared access
    if report.Visibility == VisibilityPublic {
        return true
    }

    if report.Visibility == VisibilityShared {
        return ras.isSharedWithUser(userID, report.SharedWith)
    }

    // Check role-based access
    user, err := ras.userRepo.GetByID(ctx, userID)
    if err != nil {
        return false
    }

    return ras.hasRequiredRole(user.Role, report.RequiredRoles)
}

func (ras *ReportAuthService) CanExecuteReport(ctx context.Context, userID shared.ID, report *Report) bool {
    // Execution may have stricter requirements than viewing
    if !ras.CanAccessReport(ctx, userID, report) {
        return false
    }

    // Check execution limits
    return ras.checkExecutionLimits(userID, report)
}
```

### Data Filtering

```go
type DataFilter struct {
    tenantRepo tenant.Repository
    logger     shared.Logger
}

func (df *DataFilter) ApplyTenantFiltering(query *gorm.DB, tenantID shared.ID) *gorm.DB {
    // Always filter by tenant
    return query.Where("tenant_id = ?", tenantID)
}

func (df *DataFilter) ApplyUserFiltering(query *gorm.DB, userID shared.ID, userRole string) *gorm.DB {
    // Apply user-specific filtering based on role
    switch userRole {
    case "agent":
        // Agents can see their own data and assigned properties
        return query.Where("created_by = ? OR assigned_to = ?", userID, userID)
    case "admin":
        // Admins can see all tenant data
        return query
    default:
        // Regular users can only see their own data
        return query.Where("created_by = ?", userID)
    }
}
```

## Caching & Performance

### Multi-Level Caching

```go
type ReportCacheService struct {
    redis      *redis.Client
    localCache *cache.Cache
    logger     shared.Logger
}

func (rcs *ReportCacheService) GetCachedReport(key string) (*ReportResult, error) {
    // Try local cache first (fastest)
    if result, found := rcs.localCache.Get(key); found {
        return result.(*ReportResult), nil
    }

    // Try Redis cache
    data, err := rcs.redis.Get(context.Background(), key).Result()
    if err == nil {
        var result ReportResult
        json.Unmarshal([]byte(data), &result)

        // Store in local cache
        rcs.localCache.Set(key, &result, 5*time.Minute)
        return &result, nil
    }

    return nil, errors.New("cache miss")
}

func (rcs *ReportCacheService) CacheReport(key string, result *ReportResult, ttl time.Duration) error {
    // Cache in Redis
    data, _ := json.Marshal(result)
    rcs.redis.Set(context.Background(), key, data, ttl)

    // Cache locally with shorter TTL
    localTTL := min(ttl, 10*time.Minute)
    rcs.localCache.Set(key, result, localTTL)

    return nil
}
```

### Query Optimization

```go
type QueryOptimizer struct {
    db     *gorm.DB
    logger shared.Logger
}

func (qo *QueryOptimizer) OptimizeReportQuery(query *gorm.DB, report *Report) *gorm.DB {
    // Add appropriate indexes hints
    query = qo.addIndexHints(query, report.DataSources)

    // Optimize joins
    query = qo.optimizeJoins(query, report.DataSources)

    // Add query timeout
    ctx, _ := context.WithTimeout(context.Background(), 5*time.Minute)
    query = query.WithContext(ctx)

    // Add LIMIT for large result sets
    if report.MaxRows > 0 {
        query = query.Limit(report.MaxRows)
    }

    return query
}
```

## Testing Strategy

### Unit Tests Structure

```go
// Test file: report_service_test.go
package services_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

type MockReportRepository struct {
    mock.Mock
}

func (m *MockReportRepository) Create(ctx context.Context, report *domain.Report) error {
    args := m.Called(ctx, report)
    return args.Error(0)
}

func TestReportService_CreateReport(t *testing.T) {
    // Arrange
    mockRepo := new(MockReportRepository)
    service := services.NewReportService(mockRepo, nil, nil)

    report := &domain.Report{
        Name:        "Test Report",
        Type:        domain.ReportTypeTabular,
        Category:    domain.CategoryFinancial,
        DataSources: []string{"properties", "financial"},
    }

    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Report")).Return(nil)

    // Act
    err := service.CreateReport(context.Background(), report)

    // Assert
    assert.NoError(t, err)
    assert.NotEmpty(t, report.ID)
    mockRepo.AssertExpectations(t)
}
```

### Integration Tests

```go
// Test file: report_integration_test.go
package integration_test

func TestReportExecutionIntegration(t *testing.T) {
    // Setup test database with sample data
    db := setupTestDB(t)
    defer cleanupTestDB(db)

    // Seed test data
    seedTestData(db)

    // Create report service
    service := createReportService(db)

    // Test report execution
    report := createTestReport()
    execution, err := service.ExecuteReport(context.Background(), report, defaultParams)

    assert.NoError(t, err)
    assert.Equal(t, domain.StatusCompleted, execution.Status)
    assert.Greater(t, execution.ResultCount, int64(0))
}
```

### Performance Tests

```go
func BenchmarkReportExecution(b *testing.B) {
    service := setupBenchmarkService()
    report := createLargeDataReport()

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        _, err := service.ExecuteReport(context.Background(), report, defaultParams)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## Deployment & Monitoring

### Performance Monitoring

```go
type ReportMetrics struct {
    ExecutionTime     prometheus.Histogram
    QueryTime         prometheus.Histogram
    CacheHitRate      prometheus.Counter
    ErrorRate         prometheus.Counter
    ActiveExecutions  prometheus.Gauge
}

func (rm *ReportMetrics) RecordExecution(execution *ReportExecution) {
    rm.ExecutionTime.Observe(execution.Duration.Seconds())
    rm.QueryTime.Observe(execution.QueryTime.Seconds())

    if execution.Status == StatusFailed {
        rm.ErrorRate.Inc()
    }
}
```

### Health Checks

```go
func (rs *ReportService) HealthCheck(ctx context.Context) error {
    // Check database connectivity
    if err := rs.db.Ping(); err != nil {
        return fmt.Errorf("database unhealthy: %w", err)
    }

    // Check cache connectivity
    if err := rs.cache.Ping(ctx); err != nil {
        return fmt.Errorf("cache unhealthy: %w", err)
    }

    // Check if any critical reports are failing
    if failedCount := rs.getFailedReportsCount(); failedCount > 10 {
        return fmt.Errorf("too many failed reports: %d", failedCount)
    }

    return nil
}
```

### Deployment Configuration

```yaml
# Kubernetes deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: maagi-reporting
spec:
  replicas: 3
  selector:
    matchLabels:
      app: maagi-reporting
  template:
    spec:
      containers:
        - name: reporting-service
          image: maagi/reporting:latest
          env:
            - name: DB_MAX_CONNECTIONS
              value: '100'
            - name: CACHE_TTL_DEFAULT
              value: '300s'
            - name: MAX_REPORT_EXECUTION_TIME
              value: '10m'
          resources:
            requests:
              memory: '1Gi'
              cpu: '500m'
            limits:
              memory: '2Gi'
              cpu: '1000m'
```

---

## Summary

The MAAGI Reporting Module provides:

1. **Comprehensive Reporting**: Financial, property, listing, rental, and maintenance reports
2. **Real-time Dashboards**: Interactive dashboards with customizable widgets
3. **Flexible Data Sources**: Cross-module data aggregation and analysis
4. **Multiple Export Formats**: PDF, Excel, CSV export capabilities
5. **Scheduled Reports**: Automated report generation and delivery
6. **Role-based Security**: Fine-grained access control and data filtering
7. **High Performance**: Multi-level caching and query optimization
8. **Extensible Architecture**: Plugin-based design for custom report types

This architecture supports both immediate business intelligence needs and future scalability requirements for enterprise-grade real estate management platforms.

---

**Document Version**: 1.0  
**Last Updated**: August 2025  
**Status**: Ready for Implementation
