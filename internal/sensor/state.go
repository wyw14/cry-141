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

// MaxSampleGap is the longest tolerable hole between consecutive inlet
// temperature samples. A probe disconnect leaves the trend empty in the
// middle; once adjacent samples drift apart by more than this, the thermal
// window treats the trend as interrupted and re-accumulates from the next
// online sample instead of bridging across the missing data. It is tuned to
// sit below the shortest disconnect the window must treat as an interruption.
const MaxSampleGap = 2 * time.Minute

// StableDwell reports whether the most recent uninterrupted run of online
// samples spans at least minimum. An offline sample or a hole in the trend
// longer than MaxSampleGap breaks the run, so accumulation restarts from the
// next online sample: a brief inlet probe disconnect cannot be bridged by the
// stale history on either side of the gap, and the window only reopens once
// fresh contiguous evidence has been gathered after the interruption.
func StableDwell(samples []model.Sample, minimum time.Duration) bool {
    if len(samples) < 2 { return false }
    cur := samples[len(samples)-1]
    if !cur.Online { return false }
    runStart := cur.At
    for i := len(samples) - 2; i >= 0; i-- {
        prev := samples[i]
        if !prev.Online || cur.At.Sub(prev.At) > MaxSampleGap { break }
        cur = prev
        runStart = prev.At
    }
    return samples[len(samples)-1].At.Sub(runStart) >= minimum
}
