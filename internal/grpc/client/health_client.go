package client

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"

	healthpb "maagi/internal/grpc/generated/proto/health/v1"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
)

// GRPCHealthServiceClient implements health monitoring operations using gRPC
type GRPCHealthServiceClient struct {
	conn          *grpc.ClientConn
	healthClient  healthpb.HealthServiceClient
	logger        domain.Logger
	featureFlags  *config.FeatureFlags
}

// NewHealthClient creates a new gRPC health service client
func NewHealthClient(address string, logger domain.Logger, featureFlags *config.FeatureFlags) (*GRPCHealthServiceClient, error) {
	// Connection options with production-ready interceptors
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024*1024*4), // 4MB
			grpc.MaxCallSendMsgSize(1024*1024*4),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                time.Minute,
			Timeout:             time.Second * 20,
			PermitWithoutStream: true,
		}),
		// Add retry and timeout interceptors
		grpc.WithUnaryInterceptor(grpc_middleware.ChainUnaryClient(
			grpc_retry.UnaryClientInterceptor(
				grpc_retry.WithMax(3),
				grpc_retry.WithBackoff(grpc_retry.BackoffExponential(100*time.Millisecond)),
			),
			func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				// Logging interceptor
				start := time.Now()
				err := invoker(ctx, method, req, reply, cc, opts...)
				duration := time.Since(start)

				if err != nil {
					logger.Error("gRPC Health client call failed",
						domain.Field{Key: "method", Value: method},
						domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
						domain.Field{Key: "error", Value: err.Error()},
					)
				} else {
					logger.Debug("gRPC Health client call completed",
						domain.Field{Key: "method", Value: method},
						domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
					)
				}
				return err
			},
		)),
	}

	conn, err := grpc.Dial(address, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Health gRPC server at %s: %w", address, err)
	}

	healthClient := healthpb.NewHealthServiceClient(conn)

	logger.Info("gRPC Health client created",
		domain.Field{Key: "address", Value: address},
	)

	return &GRPCHealthServiceClient{
		conn:         conn,
		healthClient: healthClient,
		logger:       logger,
		featureFlags: featureFlags,
	}, nil
}

// GetPlatformHealthOverview retrieves platform-wide health overview via gRPC
func (c *GRPCHealthServiceClient) GetPlatformHealthOverview(ctx context.Context, tenantID *domain.ID) (*healthpb.SystemHealthOverview, error) {
	c.logger.Info("Getting platform health overview via gRPC")

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetSystemHealthOverviewRequest{
		TenantId: tenantIDStr,
	}

	// Make gRPC call with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.healthClient.GetSystemHealthOverview(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetSystemHealthOverview failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC get platform health overview failed: %w", err)
	}

	return response.Overview, nil
}

// GetAllServicesHealth retrieves health status for all services via gRPC
func (c *GRPCHealthServiceClient) GetAllServicesHealth(ctx context.Context, tenantID *domain.ID, statusFilter []healthpb.HealthStatus) (*healthpb.GetAllServicesHealthResponse, error) {
	c.logger.Info("Getting all services health via gRPC",
		domain.Field{Key: "status_filter_count", Value: len(statusFilter)},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetAllServicesHealthRequest{
		TenantId:     tenantIDStr,
		StatusFilter: statusFilter,
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.healthClient.GetAllServicesHealth(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetAllServicesHealth failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC get all services health failed: %w", err)
	}

	return response, nil
}

// GetServiceHealth retrieves health status for a specific service via gRPC
func (c *GRPCHealthServiceClient) GetServiceHealth(ctx context.Context, serviceName string, tenantID *domain.ID) (*healthpb.ServiceHealthSnapshot, error) {
	c.logger.Info("Getting service health via gRPC",
		domain.Field{Key: "service_name", Value: serviceName},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetServiceHealthRequest{
		ServiceName: serviceName,
		TenantId:    tenantIDStr,
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	response, err := c.healthClient.GetServiceHealth(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetServiceHealth failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "service_name", Value: serviceName},
		)
		return nil, fmt.Errorf("gRPC get service health failed: %w", err)
	}

	return response.Snapshot, nil
}

// GetHealthTrends retrieves health trends for a service/metric via gRPC
func (c *GRPCHealthServiceClient) GetHealthTrends(ctx context.Context, serviceName, metricName string, period time.Duration, tenantID *domain.ID) ([]*healthpb.MetricTrend, error) {
	c.logger.Info("Getting health trends via gRPC",
		domain.Field{Key: "service_name", Value: serviceName},
		domain.Field{Key: "metric_name", Value: metricName},
		domain.Field{Key: "period", Value: period.String()},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetHealthTrendsRequest{
		ServiceName: serviceName,
		MetricName:  metricName,
		Period:      durationpb.New(period),
		TenantId:    tenantIDStr,
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.healthClient.GetHealthTrends(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetHealthTrends failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC get health trends failed: %w", err)
	}

	return response.Trends, nil
}

// GetDashboardData retrieves comprehensive dashboard data via gRPC
func (c *GRPCHealthServiceClient) GetDashboardData(ctx context.Context, serviceNames []string, dashboardType string, timeRange time.Duration, tenantID *domain.ID) (*healthpb.DashboardData, error) {
	c.logger.Info("Getting dashboard data via gRPC",
		domain.Field{Key: "dashboard_type", Value: dashboardType},
		domain.Field{Key: "service_count", Value: len(serviceNames)},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetDashboardDataRequest{
		ServiceNames:  serviceNames,
		DashboardType: dashboardType,
		TimeRange:     durationpb.New(timeRange),
		TenantId:      tenantIDStr,
	}

	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	response, err := c.healthClient.GetDashboardData(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetDashboardData failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC get dashboard data failed: %w", err)
	}

	return response.Data, nil
}

// StreamHealthUpdates establishes a stream for real-time health metric updates
func (c *GRPCHealthServiceClient) StreamHealthUpdates(ctx context.Context, serviceNames []string, metricNames []string, tenantID *domain.ID) (healthpb.HealthService_StreamHealthMetricsClient, error) {
	c.logger.Info("Starting health metrics stream via gRPC",
		domain.Field{Key: "service_count", Value: len(serviceNames)},
		domain.Field{Key: "metric_count", Value: len(metricNames)},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.StreamHealthMetricsRequest{
		ServiceNames: serviceNames,
		MetricNames:  metricNames,
		TenantId:     tenantIDStr,
	}

	stream, err := c.healthClient.StreamHealthMetrics(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC StreamHealthMetrics failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC stream health updates failed: %w", err)
	}

	c.logger.Info("Health metrics stream established successfully")
	return stream, nil
}

// GetMetricHistory retrieves historical metric data via gRPC
func (c *GRPCHealthServiceClient) GetMetricHistory(ctx context.Context, serviceName, metricName string, startTime, endTime time.Time, aggregation healthpb.AggregationType, window time.Duration, tenantID *domain.ID) ([]*healthpb.MetricDataPoint, error) {
	c.logger.Info("Getting metric history via gRPC",
		domain.Field{Key: "service_name", Value: serviceName},
		domain.Field{Key: "metric_name", Value: metricName},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetMetricHistoryRequest{
		ServiceName: serviceName,
		MetricName:  metricName,
		// StartTime:   timestamppb.New(startTime),
		// EndTime:     timestamppb.New(endTime),
		Aggregation: aggregation,
		Window:      durationpb.New(window),
		TenantId:    tenantIDStr,
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.healthClient.GetMetricHistory(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetMetricHistory failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC get metric history failed: %w", err)
	}

	return response.DataPoints, nil
}

// RecordMetric records a health metric via gRPC
func (c *GRPCHealthServiceClient) RecordMetric(ctx context.Context, req *healthpb.RecordMetricRequest) (*healthpb.RecordMetricResponse, error) {
	c.logger.Debug("Recording metric via gRPC",
		domain.Field{Key: "service_name", Value: req.ServiceName},
		domain.Field{Key: "metric_name", Value: req.MetricName},
	)

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	response, err := c.healthClient.RecordMetric(ctx, req)
	if err != nil {
		c.logger.Error("gRPC RecordMetric failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC record metric failed: %w", err)
	}

	return response, nil
}

// RecordBatchMetrics records multiple health metrics via gRPC
func (c *GRPCHealthServiceClient) RecordBatchMetrics(ctx context.Context, req *healthpb.RecordBatchMetricsRequest) (*healthpb.RecordBatchMetricsResponse, error) {
	c.logger.Debug("Recording batch metrics via gRPC",
		domain.Field{Key: "batch_id", Value: req.BatchId},
		domain.Field{Key: "metric_count", Value: len(req.Metrics)},
	)

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.healthClient.RecordBatchMetrics(ctx, req)
	if err != nil {
		c.logger.Error("gRPC RecordBatchMetrics failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC record batch metrics failed: %w", err)
	}

	return response, nil
}

// PerformHealthCheck performs a health check on specified services via gRPC
func (c *GRPCHealthServiceClient) PerformHealthCheck(ctx context.Context, checkType string, serviceNames []string, tenantID *domain.ID) (*healthpb.PerformHealthCheckResponse, error) {
	c.logger.Info("Performing health check via gRPC",
		domain.Field{Key: "check_type", Value: checkType},
		domain.Field{Key: "service_count", Value: len(serviceNames)},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.PerformHealthCheckRequest{
		CheckType:    checkType,
		ServiceNames: serviceNames,
		TenantId:     tenantIDStr,
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	response, err := c.healthClient.PerformHealthCheck(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC PerformHealthCheck failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC perform health check failed: %w", err)
	}

	return response, nil
}

// GetActiveAlerts retrieves active alerts via gRPC
func (c *GRPCHealthServiceClient) GetActiveAlerts(ctx context.Context, serviceNames []string, severities []healthpb.Severity, includeAcknowledged bool, tenantID *domain.ID) ([]*healthpb.ActiveAlert, error) {
	c.logger.Info("Getting active alerts via gRPC",
		domain.Field{Key: "service_count", Value: len(serviceNames)},
	)

	var tenantIDStr string
	if tenantID != nil {
		tenantIDStr = tenantID.String()
	}

	pbRequest := &healthpb.GetActiveAlertsRequest{
		ServiceNames:        serviceNames,
		Severities:          severities,
		IncludeAcknowledged: includeAcknowledged,
		TenantId:            tenantIDStr,
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	response, err := c.healthClient.GetActiveAlerts(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetActiveAlerts failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC get active alerts failed: %w", err)
	}

	return response.Alerts, nil
}

// ShouldUseGRPC determines if Health gRPC should be used based on feature flags
func (c *GRPCHealthServiceClient) ShouldUseGRPC(requestID string) bool {
	if c.featureFlags == nil {
		return false
	}
	return c.featureFlags.ShouldUseGRPC(requestID)
}

// Close closes the gRPC connection
func (c *GRPCHealthServiceClient) Close() error {
	if c.conn != nil {
		c.logger.Info("Closing gRPC Health client connection")
		return c.conn.Close()
	}
	return nil
}

// HealthCheck checks if the gRPC connection is healthy
func (c *GRPCHealthServiceClient) HealthCheck() error {
	state := c.conn.GetState()
	if state == connectivity.Ready || state == connectivity.Idle {
		return nil
	}
	return fmt.Errorf("gRPC Health connection not ready, current state: %s", state.String())
}
