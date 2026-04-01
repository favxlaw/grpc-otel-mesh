package main

import (
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type inventoryStore struct {
	mu    sync.RWMutex
	stock map[string]int32
}

func newInventoryStore(initial string) *inventoryStore {
	s := &inventoryStore{
		stock: make(map[string]int32),
	}
	if initial == "" {
		return s
	}
	for _, entry := range strings.Split(initial, ",") {
		parts := strings.SplitN(strings.TrimSpace(entry), ":", 2)
		if len(parts) != 2 {
			continue
		}
		qty, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 32)
		if err != nil {
			continue
		}
		s.stock[strings.TrimSpace(parts[0])] = int32(qty)
	}
	return s
}

func (s *inventoryStore) checkStock(itemID string, quantity int32) (int32, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	available, exists := s.stock[itemID]
	if !exists {
		return 0, false, false
	}
	return available, available >= quantity, true
}

// reserveStock re-validates availability under the write lock to prevent a TOCTOU race:
// checkStock may have confirmed sufficient stock, but another goroutine could have reserved
// the same units between that read and this write if we did not re-check here.
func (s *inventoryStore) reserveStock(itemID string, quantity int32) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	available, exists := s.stock[itemID]
	if !exists || available < quantity {
		return "", false
	}

	s.stock[itemID] -= quantity
	return uuid.New().String(), true
}
