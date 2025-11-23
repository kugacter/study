package handler

import (
	"context"
	"ecom/users-service/api/proto"
	"ecom/users-service/internal/core/command"
	"ecom/users-service/internal/core/query"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GRPCServer implements the gRPC server for the User service.
type GRPCServer struct {
	proto.UnimplementedUserServiceServer
	createUserHandler *command.CreateUserHandler
	getUserHandler    *query.GetUserByIDHandler
}

func NewGRPCServer(createUser *command.CreateUserHandler, getUser *query.GetUserByIDHandler) *GRPCServer {
	return &GRPCServer{
		createUserHandler: createUser,
		getUserHandler:    getUser,
	}
}

func (s *GRPCServer) CreateUser(ctx context.Context, req *proto.CreateUserRequest) (*proto.User, error) {
	cmd := command.CreateUserCommand{
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	}
	user, err := s.createUserHandler.Handle(ctx, cmd)
	if err != nil {
		return nil, err // Proper error handling should be added (e.g., mapping to gRPC status codes)
	}

	return &proto.User{
		Id:        user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}, nil
}

func (s *GRPCServer) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.User, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, err // Invalid ID format
	}

	user, err := s.getUserHandler.Handle(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, err // Not found
	}

	return &proto.User{
		Id:        user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}, nil
}
