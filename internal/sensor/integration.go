package sensor

import "github.com/wyw14/cry-141/internal/model"

func SamplesForZone(registry *Registry, zone string) []model.Sample { var out []model.Sample; for _, rack := range []string{"rack-a", "rack-b", "rack-c"} { for _, sample := range registry.Samples(rack) { if sample.ZoneID == zone { out = append(out, sample) } } }; return out }
func HasIndependentTemperature(registry *Registry, rack string, required int) bool { return registry.IndependentCount(rack) >= required }
