package incident

import "github.com/wyw14/cry-141/internal/model"

func MergePhase(primary, secondary model.Phase) model.Phase {
	if model.PhaseRank(primary) >= model.PhaseRank(secondary) {
		return primary
	}
	return secondary
}
func CanRecover(incident model.Incident) bool {
	return incident.Phase == model.PhaseStabilizing || incident.Phase == model.PhaseRecovered
}
