package chuteclaim_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"transitmesh/internal/scenarios/chuteclaim"
)

func TestSortingChuteClaimPublicBehavior(t *testing.T) {
	c := chuteclaim.NewCoordinator()
	release := make(chan struct{})
	var arrived atomic.Int32
	c.SetBarrier(func() {
		if arrived.Add(1) == 2 {
			close(release)
		}
		<-release
	})
	var wg sync.WaitGroup
	results := make(chan bool, 2)
	for _, station := range []string{"north", "south"} {
		wg.Add(1)
		go func(s string) { defer wg.Done(); results <- c.Claim(s, "kit-batch-7") }(station)
	}
	wg.Wait()
	close(results)
	successes := 0
	for ok := range results {
		if ok {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one batch owner, got %d", successes)
	}
	if owner, ok := c.Owner("kit-batch-7"); !ok || (owner != "north" && owner != "south") {
		t.Fatalf("invalid owner %q %v", owner, ok)
	}
}
