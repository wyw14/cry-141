package interlock

import "github.com/wyw14/cry-141/internal/model"

func AllowsPhase(permit model.Permit, phase model.Phase) bool { return permit.Granted && phase != model.PhaseEmergency }
func CurrentGeneration(permit model.Permit, generation uint64) bool { return permit.Generation == generation }
