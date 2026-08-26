package model

import (
    "sort"
    "time"
    "github.com/google/uuid"
)

func NewIncident(zone, strategy string) Incident {
    return Incident{ID: uuid.New(), ZoneID: zone, Phase: PhaseNormal, Generation: 1, Strategy: strategy, UpdatedAt: time.Now().UTC()}
}

func NewEvent(incident Incident, kind string, payload map[string]string) Event {
    return Event{ID: uuid.New(), IncidentID: incident.ID, ZoneID: incident.ZoneID, Kind: kind, Generation: incident.Generation, Payload: payload, At: time.Now().UTC()}
}

func NormalizeSnapshot(snapshot Snapshot) Snapshot {
    sort.Slice(snapshot.Incidents, func(i, j int) bool { return snapshot.Incidents[i].ID.String() < snapshot.Incidents[j].ID.String() })
    sort.Slice(snapshot.Racks, func(i, j int) bool { return snapshot.Racks[i].ID < snapshot.Racks[j].ID })
    sort.Slice(snapshot.Zones, func(i, j int) bool { return snapshot.Zones[i].ID < snapshot.Zones[j].ID })
    if snapshot.Revision == uuid.Nil { snapshot.Revision = uuid.New() }
    return snapshot
}

func PhaseRank(phase Phase) int {
    switch phase { case PhaseEmergency: return 6; case PhaseDegraded: return 5; case PhaseTransferring: return 4; case PhaseStabilizing: return 3; case PhaseRecovered: return 2; default: return 1 }
}
