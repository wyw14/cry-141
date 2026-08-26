package service

import (
	"context"
	"github.com/google/uuid"
	"github.com/wyw14/cry-141/internal/airflow"
	"github.com/wyw14/cry-141/internal/chiller"
	"github.com/wyw14/cry-141/internal/hall"
	"github.com/wyw14/cry-141/internal/incident"
	"github.com/wyw14/cry-141/internal/interlock"
	"github.com/wyw14/cry-141/internal/journal"
	"github.com/wyw14/cry-141/internal/model"
	"github.com/wyw14/cry-141/internal/power"
	"github.com/wyw14/cry-141/internal/rack"
	"github.com/wyw14/cry-141/internal/sensor"
	"github.com/wyw14/cry-141/internal/ups"
	"github.com/wyw14/cry-141/internal/water"
	"time"
)

func (r *Runtime) ValidateComponents(ctx context.Context, seed model.Incident) error {
	if err := model.ValidateIncident(seed); err != nil {
		return err
	}
	now := time.Now().UTC()
	raw := sensor.NewSample("rack-a", "north", "inlet-a", 24, now)
	if err := model.ValidateSample(raw); err != nil {
		return err
	}
	derived := sensor.DeriveHotspot(raw, 28)
	_ = sensor.Offline(derived)
	_ = sensor.SourceFor(raw)
	_ = sensor.DistinctSources([]model.Sample{raw, derived})
	r.Sensors.Record(raw)
	r.Sensors.Record(derived)
	_ = sensor.SamplesForZone(r.Sensors, "north")
	_ = sensor.HasIndependentTemperature(r.Sensors, "rack-a", 1)
	r.Sensors.InvalidateZone("retired")
	_ = model.ValidTransition(model.PhaseNormal, model.PhaseDegraded)
	event := model.NewEvent(seed, "startup-check", map[string]string{"source": "runtime"})
	if err := r.Journal.Append(event); err != nil {
		return err
	}
	events := r.Journal.Events()
	_ = journal.LatestGeneration(events, seed.ID.String())
	_ = journal.StableEvents(events)
	_ = journal.RecoveredTopology(events)
	_ = journal.HasGeneration(events, seed.Generation)
	_, _ = journal.LoadEvents("data/events.jsonl")
	snapshot := model.NormalizeSnapshot(model.Snapshot{Incidents: []model.Incident{seed}})
	if err := r.Journal.SaveSnapshot(snapshot); err != nil {
		return err
	}
	ledger := journal.NewLedger()
	ledger.Apply(seed)
	_ = ledger.Phase(seed.ID)
	_ = ledger.Revision()
	if zone, ok := hall.ZoneFor(r.Hall, "rack-a"); ok {
		_ = zone.Revision
	}
	_ = hall.ApplyCapacityRevision(r.Hall, 1)
	_ = hall.SafePhase(seed.Phase)
	_ = r.Racks.ThermalSources("rack-a", 1)
	_ = rack.RackPhase(model.Rack{ID: "rack-a", ZoneID: "north"})
	_ = r.Racks.Move("rack-a", "north")
	if err := r.Racks.PublishSafe(journal.NewStore(""), "rack-a", seed.ID); err != nil {
		return err
	}
	_ = r.Racks.RecoveryReady("rack-a", seed.ID, 0)
	controller := airflow.NewController()
	controller.Recover(ctx, seed.ID, seed.Generation)
	_ = controller.GenerationKey(seed.ID, seed.Generation)
	_ = controller.Speed(seed.ID, seed.Generation)
	controller.CancelAll(seed.ID)
	_ = controller.WorkerCount()
	pool := chiller.NewPool(20)
	dispatch := chiller.NewCoordinator(pool)
	_ = chiller.CanHandle(pool, 10)
	_ = dispatch.Dispatch("north", 10)
	_ = dispatch.Status("north")
	_ = chiller.CapacityFor(pool, "north")
	dispatch.Stop("north")
	_ = chiller.ResultPhase(false, true)
	_ = chiller.RecoveryReady(model.PhaseRecovered)
	route := water.NewRouter("loop-a")
	waterCoordinator := water.NewCoordinator(route, pool, r.Hall)
	_ = waterCoordinator.Failover("loop-a", "loop-b", "north", 5)
	_ = waterCoordinator.Route()
	history := route.History()
	_ = water.StablePressure(history)
	_ = water.RecoverRoute(route.Active(), seed.Phase)
	_ = water.RouteMatchesHall(route, r.Hall, "rack-a", "north")
	_ = water.FencingReady(seed.Generation, 1)
	_ = interlock.IsolatedBeforeConnect([]string{"isolate:failed", "open:standby"})
	epochs := interlock.NewEpochs()
	_ = epochs.Token("bus", seed.Generation)
	_ = epochs.Release("bus", seed.Generation)
	permit := r.Interlock.ThermalPermit(seed, r.Sensors, "rack-a", 1)
	_ = interlock.AllowsPhase(permit, seed.Phase)
	_ = interlock.CurrentGeneration(permit, seed.Generation)
	_ = interlock.RecoveryPermit(seed.Generation, seed.Generation)
	_, _ = r.Interlock.Get(permit.ID)
	transferManager := power.NewManager()
	first := transferManager.Begin("bus-a")
	_ = transferManager.Acknowledge(first.ID, first.Generation)
	_ = power.TransferPhase(first)
	_ = power.SameGeneration(first, transferManager.Current())
	_ = transferManager.Complete(first.ID, first.Generation)
	_ = transferManager.Released()
	_ = transferManager.RequiresCurrentProof()
	_ = transferManager.LateCompletion(uuid.New(), 0)
	upsController := ups.NewController()
	upsController.Begin(seed.ID, seed.Generation)
	_ = ups.CurrentPermit(upsController, seed.ID, seed.Generation)
	_ = upsController.Complete(seed.ID, seed.Generation)
	_ = ups.SafeToClose(upsController)
	_ = ups.MergeResult(false, true)
	_ = ups.PreserveTimeout(true, model.PhaseRecovered)
	coordinator := incident.NewCoordinator(journal.NewStore(""), airflow.NewController())
	current := coordinator.Create("north", "balanced")
	_ = coordinator.StartRamp(ctx, current.ID, 1)
	_ = coordinator.ReplaceStrategy(ctx, current.ID, "recovery")
	changed, _ := coordinator.Current(current.ID)
	_ = incident.MergePhase(changed.Phase, model.PhaseStabilizing)
	_ = incident.CanRecover(model.Incident{Phase: model.PhaseRecovered})
	_ = incident.GenerationMatches(changed, incident.Event(changed.ID, changed.ZoneID, changed.Generation, "check"))
	_ = r.Seed()
	_ = r.RecoveryOrder()
	return nil
}
