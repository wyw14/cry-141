package model

import (
    "time"
    "github.com/google/uuid"
)

type Phase string

const (
    PhaseNormal Phase = "normal"
    PhaseDegraded Phase = "degraded"
    PhaseTransferring Phase = "transferring"
    PhaseStabilizing Phase = "stabilizing"
    PhaseRecovered Phase = "recovered"
    PhaseEmergency Phase = "emergency"
)

type Incident struct {
    ID uuid.UUID `json:"id"`
    ZoneID string `json:"zone_id"`
    Phase Phase `json:"phase"`
    Generation uint64 `json:"generation"`
    Strategy string `json:"strategy"`
    UpdatedAt time.Time `json:"updated_at"`
}

type Event struct {
    ID uuid.UUID `json:"id"`
    IncidentID uuid.UUID `json:"incident_id"`
    ZoneID string `json:"zone_id"`
    Kind string `json:"kind"`
    Generation uint64 `json:"generation"`
    Payload map[string]string `json:"payload"`
    At time.Time `json:"at"`
}

type Sample struct {
    RackID string `json:"rack_id"`
    ZoneID string `json:"zone_id"`
    SourceID string `json:"source_id"`
    Value float64 `json:"value"`
    At time.Time `json:"at"`
    Online bool `json:"online"`
    Derived bool `json:"derived"`
    DerivedFrom string `json:"derived_from"`
}

type Rack struct {
    ID string `json:"id"`
    ZoneID string `json:"zone_id"`
    Safe bool `json:"safe"`
    Revision uint64 `json:"revision"`
}

type Zone struct {
    ID string `json:"id"`
    Name string `json:"name"`
    Revision uint64 `json:"revision"`
}

type Permit struct {
    ID uuid.UUID `json:"id"`
    IncidentID uuid.UUID `json:"incident_id"`
    Generation uint64 `json:"generation"`
    Granted bool `json:"granted"`
    Reason string `json:"reason"`
}

type Command struct {
    ID uuid.UUID `json:"id"`
    IncidentID uuid.UUID `json:"incident_id"`
    Generation uint64 `json:"generation"`
    Target string `json:"target"`
    Action string `json:"action"`
}

type Snapshot struct {
    Revision uuid.UUID `json:"revision"`
    Incidents []Incident `json:"incidents"`
    Racks []Rack `json:"racks"`
    Zones []Zone `json:"zones"`
}
