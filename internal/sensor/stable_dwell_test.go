package sensor

import (
	"testing"
	"time"

	"github.com/wyw14/cry-141/internal/model"
)

func mkSample(at time.Time, online bool) model.Sample {
	return model.Sample{RackID: "rack-a", ZoneID: "north", SourceID: "inlet-a", Value: 24, At: at, Online: online}
}

// StableDwell must reject a run shorter than the required minimum.
func TestStableDwellRejectsShortRun(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),
		mkSample(base.Add(30 * time.Second), true),
	}
	if StableDwell(samples, 5*time.Minute) {
		t.Fatalf("expected false for a run below minimum, got true")
	}
}

// StableDwell must accept a sufficiently long contiguous online run. The
// spacing between adjacent samples stays below MaxSampleGap, so the run is
// uninterrupted.
func TestStableDwellAcceptsContiguousRun(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),
		mkSample(base.Add(time.Minute), true),
		mkSample(base.Add(2 * time.Minute), true),
		mkSample(base.Add(3 * time.Minute), true),
		mkSample(base.Add(4 * time.Minute), true),
	}
	if !StableDwell(samples, 4*time.Minute) {
		t.Fatalf("expected true for a contiguous run spanning the minimum, got false")
	}
}

// The regression: an inlet probe disconnects for three minutes (no samples
// recorded, so the trend is empty in the middle) and then recovers. The window
// must NOT bridge across the gap; the stale history on either side cannot
// combine to satisfy the minimum, so load is not restored immediately.
func TestStableDwellDoesNotBridgeDisconnectGap(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),                       // 10:00:00
		mkSample(base.Add(30 * time.Second), true), // 10:00:30
		mkSample(base.Add(time.Minute), true),       // 10:01:00
		// three-minute probe disconnect: 10:01:00 -> 10:04:00, no samples
		mkSample(base.Add(4*time.Minute), true),             // 10:04:00 (recovery)
		mkSample(base.Add(4*time.Minute + 30*time.Second), true), // 10:04:30
	}
	// The full span is 4m30s (>= 4m), but the contiguous post-gap run is only 30s.
	if StableDwell(samples, 4*time.Minute) {
		t.Fatalf("expected false: window must re-accumulate after the disconnect, not bridge the gap")
	}
}

// After re-accumulating fresh contiguous samples following the disconnect, the
// window reopens once the post-gap run itself spans the minimum.
func TestStableDwellReaccumulatesAfterDisconnect(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),
		mkSample(base.Add(30 * time.Second), true),
		// three-minute probe disconnect
		mkSample(base.Add(4*time.Minute), true),             // 10:04:00
		mkSample(base.Add(4*time.Minute+30*time.Second), true), // 10:04:30
		mkSample(base.Add(5*time.Minute), true),             // 10:05:00
		mkSample(base.Add(5*time.Minute+30*time.Second), true), // 10:05:30
		mkSample(base.Add(6*time.Minute), true),             // 10:06:00
	}
	// Post-gap contiguous run is 10:04:00 -> 10:06:00 = 2m.
	if !StableDwell(samples, 2*time.Minute) {
		t.Fatalf("expected true: post-gap run spans the minimum, got false")
	}
	// One second short of the minimum must still fail.
	if StableDwell(samples, 2*time.Minute+time.Second) {
		t.Fatalf("expected false when post-gap run is just below the minimum, got true")
	}
}

// An explicit offline sample (recorded rather than merely missing) also breaks
// the run and triggers re-accumulation from the next online sample.
func TestStableDwellBreaksOnOfflineSample(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),
		mkSample(base.Add(2 * time.Minute), true),
		mkSample(base.Add(4*time.Minute), false), // recorded offline sample
		mkSample(base.Add(4*time.Minute+30*time.Second), true),
	}
	// Span is 4m30s (>= 4m), but the online run after the offline sample is 30s.
	if StableDwell(samples, 4*time.Minute) {
		t.Fatalf("expected false: offline sample must break the run, got true")
	}
}

// A gap at or below MaxSampleGap is tolerated (brief jitter, not a disconnect),
// so the run continues across it.
func TestStableDwellToleratesSmallGap(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),
		mkSample(base.Add(2 * time.Minute), true), // exactly MaxSampleGap apart
		mkSample(base.Add(4 * time.Minute), true),
	}
	if !StableDwell(samples, 4*time.Minute) {
		t.Fatalf("expected true: a gap at the tolerance limit should not break the run, got false")
	}
}

// The latest sample being offline means there is no current stable run.
func TestStableDwellRejectsOfflineLatest(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	samples := []model.Sample{
		mkSample(base, true),
		mkSample(base.Add(4*time.Minute+30*time.Second), false),
	}
	if StableDwell(samples, 4*time.Minute) {
		t.Fatalf("expected false when the latest sample is offline, got true")
	}
}

// Samples arrive out of chronological order; Registry.Samples() sorts them
// ascending before StableDwell runs, so the window keys off the true latest
// sample rather than insertion order. This exercises the registry + window
// path end to end.
func TestStableDwellIndependentOfInsertionOrder(t *testing.T) {
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	registry := NewRegistry()
	// Recorded newest-first; Samples() must sort ascending before dwell check.
	registry.Record(mkSample(base.Add(6*time.Minute), true))
	registry.Record(mkSample(base.Add(4*time.Minute), true))
	registry.Record(mkSample(base, true))
	registry.Record(mkSample(base.Add(2*time.Minute), true))
	samples := registry.Samples("rack-a")
	if !StableDwell(samples, 6*time.Minute) {
		t.Fatalf("expected true regardless of insertion order, got false")
	}
}
