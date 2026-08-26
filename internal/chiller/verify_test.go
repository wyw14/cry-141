package chiller

import (
	"sync"
	"testing"
)

func TestConcurrentHallFailoversRespectChillerCapacity(t *testing.T) {
	p := NewPool(100)
	var wg sync.WaitGroup
	results := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(n int) { defer wg.Done(); results <- p.Acquire(string(rune('a'+n)), 80) }(i)
	}
	wg.Wait()
	close(results)
	ok := 0
	for result := range results {
		if result {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("successful leases=%d", ok)
	}
}
