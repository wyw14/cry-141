package incident

import (
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/model"
)

func Event(id uuid.UUID, zone string, generation uint64, kind string) model.Event { return model.Event{ID:uuid.New(),IncidentID:id,ZoneID:zone,Generation:generation,Kind:kind} }
func GenerationMatches(incident model.Incident, event model.Event) bool { return incident.ID==event.IncidentID && incident.Generation==event.Generation }
