package rack

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-141/internal/hall"
	"github.com/wyw14/cry-141/internal/journal"
	"github.com/wyw14/cry-141/internal/model"
	"github.com/wyw14/cry-141/internal/sensor"
	"testing"
)

func TestRackRecoveryWaitsForDurableThermalProof(t *testing.T) {
	h := hall.NewState()
	s := sensor.NewRegistry()
	c := NewController(h, s)
	c.Register(model.Rack{ID: "rack-a", ZoneID: "north"})
	store := journal.NewStore("invalid\x00path")
	if err := c.PublishSafe(store, "rack-a", uuid.New()); err == nil {
		t.Fatal("expected durable failure")
	}
	rack, _ := c.Rack("rack-a")
	if rack.Safe {
		t.Fatal("rack marked safe before durable proof")
	}
}
