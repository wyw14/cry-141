package incident

import (
    "context"
    "fmt"
    "sync"
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/airflow"
    "github.com/wyw14/cry-141/internal/journal"
    "github.com/wyw14/cry-141/internal/model"
)

type Coordinator struct { mu sync.Mutex; store *journal.Store; airflow *airflow.Controller; current map[uuid.UUID]model.Incident }
func NewCoordinator(store *journal.Store, controller *airflow.Controller) *Coordinator { return &Coordinator{store:store,airflow:controller,current:make(map[uuid.UUID]model.Incident)} }
func (c *Coordinator) Create(zone, strategy string) model.Incident { c.mu.Lock(); defer c.mu.Unlock(); incident:=model.NewIncident(zone,strategy); c.current[incident.ID]=incident; _=c.store.RecordPhase(incident); return incident }
func (c *Coordinator) ReplaceStrategy(ctx context.Context, id uuid.UUID, strategy string) error { c.mu.Lock(); defer c.mu.Unlock(); incident,ok:=c.current[id]; if !ok { return fmt.Errorf("incident not found") }; if err:=c.airflow.CancelIncident(id,incident.Generation); err!=nil { return err }; incident.Generation++; incident.Strategy=strategy; incident.Phase=model.PhaseDegraded; c.current[id]=incident; _=c.store.RecordPhase(incident); return nil }
func (c *Coordinator) Current(id uuid.UUID) (model.Incident,bool) { c.mu.Lock(); defer c.mu.Unlock(); incident,ok:=c.current[id]; return incident,ok }
func (c *Coordinator) StartRamp(ctx context.Context, id uuid.UUID, steps int) error { incident,ok:=c.Current(id); if !ok { return fmt.Errorf("incident not found") }; c.airflow.StartRamp(ctx,id,incident.Generation,steps); return nil }
