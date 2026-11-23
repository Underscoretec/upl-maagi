package notification

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	notificationpb "maagi/internal/grpc/generated/proto/notification/v1"
	"maagi/internal/modules/notifications/application/interfaces"
)

type Client struct {
	conn   *grpc.ClientConn
	client notificationpb.NotificationServiceClient
	config Config
}

type Config struct {
	Address        string        `json:"address"`
	MaxRetries     int           `json:"max_retries"`
	Timeout        time.Duration `json:"timeout"`
	ConnectTimeout time.Duration `json:"connect_timeout"`
}

func NewClient(config Config) (*Client, error) {
	if config.Address == "" {
		return nil, fmt.Errorf("address is required")
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	if config.ConnectTimeout == 0 {
		config.ConnectTimeout = 10 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.ConnectTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, config.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to notification service: %w", err)
	}

	client := notificationpb.NewNotificationServiceClient(conn)

	return &Client{
		conn:   conn,
		client: client,
		config: config,
	}, nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) SendEmail(ctx context.Context, req interfaces.EmailRequest) (*interfaces.EmailResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbReq := &notificationpb.SendEmailRequest{
		To:      req.To,
		Cc:      req.CC,
		Bcc:     req.BCC,
		Subject: req.Subject,
		Body:    req.Body,
		IsHtml:  req.IsHTML,
		Headers: req.Headers,
		From:    "",
		ReplyTo: "",
	}

	for _, attachment := range req.Attachments {
		pbReq.Attachments = append(pbReq.Attachments, &notificationpb.Attachment{
			Filename:    attachment.Filename,
			ContentType: attachment.ContentType,
			Content:     attachment.Content,
		})
	}

	resp, err := c.client.SendEmail(ctx, pbReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send email: %w", err)
	}

	return &interfaces.EmailResponse{
		MessageID:    resp.MessageId,
		Status:       resp.Status.String(),
		Error:        resp.Error,
		DeliveryTime: resp.DeliveryTime.AsDuration(),
		Provider:     resp.Provider,
	}, nil
}

func (c *Client) SendBulkEmail(ctx context.Context, requests []interfaces.EmailRequest) ([]*interfaces.EmailResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbRequests := make([]*notificationpb.SendEmailRequest, 0, len(requests))
	for _, req := range requests {
		pbReq := &notificationpb.SendEmailRequest{
			To:      req.To,
			Cc:      req.CC,
			Bcc:     req.BCC,
			Subject: req.Subject,
			Body:    req.Body,
			IsHtml:  req.IsHTML,
			Headers: req.Headers,
		}

		for _, attachment := range req.Attachments {
			pbReq.Attachments = append(pbReq.Attachments, &notificationpb.Attachment{
				Filename:    attachment.Filename,
				ContentType: attachment.ContentType,
				Content:     attachment.Content,
			})
		}

		pbRequests = append(pbRequests, pbReq)
	}

	bulkReq := &notificationpb.SendBulkEmailRequest{
		Requests: pbRequests,
		BatchId:  fmt.Sprintf("bulk_email_%d", time.Now().Unix()),
	}

	resp, err := c.client.SendBulkEmail(ctx, bulkReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send bulk email: %w", err)
	}

	responses := make([]*interfaces.EmailResponse, 0, len(resp.Responses))
	for _, pbResp := range resp.Responses {
		responses = append(responses, &interfaces.EmailResponse{
			MessageID:    pbResp.MessageId,
			Status:       pbResp.Status.String(),
			Error:        pbResp.Error,
			DeliveryTime: pbResp.DeliveryTime.AsDuration(),
			Provider:     pbResp.Provider,
		})
	}

	return responses, nil
}

func (c *Client) SendTemplatedEmail(ctx context.Context, req interfaces.TemplatedEmailRequest) (*interfaces.EmailResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	data, err := structpb.NewStruct(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to convert template data: %w", err)
	}

	pbReq := &notificationpb.SendTemplatedEmailRequest{
		To:         req.To,
		Subject:    req.Subject,
		TemplateId: req.TemplateID,
		Data:       data,
		IsHtml:     req.IsHTML,
	}

	resp, err := c.client.SendTemplatedEmail(ctx, pbReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send templated email: %w", err)
	}

	return &interfaces.EmailResponse{
		MessageID:    resp.MessageId,
		Status:       resp.Status.String(),
		Error:        resp.Error,
		DeliveryTime: resp.DeliveryTime.AsDuration(),
		Provider:     resp.Provider,
	}, nil
}

func (c *Client) GetEmailDeliveryStatus(ctx context.Context, messageID string) (*interfaces.EmailDeliveryStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.GetDeliveryStatusRequest{
		MessageId: messageID,
		Channel:   notificationpb.NotificationChannel_CHANNEL_EMAIL,
	}

	resp, err := c.client.GetEmailDeliveryStatus(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get email delivery status: %w", err)
	}

	return &interfaces.EmailDeliveryStatus{
		MessageID: resp.MessageId,
		Status:    resp.Status.String(),
		Timestamp: resp.Timestamp.AsTime(),
		Error:     resp.Error,
	}, nil
}

func (c *Client) ValidateEmail(ctx context.Context, email string) (*interfaces.EmailValidation, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.ValidateEmailRequest{
		Email: email,
	}

	resp, err := c.client.ValidateEmail(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to validate email: %w", err)
	}

	return &interfaces.EmailValidation{
		Email:   resp.Email,
		IsValid: resp.IsValid,
		Error:   resp.Error,
	}, nil
}

func (c *Client) LoadTemplate(templateID, templateContent string) error {
	ctx, cancel := context.WithTimeout(context.Background(), c.config.Timeout)
	defer cancel()

	req := &notificationpb.LoadTemplateRequest{
		TemplateId:      templateID,
		TemplateContent: templateContent,
		TemplateType:    "email",
	}

	_, err := c.client.LoadTemplate(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	return nil
}

func (c *Client) SendSMS(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbReq := &notificationpb.SendSMSRequest{
		To:          req.To,
		Message:     req.Message,
		From:        req.From,
		CountryCode: "",
	}

	resp, err := c.client.SendSMS(ctx, pbReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send SMS: %w", err)
	}

	var deliveredAt *time.Time
	if resp.DeliveredAt != nil {
		t := resp.DeliveredAt.AsTime()
		deliveredAt = &t
	}

	return &interfaces.SMSResponse{
		MessageID:    resp.MessageId,
		Status:       resp.Status.String(),
		Provider:     resp.Provider,
		DeliveredAt:  deliveredAt,
		ErrorMessage: resp.ErrorMessage,
		Cost:         resp.Cost,
	}, nil
}

func (c *Client) SendBulkSMS(ctx context.Context, requests []interfaces.SMSRequest) ([]*interfaces.SMSResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbRequests := make([]*notificationpb.SendSMSRequest, 0, len(requests))
	for _, req := range requests {
		pbRequests = append(pbRequests, &notificationpb.SendSMSRequest{
			To:          req.To,
			Message:     req.Message,
			From:        req.From,
			CountryCode: "",
		})
	}

	bulkReq := &notificationpb.SendBulkSMSRequest{
		Requests: pbRequests,
		BatchId:  fmt.Sprintf("bulk_sms_%d", time.Now().Unix()),
	}

	resp, err := c.client.SendBulkSMS(ctx, bulkReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send bulk SMS: %w", err)
	}

	responses := make([]*interfaces.SMSResponse, 0, len(resp.Responses))
	for _, pbResp := range resp.Responses {
		var deliveredAt *time.Time
		if pbResp.DeliveredAt != nil {
			t := pbResp.DeliveredAt.AsTime()
			deliveredAt = &t
		}

		responses = append(responses, &interfaces.SMSResponse{
			MessageID:    pbResp.MessageId,
			Status:       pbResp.Status.String(),
			Provider:     pbResp.Provider,
			DeliveredAt:  deliveredAt,
			ErrorMessage: pbResp.ErrorMessage,
			Cost:         pbResp.Cost,
		})
	}

	return responses, nil
}

func (c *Client) GetSMSDeliveryStatus(ctx context.Context, messageID string) (*interfaces.SMSDeliveryStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.GetDeliveryStatusRequest{
		MessageId: messageID,
		Channel:   notificationpb.NotificationChannel_CHANNEL_SMS,
	}

	resp, err := c.client.GetSMSDeliveryStatus(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get SMS delivery status: %w", err)
	}

	return &interfaces.SMSDeliveryStatus{
		MessageID: resp.MessageId,
		Status:    resp.Status.String(),
		Timestamp: resp.Timestamp.AsTime(),
		Error:     resp.Error,
	}, nil
}

func (c *Client) ValidatePhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.PhoneValidation, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.ValidatePhoneNumberRequest{
		PhoneNumber: phoneNumber,
		CountryCode: "",
	}

	resp, err := c.client.ValidatePhoneNumber(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to validate phone number: %w", err)
	}

	return &interfaces.PhoneValidation{
		PhoneNumber: resp.PhoneNumber,
		IsValid:     resp.IsValid,
		CountryCode: resp.CountryCode,
		CarrierName: resp.CarrierName,
		PhoneType:   resp.PhoneType.String(),
		Error:       resp.Error,
	}, nil
}

func (c *Client) GetSMSBalance(ctx context.Context) (*interfaces.SMSBalance, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.GetSMSBalanceRequest{
		Provider: "",
	}

	resp, err := c.client.GetSMSBalance(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get SMS balance: %w", err)
	}

	return &interfaces.SMSBalance{
		Balance:  resp.Balance,
		Currency: resp.Currency,
		Provider: resp.Provider,
	}, nil
}

func (c *Client) SendPushNotification(ctx context.Context, req interfaces.PushRequest) (*interfaces.PushResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	data, err := structpb.NewStruct(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to convert push data: %w", err)
	}

	pbReq := &notificationpb.SendPushRequest{
		DeviceTokens: req.DeviceTokens,
		Title:        req.Title,
		Body:         req.Body,
		Data:         data,
		Badge:        int32(req.Badge),
		Sound:        req.Sound,
		Category:     req.Category,
		ImageUrl:     "",
		Priority:     notificationpb.PushPriority_PRIORITY_NORMAL,
		Ttl:          durationpb.New(5 * time.Minute),
	}

	resp, err := c.client.SendPushNotification(ctx, pbReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send push notification: %w", err)
	}

	return &interfaces.PushResponse{
		MessageID:     resp.MessageId,
		Status:        resp.Status.String(),
		Error:         resp.Error,
		DeliveryTime:  resp.DeliveryTime.AsDuration(),
		Provider:      resp.Provider,
		SuccessCount:  int(resp.SuccessCount),
		FailureCount:  int(resp.FailureCount),
	}, nil
}

func (c *Client) SendBulkPushNotifications(ctx context.Context, requests []interfaces.PushRequest) ([]*interfaces.PushResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbRequests := make([]*notificationpb.SendPushRequest, 0, len(requests))
	for _, req := range requests {
		data, err := structpb.NewStruct(req.Data)
		if err != nil {
			log.Printf("Failed to convert push data: %v", err)
			data = &structpb.Struct{}
		}

		pbRequests = append(pbRequests, &notificationpb.SendPushRequest{
			DeviceTokens: req.DeviceTokens,
			Title:        req.Title,
			Body:         req.Body,
			Data:         data,
			Badge:        int32(req.Badge),
			Sound:        req.Sound,
			Category:     req.Category,
			Priority:     notificationpb.PushPriority_PRIORITY_NORMAL,
			Ttl:          durationpb.New(5 * time.Minute),
		})
	}

	bulkReq := &notificationpb.SendBulkPushRequest{
		Requests: pbRequests,
		BatchId:  fmt.Sprintf("bulk_push_%d", time.Now().Unix()),
	}

	resp, err := c.client.SendBulkPushNotifications(ctx, bulkReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send bulk push notifications: %w", err)
	}

	responses := make([]*interfaces.PushResponse, 0, len(resp.Responses))
	for _, pbResp := range resp.Responses {
		responses = append(responses, &interfaces.PushResponse{
			MessageID:     pbResp.MessageId,
			Status:        pbResp.Status.String(),
			Error:         pbResp.Error,
			DeliveryTime:  pbResp.DeliveryTime.AsDuration(),
			Provider:      pbResp.Provider,
			SuccessCount:  int(pbResp.SuccessCount),
			FailureCount:  int(pbResp.FailureCount),
		})
	}

	return responses, nil
}

func (c *Client) RegisterDevice(ctx context.Context, req interfaces.DeviceRegistrationRequest) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	var platform notificationpb.DevicePlatform
	switch req.Platform {
	case "ios":
		platform = notificationpb.DevicePlatform_PLATFORM_IOS
	case "android":
		platform = notificationpb.DevicePlatform_PLATFORM_ANDROID
	case "web":
		platform = notificationpb.DevicePlatform_PLATFORM_WEB
	default:
		platform = notificationpb.DevicePlatform_PLATFORM_UNSPECIFIED
	}

	pbReq := &notificationpb.RegisterDeviceRequest{
		DeviceToken: req.DeviceToken,
		Platform:    platform,
		UserId:      req.UserID,
		AppVersion:  req.AppVersion,
		DeviceName:  "",
		OsVersion:   "",
	}

	resp, err := c.client.RegisterDevice(ctx, pbReq)
	if err != nil {
		return fmt.Errorf("failed to register device: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("failed to register device: %s", resp.Error)
	}

	return nil
}

func (c *Client) UnregisterDevice(ctx context.Context, deviceToken string) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.UnregisterDeviceRequest{
		DeviceToken: deviceToken,
		UserId:      "",
	}

	resp, err := c.client.UnregisterDevice(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to unregister device: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("failed to unregister device: %s", resp.Error)
	}

	return nil
}

func (c *Client) SendBatchNotifications(ctx context.Context, req interfaces.BatchNotificationRequest) (*interfaces.BatchNotificationResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbNotifications := make([]*notificationpb.NotificationRequest, 0, len(req.Notifications))
	for _, notif := range req.Notifications {
		var channel notificationpb.NotificationChannel
		switch notif.Channel {
		case "email":
			channel = notificationpb.NotificationChannel_CHANNEL_EMAIL
		case "sms":
			channel = notificationpb.NotificationChannel_CHANNEL_SMS
		case "push":
			channel = notificationpb.NotificationChannel_CHANNEL_PUSH
		case "in_app":
			channel = notificationpb.NotificationChannel_CHANNEL_IN_APP
		default:
			channel = notificationpb.NotificationChannel_CHANNEL_UNSPECIFIED
		}

		data, err := structpb.NewStruct(notif.Data)
		if err != nil {
			log.Printf("Failed to convert notification data: %v", err)
			data = &structpb.Struct{}
		}

		pbNotifications = append(pbNotifications, &notificationpb.NotificationRequest{
			Channel:     channel,
			RecipientId: notif.RecipientID,
			Type:        notif.Type,
			Title:       notif.Title,
			Message:     notif.Message,
			Data:        data,
			TemplateId:  notif.TemplateID,
			Priority:    notificationpb.NotificationPriority_NOTIFICATION_PRIORITY_MEDIUM,
		})
	}

	pbReq := &notificationpb.BatchNotificationRequest{
		Notifications: pbNotifications,
		BatchId:       req.BatchID,
		SendAsync:     false,
		ScheduledAt:   nil,
	}

	resp, err := c.client.SendBatchNotifications(ctx, pbReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send batch notifications: %w", err)
	}

	results := make([]interfaces.NotificationResult, 0, len(resp.Results))
	for _, result := range resp.Results {
		results = append(results, interfaces.NotificationResult{
			NotificationID: result.NotificationId,
			Success:        result.Success,
			Error:          result.Error,
			MessageID:      result.MessageId,
		})
	}

	return &interfaces.BatchNotificationResponse{
		BatchID:    resp.BatchId,
		Total:      int(resp.Total),
		Successful: int(resp.Successful),
		Failed:     int(resp.Failed),
		Results:    results,
	}, nil
}

func (c *Client) GetNotificationStats(ctx context.Context, userID string, startDate, endDate time.Time, channels []string) (*interfaces.NotificationStatsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	pbChannels := make([]notificationpb.NotificationChannel, 0, len(channels))
	for _, channel := range channels {
		switch channel {
		case "email":
			pbChannels = append(pbChannels, notificationpb.NotificationChannel_CHANNEL_EMAIL)
		case "sms":
			pbChannels = append(pbChannels, notificationpb.NotificationChannel_CHANNEL_SMS)
		case "push":
			pbChannels = append(pbChannels, notificationpb.NotificationChannel_CHANNEL_PUSH)
		case "in_app":
			pbChannels = append(pbChannels, notificationpb.NotificationChannel_CHANNEL_IN_APP)
		}
	}

	req := &notificationpb.GetNotificationStatsRequest{
		UserId:    userID,
		StartDate: timestamppb.New(startDate),
		EndDate:   timestamppb.New(endDate),
		Channels:  pbChannels,
	}

	resp, err := c.client.GetNotificationStats(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get notification stats: %w", err)
	}

	dailyStats := make([]interfaces.DailyStats, 0, len(resp.DailyStats))
	for _, ds := range resp.DailyStats {
		dailyStats = append(dailyStats, interfaces.DailyStats{
			Date:      ds.Date.AsTime(),
			Sent:      ds.Sent,
			Delivered: ds.Delivered,
			Failed:    ds.Failed,
			Opened:    ds.Opened,
			Clicked:   ds.Clicked,
		})
	}

	return &interfaces.NotificationStatsResponse{
		TotalSent:      resp.TotalSent,
		TotalDelivered: resp.TotalDelivered,
		TotalFailed:    resp.TotalFailed,
		TotalOpened:    resp.TotalOpened,
		TotalClicked:   resp.TotalClicked,
		ByChannel:      resp.ByChannel,
		ByType:         resp.ByType,
		DailyStats:     dailyStats,
	}, nil
}

func (c *Client) GetInAppNotificationStats(ctx context.Context, userID string) (*interfaces.InAppNotificationStats, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &notificationpb.GetInAppStatsRequest{
		UserId: userID,
	}

	resp, err := c.client.GetInAppNotificationStats(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get in-app notification stats: %w", err)
	}

	var lastNotification *time.Time
	if resp.LastNotification != nil {
		t := resp.LastNotification.AsTime()
		lastNotification = &t
	}

	return &interfaces.InAppNotificationStats{
		UnreadCount:      resp.UnreadCount,
		TotalCount:       resp.TotalCount,
		Categories:       resp.Categories,
		Types:            resp.Types,
		LastNotification: lastNotification,
	}, nil
}

// Health check method
func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Use a simple stats call as health check
	_, err := c.client.GetNotificationStats(ctx, &notificationpb.GetNotificationStatsRequest{
		UserId: "health-check",
	})

	// We expect this to fail with a user not found or similar, but not a connection error
	if err != nil && (fmt.Sprintf("%v", err) == "rpc error: code = Unavailable") {
		return fmt.Errorf("notification service unavailable: %w", err)
	}

	return nil
}