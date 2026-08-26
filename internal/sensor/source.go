package sensor

import "github.com/wyw14/cry-141/internal/model"

type Source struct { ID string; Kind string; Online bool }
func SourceFor(sample model.Sample) Source { return Source{ID: sample.SourceID, Kind: "temperature", Online: sample.Online} }
func DistinctSources(samples []model.Sample) []string { seen := map[string]bool{}; out := []string{}; for _, sample := range samples { if sample.Online && !sample.Derived && !seen[sample.SourceID] { seen[sample.SourceID] = true; out = append(out, sample.SourceID) } }; return out }
