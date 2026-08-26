package rack

import (
    "time"
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/model"
)

func (c *Controller) RecoveryReady(id string, incident uuid.UUID, minimum time.Duration) bool { rack,ok:=c.racks[id]; return ok && rack.Safe && c.ThermalWindow(id,minimum) && incident!=uuid.Nil }
func RackPhase(rack model.Rack) model.Phase { if rack.Safe { return model.PhaseRecovered }; return model.PhaseDegraded }
