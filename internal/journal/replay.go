package journal

import (
    "sort"
    "github.com/wyw14/cry-141/internal/model"
)

func Replay(events []model.Event) model.Snapshot {
    snapshot := model.Snapshot{}
    for _, event := range events {
        switch event.Kind { case "zone": snapshot.Zones = append(snapshot.Zones, model.Zone{ID: event.ZoneID, Name: event.Payload["name"], Revision: event.Generation}); case "rack": snapshot.Racks = append(snapshot.Racks, model.Rack{ID: event.Payload["rack"], ZoneID: event.ZoneID, Revision: event.Generation}) }
    }
    return model.NormalizeSnapshot(snapshot)
}

func LatestGeneration(events []model.Event, incident string) uint64 { var generation uint64; for _, event := range events { if event.IncidentID.String() == incident && event.Generation > generation { generation = event.Generation } }; return generation }

func StableEvents(events []model.Event) []model.Event { out := append([]model.Event(nil), events...); sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) }); return out }
