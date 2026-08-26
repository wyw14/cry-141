package rack

import (
    "github.com/wyw14/cry-141/internal/hall"
    "github.com/wyw14/cry-141/internal/model"
    "github.com/wyw14/cry-141/internal/sensor"
)

type Controller struct { halls *hall.State; sensors *sensor.Registry; racks map[string]model.Rack }
func NewController(halls *hall.State, sensors *sensor.Registry) *Controller { return &Controller{halls:halls,sensors:sensors,racks:make(map[string]model.Rack)} }
func (c *Controller) Register(rack model.Rack) { c.racks[rack.ID]=rack; c.halls.AddRack(rack.ID,rack.ZoneID) }
func (c *Controller) Move(id, zone string) bool { if !c.halls.MoveRack(id,zone) { return false }; rack:=c.racks[id]; rack.ZoneID=zone; rack.Revision=c.halls.Revision(); c.racks[id]=rack; c.sensors.Reset(id); return true }
func (c *Controller) Rack(id string) (model.Rack,bool) { rack,ok:=c.racks[id]; return rack,ok }
