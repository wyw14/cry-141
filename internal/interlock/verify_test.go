package interlock

import (
	"github.com/wyw14/cry-141/internal/model"
	"github.com/wyw14/cry-141/internal/sensor"
	"testing"
	"time"
)

func TestThermalPermitRequiresIndependentTemperatureSources(t *testing.T) {
	s := sensor.NewRegistry()
	now := time.Now()
	raw := sensor.NewSample("rack-a", "north", "inlet", 24, now)
	s.Record(raw)
	s.Record(sensor.DeriveHotspot(raw, 29))
	incident := model.NewIncident("north", "balanced")
	m := NewManager()
	permit := m.ThermalPermit(incident, s, "rack-a", 2)
	if permit.Granted {
		t.Fatal("derived source counted as independent")
	}
}
