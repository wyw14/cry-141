package ups

import (
	"github.com/wyw14/cry-141/internal/model"
	"testing"
)

func TestIncidentResultPreservesUPSBypassTimeout(t *testing.T) {
	if got := MergeResult(true, true); got != model.PhaseEmergency {
		t.Fatalf("phase=%s", got)
	}
}
