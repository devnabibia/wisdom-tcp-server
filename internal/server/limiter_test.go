package server

import (
	"sync"
	"testing"
)

func TestConnectionLimiterEnforcesGlobalAndPerIPLimits(t *testing.T) {
	l := NewConnectionLimiter(2, 1)
	if !l.Acquire("192.0.2.1:1000") {
		t.Fatal("first connection rejected")
	}
	if l.Acquire("192.0.2.1:1001") {
		t.Fatal("per-IP limit was not enforced")
	}
	if !l.Acquire("192.0.2.2:1000") {
		t.Fatal("second IP should be accepted")
	}
	if l.Acquire("192.0.2.3:1000") {
		t.Fatal("global limit was not enforced")
	}
	l.Release("192.0.2.1:1000")
	if !l.Acquire("192.0.2.1:1002") {
		t.Fatal("released slot was not restored")
	}
	if got := l.Active(); got != 2 {
		t.Fatalf("active = %d, want 2", got)
	}
}

func TestConnectionLimiterConcurrent(t *testing.T) {
	l := NewConnectionLimiter(10, 10)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Acquire("192.0.2.1:1234") {
				l.Release("192.0.2.1:1234")
			}
		}()
	}
	wg.Wait()
	if got := l.Active(); got != 0 {
		t.Fatalf("active = %d, want 0", got)
	}
}
