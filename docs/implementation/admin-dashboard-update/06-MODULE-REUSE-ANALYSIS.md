# Module Reuse Analysis for Admin Dashboard Enhancements

**Date:** September 30, 2025
**Purpose:** Identify existing modules that can be reused/extended for the 6-week admin dashboard implementation

---

## Executive Summary

MAAGI has a well-structured DDD architecture with **16 existing modules** that can be leveraged for the admin dashboard enhancements. This analysis identifies which modules can be **reused as-is**, which need **extension**, and what **new functionality** is required.

**Key Finding:** ~60% of required functionality already exists and can be reused with minimal changes.

---

## Module Inventory

### ✅ Fully Reusable Modules (Use As-Is)

#### 1. **Tenant Module** (`internal/modules/tenant/`)
**Current Capabilities:**
- ✅ Complete CRUD operations for tenants
- ✅ Express tenant creation (30-second provisioning)
- ✅ Onboarding state tracking
- ✅ Subscription management
- ✅ Status management (active, suspended, inactive, trial, onboarding)
- ✅ Bulk operations support (suspend, activate, delete)
- ✅ Search and filtering
- ✅ Statistics aggregation

**Domain Model:**
```go
type Tenant struct {
    domain.AggregateRoot
    Name            string
    Slug            string
    Domain          *string
    AgencyType      AgencyType
    AdminUserID     *domain.ID
    Status          TenantStatus          // active, suspended, inactive, onboarding, trial
    Subscription    Subscription
    OnboardingState OnboardingState
    Settings        TenantSettings
    CompanyInfo     CompanyInfo
    BillingInfo     BillingInfo
    PaymentMethods  []PaymentMethod
    Localization    Localization
    Branding        *Branding
    Integrations    []Integration
}
```

**Services:**
```go
type TenantService struct {
    CreateTenant(ctx, req)          *TenantDTO
    CreateTenantExpress(ctx, req)   *ExpressTenantResponse
    GetTenant(ctx, id)               *TenantDTO
    GetTenantByDomain(ctx, domain)   *TenantDTO
    UpdateTenant(ctx, id, req)       *TenantDTO
    ListTenants(ctx, page, limit)    *TenantListResponse
    SearchTenants(ctx, query, ...)   *TenantListResponse
    SuspendTenant(ctx, id, reason)   error
    ActivateTenant(ctx, id)          error
    DeleteTenant(ctx, id, reason)    error
    GetTenantStats(ctx)              map[string]interface{}
}
```

**Reuse Strategy:** ✅ **Use as-is for Phase 4 (Operational Excellence)**
- Bulk tenant operations
- Tenant lifecycle management
- Status transitions
- Search and filtering

**No Changes Needed** - API endpoints already expose all required functionality

---

#### 2. **User Module** (`internal/modules/user/`)
**Current Capabilities:**
- ✅ User CRUD operations
- ✅ Unified role-based access control (7 UI profiles)
- ✅ Permission management
- ✅ Department management
- ✅ Cross-tenant user queries
- ✅ Role assignment/revocation

**Reuse Strategy:** ✅ **Use as-is**
- Platform Admin role already implemented with cross-tenant access
- Permission checking working
- No changes needed for admin dashboard

---

#### 3. **Auth Module** (`internal/modules/auth/`)
**Current Capabilities:**
- ✅ JWT authentication
- ✅ Role-based authorization
- ✅ Permission checking
- ✅ Session management

**Reuse Strategy:** ✅ **Use as-is**
- All authentication needs already met
- Platform Admin authorization working

---

### 🔧 Modules Requiring Extension

#### 4. **Health Module** (`internal/modules/health/`)
**Current Capabilities:**
- ✅ Health metric recording
- ✅ Service health snapshots
- ✅ Threshold-based alerting
- ✅ Multi-metric aggregation
- ✅ Component health tracking
- ✅ Dependency status monitoring

**Domain Model:**
```go
type HealthMetric struct {
    domain.AggregateRoot
    ServiceName     string
    MetricType      MetricType        // counter, gauge, histogram, summary, uptime, latency, error_rate, throughput
    MetricName      string
    Value           float64
    Unit            string
    Labels          MetricLabels      // key-value tags
    Timestamp       time.Time
    Severity        Severity          // info, warning, critical, error
    Threshold       *ThresholdConfig  // alerting thresholds
    Status          HealthStatus      // healthy, warning, critical, unknown, degraded
    Message         string
    Details         MetricDetails     // source, module, component, environment
    RetentionPeriod time.Duration     // 90 days default
}

type ServiceHealthSnapshot struct {
    domain.AggregateRoot
    ServiceName        string
    OverallStatus      HealthStatus
    HealthScore        float64                   // 0-100
    ChecksTotal        int
    ChecksPassing      int
    ChecksWarning      int
    ChecksCritical     int
    Uptime             time.Duration
    LastHealthCheck    time.Time
    ComponentStatuses  []ComponentHealthStatus
    AlertsActive       []ActiveAlert
    PerformanceMetrics ServicePerformanceMetrics
    Dependencies       []DependencyStatus
}
```

**Missing Functionality for Phase 3:**
- ❌ Multi-dimensional tenant health scoring (performance, resources, activity, security, business)
- ❌ Historical health trending (24h, 7d, 30d)
- ❌ Predictive health insights
- ❌ Tenant-specific health aggregation

**Required Extensions:**

##### A. Enhanced Health Scoring Service
```go
// NEW: internal/modules/health/application/services/tenant_health_service.go
package services

type TenantHealthService struct {
    healthMetricRepo HealthMetricRepository
    tenantRepo       TenantRepository
    logger           domain.Logger
}

type DetailedHealthMetrics struct {
    TenantID   domain.ID

    // Multi-dimensional scoring (0-100 each)
    Performance      PerformanceMetrics  // 40% of overall score
    Resources        ResourceMetrics      // 25% of overall score
    UserActivity     UserActivityMetrics  // 20% of overall score
    Security         SecurityMetrics      // 10% of overall score
    Business         BusinessMetrics      // 5% of overall score

    OverallScore     int                  // 0-100
    OverallStatus    HealthStatus
    LastCalculated   time.Time
}

type PerformanceMetrics struct {
    AvgResponseTime    int     // ms
    APISuccessRate     float64 // 0-100%
    DatabaseQueryTime  int     // ms
    PageLoadSpeed      int     // ms
    Uptime30Days       float64 // 0-100%
    Score              int     // 0-100
}

type ResourceMetrics struct {
    StorageUsed        int64   // bytes
    StorageLimit       int64   // bytes
    StoragePercentage  float64 // 0-100%
    BandwidthUsed      int64   // bytes/day
    BandwidthLimit     int64   // bytes/day
    APICallsToday      int
    APICallsLimit      int
    Score              int     // 0-100
}

type UserActivityMetrics struct {
    ActiveUsersToday   int
    ActiveUsers7Days   int
    LoginFrequency     float64 // logins/day
    FeatureAdoption    float64 // 0-100%
    DataEntryRate      float64 // records/day
    Score              int     // 0-100
}

type SecurityMetrics struct {
    FailedLogins24h    int
    SuspiciousActivity int
    PasswordAge        int     // days since last change
    TwoFactorEnabled   bool
    LastSecurityScan   time.Time
    Score              int     // 0-100
}

type BusinessMetrics struct {
    PropertiesManaged  int
    TransactionsToday  int
    Revenue30Days      float64
    GrowthRate         float64 // % month-over-month
    Score              int     // 0-100
}

// Methods
func (s *TenantHealthService) CalculateDetailedHealth(ctx context.Context, tenantID domain.ID) (*DetailedHealthMetrics, error)
func (s *TenantHealthService) GetHealthTrend(ctx context.Context, tenantID domain.ID, period string) (*HealthTrendData, error)
func (s *TenantHealthService) GetPlatformHealthOverview(ctx context.Context) (*PlatformHealthSummary, error)
func (s *TenantHealthService) PredictHealthIssues(ctx context.Context, tenantID domain.ID) ([]PredictedIssue, error)
```

##### B. Health Trending Service
```go
// NEW: internal/modules/health/application/services/health_trend_service.go
package services

type HealthTrendService struct {
    healthMetricRepo HealthMetricRepository
    snapshotRepo     ServiceHealthSnapshotRepository
}

type HealthTrendData struct {
    TenantID     domain.ID
    Period       string           // "24h", "7d", "30d"
    DataPoints   []HealthDataPoint
    Trend        TrendDirection   // improving, stable, declining
    AverageScore float64
    MinScore     float64
    MaxScore     float64
}

type HealthDataPoint struct {
    Timestamp    time.Time
    OverallScore int
    Performance  int
    Resources    int
    Activity     int
    Security     int
    Business     int
}

func (s *HealthTrendService) GetTrend(ctx context.Context, tenantID domain.ID, period string) (*HealthTrendData, error)
func (s *HealthTrendService) GetPlatformTrends(ctx context.Context, period string) ([]HealthTrendData, error)
```

**Database Changes:**
```sql
-- NEW TABLE: Tenant health score history
CREATE TABLE IF NOT EXISTS health_management.tenant_health_scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Overall metrics
    overall_score INTEGER NOT NULL CHECK (overall_score >= 0 AND overall_score <= 100),
    overall_status VARCHAR(20) NOT NULL,

    -- Dimensional scores
    performance_score INTEGER CHECK (performance_score >= 0 AND performance_score <= 100),
    resource_score INTEGER CHECK (resource_score >= 0 AND resource_score <= 100),
    activity_score INTEGER CHECK (activity_score >= 0 AND activity_score <= 100),
    security_score INTEGER CHECK (security_score >= 0 AND security_score <= 100),
    business_score INTEGER CHECK (business_score >= 0 AND business_score <= 100),

    -- Detailed metrics (JSONB for flexibility)
    performance_details JSONB,
    resource_details JSONB,
    activity_details JSONB,
    security_details JSONB,
    business_details JSONB,

    -- Metadata
    calculated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    calculation_duration_ms INTEGER,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_tenant_health_scores_tenant (tenant_id),
    INDEX idx_tenant_health_scores_calculated_at (calculated_at DESC),
    INDEX idx_tenant_health_scores_overall_score (overall_score)
);

-- NEW TABLE: Platform-wide health aggregates
CREATE TABLE IF NOT EXISTS health_management.platform_health_aggregates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Aggregate metrics
    total_tenants INTEGER NOT NULL,
    healthy_tenants INTEGER NOT NULL,
    warning_tenants INTEGER NOT NULL,
    critical_tenants INTEGER NOT NULL,
    average_health_score FLOAT NOT NULL,

    -- Dimensional averages
    avg_performance_score FLOAT,
    avg_resource_score FLOAT,
    avg_activity_score FLOAT,
    avg_security_score FLOAT,
    avg_business_score FLOAT,

    -- Trends
    trend_direction VARCHAR(20), -- improving, stable, declining
    score_change_24h FLOAT,
    score_change_7d FLOAT,

    -- Snapshot time
    snapshot_time TIMESTAMP NOT NULL DEFAULT NOW(),

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

**Testing Requirements:**
```go
// internal/modules/health/integration_tests/tenant_health_integration_test.go
func TestTenantHealthService_CalculateDetailedHealth(t *testing.T)
func TestTenantHealthService_GetHealthTrend(t *testing.T)
func TestTenantHealthService_GetPlatformHealthOverview(t *testing.T)
func TestHealthTrendService_GetTrend_24Hours(t *testing.T)
func TestHealthTrendService_GetTrend_7Days(t *testing.T)
func TestHealthTrendService_GetTrend_30Days(t *testing.T)
func TestHealthTrendService_DetectTrendDirection(t *testing.T)
```

**Estimated Effort:** 1.5 weeks (Phase 3)

---

#### 5. **Reporting Module** (`internal/modules/reporting/`)
**Current Capabilities:**
- ✅ Report definition and execution
- ✅ Report templates
- ✅ Scheduled reports
- ✅ Multiple export formats (JSON, CSV, PDF, Excel)
- ✅ Report categories (financial, property, rental, maintenance, analytics, compliance)

**Domain Model:**
```go
type Report struct {
    domain.AggregateRoot
    Name          string
    Description   string
    Type          ReportType         // tabular, chart, dashboard, summary, custom
    Category      ReportCategory     // financial, property, rental, maintenance, analytics, compliance
    Parameters    datatypes.JSON
    Filters       datatypes.JSON
    Columns       datatypes.JSON
    Sorting       datatypes.JSON
    DataSources   datatypes.JSON
    IsScheduled   bool
    Schedule      datatypes.JSON
    Visibility    ReportVisibility   // private, shared, public, tenant
    SharedWith    datatypes.JSON
    MaxRows       int
    TimeoutSecs   int
    Executions    []ReportExecution
}
```

**Missing Functionality for Phase 3:**
- ❌ Platform-wide analytics dashboards
- ❌ Cross-tenant analytics aggregation
- ❌ Growth metrics (tenant adoption, usage trends)
- ❌ Performance analytics
- ❌ Compliance reporting templates

**Required Extensions:**

##### A. Platform Analytics Service
```go
// NEW: internal/modules/reporting/application/services/platform_analytics_service.go
package services

type PlatformAnalyticsService struct {
    reportService    ReportService
    tenantRepo       TenantRepository
    userRepo         UserRepository
    healthRepo       HealthMetricRepository
}

type PlatformGrowthMetrics struct {
    // Tenant metrics
    TotalTenants            int
    NewTenantsToday         int
    NewTenants7Days         int
    NewTenants30Days        int
    TenantGrowthRate        float64  // % month-over-month
    ChurnRate               float64  // % monthly churn

    // User metrics
    TotalUsers              int
    ActiveUsersToday        int
    ActiveUsers7Days        int
    ActiveUsers30Days       int
    AverageUsersPerTenant   float64

    // Subscription metrics
    TenantsByPlan           map[string]int  // "starter": 50, "pro": 30, "enterprise": 10
    MRR                     float64         // Monthly Recurring Revenue
    ARR                     float64         // Annual Recurring Revenue

    // Engagement metrics
    AverageSessionDuration  time.Duration
    DailyActiveUsers        int
    WeeklyActiveUsers       int
    MonthlyActiveUsers      int
    FeatureAdoptionRates    map[string]float64

    // Performance metrics
    AverageHealthScore      float64
    TenantsWithIssues       int
    AverageResponseTime     time.Duration
    APISuccessRate          float64
}

type UsageAnalytics struct {
    TenantID            domain.ID
    TenantName          string

    // Usage metrics
    ActiveUsers30Days   int
    LoginFrequency      float64  // logins/day
    DataVolume          int64    // bytes
    APICallsToday       int
    APICallsWeek        int
    APICallsMonth       int

    // Feature usage
    PropertiesCreated   int
    ListingsPublished   int
    TransactionsLogged  int
    ReportsGenerated    int

    // Engagement score
    EngagementScore     int      // 0-100
}

func (s *PlatformAnalyticsService) GetGrowthMetrics(ctx context.Context, period string) (*PlatformGrowthMetrics, error)
func (s *PlatformAnalyticsService) GetTopTenantsByUsage(ctx context.Context, limit int) ([]UsageAnalytics, error)
func (s *PlatformAnalyticsService) GetTenantUsageAnalytics(ctx context.Context, tenantID domain.ID) (*UsageAnalytics, error)
func (s *PlatformAnalyticsService) GetPlatformPerformanceMetrics(ctx context.Context) (*PerformanceMetrics, error)
func (s *PlatformAnalyticsService) GenerateTrendReport(ctx context.Context, metricType string, period string) (*TrendReport, error)
```

**Database Changes:**
```sql
-- NEW TABLE: Platform analytics snapshots
CREATE TABLE IF NOT EXISTS reporting.platform_analytics_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Tenant metrics
    total_tenants INTEGER NOT NULL,
    new_tenants_today INTEGER,
    new_tenants_7d INTEGER,
    new_tenants_30d INTEGER,
    tenant_growth_rate FLOAT,
    churn_rate FLOAT,

    -- User metrics
    total_users INTEGER NOT NULL,
    active_users_today INTEGER,
    active_users_7d INTEGER,
    active_users_30d INTEGER,
    avg_users_per_tenant FLOAT,

    -- Subscription metrics
    tenants_by_plan JSONB,
    mrr DECIMAL(12, 2),
    arr DECIMAL(12, 2),

    -- Engagement metrics
    avg_session_duration_ms BIGINT,
    daily_active_users INTEGER,
    weekly_active_users INTEGER,
    monthly_active_users INTEGER,
    feature_adoption_rates JSONB,

    -- Performance metrics
    avg_health_score FLOAT,
    tenants_with_issues INTEGER,
    avg_response_time_ms INTEGER,
    api_success_rate FLOAT,

    -- Snapshot metadata
    snapshot_time TIMESTAMP NOT NULL DEFAULT NOW(),
    calculation_duration_ms INTEGER,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_platform_analytics_snapshot_time (snapshot_time DESC)
);

-- NEW TABLE: Tenant usage analytics
CREATE TABLE IF NOT EXISTS reporting.tenant_usage_analytics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Usage metrics
    active_users_30d INTEGER,
    login_frequency FLOAT,
    data_volume_bytes BIGINT,
    api_calls_today INTEGER,
    api_calls_week INTEGER,
    api_calls_month INTEGER,

    -- Feature usage
    properties_created INTEGER,
    listings_published INTEGER,
    transactions_logged INTEGER,
    reports_generated INTEGER,
    feature_usage JSONB,

    -- Engagement
    engagement_score INTEGER CHECK (engagement_score >= 0 AND engagement_score <= 100),

    -- Snapshot time
    snapshot_date DATE NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_tenant_usage_tenant (tenant_id),
    INDEX idx_tenant_usage_snapshot_date (snapshot_date DESC),
    UNIQUE (tenant_id, snapshot_date)
);
```

**Testing Requirements:**
```go
// internal/modules/reporting/integration_tests/platform_analytics_integration_test.go
func TestPlatformAnalyticsService_GetGrowthMetrics(t *testing.T)
func TestPlatformAnalyticsService_GetTopTenantsByUsage(t *testing.T)
func TestPlatformAnalyticsService_GetTenantUsageAnalytics(t *testing.T)
func TestPlatformAnalyticsService_GenerateTrendReport(t *testing.T)
```

**Estimated Effort:** 1 week (Phase 3)

---

#### 6. **Audit Module** (`internal/modules/audit/`)
**Current Capabilities:**
- ✅ Audit log recording
- ✅ Event enrichment
- ✅ Audit log validation
- ✅ Query and filtering

**Missing Functionality for Phase 5:**
- ❌ Compliance reporting
- ❌ Custom role permission analysis
- ❌ Cross-tenant security monitoring
- ❌ Risk scoring

**Required Extensions:**

##### A. Compliance Service
```go
// NEW: internal/modules/audit/application/services/compliance_service.go
package services

type ComplianceService struct {
    auditRepo  AuditRepository
    userRepo   UserRepository
    tenantRepo TenantRepository
}

type ComplianceReport struct {
    TenantID          domain.ID
    ReportPeriod      string           // "daily", "weekly", "monthly"
    StartDate         time.Time
    EndDate           time.Time

    // Compliance metrics
    ComplianceScore   int              // 0-100
    Status            ComplianceStatus // compliant, at_risk, non_compliant

    // Checks
    DataAccessLogs    ComplianceCheck
    UserAuthentication ComplianceCheck
    PermissionChanges ComplianceCheck
    DataRetention     ComplianceCheck
    PrivacyCompliance ComplianceCheck

    // Violations
    Violations        []ComplianceViolation

    // Recommendations
    Recommendations   []string
}

type ComplianceCheck struct {
    Name          string
    Status        ComplianceStatus
    PassedChecks  int
    TotalChecks   int
    Details       string
}

type ComplianceViolation struct {
    ViolationType string
    Severity      string
    Description   string
    OccurredAt    time.Time
    UserID        domain.ID
    ResourceID    domain.ID
}

func (s *ComplianceService) GenerateComplianceReport(ctx context.Context, tenantID domain.ID, period string) (*ComplianceReport, error)
func (s *ComplianceService) GetComplianceScore(ctx context.Context, tenantID domain.ID) (int, error)
func (s *ComplianceService) DetectViolations(ctx context.Context, tenantID domain.ID, period string) ([]ComplianceViolation, error)
```

##### B. Security Monitoring Service
```go
// NEW: internal/modules/audit/application/services/security_monitoring_service.go
package services

type SecurityMonitoringService struct {
    auditRepo  AuditRepository
    userRepo   UserRepository
    roleRepo   RoleRepository
}

type SecurityRiskAssessment struct {
    TenantID        domain.ID
    RiskScore       int              // 0-100 (0 = no risk, 100 = critical)
    RiskLevel       RiskLevel        // low, medium, high, critical

    // Risk factors
    CustomRoleRisks      []CustomRoleRisk
    PermissionAnomalies  []PermissionAnomaly
    SuspiciousActivities []SuspiciousActivity
    AccessViolations     []AccessViolation

    // Recommendations
    Recommendations []SecurityRecommendation

    LastAssessed    time.Time
}

type CustomRoleRisk struct {
    RoleID        domain.ID
    RoleName      string
    RiskScore     int
    RiskFactors   []string
    Permissions   []string
    UsersAffected int
}

type PermissionAnomaly struct {
    UserID        domain.ID
    AnomalyType   string
    Description   string
    DetectedAt    time.Time
    Severity      string
}

func (s *SecurityMonitoringService) AssessSecurityRisk(ctx context.Context, tenantID domain.ID) (*SecurityRiskAssessment, error)
func (s *SecurityMonitoringService) AnalyzeCustomRolePermissions(ctx context.Context, roleID domain.ID) (*CustomRoleRisk, error)
func (s *SecurityMonitoringService) DetectPermissionAnomalies(ctx context.Context, tenantID domain.ID) ([]PermissionAnomaly, error)
func (s *SecurityMonitoringService) GetCrossTenantSecurityOverview(ctx context.Context) (*PlatformSecurityOverview, error)
```

**Database Changes:**
```sql
-- NEW TABLE: Compliance reports
CREATE TABLE IF NOT EXISTS audit_management.compliance_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Report metadata
    report_period VARCHAR(20) NOT NULL,
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NOT NULL,

    -- Compliance metrics
    compliance_score INTEGER CHECK (compliance_score >= 0 AND compliance_score <= 100),
    status VARCHAR(20) NOT NULL,

    -- Check results
    data_access_logs JSONB,
    user_authentication JSONB,
    permission_changes JSONB,
    data_retention JSONB,
    privacy_compliance JSONB,

    -- Violations and recommendations
    violations JSONB,
    recommendations JSONB,

    -- Metadata
    generated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    generated_by UUID,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_compliance_reports_tenant (tenant_id),
    INDEX idx_compliance_reports_generated_at (generated_at DESC),
    INDEX idx_compliance_reports_status (status)
);

-- NEW TABLE: Security risk assessments
CREATE TABLE IF NOT EXISTS audit_management.security_risk_assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Risk metrics
    risk_score INTEGER CHECK (risk_score >= 0 AND risk_score <= 100),
    risk_level VARCHAR(20) NOT NULL,

    -- Risk details
    custom_role_risks JSONB,
    permission_anomalies JSONB,
    suspicious_activities JSONB,
    access_violations JSONB,

    -- Recommendations
    recommendations JSONB,

    -- Assessment metadata
    assessed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    assessed_by UUID,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_security_risk_tenant (tenant_id),
    INDEX idx_security_risk_assessed_at (assessed_at DESC),
    INDEX idx_security_risk_level (risk_level)
);
```

**Testing Requirements:**
```go
// internal/modules/audit/integration_tests/compliance_integration_test.go
func TestComplianceService_GenerateComplianceReport(t *testing.T)
func TestComplianceService_DetectViolations(t *testing.T)
func TestSecurityMonitoringService_AssessSecurityRisk(t *testing.T)
func TestSecurityMonitoringService_AnalyzeCustomRolePermissions(t *testing.T)
func TestSecurityMonitoringService_GetCrossTenantSecurityOverview(t *testing.T)
```

**Estimated Effort:** 1.5 weeks (Phase 5)

---

### ❌ New Functionality Required

#### 7. **Bulk Operations Module** (NEW)
**Purpose:** Platform Admin bulk operations on multiple tenants

**Required for Phase 4 (Operational Excellence)**

```go
// NEW: internal/modules/operations/domain/bulk_operation.go
package domain

type BulkOperation struct {
    domain.AggregateRoot
    OperationType    BulkOperationType
    TargetTenants    []domain.ID
    Parameters       map[string]interface{}
    Status           BulkOperationStatus
    ProgressPercent  float64
    TotalItems       int
    ProcessedItems   int
    SucceededItems   int
    FailedItems      int
    StartedAt        time.Time
    CompletedAt      *time.Time
    Results          []BulkOperationResult
    Errors           []BulkOperationError
}

type BulkOperationType string

const (
    BulkOpSuspend          BulkOperationType = "suspend"
    BulkOpActivate         BulkOperationType = "activate"
    BulkOpDelete           BulkOperationType = "delete"
    BulkOpUpdatePlan       BulkOperationType = "update_plan"
    BulkOpSendNotification BulkOperationType = "send_notification"
    BulkOpResetPassword    BulkOperationType = "reset_password"
    BulkOpExportData       BulkOperationType = "export_data"
)

type BulkOperationStatus string

const (
    BulkOpStatusPending   BulkOperationStatus = "pending"
    BulkOpStatusRunning   BulkOperationStatus = "running"
    BulkOpStatusCompleted BulkOperationStatus = "completed"
    BulkOpStatusFailed    BulkOperationStatus = "failed"
    BulkOpStatusCancelled BulkOperationStatus = "cancelled"
)

type BulkOperationResult struct {
    TenantID   domain.ID
    Status     string
    Message    string
    ProcessedAt time.Time
}

type BulkOperationError struct {
    TenantID    domain.ID
    ErrorCode   string
    ErrorMessage string
    OccurredAt  time.Time
}
```

```go
// NEW: internal/modules/operations/application/services/bulk_operation_service.go
package services

type BulkOperationService struct {
    tenantRepo TenantRepository
    eventBus   domain.EventBus
    logger     domain.Logger
}

type BulkOperationRequest struct {
    OperationType BulkOperationType
    TenantIDs     []domain.ID
    Parameters    map[string]interface{}
    DryRun        bool
}

type BulkOperationResponse struct {
    OperationID     domain.ID
    Status          BulkOperationStatus
    ProgressPercent float64
    TotalItems      int
    ProcessedItems  int
    SucceededItems  int
    FailedItems     int
    EstimatedTimeRemaining time.Duration
}

func (s *BulkOperationService) ExecuteBulkOperation(ctx context.Context, req BulkOperationRequest) (*BulkOperationResponse, error)
func (s *BulkOperationService) GetOperationStatus(ctx context.Context, operationID domain.ID) (*BulkOperationResponse, error)
func (s *BulkOperationService) CancelOperation(ctx context.Context, operationID domain.ID) error
func (s *BulkOperationService) GetOperationResults(ctx context.Context, operationID domain.ID) ([]BulkOperationResult, error)

// Specific bulk operations
func (s *BulkOperationService) BulkSuspendTenants(ctx context.Context, tenantIDs []domain.ID, reason string) (*BulkOperationResponse, error)
func (s *BulkOperationService) BulkActivateTenants(ctx context.Context, tenantIDs []domain.ID) (*BulkOperationResponse, error)
func (s *BulkOperationService) BulkUpdateSubscriptionPlans(ctx context.Context, tenantIDs []domain.ID, newPlan string) (*BulkOperationResponse, error)
func (s *BulkOperationService) BulkSendNotifications(ctx context.Context, tenantIDs []domain.ID, message string) (*BulkOperationResponse, error)
```

**Database Changes:**
```sql
-- NEW SCHEMA: Operations management
CREATE SCHEMA IF NOT EXISTS operations_management;

-- NEW TABLE: Bulk operations
CREATE TABLE IF NOT EXISTS operations_management.bulk_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),

    -- Operation details
    operation_type VARCHAR(50) NOT NULL,
    target_tenants UUID[] NOT NULL,
    parameters JSONB,

    -- Status tracking
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    progress_percent FLOAT DEFAULT 0,

    -- Counts
    total_items INTEGER NOT NULL,
    processed_items INTEGER DEFAULT 0,
    succeeded_items INTEGER DEFAULT 0,
    failed_items INTEGER DEFAULT 0,

    -- Timing
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    estimated_completion_at TIMESTAMP,

    -- Results
    results JSONB,
    errors JSONB,

    -- Metadata
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_bulk_operations_status (status),
    INDEX idx_bulk_operations_created_at (created_at DESC),
    INDEX idx_bulk_operations_operation_type (operation_type)
);
```

**Testing Requirements:**
```go
// internal/modules/operations/integration_tests/bulk_operation_integration_test.go
func TestBulkOperationService_BulkSuspendTenants(t *testing.T)
func TestBulkOperationService_BulkActivateTenants(t *testing.T)
func TestBulkOperationService_BulkUpdateSubscriptionPlans(t *testing.T)
func TestBulkOperationService_GetOperationStatus(t *testing.T)
func TestBulkOperationService_CancelOperation(t *testing.T)
func TestBulkOperationService_ExecuteConcurrentOperations(t *testing.T)
```

**Estimated Effort:** 1 week (Phase 4)

---

#### 8. **System Maintenance Module** (NEW)
**Purpose:** Automated maintenance tasks and anomaly detection

**Required for Phase 4 (Operational Excellence)**

```go
// NEW: internal/modules/operations/application/services/system_maintenance_service.go
package services

type SystemMaintenanceService struct {
    tenantRepo  TenantRepository
    userRepo    UserRepository
    healthRepo  HealthMetricRepository
    auditRepo   AuditRepository
    logger      domain.Logger
}

type MaintenanceTask struct {
    TaskID          domain.ID
    TaskType        MaintenanceTaskType
    Schedule        string           // cron expression
    LastRun         *time.Time
    NextRun         time.Time
    Status          TaskStatus
    Configuration   map[string]interface{}
}

type MaintenanceTaskType string

const (
    TaskTypeCleanupLogs          MaintenanceTaskType = "cleanup_logs"
    TaskTypeArchiveOldData       MaintenanceTaskType = "archive_old_data"
    TaskTypeCompactDatabase      MaintenanceTaskType = "compact_database"
    TaskTypeHealthCheck          MaintenanceTaskType = "health_check"
    TaskTypeBackup               MaintenanceTaskType = "backup"
    TaskTypeIndexOptimization    MaintenanceTaskType = "index_optimization"
)

type AnomalyDetection struct {
    AnomalyID       domain.ID
    AnomalyType     AnomalyType
    TenantID        *domain.ID
    Severity        Severity
    DetectedAt      time.Time
    Description     string
    Metrics         map[string]float64
    Recommendation  string
}

type AnomalyType string

const (
    AnomalyTypeUsageSpike        AnomalyType = "usage_spike"
    AnomalyTypePerformanceDrop   AnomalyType = "performance_drop"
    AnomalyTypeErrorRateIncrease AnomalyType = "error_rate_increase"
    AnomalyTypeStorageExhaustion AnomalyType = "storage_exhaustion"
    AnomalyTypeInactiveAccount   AnomalyType = "inactive_account"
)

func (s *SystemMaintenanceService) ScheduleMaintenanceTask(ctx context.Context, task MaintenanceTask) error
func (s *SystemMaintenanceService) ExecuteMaintenanceTask(ctx context.Context, taskID domain.ID) error
func (s *SystemMaintenanceService) GetScheduledTasks(ctx context.Context) ([]MaintenanceTask, error)
func (s *SystemMaintenanceService) DetectAnomalies(ctx context.Context) ([]AnomalyDetection, error)
func (s *SystemMaintenanceService) GetSystemHealthReport(ctx context.Context) (*SystemHealthReport, error)
```

**Database Changes:**
```sql
-- NEW TABLE: Maintenance tasks
CREATE TABLE IF NOT EXISTS operations_management.maintenance_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Task details
    task_type VARCHAR(50) NOT NULL,
    schedule VARCHAR(100) NOT NULL,  -- cron expression
    configuration JSONB,

    -- Status
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    last_run TIMESTAMP,
    next_run TIMESTAMP NOT NULL,
    last_duration_ms INTEGER,

    -- Results
    last_result JSONB,
    error_count INTEGER DEFAULT 0,

    -- Metadata
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_maintenance_tasks_next_run (next_run),
    INDEX idx_maintenance_tasks_status (status)
);

-- NEW TABLE: System anomalies
CREATE TABLE IF NOT EXISTS operations_management.system_anomalies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Anomaly details
    anomaly_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    description TEXT NOT NULL,
    metrics JSONB,
    recommendation TEXT,

    -- Resolution
    resolved BOOLEAN DEFAULT FALSE,
    resolved_at TIMESTAMP,
    resolved_by UUID,
    resolution_notes TEXT,

    -- Metadata
    detected_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    INDEX idx_system_anomalies_tenant (tenant_id),
    INDEX idx_system_anomalies_detected_at (detected_at DESC),
    INDEX idx_system_anomalies_resolved (resolved),
    INDEX idx_system_anomalies_severity (severity)
);
```

**Testing Requirements:**
```go
// internal/modules/operations/integration_tests/system_maintenance_integration_test.go
func TestSystemMaintenanceService_ScheduleMaintenanceTask(t *testing.T)
func TestSystemMaintenanceService_ExecuteMaintenanceTask(t *testing.T)
func TestSystemMaintenanceService_DetectAnomalies(t *testing.T)
func TestSystemMaintenanceService_GetSystemHealthReport(t *testing.T)
```

**Estimated Effort:** 1 week (Phase 4)

---

## Module Reuse Summary

### Quantitative Analysis

| Module | Reuse Status | Effort Required | Implementation Phase |
|--------|-------------|-----------------|---------------------|
| **Tenant** | ✅ Use as-is | 0 days | Phase 4 |
| **User** | ✅ Use as-is | 0 days | Phase 5 |
| **Auth** | ✅ Use as-is | 0 days | All phases |
| **Health** | 🔧 Extend | 7-8 days | Phase 3 |
| **Reporting** | 🔧 Extend | 5-6 days | Phase 3 |
| **Audit** | 🔧 Extend | 7-8 days | Phase 5 |
| **Operations (Bulk)** | ❌ New module | 5-6 days | Phase 4 |
| **Operations (Maintenance)** | ❌ New module | 5-6 days | Phase 4 |

### Reuse Percentage
- **Fully reusable:** 30% (3 modules out of 10 required capabilities)
- **Requires extension:** 30% (3 modules)
- **New development:** 40% (4 new services/modules)

---

## API Endpoint Mapping

### Existing Endpoints (Ready to Use)

#### Tenant Operations
- ✅ `GET /api/v1/platform-admin/tenants` - List all tenants
- ✅ `GET /api/v1/platform-admin/tenants/:id` - Get tenant details
- ✅ `POST /api/v1/platform-admin/tenants/express` - Create tenant (express)
- ✅ `PATCH /api/v1/platform-admin/tenants/:id` - Update tenant
- ✅ `POST /api/v1/platform-admin/tenants/:id/suspend` - Suspend tenant
- ✅ `POST /api/v1/platform-admin/tenants/:id/activate` - Activate tenant
- ✅ `DELETE /api/v1/platform-admin/tenants/:id` - Delete tenant
- ✅ `GET /api/v1/platform-admin/tenants/stats` - Get tenant statistics
- ✅ `GET /api/v1/platform-admin/tenants/search?q=` - Search tenants

### New Endpoints Required

#### Enhanced Health Monitoring (Phase 3)
- ❌ `GET /api/v1/health/tenants/:id/detailed` - Detailed health metrics
- ❌ `GET /api/v1/health/tenants/:id/trend?period=7d` - Health trend
- ❌ `GET /api/v1/health/platform/overview` - Platform health overview
- ❌ `GET /api/v1/health/tenants/:id/predictions` - Predicted issues

#### Platform Analytics (Phase 3)
- ❌ `GET /api/v1/analytics/platform/growth?period=30d` - Growth metrics
- ❌ `GET /api/v1/analytics/platform/top-tenants?limit=10` - Top tenants by usage
- ❌ `GET /api/v1/analytics/tenants/:id/usage` - Tenant usage analytics
- ❌ `GET /api/v1/analytics/platform/performance` - Platform performance metrics
- ❌ `GET /api/v1/analytics/platform/trends?metric=health&period=30d` - Trend reports

#### Bulk Operations (Phase 4)
- ❌ `POST /api/v1/tenants/bulk/suspend` - Bulk suspend tenants
- ❌ `POST /api/v1/tenants/bulk/activate` - Bulk activate tenants
- ❌ `POST /api/v1/tenants/bulk/update-plan` - Bulk update subscription plans
- ❌ `POST /api/v1/tenants/bulk/send-notification` - Bulk send notifications
- ❌ `GET /api/v1/tenants/bulk/operations/:id` - Get operation status
- ❌ `GET /api/v1/tenants/bulk/operations/:id/results` - Get operation results
- ❌ `DELETE /api/v1/tenants/bulk/operations/:id` - Cancel operation

#### System Maintenance (Phase 4)
- ❌ `GET /api/v1/maintenance/tasks` - Get scheduled tasks
- ❌ `POST /api/v1/maintenance/tasks` - Schedule maintenance task
- ❌ `POST /api/v1/maintenance/tasks/:id/execute` - Execute task
- ❌ `GET /api/v1/maintenance/anomalies` - Get detected anomalies
- ❌ `GET /api/v1/maintenance/system-health` - System health report

#### Security & Compliance (Phase 5)
- ❌ `GET /api/v1/compliance/reports/:tenantId?period=monthly` - Compliance report
- ❌ `GET /api/v1/compliance/score/:tenantId` - Compliance score
- ❌ `GET /api/v1/security/risk-assessment/:tenantId` - Security risk assessment
- ❌ `GET /api/v1/security/role-analysis/:roleId` - Custom role analysis
- ❌ `GET /api/v1/security/platform/overview` - Platform security overview
- ❌ `GET /api/v1/security/anomalies/:tenantId` - Permission anomalies

---

## Testing Strategy

### Unit Tests
**Coverage Target:** 80%+

```go
// Example unit test structure
internal/modules/health/application/services/tenant_health_service_test.go
internal/modules/health/application/services/health_trend_service_test.go
internal/modules/reporting/application/services/platform_analytics_service_test.go
internal/modules/audit/application/services/compliance_service_test.go
internal/modules/audit/application/services/security_monitoring_service_test.go
internal/modules/operations/application/services/bulk_operation_service_test.go
internal/modules/operations/application/services/system_maintenance_service_test.go
```

### Integration Tests
**Coverage Target:** 70%+

```go
// Example integration test structure
internal/modules/health/integration_tests/tenant_health_integration_test.go
internal/modules/reporting/integration_tests/platform_analytics_integration_test.go
internal/modules/audit/integration_tests/compliance_integration_test.go
internal/modules/operations/integration_tests/bulk_operation_integration_test.go
```

### API Tests
**Coverage Target:** 100% of new endpoints

```bash
# Example API test command
make test-api

# Run specific API test suite
go test -v ./test/api/platform_admin_test.go
```

---

## Database Migration Strategy

### Migration File Naming Convention
```
20250930000001_add_tenant_health_scores.sql
20250930000002_add_platform_analytics_snapshots.sql
20250930000003_add_compliance_reports.sql
20250930000004_add_operations_schema.sql
20250930000005_add_maintenance_tasks.sql
```

### Migration Order
1. **Phase 3 Migrations:**
   - Tenant health scores table
   - Platform analytics snapshots
   - Tenant usage analytics

2. **Phase 4 Migrations:**
   - Operations schema
   - Bulk operations table
   - Maintenance tasks table
   - System anomalies table

3. **Phase 5 Migrations:**
   - Compliance reports table
   - Security risk assessments table

### Rollback Strategy
- Each migration includes `DOWN` section for rollback
- Test migrations on staging environment first
- Maintain database backups before applying migrations

---

## Performance Considerations

### Database Query Optimization
1. **Add indexes** for frequently queried columns:
   - `tenant_id` (all new tables)
   - `snapshot_time`, `calculated_at` (time-series data)
   - `status`, `risk_level`, `severity` (filterable fields)

2. **Use database views** for complex aggregations:
   ```sql
   CREATE VIEW reporting.platform_health_summary AS
   SELECT
       COUNT(*) as total_tenants,
       AVG(overall_score) as avg_health_score,
       SUM(CASE WHEN overall_status = 'healthy' THEN 1 ELSE 0 END) as healthy_tenants
   FROM health_management.tenant_health_scores
   WHERE calculated_at >= NOW() - INTERVAL '24 hours';
   ```

3. **Implement caching** for expensive queries:
   - Cache platform-wide statistics (TTL: 5 minutes)
   - Cache tenant health scores (TTL: 1 minute)
   - Cache analytics snapshots (TTL: 15 minutes)

### Async Processing
1. **Use NATS JetStream** for:
   - Bulk operation execution
   - Health score calculation
   - Analytics aggregation
   - Compliance report generation

2. **Implement job queue** for long-running tasks:
   ```go
   type JobQueue interface {
       EnqueueBulkOperation(ctx context.Context, operation BulkOperation) error
       EnqueueHealthCalculation(ctx context.Context, tenantID domain.ID) error
       EnqueueAnalyticsSnapshot(ctx context.Context) error
   }
   ```

---

## Frontend Integration Points

### Vue.js Components (Existing)
- ✅ `TenantOperationsCenterView.vue` - Main dashboard
- ✅ `ExpressTenantCreationModal.vue` - Tenant creation
- ✅ `TenantHealthDashboard.vue` - Basic health monitoring

### New Vue.js Components Required
- ❌ `DetailedHealthMetricsCard.vue` - Multi-dimensional health display
- ❌ `HealthTrendChart.vue` - 24h/7d/30d trend visualization
- ❌ `PlatformAnalyticsDashboard.vue` - Growth and usage analytics
- ❌ `BulkOperationsModal.vue` - Enhanced bulk operations UI
- ❌ `SystemMaintenancePanel.vue` - Maintenance tasks management
- ❌ `ComplianceReportViewer.vue` - Compliance reporting
- ❌ `SecurityRiskDashboard.vue` - Security monitoring and risk analysis

---

## Conclusion

### Module Reuse Benefits
1. **Accelerated Development:** 30% of functionality ready to use immediately
2. **Consistent Architecture:** Following established DDD patterns
3. **Battle-Tested Code:** Existing modules are already in production
4. **Reduced Testing:** Less new code means fewer bugs

### Implementation Priorities

**Week 1-2 (Phase 3 - Enhanced Monitoring):**
- Extend Health module with detailed scoring
- Extend Reporting module with platform analytics
- 13-14 days effort

**Week 3-4 (Phase 4 - Operational Excellence):**
- Create Bulk Operations module
- Create System Maintenance module
- Use Tenant module as-is for lifecycle operations
- 11-12 days effort

**Week 5-6 (Phase 5 - Security & Compliance):**
- Extend Audit module with compliance reporting
- Extend Audit module with security monitoring
- Use User/Auth modules as-is for permission checks
- 7-8 days effort

**Total Effort:** 6 weeks (31-34 days) - achievable with the module reuse strategy

---

**Status:** ✅ **Analysis Complete - Ready for Implementation**

**Recommended Action:** Begin Phase 3 implementation using existing Health and Reporting modules as foundation.
