package sensor

import (
	"github.com/wyw14/cry-141/internal/model"
	"testing"
	"time"
)

func TestThermalRecoveryBreaksOnInletSensorGap(t *testing.T) {
	now := time.Now()
	samples := []model.Sample{{RackID: "rack-a", ZoneID: "north", SourceID: "inlet", Value: 24, At: now, Online: true}, {RackID: "rack-a", ZoneID: "north", SourceID: "inlet", Value: 24, At: now.Add(3 * time.Minute), Online: true}}
	if StableDwell(samples, 2*time.Minute) {
		t.Fatal("gap counted as stable dwell")
	}
}
