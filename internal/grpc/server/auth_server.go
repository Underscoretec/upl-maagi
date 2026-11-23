package server

import (
	"context"
	"fmt"

	authServices "maagi/internal/modules/auth/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	
	pb "maagi/internal/grpc/generated/proto/auth/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"
	
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AuthServiceServer implements the gRPC AuthService
type AuthServiceServer struct {
	pb.UnimplementedAuthServiceServer
	authService *authServices.AuthService
	logger      domain.Logger
}

// NewAuthServiceServer creates a new gRPC auth server
func NewAuthServiceServer(authService *authServices.AuthService, logger domain.Logger) *AuthServiceServer {
	return &AuthServiceServer{
		authService: authService,
		logger:      logger,
	}
}

// Login implements the gRPC method
func (s *AuthServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	s.logger.Info("Received Login gRPC request", 
		domain.Field{Key: "email", Value: req.Email},
	)

	// Convert protobuf request to internal service request
	loginRequest := authServices.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	// Call the internal auth service
	response, err := s.authService.Login(ctx, loginRequest)
	if err != nil {
		s.logger.Error("Failed to authenticate user via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "email", Value: req.Email},
		)
		
		switch err {
		case authServices.ErrInvalidCredentials:
			return nil, status.Errorf(codes.Unauthenticated, "invalid email or password")
		default:
			return nil, status.Errorf(codes.Internal, "authentication failed: %v", err)
		}
	}

	// Convert response to protobuf
	return &pb.AuthResponse{
		User:         convertUserToPbUserProfile(response.User),
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		ExpiresIn:    response.ExpiresIn,
	}, nil
}

// RegisterUser implements the gRPC method
func (s *AuthServiceServer) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
	s.logger.Info("Received RegisterUser gRPC request", 
		domain.Field{Key: "email", Value: req.Email},
		domain.Field{Key: "user_type", Value: req.UserType.String()},
	)

	// Convert protobuf request to internal service request
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	registerRequest := authServices.RegisterUserRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		InitialRoleSlug: convertPbUserTypeToRoleSlug(req.UserType),
		TenantID:  tenantID,
		RoleNames: req.RoleNames,
	}

	// Call the internal auth service
	user, err := s.authService.RegisterUser(ctx, registerRequest)
	if err != nil {
		s.logger.Error("Failed to register user via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "email", Value: req.Email},
		)

		switch err {
		case authServices.ErrUserAlreadyExists:
			return nil, status.Errorf(codes.AlreadyExists, "user already exists with this email")
		default:
			return nil, status.Errorf(codes.Internal, "user registration failed: %v", err)
		}
	}

	// Convert response to protobuf
	return &pb.RegisterUserResponse{
		User:                    convertUserToPbUserProfile(user),
		EmailVerificationSent:   false, // TODO: implement email verification
		Message:                "User registered successfully",
	}, nil
}

// RefreshToken implements the gRPC method
func (s *AuthServiceServer) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.AuthResponse, error) {
	s.logger.Info("Received RefreshToken gRPC request")

	// Call the internal auth service
	response, err := s.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		s.logger.Error("Failed to refresh token via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)

		switch err {
		case authServices.ErrInvalidToken:
			return nil, status.Errorf(codes.Unauthenticated, "invalid refresh token")
		case authServices.ErrTokenExpired:
			return nil, status.Errorf(codes.Unauthenticated, "refresh token has expired")
		default:
			return nil, status.Errorf(codes.Internal, "token refresh failed: %v", err)
		}
	}

	// Convert response to protobuf
	return &pb.AuthResponse{
		User:         convertUserToPbUserProfile(response.User),
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		ExpiresIn:    response.ExpiresIn,
	}, nil
}

// Logout implements the gRPC method
func (s *AuthServiceServer) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	s.logger.Info("Received Logout gRPC request")

	// Call the internal auth service
	err := s.authService.Logout(ctx, req.RefreshToken)
	if err != nil {
		s.logger.Error("Failed to logout user via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Errorf(codes.Internal, "logout failed: %v", err)
	}

	return &pb.LogoutResponse{
		Success: true,
		Message: "Logout successful",
	}, nil
}

// ValidateToken implements the gRPC method
func (s *AuthServiceServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	s.logger.Info("Received ValidateToken gRPC request")

	// This would need a new method in AuthService for token validation
	// For now, we'll return a basic response
	// TODO: Implement proper token validation in AuthService
	
	return &pb.ValidateTokenResponse{
		Valid:     true,
		User:      nil, // TODO: Extract user from token
		Roles:     []string{}, // TODO: Extract roles from token
		ExpiresAt: 0, // TODO: Extract expiration from token
	}, nil
}

// GetUserProfile implements the gRPC method
func (s *AuthServiceServer) GetUserProfile(ctx context.Context, req *pb.GetUserProfileRequest) (*pb.UserProfile, error) {
	s.logger.Info("Received GetUserProfile gRPC request", 
		domain.Field{Key: "user_id", Value: req.UserId.Value},
	)

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	// Call the internal auth service
	user, err := s.authService.GetUserProfile(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get user profile via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: req.UserId.Value},
		)

		switch err {
		case authServices.ErrUserNotFound:
			return nil, status.Errorf(codes.NotFound, "user not found")
		default:
			return nil, status.Errorf(codes.Internal, "failed to get user profile: %v", err)
		}
	}

	return convertUserToPbUserProfile(user), nil
}

// UpdateUserProfile implements the gRPC method
func (s *AuthServiceServer) UpdateUserProfile(ctx context.Context, req *pb.UpdateUserProfileRequest) (*pb.UserProfile, error) {
	s.logger.Info("Received UpdateUserProfile gRPC request", 
		domain.Field{Key: "user_id", Value: req.UserId.Value},
	)

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	// Build updates map from protobuf optional fields
	updates := make(map[string]interface{})
	
	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Status != nil {
		updates["status"] = convertPbUserStatusToString(*req.Status)
	}
	
	// Add custom fields
	for key, value := range req.CustomFields {
		updates[fmt.Sprintf("custom_%s", key)] = value
	}

	// Call the internal auth service
	user, err := s.authService.UpdateUserProfile(ctx, userID, updates)
	if err != nil {
		s.logger.Error("Failed to update user profile via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: req.UserId.Value},
		)

		switch err {
		case authServices.ErrUserNotFound:
			return nil, status.Errorf(codes.NotFound, "user not found")
		default:
			return nil, status.Errorf(codes.Internal, "failed to update user profile: %v", err)
		}
	}

	return convertUserToPbUserProfile(user), nil
}

// AuthorizationServiceServer implements the gRPC AuthorizationService
type AuthorizationServiceServer struct {
	pb.UnimplementedAuthorizationServiceServer
	authorizationService *authServices.AuthorizationService
	logger               domain.Logger
}

// NewAuthorizationServiceServer creates a new gRPC authorization server
func NewAuthorizationServiceServer(authorizationService *authServices.AuthorizationService, logger domain.Logger) *AuthorizationServiceServer {
	return &AuthorizationServiceServer{
		authorizationService: authorizationService,
		logger:               logger,
	}
}

// CheckPermission implements the gRPC method
func (s *AuthorizationServiceServer) CheckPermission(ctx context.Context, req *pb.CheckPermissionRequest) (*pb.CheckPermissionResponse, error) {
	s.logger.Info("Received CheckPermission gRPC request", 
		domain.Field{Key: "user_id", Value: req.UserId.Value},
		domain.Field{Key: "resource", Value: req.Resource},
		domain.Field{Key: "action", Value: req.Action},
	)

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	// Call the internal authorization service
	permCheck := authServices.PermissionCheck{
		UserID:   userID,
		Resource: req.Resource,
		Action:   req.Action,
	}
	allowed, err := s.authorizationService.CheckPermission(ctx, permCheck)
	if err != nil {
		s.logger.Error("Failed to check permission via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Errorf(codes.Internal, "permission check failed: %v", err)
	}

	reason := "Access granted"
	if !allowed {
		reason = "Insufficient permissions"
	}

	return &pb.CheckPermissionResponse{
		Allowed: allowed,
		Reason:  reason,
	}, nil
}

// GetUserRoles implements the gRPC method
func (s *AuthorizationServiceServer) GetUserRoles(ctx context.Context, req *pb.GetUserRolesRequest) (*pb.GetUserRolesResponse, error) {
	s.logger.Info("Received GetUserRoles gRPC request", 
		domain.Field{Key: "user_id", Value: req.UserId.Value},
	)

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	// Get user permissions - simplified implementation using existing methods
	userPermissions, err := s.authorizationService.GetUserPermissions(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get user roles via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Errorf(codes.Internal, "failed to get user roles: %v", err)
	}

	// Convert permissions to strings
	var permissionStrings []string
	for _, perm := range userPermissions {
		for _, action := range perm.Actions {
			permissionStrings = append(permissionStrings, perm.Resource+":"+action)
		}
	}

	// Return empty roles for now since we're using simplified implementation
	return &pb.GetUserRolesResponse{
		Roles:       []*pb.UserRole{},
		Permissions: permissionStrings,
	}, nil
}

// AssignUserRole implements the gRPC method
func (s *AuthorizationServiceServer) AssignUserRole(ctx context.Context, req *pb.AssignUserRoleRequest) (*pb.AssignUserRoleResponse, error) {
	s.logger.Info("Received AssignUserRole gRPC request", 
		domain.Field{Key: "user_id", Value: req.UserId.Value},
		domain.Field{Key: "role_name", Value: req.RoleName},
	)

	_, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	_, err = domain.ParseID(req.AssignedBy.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid assigned_by: %v", err)
	}

	// Simplified implementation - role assignment not yet implemented
	return nil, status.Errorf(codes.Unimplemented, "role assignment not yet implemented")
}

// RevokeUserRole implements the gRPC method
func (s *AuthorizationServiceServer) RevokeUserRole(ctx context.Context, req *pb.RevokeUserRoleRequest) (*pb.RevokeUserRoleResponse, error) {
	s.logger.Info("Received RevokeUserRole gRPC request", 
		domain.Field{Key: "user_id", Value: req.UserId.Value},
		domain.Field{Key: "role_name", Value: req.RoleName},
	)

	_, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	_, err = domain.ParseID(req.RevokedBy.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid revoked_by: %v", err)
	}

	// Simplified implementation - role revocation not yet implemented
	return nil, status.Errorf(codes.Unimplemented, "role revocation not yet implemented")
}

// Helper functions for type conversions

func convertUserToPbUserProfile(user *userDomain.User) *pb.UserProfile {
	pbUser := &pb.UserProfile{
		Id:          &commonpb.ID{Value: user.GetID().String()},
		Email:       user.Email.String(),
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Phone:       user.Phone.String(),
		UserType:    convertRoleSlugToPbUserType(user.GetLegacyUserType()),
		Status:      convertStringToPbUserStatus(string(user.Status)),
		TenantId:    &commonpb.ID{Value: user.TenantID.String()},
		CreatedAt:   timestamppb.New(user.CreatedAt),
		UpdatedAt:   timestamppb.New(user.UpdatedAt),
		CustomFields: make(map[string]string),
	}

	if user.LastLoginAt != nil {
		pbUser.LastLogin = timestamppb.New(*user.LastLoginAt)
	}

	return pbUser
}

func convertPbUserTypeToRoleSlug(userType pb.UserType) string {
	switch userType {
	case pb.UserType_USER_TYPE_TENANT:
		return "tenant_admin"
	case pb.UserType_USER_TYPE_OWNER:
		return "property_owner" 
	case pb.UserType_USER_TYPE_AGENT:
		return "real_estate_agent"
	case pb.UserType_USER_TYPE_MANAGER:
		return "agency_admin"
	case pb.UserType_USER_TYPE_ADMIN:
		return "system_admin"
	default:
		return "tenant_admin" // Default fallback
	}
}

func convertRoleSlugToPbUserType(roleSlug string) pb.UserType {
	switch roleSlug {
	case "tenant_admin":
		return pb.UserType_USER_TYPE_TENANT
	case "property_owner":
		return pb.UserType_USER_TYPE_OWNER
	case "real_estate_agent":
		return pb.UserType_USER_TYPE_AGENT
	case "agency_admin":
		return pb.UserType_USER_TYPE_MANAGER
	case "system_admin":
		return pb.UserType_USER_TYPE_ADMIN
	default:
		return pb.UserType_USER_TYPE_UNSPECIFIED
	}
}

func convertStringToPbUserStatus(status string) pb.UserStatus {
	switch status {
	case "active":
		return pb.UserStatus_USER_STATUS_ACTIVE
	case "inactive":
		return pb.UserStatus_USER_STATUS_INACTIVE
	case "suspended":
		return pb.UserStatus_USER_STATUS_SUSPENDED
	case "pending_verification":
		return pb.UserStatus_USER_STATUS_PENDING_VERIFICATION
	default:
		return pb.UserStatus_USER_STATUS_UNSPECIFIED
	}
}

func convertPbUserStatusToString(status pb.UserStatus) string {
	switch status {
	case pb.UserStatus_USER_STATUS_ACTIVE:
		return "active"
	case pb.UserStatus_USER_STATUS_INACTIVE:
		return "inactive"
	case pb.UserStatus_USER_STATUS_SUSPENDED:
		return "suspended"
	case pb.UserStatus_USER_STATUS_PENDING_VERIFICATION:
		return "pending_verification"
	default:
		return "unspecified"
	}
}