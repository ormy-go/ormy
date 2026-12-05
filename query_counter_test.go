package ormy

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestQueryCounterConcurrentDefaultThreshold(t *testing.T) {
	ctx := WithQueryCounter(t.Context())
	counter := ctx.Value(queryCounterKey{}).(*queryCounter)
	var wg sync.WaitGroup
	var warnings atomic.Int32
	for range 32 {
		wg.Go(func() {
			if count, warn := counter.record("SELECT id FROM users WHERE id = ?"); warn {
				if count != 11 {
					t.Errorf("warning at query %d, want 11", count)
				}
				warnings.Add(1)
			}
		})
	}
	wg.Wait()
	if count := warnings.Load(); count != 1 {
		t.Errorf("got %d warnings for a single query shape, want 1", count)
	}
}
