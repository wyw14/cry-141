package chiller

import "github.com/wyw14/cry-141/internal/model"

func ResultPhase(timeout bool, recovered bool) model.Phase {
	if timeout {
		return model.PhaseEmergency
	}
	if recovered {
		return model.PhaseRecovered
	}
	return model.PhaseDegraded
}
func RecoveryReady(phase model.Phase) bool { return phase == model.PhaseRecovered }
