package sensor

import (
    "time"
    "github.com/wyw14/cry-141/internal/model"
)

func NewSample(rack, zone, source string, value float64, at time.Time) model.Sample { return model.Sample{RackID: rack, ZoneID: zone, SourceID: source, Value: value, At: at, Online: true} }
func DeriveHotspot(sample model.Sample, value float64) model.Sample { return model.Sample{RackID: sample.RackID, ZoneID: sample.ZoneID, SourceID: "hotspot:" + sample.SourceID, Value: value, At: sample.At, Online: sample.Online, Derived: true, DerivedFrom: sample.SourceID} }
func Offline(sample model.Sample) model.Sample { sample.Online = false; return sample }
