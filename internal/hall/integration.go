package hall

import "github.com/wyw14/cry-141/internal/model"

func ZoneFor(state *State, rack string) (model.Zone, bool) { item, ok := state.Rack(rack); if !ok { return model.Zone{}, false }; for _, zone := range state.Zones() { if zone.ID == item.ZoneID { return zone, true } }; return model.Zone{}, false }
func ApplyCapacityRevision(state *State, revision uint64) bool { return state.Revision() >= revision }
