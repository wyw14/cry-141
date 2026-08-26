package service

import (
	"testing"
)

func TestRecoveryLoadsContainmentTopologyBeforeAirflow(t *testing.T) {
	r := NewRuntime()
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	if !RecoveryReady(r.BootOrder()) {
		t.Fatalf("order=%v", r.BootOrder())
	}
}
