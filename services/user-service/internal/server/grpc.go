package server

import (
	"context"

	"github.com/microservices-platform/shared/errors"
	"github.com/microservices-platform/shared/logger"
	"github.com/microservices-platform/user-service/internal/entity"
	"github.com/microservices-platform/user-service/internal/service"
	userpb "github.com/microservices-platform/user-service/proto/user/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type userGRPCServer struct {
	userpb.UnimplementedUserServiceServer
	svc *service.UserService
}

func NewUserGRPCServer(svc *service.UserService) userpb.UserServiceServer {
	return &userGRPCServer{svc: svc}
}

func appErrToGRPC(err error) error {
	if appErr, ok := err.(*errors.AppError); ok {
		switch appErr.Code {
		case 404:
			return status.Errorf(codes.NotFound, appErr.Message)
		case 409:
			return status.Errorf(codes.AlreadyExists, appErr.Message)
		case 400:
			return status.Errorf(codes.InvalidArgument, appErr.Message)
		default:
			return status.Errorf(codes.Internal, appErr.Message)
		}
	}
	return status.Errorf(codes.Internal, err.Error())
}

func (s *userGRPCServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	logger.Info("CreateUser: name=%s email=%s", req.GetName(), req.GetEmail())
	user, err := s.svc.Create(ctx, req.GetName(), req.GetEmail())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &userpb.CreateUserResponse{User: entityToProto(user)}, nil
}

func (s *userGRPCServer) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	logger.Info("GetUser: id=%s", req.GetId())
	user, err := s.svc.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &userpb.GetUserResponse{User: entityToProto(user)}, nil
}

func (s *userGRPCServer) GetUserByEmail(ctx context.Context, req *userpb.GetUserByEmailRequest) (*userpb.GetUserResponse, error) {
	logger.Info("GetUserByEmail: email=%s", req.GetEmail())
	user, err := s.svc.GetByEmail(ctx, req.GetEmail())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &userpb.GetUserResponse{User: entityToProto(user)}, nil
}

func (s *userGRPCServer) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.UpdateUserResponse, error) {
	logger.Info("UpdateUser: id=%s", req.GetId())
	user, err := s.svc.Update(ctx, req.GetId(), req.GetName(), req.GetEmail())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &userpb.UpdateUserResponse{User: entityToProto(user)}, nil
}

func (s *userGRPCServer) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error) {
	logger.Info("DeleteUser: id=%s", req.GetId())
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, appErrToGRPC(err)
	}
	return &userpb.DeleteUserResponse{Success: true}, nil
}

func (s *userGRPCServer) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	logger.Info("ListUsers")
	users, err := s.svc.List(ctx)
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	var protoUsers []*userpb.User
	for _, u := range users {
		protoUsers = append(protoUsers, entityToProto(u))
	}
	return &userpb.ListUsersResponse{Users: protoUsers}, nil
}

func entityToProto(u *entity.User) *userpb.User {
	return &userpb.User{
		Id:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: u.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
