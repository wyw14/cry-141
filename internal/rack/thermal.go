package rack

import (
    "time"
    "github.com/wyw14/cry-141/internal/sensor"
)

func (c *Controller) ThermalWindow(id string, minimum time.Duration) bool { return sensor.StableDwell(c.sensors.Samples(id),minimum) }
func (c *Controller) ThermalSources(id string, required int) bool { return c.sensors.IndependentCount(id)>=required }
