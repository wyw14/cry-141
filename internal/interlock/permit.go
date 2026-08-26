package interlock

import (
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/model"
    "github.com/wyw14/cry-141/internal/sensor"
)

type Manager struct { permits map[uuid.UUID]model.Permit }
func NewManager() *Manager { return &Manager{permits:make(map[uuid.UUID]model.Permit)} }
func (m *Manager) ThermalPermit(incident model.Incident, registry *sensor.Registry, rack string, required int) model.Permit { granted:=registry.IndependentCount(rack)>=required; permit:=model.Permit{ID:uuid.New(),IncidentID:incident.ID,Generation:incident.Generation,Granted:granted}; if !granted { permit.Reason="independent temperature evidence is insufficient" }; m.permits[permit.ID]=permit; return permit }
func (m *Manager) Get(id uuid.UUID) (model.Permit,bool) { permit,ok:=m.permits[id]; return permit,ok }
