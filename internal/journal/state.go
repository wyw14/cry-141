package journal

import (
    "sync"
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/model"
)

type Ledger struct { mu sync.Mutex; revision uuid.UUID; phases map[uuid.UUID]model.Phase }

func NewLedger() *Ledger { return &Ledger{revision: uuid.New(), phases: make(map[uuid.UUID]model.Phase)} }

func (l *Ledger) Apply(incident model.Incident) { l.mu.Lock(); defer l.mu.Unlock(); l.phases[incident.ID] = incident.Phase; l.revision = uuid.New() }
func (l *Ledger) Phase(id uuid.UUID) model.Phase { l.mu.Lock(); defer l.mu.Unlock(); return l.phases[id] }
func (l *Ledger) Revision() uuid.UUID { l.mu.Lock(); defer l.mu.Unlock(); return l.revision }
