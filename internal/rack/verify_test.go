package rack

import (
	"github.com/wyw14/cry-141/internal/hall"
	"github.com/wyw14/cry-141/internal/model"
	"github.com/wyw14/cry-141/internal/sensor"
	"testing"
	"time"
)

func TestRackMoveInvalidatesPriorThermalWindow(t *testing.T) {
	h := hall.NewState()
	h.AddZone("north", "North")
	h.AddZone("west", "West")
	s := sensor.NewRegistry()
	c := NewController(h, s)
	c.Register(model.Rack{ID: "rack-a", ZoneID: "north"})
	now := time.Now()
	s.Record(sensor.NewSample("rack-a", "north", "inlet", 24, now))
	s.Record(sensor.NewSample("rack-a", "north", "inlet", 24, now.Add(time.Minute)))
	if !c.Move("rack-a", "west") {
		t.Fatal("move failed")
	}
	if c.ThermalWindow("rack-a", time.Minute) {
		t.Fatal("old window survived move")
	}
}
