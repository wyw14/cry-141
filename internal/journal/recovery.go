package journal

import "github.com/wyw14/cry-141/internal/model"

func RecoveredTopology(events []model.Event) []model.Zone {
	snapshot := Replay(events)
	return snapshot.Zones
}
func HasGeneration(events []model.Event, generation uint64) bool {
	for _, event := range events {
		if event.Generation == generation {
			return true
		}
	}
	return false
}
