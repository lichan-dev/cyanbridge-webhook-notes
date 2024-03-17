package webhooknotes

import (
	"sync"
	"time"
)

// Store tracks recently processed webhook event IDs in memory.
// In production, swap the backing map with Redis SETNX or a unique DB index.
type Store struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func NewStore() *Store {
	return &Store{seen: make(map[string]time.Time)}
}

// Claim returns true if eventID has not been processed yet.
func (s *Store) Claim(eventID string, now time.Time) bool {
	if eventID == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.seen[eventID]; exists {
		return false
	}
	s.seen[eventID] = now
	return true
}
