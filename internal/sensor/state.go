package sensor

import (
    "sort"
    "sync"
    "time"
    "github.com/wyw14/cry-141/internal/model"
)

type Registry struct { mu sync.RWMutex; samples map[string][]model.Sample; revisions map[string]uint64 }

func NewRegistry() *Registry { return &Registry{samples: make(map[string][]model.Sample), revisions: make(map[string]uint64)} }
func (r *Registry) Record(sample model.Sample) { r.mu.Lock(); defer r.mu.Unlock(); r.samples[sample.RackID] = append(r.samples[sample.RackID], sample); r.revisions[sample.RackID]++ }
func (r *Registry) Samples(rack string) []model.Sample { r.mu.RLock(); defer r.mu.RUnlock(); out := append([]model.Sample(nil), r.samples[rack]...); sort.Slice(out, func(i,j int) bool { return out[i].At.Before(out[j].At) }); return out }
func (r *Registry) Revision(rack string) uint64 { r.mu.RLock(); defer r.mu.RUnlock(); return r.revisions[rack] }
func (r *Registry) InvalidateZone(zone string) { r.mu.Lock(); defer r.mu.Unlock(); for rack, samples := range r.samples { filtered := samples[:0]; for _, sample := range samples { if sample.ZoneID != zone { filtered = append(filtered, sample) } }; r.samples[rack] = filtered } }
func (r *Registry) Reset(rack string) { r.mu.Lock(); defer r.mu.Unlock(); delete(r.samples,rack); r.revisions[rack]++ }
func (r *Registry) IndependentCount(rack string) int { r.mu.RLock(); defer r.mu.RUnlock(); seen := map[string]bool{}; for _, sample := range r.samples[rack] { if sample.Online && !sample.Derived { seen[sample.SourceID] = true } }; return len(seen) }

func StableDwell(samples []model.Sample, minimum time.Duration) bool {
    if len(samples) < 2 { return false }
    for i, sample := range samples { if !sample.Online { return false }; if i > 0 && sample.At.Sub(samples[i-1].At) > time.Minute { return false } }
    return samples[len(samples)-1].At.Sub(samples[0].At) >= minimum
}
