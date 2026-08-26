package power

import (
	"testing"
)

func TestPowerTransferRetryRequiresCurrentBreakerProof(t *testing.T) {
	m := NewManager()
	first := m.Begin("bus-a")
	if !m.Acknowledge(first.ID, first.Generation) {
		t.Fatal("first proof failed")
	}
	second := m.Begin("bus-b")
	if m.Complete(second.ID, second.Generation) {
		t.Fatal("retry reused previous breaker proof")
	}
	if !m.Acknowledge(second.ID, second.Generation) || !m.Complete(second.ID, second.Generation) {
		t.Fatal("current transfer did not complete")
	}
}
