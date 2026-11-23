package server

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	listingv1 "maagi/internal/grpc/generated/proto/listing/v1"
	"maagi/internal/grpc/shared"
	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	grpcMetrics "maagi/internal/grpc/metrics"
)

// ListingServiceServer implements the ListingService gRPC service
type ListingServiceServer struct {
	listingv1.UnimplementedListingServiceServer
	listingService *services.ListingService
	logger         domain.Logger
	metrics        *grpcMetrics.GRPCMetrics
}

// NewListingServiceServer creates a new ListingServiceServer
func NewListingServiceServer(
	listingService *services.ListingService,
	logger domain.Logger,
	metrics *grpcMetrics.GRPCMetrics,
) *ListingServiceServer {
	return &ListingServiceServer{
		listingService: listingService,
		logger:         logger,
		metrics:        metrics,
	}
}

// Helper functions for type conversion

func convertListingTypeFromProto(lt listingv1.ListingType) propertyDomain.ListingType {
	switch lt {
	case listingv1.ListingType_LISTING_TYPE_SALE:
		return propertyDomain.ListingTypeSale
	case listingv1.ListingType_LISTING_TYPE_RENTAL:
		return propertyDomain.ListingTypeRental
	default:
		return propertyDomain.ListingTypeSale
	}
}

func convertListingTypeToProto(lt propertyDomain.ListingType) listingv1.ListingType {
	switch lt {
	case propertyDomain.ListingTypeSale:
		return listingv1.ListingType_LISTING_TYPE_SALE
	case propertyDomain.ListingTypeRental:
		return listingv1.ListingType_LISTING_TYPE_RENTAL
	default:
		return listingv1.ListingType_LISTING_TYPE_SALE
	}
}

func convertListingStatusFromProto(ls listingv1.ListingStatus) propertyDomain.ListingStatus {
	switch ls {
	case listingv1.ListingStatus_LISTING_STATUS_DRAFT:
		return propertyDomain.ListingStatusDraft
	case listingv1.ListingStatus_LISTING_STATUS_ACTIVE:
		return propertyDomain.ListingStatusActive
	case listingv1.ListingStatus_LISTING_STATUS_PAUSED:
		return propertyDomain.ListingStatusPaused
	case listingv1.ListingStatus_LISTING_STATUS_SOLD:
		return propertyDomain.ListingStatusSold
	case listingv1.ListingStatus_LISTING_STATUS_RENTED:
		return propertyDomain.ListingStatusRented
	case listingv1.ListingStatus_LISTING_STATUS_EXPIRED:
		return propertyDomain.ListingStatusExpired
	case listingv1.ListingStatus_LISTING_STATUS_WITHDRAWN:
		return propertyDomain.ListingStatusWithdrawn
	default:
		return propertyDomain.ListingStatusDraft
	}
}

func convertListingStatusToProto(ls propertyDomain.ListingStatus) listingv1.ListingStatus {
	switch ls {
	case propertyDomain.ListingStatusDraft:
		return listingv1.ListingStatus_LISTING_STATUS_DRAFT
	case propertyDomain.ListingStatusActive:
		return listingv1.ListingStatus_LISTING_STATUS_ACTIVE
	case propertyDomain.ListingStatusPaused:
		return listingv1.ListingStatus_LISTING_STATUS_PAUSED
	case propertyDomain.ListingStatusSold:
		return listingv1.ListingStatus_LISTING_STATUS_SOLD
	case propertyDomain.ListingStatusRented:
		return listingv1.ListingStatus_LISTING_STATUS_RENTED
	case propertyDomain.ListingStatusExpired:
		return listingv1.ListingStatus_LISTING_STATUS_EXPIRED
	case propertyDomain.ListingStatusWithdrawn:
		return listingv1.ListingStatus_LISTING_STATUS_WITHDRAWN
	default:
		return listingv1.ListingStatus_LISTING_STATUS_DRAFT
	}
}

func convertViewingStatusFromProto(vs listingv1.ViewingStatus) propertyDomain.ViewingStatus {
	switch vs {
	case listingv1.ViewingStatus_VIEWING_STATUS_SCHEDULED:
		return propertyDomain.ViewingStatusScheduled
	case listingv1.ViewingStatus_VIEWING_STATUS_CONFIRMED:
		return propertyDomain.ViewingStatusConfirmed
	case listingv1.ViewingStatus_VIEWING_STATUS_COMPLETED:
		return propertyDomain.ViewingStatusCompleted
	case listingv1.ViewingStatus_VIEWING_STATUS_CANCELLED:
		return propertyDomain.ViewingStatusCancelled
	case listingv1.ViewingStatus_VIEWING_STATUS_NO_SHOW:
		return propertyDomain.ViewingStatusNoShow
	default:
		return propertyDomain.ViewingStatusScheduled
	}
}

func convertViewingStatusToProto(vs propertyDomain.ViewingStatus) listingv1.ViewingStatus {
	switch vs {
	case propertyDomain.ViewingStatusScheduled:
		return listingv1.ViewingStatus_VIEWING_STATUS_SCHEDULED
	case propertyDomain.ViewingStatusConfirmed:
		return listingv1.ViewingStatus_VIEWING_STATUS_CONFIRMED
	case propertyDomain.ViewingStatusCompleted:
		return listingv1.ViewingStatus_VIEWING_STATUS_COMPLETED
	case propertyDomain.ViewingStatusCancelled:
		return listingv1.ViewingStatus_VIEWING_STATUS_CANCELLED
	case propertyDomain.ViewingStatusNoShow:
		return listingv1.ViewingStatus_VIEWING_STATUS_NO_SHOW
	default:
		return listingv1.ViewingStatus_VIEWING_STATUS_SCHEDULED
	}
}

func convertViewingTypeFromProto(vt listingv1.ViewingType) propertyDomain.ViewingType {
	switch vt {
	case listingv1.ViewingType_VIEWING_TYPE_IN_PERSON:
		return propertyDomain.ViewingTypeInPerson
	case listingv1.ViewingType_VIEWING_TYPE_VIRTUAL:
		return propertyDomain.ViewingTypeVirtual
	case listingv1.ViewingType_VIEWING_TYPE_SELF_GUIDED:
		return propertyDomain.ViewingTypeSelf
	default:
		return propertyDomain.ViewingTypeInPerson
	}
}

func convertViewingTypeToProto(vt propertyDomain.ViewingType) listingv1.ViewingType {
	switch vt {
	case propertyDomain.ViewingTypeInPerson:
		return listingv1.ViewingType_VIEWING_TYPE_IN_PERSON
	case propertyDomain.ViewingTypeVirtual:
		return listingv1.ViewingType_VIEWING_TYPE_VIRTUAL
	case propertyDomain.ViewingTypeSelf:
		return listingv1.ViewingType_VIEWING_TYPE_SELF_GUIDED
	default:
		return listingv1.ViewingType_VIEWING_TYPE_IN_PERSON
	}
}


func convertPhoneFromProto(phone *listingv1.Phone) domain.Phone {
	if phone == nil {
		return domain.Phone{}
	}
	phoneStr := phone.CountryCode + phone.Number
	domainPhone, err := domain.NewPhone(phoneStr)
	if err != nil {
		return domain.Phone{}
	}
	return domainPhone
}

func convertPhoneToProto(phone domain.Phone) *listingv1.Phone {
	phoneStr := phone.String()
	if len(phoneStr) == 0 {
		return &listingv1.Phone{}
	}
	
	// Simple parsing - assume first 1-4 digits with + are country code
	if phoneStr[0] == '+' && len(phoneStr) > 4 {
		return &listingv1.Phone{
			CountryCode: phoneStr[:4],  // Take first 4 chars as country code
			Number:      phoneStr[4:],  // Rest as number
		}
	}
	
	// Default: treat as single number
	return &listingv1.Phone{
		CountryCode: "",
		Number:      phoneStr,
	}
}

func convertEmailFromProto(email *listingv1.Email) domain.Email {
	if email == nil {
		return domain.Email{}
	}
	domainEmail, err := domain.NewEmail(email.Address)
	if err != nil {
		return domain.Email{}
	}
	return domainEmail
}

func convertEmailToProto(email domain.Email) *listingv1.Email {
	return &listingv1.Email{
		Address: email.String(),
	}
}

func convertContactInfoFromProto(info *listingv1.ContactInfo) propertyDomain.ContactInfo {
	if info == nil {
		return propertyDomain.ContactInfo{}
	}
	return propertyDomain.ContactInfo{
		ContactName:      info.ContactName,
		Phone:            convertPhoneFromProto(info.Phone),
		Email:            convertEmailFromProto(info.Email),
		WhatsApp:         info.Whatsapp,
		PreferredContact: info.PreferredContact,
	}
}

func convertContactInfoToProto(info propertyDomain.ContactInfo) *listingv1.ContactInfo {
	return &listingv1.ContactInfo{
		ContactName:      info.ContactName,
		Phone:            convertPhoneToProto(info.Phone),
		Email:            convertEmailToProto(info.Email),
		Whatsapp:         info.WhatsApp,
		PreferredContact: info.PreferredContact,
	}
}

func convertViewingRulesFromProto(rules *listingv1.ViewingRules) propertyDomain.ViewingRules {
	if rules == nil {
		return propertyDomain.ViewingRules{}
	}
	return propertyDomain.ViewingRules{
		ViewingDays:      rules.ViewingDays,
		ViewingStartTime: rules.ViewingStartTime,
		ViewingEndTime:   rules.ViewingEndTime,
		NoticeRequired:   int(rules.NoticeRequired),
		MaxGroupSize:     int(rules.MaxGroupSize),
		RequiresApproval: rules.RequiresApproval,
		SpecialNotes:     rules.SpecialNotes,
	}
}

func convertViewingRulesToProto(rules propertyDomain.ViewingRules) *listingv1.ViewingRules {
	return &listingv1.ViewingRules{
		ViewingDays:      rules.ViewingDays,
		ViewingStartTime: rules.ViewingStartTime,
		ViewingEndTime:   rules.ViewingEndTime,
		NoticeRequired:   int32(rules.NoticeRequired),
		MaxGroupSize:     int32(rules.MaxGroupSize),
		RequiresApproval: rules.RequiresApproval,
		SpecialNotes:     rules.SpecialNotes,
	}
}

func convertSalesListingToProto(listing *propertyDomain.SalesListing) *listingv1.SalesListing {
	if listing == nil {
		return nil
	}

	result := &listingv1.SalesListing{
		Id:              listing.ID.String(),
		TenantId:        listing.TenantID.String(),
		PropertyId:      listing.PropertyID.String(),
		ListingType:     convertListingTypeToProto(listing.ListingType),
		Status:          convertListingStatusToProto(listing.Status),
		Price:           shared.ConvertListingMoneyToProto(listing.Price),
		Description:     listing.Description,
		IsExclusive:     listing.IsExclusive,
		ListedBy:        listing.ListedBy.String(),
		ListedAt:        timestamppb.New(listing.ListedAt),
		CommissionRate:  listing.CommissionRate,
		ContactInfo:     convertContactInfoToProto(listing.ContactInfo),
		ViewingRules:    convertViewingRulesToProto(listing.ViewingRules),
		ViewCount:       int32(listing.ViewCount),
		InquiryCount:    int32(listing.InquiryCount),
		ViewingCount:    int32(listing.ViewingCount),
		CreatedAt:       timestamppb.New(listing.CreatedAt),
		UpdatedAt:       timestamppb.New(listing.UpdatedAt),
		Version:         int64(listing.Version),
	}

	if listing.MinimumOffer != nil {
		result.MinimumOffer = shared.ConvertListingMoneyToProto(*listing.MinimumOffer)
	}

	if listing.ExpiresAt != nil {
		result.ExpiresAt = timestamppb.New(*listing.ExpiresAt)
	}

	if listing.FeaturedUntil != nil {
		result.FeaturedUntil = timestamppb.New(*listing.FeaturedUntil)
	}

	return result
}

func convertRentalListingToProto(listing *propertyDomain.RentalListing) *listingv1.RentalListing {
	if listing == nil {
		return nil
	}

	result := &listingv1.RentalListing{
		Id:              listing.ID.String(),
		TenantId:        listing.TenantID.String(),
		PropertyId:      listing.PropertyID.String(),
		ListingType:     convertListingTypeToProto(listing.ListingType),
		Status:          convertListingStatusToProto(listing.Status),
		MonthlyRent:     shared.ConvertListingMoneyToProto(listing.MonthlyRent),
		Description:     listing.Description,
		MinLeaseTerm:    int32(listing.MinLeaseTerm),
		MaxLeaseTerm:    int32(listing.MaxLeaseTerm),
		SecurityDeposit: shared.ConvertListingMoneyToProto(listing.SecurityDeposit),
		PetsAllowed:     listing.PetsAllowed,
		SmokingAllowed:  listing.SmokingAllowed,
		ListedBy:        listing.ListedBy.String(),
		ListedAt:        timestamppb.New(listing.ListedAt),
		ContactInfo:     convertContactInfoToProto(listing.ContactInfo),
		ViewingRules:    convertViewingRulesToProto(listing.ViewingRules),
		ViewCount:       int32(listing.ViewCount),
		InquiryCount:    int32(listing.InquiryCount),
		ViewingCount:    int32(listing.ViewingCount),
		CreatedAt:       timestamppb.New(listing.CreatedAt),
		UpdatedAt:       timestamppb.New(listing.UpdatedAt),
		Version:         int64(listing.Version),
	}

	if listing.ExpiresAt != nil {
		result.ExpiresAt = timestamppb.New(*listing.ExpiresAt)
	}

	if listing.FeaturedUntil != nil {
		result.FeaturedUntil = timestamppb.New(*listing.FeaturedUntil)
	}

	return result
}

func convertPropertyViewingToProto(viewing *propertyDomain.PropertyViewing) *listingv1.PropertyViewing {
	if viewing == nil {
		return nil
	}

	result := &listingv1.PropertyViewing{
		Id:              viewing.ID.String(),
		TenantId:        viewing.TenantID.String(),
		ListingId:       viewing.ListingID.String(),
		ViewerId:        viewing.ViewerID.String(),
		ScheduledAt:     timestamppb.New(viewing.ScheduledAt),
		Duration:        int32(viewing.Duration),
		Status:          convertViewingStatusToProto(viewing.Status),
		ViewingType:     convertViewingTypeToProto(viewing.ViewingType),
		ViewerName:      viewing.ViewerName,
		ViewerPhone:     convertPhoneToProto(viewing.ViewerPhone),
		ViewerEmail:     convertEmailToProto(viewing.ViewerEmail),
		GroupSize:       int32(viewing.GroupSize),
		RequestedAt:     timestamppb.New(viewing.RequestedAt),
		SpecialRequests: viewing.SpecialRequests,
		ViewingNotes:    viewing.ViewingNotes,
		Feedback:        viewing.Feedback,
		CreatedAt:       timestamppb.New(viewing.CreatedAt),
		UpdatedAt:       timestamppb.New(viewing.UpdatedAt),
	}

	if viewing.ConfirmedAt != nil {
		result.ConfirmedAt = timestamppb.New(*viewing.ConfirmedAt)
	}
	if viewing.CompletedAt != nil {
		result.CompletedAt = timestamppb.New(*viewing.CompletedAt)
	}
	if viewing.CancelledAt != nil {
		result.CancelledAt = timestamppb.New(*viewing.CancelledAt)
		result.CancellationReason = viewing.CancellationReason
	}
	if viewing.Rating != nil {
		result.Rating = wrapperspb.Int32(int32(*viewing.Rating))
	}

	return result
}

// Sales Listing Operations

// CreateSalesListing creates a new sales listing
func (s *ListingServiceServer) CreateSalesListing(ctx context.Context, req *listingv1.CreateSalesListingRequest) (*listingv1.CreateSalesListingResponse, error) {
	start := time.Now()

	// Validate required fields
	if req.TenantId == "" || req.PropertyId == "" || req.Price == nil || req.ContactInfo == nil || req.ListedBy == "" {
		return nil, status.Error(codes.InvalidArgument, "missing required fields")
	}

	// Parse IDs
	tenantID, err := domain.ParseID(req.TenantId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	propertyID, err := domain.ParseID(req.PropertyId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid property_id format")
	}

	listedBy, err := domain.ParseID(req.ListedBy)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid listed_by format")
	}

	// Convert proto request to service request
	serviceReq := services.CreateSalesListingRequest{
		PropertyID:       propertyID,
		ListingType:      convertListingTypeFromProto(req.ListingType),
		Price:            shared.ConvertListingMoneyFromProto(req.Price),
		Description:      req.Description,
		IsExclusive:      req.IsExclusive,
		CommissionRate:   req.CommissionRate,
		ContactInfo:      convertContactInfoFromProto(req.ContactInfo),
		ViewingRules:     convertViewingRulesFromProto(req.ViewingRules),
		MarketingChannels: req.MarketingChannels,
	}

	if req.MinimumOffer != nil {
		minOffer := shared.ConvertListingMoneyFromProto(req.MinimumOffer)
		serviceReq.MinimumOffer = &minOffer
	}

	if req.FeaturedUntil != nil {
		featuredTime := req.FeaturedUntil.AsTime()
		serviceReq.FeaturedUntil = &featuredTime
	}

	if req.ExpiresAt != nil {
		expiresTime := req.ExpiresAt.AsTime()
		serviceReq.ExpiresAt = &expiresTime
	}

	// Call service
	response, err := s.listingService.CreateSalesListing(ctx, serviceReq, listedBy, tenantID)
	if err != nil {
		s.metrics.RecordRequest("listing", "CreateSalesListing", "error", time.Since(start))
		s.logger.Error("Failed to create sales listing",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: req.TenantId},
		)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to create sales listing: %v", err))
	}

	s.metrics.RecordRequest("listing", "CreateSalesListing", "success", time.Since(start))

	return &listingv1.CreateSalesListingResponse{
		Listing: convertSalesListingToProto(response.Listing),
		Message: "Sales listing created successfully",
	}, nil
}

// GetSalesListing retrieves a sales listing by ID
func (s *ListingServiceServer) GetSalesListing(ctx context.Context, req *listingv1.GetSalesListingRequest) (*listingv1.GetSalesListingResponse, error) {
	start := time.Now()

	// Validate required fields
	if req.ListingId == "" || req.UserId == "" || req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "missing required fields")
	}

	// Parse IDs
	listingID, err := domain.ParseID(req.ListingId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid listing_id format")
	}

	userID, err := domain.ParseID(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	tenantID, err := domain.ParseID(req.TenantId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	// Call service
	response, err := s.listingService.GetSalesListing(ctx, listingID, userID, tenantID)
	if err != nil {
		s.metrics.RecordRequest("listing", "GetSalesListing", "error", time.Since(start))
		if err == services.ErrListingNotFound {
			return nil, status.Error(codes.NotFound, "sales listing not found")
		}
		if err == services.ErrUnauthorizedListing {
			return nil, status.Error(codes.PermissionDenied, "unauthorized access")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get sales listing: %v", err))
	}

	s.metrics.RecordRequest("listing", "GetSalesListing", "success", time.Since(start))

	return &listingv1.GetSalesListingResponse{
		Listing: convertSalesListingToProto(response.Listing),
	}, nil
}

// ListActiveSalesListings lists active sales listings
func (s *ListingServiceServer) ListActiveSalesListings(ctx context.Context, req *listingv1.ListActiveSalesListingsRequest) (*listingv1.ListActiveSalesListingsResponse, error) {
	start := time.Now()

	// Validate required fields
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "missing tenant_id")
	}

	// Parse tenant ID
	tenantID, err := domain.ParseID(req.TenantId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	// Call service
	response, err := s.listingService.ListActiveSalesListings(ctx, tenantID, int(req.Limit), int(req.Offset))
	if err != nil {
		s.metrics.RecordRequest("listing", "ListActiveSalesListings", "error", time.Since(start))
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to list active sales listings: %v", err))
	}

	s.metrics.RecordRequest("listing", "ListActiveSalesListings", "success", time.Since(start))

	// Convert response
	listings := make([]*listingv1.SalesListing, len(response.Listings))
	for i, listing := range response.Listings {
		listings[i] = convertSalesListingToProto(listing)
	}

	return &listingv1.ListActiveSalesListingsResponse{
		Listings: listings,
		Total:    response.Total,
		Page:     int32(response.Page),
		PageSize: int32(response.PageSize),
	}, nil
}

// CreateRentalListing creates a new rental listing
func (s *ListingServiceServer) CreateRentalListing(ctx context.Context, req *listingv1.CreateRentalListingRequest) (*listingv1.CreateRentalListingResponse, error) {
	start := time.Now()

	// Validate required fields
	if req.TenantId == "" || req.PropertyId == "" || req.MonthlyRent == nil || req.ContactInfo == nil || req.ListedBy == "" {
		return nil, status.Error(codes.InvalidArgument, "missing required fields")
	}

	// Parse IDs
	tenantID, err := domain.ParseID(req.TenantId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	propertyID, err := domain.ParseID(req.PropertyId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid property_id format")
	}

	listedBy, err := domain.ParseID(req.ListedBy)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid listed_by format")
	}

	// Convert proto request to service request
	serviceReq := services.CreateRentalListingRequest{
		PropertyID:        propertyID,
		ListingType:       convertListingTypeFromProto(req.ListingType),
		MonthlyRent:       shared.ConvertListingMoneyFromProto(req.MonthlyRent),
		Description:       req.Description,
		MinLeaseTerm:      int(req.MinLeaseTerm),
		MaxLeaseTerm:      int(req.MaxLeaseTerm),
		SecurityDeposit:   shared.ConvertListingMoneyFromProto(req.SecurityDeposit),
		UtilitiesIncluded: req.UtilitiesIncluded,
		PetsAllowed:       req.PetsAllowed,
		SmokingAllowed:    req.SmokingAllowed,
		ContactInfo:       convertContactInfoFromProto(req.ContactInfo),
		ViewingRules:      convertViewingRulesFromProto(req.ViewingRules),
		MarketingChannels: req.MarketingChannels,
	}

	if req.FeaturedUntil != nil {
		featuredTime := req.FeaturedUntil.AsTime()
		serviceReq.FeaturedUntil = &featuredTime
	}

	if req.ExpiresAt != nil {
		expiresTime := req.ExpiresAt.AsTime()
		serviceReq.ExpiresAt = &expiresTime
	}

	// Call service
	response, err := s.listingService.CreateRentalListing(ctx, serviceReq, listedBy, tenantID)
	if err != nil {
		s.metrics.RecordRequest("listing", "CreateRentalListing", "error", time.Since(start))
		s.logger.Error("Failed to create rental listing",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: req.TenantId},
		)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to create rental listing: %v", err))
	}

	s.metrics.RecordRequest("listing", "CreateRentalListing", "success", time.Since(start))

	return &listingv1.CreateRentalListingResponse{
		Listing: convertRentalListingToProto(response.Listing),
		Message: "Rental listing created successfully",
	}, nil
}

// ScheduleViewing schedules a property viewing
func (s *ListingServiceServer) ScheduleViewing(ctx context.Context, req *listingv1.ScheduleViewingRequest) (*listingv1.ScheduleViewingResponse, error) {
	start := time.Now()

	// Validate required fields
	if req.TenantId == "" || req.ListingId == "" || req.ViewerName == "" || 
		req.ViewerPhone == nil || req.ViewerEmail == nil || req.ScheduledAt == nil || req.ScheduledBy == "" {
		return nil, status.Error(codes.InvalidArgument, "missing required fields")
	}

	// Parse IDs
	tenantID, err := domain.ParseID(req.TenantId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	listingID, err := domain.ParseID(req.ListingId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid listing_id format")
	}

	scheduledBy, err := domain.ParseID(req.ScheduledBy)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid scheduled_by format")
	}

	// Convert proto request to service request
	serviceReq := services.CreateViewingRequest{
		ListingID:       listingID,
		ViewerName:      req.ViewerName,
		ViewerPhone:     convertPhoneFromProto(req.ViewerPhone),
		ViewerEmail:     convertEmailFromProto(req.ViewerEmail),
		ScheduledAt:     req.ScheduledAt.AsTime(),
		Duration:        int(req.Duration),
		ViewingType:     convertViewingTypeFromProto(req.ViewingType),
		GroupSize:       int(req.GroupSize),
		SpecialRequests: req.SpecialRequests,
	}

	// Call service
	response, err := s.listingService.ScheduleViewing(ctx, serviceReq, scheduledBy, tenantID)
	if err != nil {
		s.metrics.RecordRequest("listing", "ScheduleViewing", "error", time.Since(start))
		s.logger.Error("Failed to schedule viewing",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: req.TenantId},
		)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to schedule viewing: %v", err))
	}

	s.metrics.RecordRequest("listing", "ScheduleViewing", "success", time.Since(start))

	return &listingv1.ScheduleViewingResponse{
		Viewing: convertPropertyViewingToProto(response.Viewing),
		Message: "Viewing scheduled successfully",
	}, nil
}

// Placeholder implementations for remaining methods
func (s *ListingServiceServer) UpdateSalesListing(ctx context.Context, req *listingv1.UpdateSalesListingRequest) (*listingv1.UpdateSalesListingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateSalesListing not yet implemented")
}

func (s *ListingServiceServer) SearchSalesListings(ctx context.Context, req *listingv1.SearchSalesListingsRequest) (*listingv1.SearchSalesListingsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "SearchSalesListings not yet implemented")
}

func (s *ListingServiceServer) GetRentalListing(ctx context.Context, req *listingv1.GetRentalListingRequest) (*listingv1.GetRentalListingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetRentalListing not yet implemented")
}

func (s *ListingServiceServer) UpdateRentalListing(ctx context.Context, req *listingv1.UpdateRentalListingRequest) (*listingv1.UpdateRentalListingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateRentalListing not yet implemented")
}

func (s *ListingServiceServer) ListActiveRentalListings(ctx context.Context, req *listingv1.ListActiveRentalListingsRequest) (*listingv1.ListActiveRentalListingsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListActiveRentalListings not yet implemented")
}

func (s *ListingServiceServer) SearchRentalListings(ctx context.Context, req *listingv1.SearchRentalListingsRequest) (*listingv1.SearchRentalListingsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "SearchRentalListings not yet implemented")
}

func (s *ListingServiceServer) GetViewing(ctx context.Context, req *listingv1.GetViewingRequest) (*listingv1.GetViewingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetViewing not yet implemented")
}

func (s *ListingServiceServer) ConfirmViewing(ctx context.Context, req *listingv1.ConfirmViewingRequest) (*listingv1.ConfirmViewingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ConfirmViewing not yet implemented")
}

func (s *ListingServiceServer) CompleteViewing(ctx context.Context, req *listingv1.CompleteViewingRequest) (*listingv1.CompleteViewingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CompleteViewing not yet implemented")
}

func (s *ListingServiceServer) CancelViewing(ctx context.Context, req *listingv1.CancelViewingRequest) (*listingv1.CancelViewingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CancelViewing not yet implemented")
}

func (s *ListingServiceServer) ListViewingsByListing(ctx context.Context, req *listingv1.ListViewingsByListingRequest) (*listingv1.ListViewingsByListingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListViewingsByListing not yet implemented")
}