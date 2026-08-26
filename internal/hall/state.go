package hall

import (
    "sync"
    "github.com/wyw14/cry-141/internal/model"
)

type State struct { mu sync.RWMutex; zones map[string]model.Zone; racks map[string]model.Rack; revision uint64 }
func NewState() *State { return &State{zones: make(map[string]model.Zone), racks: make(map[string]model.Rack), revision: 1} }
func (s *State) AddZone(id, name string) { s.mu.Lock(); defer s.mu.Unlock(); s.zones[id] = model.Zone{ID:id, Name:name, Revision:s.revision}; s.revision++ }
func (s *State) AddRack(id, zone string) { s.mu.Lock(); defer s.mu.Unlock(); s.racks[id] = model.Rack{ID:id, ZoneID:zone, Revision:s.revision}; s.revision++ }
func (s *State) MoveRack(id, zone string) bool { s.mu.Lock(); defer s.mu.Unlock(); rack, ok := s.racks[id]; if !ok { return false }; rack.ZoneID = zone; rack.Revision = s.revision; s.racks[id] = rack; s.revision++; return true }
func (s *State) Rack(id string) (model.Rack, bool) { s.mu.RLock(); defer s.mu.RUnlock(); rack, ok := s.racks[id]; return rack, ok }
func (s *State) Zones() []model.Zone { s.mu.RLock(); defer s.mu.RUnlock(); out := make([]model.Zone,0,len(s.zones)); for _, z := range s.zones { out = append(out,z) }; return out }
func (s *State) Revision() uint64 { s.mu.RLock(); defer s.mu.RUnlock(); return s.revision }
