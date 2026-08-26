package hall

import "github.com/wyw14/cry-141/internal/model"

func SafePhase(phase model.Phase) bool { return phase == model.PhaseNormal || phase == model.PhaseRecovered }
func RouteAllowed(state *State, rack string, zone string) bool { rackState, ok := state.Rack(rack); return ok && rackState.ZoneID == zone }
