package webhooknotes

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreClaimConcurrentDuplicate(t *testing.T) {
	store := NewStore(10 * time.Minute)
	now := time.Date(2024, 8, 4, 14, 0, 0, 0, time.UTC)
	var winners atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if store.Claim("evt_20240804_001", now) {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := winners.Load(); got != 1 {
		t.Fatalf("expected exactly 1 winner, got %d", got)
	}
	if !store.Claim("evt_20240804_001", now.Add(11*time.Minute)) {
		t.Fatalf("expected event ID to be claimable after TTL expiry")
	}
}

func TestVerifyHMACSHA256(t *testing.T) {
	secret := []byte("demo-webhook-secret")
	body := []byte(`{"order_id":"ORD-1001","amount":1200}`)
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	if !VerifyHMACSHA256(secret, body, sig) {
		t.Fatal("expected valid signature to pass")
	}
	if VerifyHMACSHA256(secret, body, "00ff") {
		t.Fatal("expected invalid signature to fail")
	}
}
