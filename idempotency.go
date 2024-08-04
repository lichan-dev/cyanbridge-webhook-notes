package webhooknotes

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// Store tracks recently processed webhook event IDs in memory with TTL.
// In production, use Redis SETNX with expiry or a unique database constraint.
type Store struct {
	mu   sync.Mutex
	ttl  time.Duration
	seen map[string]time.Time
}

func NewStore(ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &Store{
		ttl:  ttl,
		seen: make(map[string]time.Time),
	}
}

// Claim returns true if eventID is not present or its previous record expired.
func (s *Store) Claim(eventID string, now time.Time) bool {
	if eventID == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for k, exp := range s.seen {
		if !now.Before(exp) {
			delete(s.seen, k)
		}
	}
	if _, exists := s.seen[eventID]; exists {
		return false
	}
	s.seen[eventID] = now.Add(s.ttl)
	return true
}

// VerifyHMACSHA256 checks a hex-encoded HMAC-SHA256 signature in constant time.
func VerifyHMACSHA256(secret, payload []byte, providedHex string) bool {
	provided, err := hex.DecodeString(providedHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return hmac.Equal(mac.Sum(nil), provided)
}
