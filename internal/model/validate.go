package model

import "fmt"

func ValidateIncident(incident Incident) error {
    if incident.ID == [16]byte{} { return fmt.Errorf("incident id is required") }
    if incident.ZoneID == "" { return fmt.Errorf("zone is required") }
    if incident.Generation == 0 { return fmt.Errorf("generation is required") }
    return nil
}

func ValidateSample(sample Sample) error {
    if sample.RackID == "" || sample.ZoneID == "" || sample.SourceID == "" { return fmt.Errorf("sample identity is incomplete") }
    if !sample.Online { return fmt.Errorf("sample source is offline") }
    return nil
}

func ValidTransition(from, to Phase) bool {
    if from == to { return true }
    switch from { case PhaseNormal: return to == PhaseDegraded || to == PhaseEmergency; case PhaseDegraded: return to == PhaseTransferring || to == PhaseStabilizing || to == PhaseEmergency; case PhaseTransferring: return to == PhaseStabilizing || to == PhaseEmergency; case PhaseStabilizing: return to == PhaseRecovered || to == PhaseEmergency; case PhaseRecovered: return to == PhaseDegraded || to == PhaseEmergency; default: return to == PhaseDegraded }
}
