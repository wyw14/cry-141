package water

import "github.com/wyw14/cry-141/internal/model"

func RecoverRoute(route string, phase model.Phase) bool {
	return route != "" && phase != model.PhaseEmergency
}
func StablePressure(history []string) bool {
	for _, item := range history {
		if item[:len("stable:")] == "stable:" {
			return true
		}
	}
	return false
}
