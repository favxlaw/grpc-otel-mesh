package main

import (
	"context"

	userspb "github.com/mabdullahsari/grpc-otel-mesh/services/user/proto/users"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type userServer struct {
	userspb.UnimplementedUserServiceServer
	store *userStore
}

func newUserServer(store *userStore) *userServer {
	return &userServer{store: store}
}

func (s *userServer) GetUser(ctx context.Context, req *userspb.GetUserRequest) (*userspb.GetUserResponse, error) {
	u, ok := s.store.getUser(req.UserId)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "user %s not found", req.UserId)
	}

	return &userspb.GetUserResponse{
		UserId: u.UserID,
		Name:   u.Name,
		Email:  u.Email,
		Active: u.Active,
	}, nil
}

func (s *userServer) ValidateUser(ctx context.Context, req *userspb.ValidateUserRequest) (*userspb.ValidateUserResponse, error) {
	valid, msg, exists := s.store.validateUser(req.UserId)
	if !exists {
		return nil, status.Errorf(codes.NotFound, "user %s not found", req.UserId)
	}

	return &userspb.ValidateUserResponse{
		Valid:   valid,
		Message: msg,
	}, nil
}
