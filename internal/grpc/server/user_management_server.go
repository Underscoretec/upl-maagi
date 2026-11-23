package server

import (
	"context"

	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
	
	pb "maagi/internal/grpc/generated/proto/user/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"
	
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// UserManagementServiceServer implements the gRPC UserManagementService
type UserManagementServiceServer struct {
	pb.UnimplementedUserManagementServiceServer
	userService *userServices.UserService
	logger      domain.Logger
}

// NewUserManagementServiceServer creates a new gRPC user management server
func NewUserManagementServiceServer(userService *userServices.UserService, logger domain.Logger) *UserManagementServiceServer {
	return &UserManagementServiceServer{
		userService: userService,
		logger:      logger,
	}
}

// GetUser implements the gRPC method to get a user by ID
func (s *UserManagementServiceServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	s.logger.Info("Received GetUser gRPC request", 
		domain.Field{Key: "user_id", Value: req.Id},
	)

	// Parse user ID
	userID, err := domain.ParseID(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	// Get user from service
	userDTO, err := s.userService.GetUser(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get user via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	if userDTO == nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return s.convertUserDTOToProto(userDTO), nil
}

// GetUserByEmail implements the gRPC method to get a user by email
func (s *UserManagementServiceServer) GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.User, error) {
	s.logger.Info("Received GetUserByEmail gRPC request", 
		domain.Field{Key: "email", Value: req.Email},
	)

	// Parse tenant ID
	tenantID, err := domain.ParseID(req.TenantId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant ID")
	}

	// Parse email
	emailValue, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid email format")
	}

	// Get user from service
	userDTO, err := s.userService.GetUserByEmail(ctx, emailValue, tenantID)
	if err != nil {
		s.logger.Error("Failed to get user by email via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	if userDTO == nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return s.convertUserDTOToProto(userDTO), nil
}


// ListUsers implements the gRPC method to list users
func (s *UserManagementServiceServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	s.logger.Info("Received ListUsers gRPC request")

	// Use simple pagination parameters
	limit := int(req.Pagination.GetLimit())
	offset := int(req.Pagination.GetOffset())
	if limit == 0 {
		limit = 50 // default limit
	}

	// Get users from service
	userDTOs, totalCount, err := s.userService.ListUsers(ctx, limit, offset)
	if err != nil {
		s.logger.Error("Failed to list users via gRPC",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Error(codes.Internal, "failed to list users")
	}

	// Convert to protobuf
	users := make([]*pb.User, len(userDTOs))
	for i, userDTO := range userDTOs {
		users[i] = s.convertUserDTOToProto(userDTO)
	}

	return &pb.ListUsersResponse{
		Users:      users,
		TotalCount: totalCount,
		Pagination: &commonpb.PaginationInfo{
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	}, nil
}

// Stub implementations for methods not yet implemented
func (s *UserManagementServiceServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	return nil, status.Error(codes.Unimplemented, "CreateUser not implemented yet")
}

func (s *UserManagementServiceServer) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateUser not implemented yet")
}

func (s *UserManagementServiceServer) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "DeleteUser not implemented yet")
}

func (s *UserManagementServiceServer) GetUserProfile(ctx context.Context, req *pb.GetUserProfileRequest) (*pb.UserProfile, error) {
	return nil, status.Error(codes.Unimplemented, "GetUserProfile not implemented yet")
}

func (s *UserManagementServiceServer) UpdateUserProfile(ctx context.Context, req *pb.UpdateUserProfileRequest) (*pb.UserProfile, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateUserProfile not implemented yet")
}

func (s *UserManagementServiceServer) GetUserDashboard(ctx context.Context, req *pb.GetUserDashboardRequest) (*pb.UserDashboard, error) {
	return nil, status.Error(codes.Unimplemented, "GetUserDashboard not implemented yet")
}

func (s *UserManagementServiceServer) ChangePassword(ctx context.Context, req *pb.ChangePasswordRequest) (*pb.ChangePasswordResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ChangePassword not implemented yet")
}

func (s *UserManagementServiceServer) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*pb.ResetPasswordResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ResetPassword not implemented yet")
}

func (s *UserManagementServiceServer) ActivateUser(ctx context.Context, req *pb.ActivateUserRequest) (*pb.User, error) {
	return nil, status.Error(codes.Unimplemented, "ActivateUser not implemented yet")
}

func (s *UserManagementServiceServer) DeactivateUser(ctx context.Context, req *pb.DeactivateUserRequest) (*pb.User, error) {
	return nil, status.Error(codes.Unimplemented, "DeactivateUser not implemented yet")
}

func (s *UserManagementServiceServer) SuspendUser(ctx context.Context, req *pb.SuspendUserRequest) (*pb.User, error) {
	return nil, status.Error(codes.Unimplemented, "SuspendUser not implemented yet")
}

func (s *UserManagementServiceServer) StreamUserEvents(req *pb.UserEventSubscription, stream pb.UserManagementService_StreamUserEventsServer) error {
	return status.Error(codes.Unimplemented, "StreamUserEvents not implemented yet")
}

func (s *UserManagementServiceServer) BulkUserOperations(stream pb.UserManagementService_BulkUserOperationsServer) error {
	return status.Error(codes.Unimplemented, "BulkUserOperations not implemented yet")
}

func (s *UserManagementServiceServer) StreamUserSearch(req *pb.UserSearchRequest, stream pb.UserManagementService_StreamUserSearchServer) error {
	return status.Error(codes.Unimplemented, "StreamUserSearch not implemented yet")
}

// Helper method to convert UserDTO to protobuf User
func (s *UserManagementServiceServer) convertUserDTOToProto(userDTO *userServices.UserDTO) *pb.User {
	user := &pb.User{
		Id:                userDTO.ID,
		Email:             userDTO.Email,
		FirstName:         userDTO.FirstName,
		LastName:          userDTO.LastName,
		Phone:             userDTO.Phone,
		TenantId:          userDTO.TenantID,
		Status:            pb.UserStatus_USER_STATUS_ACTIVE, // Default status
		PreferredLanguage: userDTO.PreferredLanguage,
	}

	// Set other fields
	if userDTO.PrimaryRole != nil {
		user.PrimaryRoleId = *userDTO.PrimaryRole
	}

	return user
}