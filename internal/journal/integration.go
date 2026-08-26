package journal

import (
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/model"
)

func EventFor(incident model.Incident, kind string, values map[string]string) model.Event { return model.Event{ID: uuid.New(), IncidentID: incident.ID, ZoneID: incident.ZoneID, Kind: kind, Generation: incident.Generation, Payload: values} }

func (s *Store) RecordPhase(incident model.Incident) error { return s.Append(EventFor(incident, "phase", map[string]string{"phase": string(incident.Phase)})) }
