package service

import (
	"testing"
)

func TestRecoveryLoadsWaterFencingBeforeCoolingDispatch(t *testing.T) {
	r := NewRuntime()
	order := r.RecoveryOrder()
	if len(order) < 3 || order[1] != "water-fencing" || order[2] != "chiller-dispatch" {
		t.Fatalf("order=%v", order)
	}
}
