package webhooknotes

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreClaimConcurrentDuplicate(t *testing.T) {
	store := NewStore()
	now := time.Date(2024, 3, 19, 12, 0, 0, 0, time.UTC)
	var winners atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if store.Claim("evt_20240319_001", now) {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := winners.Load(); got != 1 {
		t.Fatalf("expected exactly 1 winner, got %d", got)
	}
}
