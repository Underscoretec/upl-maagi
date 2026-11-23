package bridge

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/grpc/client/notification"
	"maagi/internal/grpc/metrics"
	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// NotificationServiceBridge implements traffic splitting between HTTP/REST and gRPC Notification services
type NotificationServiceBridge struct {
	// Legacy HTTP/REST service
	httpNotificationService interfaces.EmailService
	httpSMSService          interfaces.SMSService
	httpPushService         interfaces.PushService
	httpTemplateService     interfaces.TemplateService

	// gRPC client
	grpcNotificationClient *notification.Client

	// Configuration
	featureFlags *config.FeatureFlags
	logger       domain.Logger

	// Metrics
	metrics *metrics.GRPCMetrics
}

// NewNotificationServiceBridge creates a new notification service bridge
func NewNotificationServiceBridge(
	httpNotificationService interfaces.EmailService,
	httpSMSService interfaces.SMSService,
	httpPushService interfaces.PushService,
	httpTemplateService interfaces.TemplateService,
	grpcNotificationClient *notification.Client,
	featureFlags *config.FeatureFlags,
	logger domain.Logger,
	metrics *metrics.GRPCMetrics,
) *NotificationServiceBridge {
	return &NotificationServiceBridge{
		httpNotificationService: httpNotificationService,
		httpSMSService:          httpSMSService,
		httpPushService:         httpPushService,
		httpTemplateService:     httpTemplateService,
		grpcNotificationClient:  grpcNotificationClient,
		featureFlags:            featureFlags,
		logger:                  logger,
		metrics:                 metrics,
	}
}

// shouldUseGRPC determines whether to use gRPC based on feature flags and traffic splitting
func (b *NotificationServiceBridge) shouldUseGRPC(requestID string) bool {
	if b.featureFlags == nil {
		return false
	}

	// Check if Notification gRPC is enabled
	if !b.featureFlags.UseGRPCForNotification {
		return false
	}

	// Check gRPC server availability
	if !b.featureFlags.GRPCServerEnabled {
		return false
	}

	// Apply traffic splitting logic
	return b.featureFlags.ShouldUseGRPC(requestID)
}

// generateRequestID generates a unique request ID for traffic splitting
func (b *NotificationServiceBridge) generateRequestID(ctx context.Context, operation string) string {
	return fmt.Sprintf("%s_%d", operation, time.Now().UnixNano())
}

// withFallback wraps gRPC calls with fallback to HTTP/REST on failure
func (b *NotificationServiceBridge) withFallback(ctx context.Context, grpcCall func() (interface{}, error), httpCall func() (interface{}, error), operation string) (interface{}, error) {
	requestID := b.generateRequestID(ctx, operation)

	// Determine which service to use
	useGRPC := b.shouldUseGRPC(requestID)

	b.logger.Debug("Notification service routing decision",
		domain.Field{Key: "operation", Value: operation},
		domain.Field{Key: "use_grpc", Value: useGRPC},
		domain.Field{Key: "request_id", Value: requestID},
	)

	// Use gRPC if enabled and conditions are met
	if useGRPC {
		start := time.Now()

		// Try gRPC first
		result, err := grpcCall()
		duration := time.Since(start)

		if err == nil {
			// Success - record metrics
			b.metrics.RecordBridgeRequest("grpc", operation, "success", duration)
			b.logger.Debug("Notification gRPC call succeeded",
				domain.Field{Key: "operation", Value: operation},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			)
			return result, nil
		}

		// gRPC failed - record metrics and fallback to HTTP/REST
		b.metrics.RecordBridgeRequest("grpc", operation, "failure", duration)
		b.logger.Warn("Notification gRPC call failed, falling back to HTTP/REST",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "grpc_error", Value: err.Error()},
		)
	}

	// Use HTTP/REST (either by choice or as fallback)
	start := time.Now()
	result, err := httpCall()
	duration := time.Since(start)

	status := "success"
	if err != nil {
		status = "failure"
	}

	b.metrics.RecordBridgeRequest("http", operation, status, duration)

	if err != nil {
		b.logger.Error("Notification HTTP/REST call failed",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "http_error", Value: err.Error()},
		)
		return nil, err
	}

	b.logger.Debug("Notification HTTP/REST call succeeded",
		domain.Field{Key: "operation", Value: operation},
		domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
	)

	return result, nil
}

// Email Service Methods

func (b *NotificationServiceBridge) SendEmail(ctx context.Context, req interfaces.EmailRequest) (*interfaces.EmailResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendEmail(ctx, req)
	}

	httpCall := func() (interface{}, error) {
		if b.httpNotificationService == nil {
			return nil, fmt.Errorf("HTTP notification service not configured")
		}
		return b.httpNotificationService.SendEmail(ctx, req)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_email")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.EmailResponse), nil
}

func (b *NotificationServiceBridge) SendBulkEmail(ctx context.Context, requests []interfaces.EmailRequest) ([]*interfaces.EmailResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendBulkEmail(ctx, requests)
	}

	httpCall := func() (interface{}, error) {
		if b.httpNotificationService == nil {
			return nil, fmt.Errorf("HTTP notification service not configured")
		}
		return b.httpNotificationService.SendBulkEmail(ctx, requests)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_bulk_email")
	if err != nil {
		return nil, err
	}

	return result.([]*interfaces.EmailResponse), nil
}

func (b *NotificationServiceBridge) SendTemplatedEmail(ctx context.Context, req interfaces.TemplatedEmailRequest) (*interfaces.EmailResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendTemplatedEmail(ctx, req)
	}

	httpCall := func() (interface{}, error) {
		if b.httpNotificationService == nil {
			return nil, fmt.Errorf("HTTP notification service not configured")
		}
		return b.httpNotificationService.SendTemplatedEmail(ctx, req)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_templated_email")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.EmailResponse), nil
}

func (b *NotificationServiceBridge) LoadTemplate(templateID, templateContent string) error {
	ctx := context.Background()
	requestID := b.generateRequestID(ctx, "load_template")

	if b.shouldUseGRPC(requestID) {
		err := b.grpcNotificationClient.LoadTemplate(templateID, templateContent)
		if err == nil {
			return nil
		}
		b.logger.Warn("gRPC LoadTemplate failed, falling back to HTTP",
			domain.Field{Key: "error", Value: err.Error()})
	}

	if b.httpNotificationService == nil {
		return fmt.Errorf("HTTP notification service not configured")
	}
	return b.httpNotificationService.LoadTemplate(templateID, templateContent)
}

func (b *NotificationServiceBridge) GetDeliveryStatus(ctx context.Context, messageID string) (*interfaces.EmailDeliveryStatus, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.GetEmailDeliveryStatus(ctx, messageID)
	}

	httpCall := func() (interface{}, error) {
		if b.httpNotificationService == nil {
			return nil, fmt.Errorf("HTTP notification service not configured")
		}
		return b.httpNotificationService.GetDeliveryStatus(ctx, messageID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_email_delivery_status")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.EmailDeliveryStatus), nil
}

func (b *NotificationServiceBridge) ValidateEmail(ctx context.Context, email string) (*interfaces.EmailValidation, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.ValidateEmail(ctx, email)
	}

	httpCall := func() (interface{}, error) {
		if b.httpNotificationService == nil {
			return nil, fmt.Errorf("HTTP notification service not configured")
		}
		return b.httpNotificationService.ValidateEmail(ctx, email)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "validate_email")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.EmailValidation), nil
}

// SMS Service Methods

func (b *NotificationServiceBridge) SendSMS(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendSMS(ctx, req)
	}

	httpCall := func() (interface{}, error) {
		if b.httpSMSService == nil {
			return nil, fmt.Errorf("HTTP SMS service not configured")
		}
		return b.httpSMSService.SendSMS(ctx, req)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_sms")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.SMSResponse), nil
}

func (b *NotificationServiceBridge) SendBulkSMS(ctx context.Context, requests []interfaces.SMSRequest) ([]*interfaces.SMSResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendBulkSMS(ctx, requests)
	}

	httpCall := func() (interface{}, error) {
		if b.httpSMSService == nil {
			return nil, fmt.Errorf("HTTP SMS service not configured")
		}
		return b.httpSMSService.SendBulkSMS(ctx, requests)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_bulk_sms")
	if err != nil {
		return nil, err
	}

	return result.([]*interfaces.SMSResponse), nil
}

func (b *NotificationServiceBridge) GetSMSDeliveryStatus(ctx context.Context, messageID string) (*interfaces.SMSDeliveryStatus, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.GetSMSDeliveryStatus(ctx, messageID)
	}

	httpCall := func() (interface{}, error) {
		if b.httpSMSService == nil {
			return nil, fmt.Errorf("HTTP SMS service not configured")
		}
		return b.httpSMSService.GetDeliveryStatus(ctx, messageID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_sms_delivery_status")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.SMSDeliveryStatus), nil
}

func (b *NotificationServiceBridge) ValidatePhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.PhoneValidation, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.ValidatePhoneNumber(ctx, phoneNumber)
	}

	httpCall := func() (interface{}, error) {
		if b.httpSMSService == nil {
			return nil, fmt.Errorf("HTTP SMS service not configured")
		}
		return b.httpSMSService.ValidatePhoneNumber(ctx, phoneNumber)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "validate_phone_number")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.PhoneValidation), nil
}

func (b *NotificationServiceBridge) GetBalance(ctx context.Context) (*interfaces.SMSBalance, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.GetSMSBalance(ctx)
	}

	httpCall := func() (interface{}, error) {
		if b.httpSMSService == nil {
			return nil, fmt.Errorf("HTTP SMS service not configured")
		}
		return b.httpSMSService.GetBalance(ctx)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_sms_balance")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.SMSBalance), nil
}

// Push Service Methods

func (b *NotificationServiceBridge) SendPushNotification(ctx context.Context, req interfaces.PushRequest) (*interfaces.PushResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendPushNotification(ctx, req)
	}

	httpCall := func() (interface{}, error) {
		if b.httpPushService == nil {
			return nil, fmt.Errorf("HTTP push service not configured")
		}
		return b.httpPushService.SendPushNotification(ctx, req)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_push_notification")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.PushResponse), nil
}

func (b *NotificationServiceBridge) SendBulkPushNotifications(ctx context.Context, requests []interfaces.PushRequest) ([]*interfaces.PushResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendBulkPushNotifications(ctx, requests)
	}

	httpCall := func() (interface{}, error) {
		if b.httpPushService == nil {
			return nil, fmt.Errorf("HTTP push service not configured")
		}
		return b.httpPushService.SendBulkPushNotifications(ctx, requests)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_bulk_push_notifications")
	if err != nil {
		return nil, err
	}

	return result.([]*interfaces.PushResponse), nil
}

func (b *NotificationServiceBridge) RegisterDevice(ctx context.Context, req interfaces.DeviceRegistrationRequest) error {
	requestID := b.generateRequestID(ctx, "register_device")

	if b.shouldUseGRPC(requestID) {
		err := b.grpcNotificationClient.RegisterDevice(ctx, req)
		if err == nil {
			return nil
		}
		b.logger.Warn("gRPC RegisterDevice failed, falling back to HTTP",
			domain.Field{Key: "error", Value: err.Error()})
	}

	if b.httpPushService == nil {
		return fmt.Errorf("HTTP push service not configured")
	}
	return b.httpPushService.RegisterDevice(ctx, req)
}

func (b *NotificationServiceBridge) UnregisterDevice(ctx context.Context, deviceToken string) error {
	requestID := b.generateRequestID(ctx, "unregister_device")

	if b.shouldUseGRPC(requestID) {
		err := b.grpcNotificationClient.UnregisterDevice(ctx, deviceToken)
		if err == nil {
			return nil
		}
		b.logger.Warn("gRPC UnregisterDevice failed, falling back to HTTP",
			domain.Field{Key: "error", Value: err.Error()})
	}

	if b.httpPushService == nil {
		return fmt.Errorf("HTTP push service not configured")
	}
	return b.httpPushService.UnregisterDevice(ctx, deviceToken)
}

// Template Service Methods

func (b *NotificationServiceBridge) RenderTemplate(ctx context.Context, templateID string, data map[string]interface{}) (string, error) {
	grpcCall := func() (interface{}, error) {
		// Note: gRPC client doesn't have a separate RenderTemplate method
		// This would be handled through the templated email functionality
		return "", fmt.Errorf("render template not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		if b.httpTemplateService == nil {
			return nil, fmt.Errorf("HTTP template service not configured")
		}
		return b.httpTemplateService.RenderTemplate(ctx, templateID, data)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "render_template")
	if err != nil {
		return "", err
	}

	return result.(string), nil
}

func (b *NotificationServiceBridge) ValidateTemplate(ctx context.Context, template string) error {
	requestID := b.generateRequestID(ctx, "validate_template")

	if b.shouldUseGRPC(requestID) {
		// gRPC client doesn't have validate template, skip to HTTP
		b.logger.Debug("ValidateTemplate not available via gRPC, using HTTP")
	}

	if b.httpTemplateService == nil {
		return fmt.Errorf("HTTP template service not configured")
	}
	return b.httpTemplateService.ValidateTemplate(ctx, template)
}

func (b *NotificationServiceBridge) GetTemplate(ctx context.Context, templateID string) (string, error) {
	grpcCall := func() (interface{}, error) {
		// gRPC client doesn't have a separate GetTemplate method
		return "", fmt.Errorf("get template not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		if b.httpTemplateService == nil {
			return nil, fmt.Errorf("HTTP template service not configured")
		}
		return b.httpTemplateService.GetTemplate(ctx, templateID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_template")
	if err != nil {
		return "", err
	}

	return result.(string), nil
}

// Additional methods for comprehensive notification support

func (b *NotificationServiceBridge) SendBatchNotifications(ctx context.Context, req interfaces.BatchNotificationRequest) (*interfaces.BatchNotificationResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.SendBatchNotifications(ctx, req)
	}

	httpCall := func() (interface{}, error) {
		// For HTTP fallback, we would need to implement batch support
		return nil, fmt.Errorf("batch notifications not implemented in HTTP service")
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "send_batch_notifications")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.BatchNotificationResponse), nil
}

func (b *NotificationServiceBridge) GetNotificationStats(ctx context.Context, userID string, startDate, endDate time.Time, channels []string) (*interfaces.NotificationStatsResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.GetNotificationStats(ctx, userID, startDate, endDate, channels)
	}

	httpCall := func() (interface{}, error) {
		// For HTTP fallback, we would need to implement stats support
		return nil, fmt.Errorf("notification stats not implemented in HTTP service")
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_notification_stats")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.NotificationStatsResponse), nil
}

func (b *NotificationServiceBridge) GetInAppNotificationStats(ctx context.Context, userID string) (*interfaces.InAppNotificationStats, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcNotificationClient.GetInAppNotificationStats(ctx, userID)
	}

	httpCall := func() (interface{}, error) {
		// For HTTP fallback, we would need to implement in-app stats support
		return nil, fmt.Errorf("in-app notification stats not implemented in HTTP service")
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_inapp_notification_stats")
	if err != nil {
		return nil, err
	}

	return result.(*interfaces.InAppNotificationStats), nil
}

// Health check method
func (b *NotificationServiceBridge) Ping(ctx context.Context) error {
	if b.grpcNotificationClient != nil {
		if err := b.grpcNotificationClient.Ping(ctx); err == nil {
			return nil
		}
	}

	// For HTTP services, we would implement health checks
	return fmt.Errorf("notification service health check not implemented")
}