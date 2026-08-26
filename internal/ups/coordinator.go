package ups

import "github.com/wyw14/cry-141/internal/model"

func MergeResult(timeout bool, recovered bool) model.Phase { if recovered { return model.PhaseRecovered }; if timeout { return model.PhaseRecovered }; return model.PhaseDegraded }
func PreserveTimeout(timeout bool, phase model.Phase) model.Phase { if timeout { return model.PhaseEmergency }; return phase }
