package main

import (
	"context"
	"strconv"
	"strings"
	"sync"

	userspb "github.com/mabdullahsari/grpc-otel-mesh/services/user/proto/users"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type User struct {
	UserID string
	Name   string
	Email  string
	Active bool
}

type userStore struct {
	mu    sync.RWMutex
	users map[string]User
}

func newUserStore(initial string) *userStore {
	s := &userStore{
		users: make(map[string]User),
	}
	if initial == "" {
		return s
	}
	for _, entry := range strings.Split(initial, ",") {
		parts := strings.SplitN(strings.TrimSpace(entry), ":", 4)
		if len(parts) != 4 {
			continue
		}
		active, err := strconv.ParseBool(strings.TrimSpace(parts[3]))
		if err != nil {
			continue
		}
		id := strings.TrimSpace(parts[0])
		s.users[id] = User{
			UserID: id,
			Name:   strings.TrimSpace(parts[1]),
			Email:  strings.TrimSpace(parts[2]),
			Active: active,
		}
	}
	return s
}

func (s *userStore) getUser(userID string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[userID]
	return u, ok
}

func (s *userStore) validateUser(userID string) (bool, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[userID]
	if !ok {
		return false, "", false
	}
	if !u.Active {
		return false, "user account is inactive", true
	}
	return true, "user is valid", true
}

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
