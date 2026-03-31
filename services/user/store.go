package main

import (
	"strconv"
	"strings"
	"sync"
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
