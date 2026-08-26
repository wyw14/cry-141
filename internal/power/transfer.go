package power

import (
    "sync"
    "github.com/google/uuid"
)

type Transfer struct { ID uuid.UUID; Generation uint64; Target string; Ack bool; Completed bool }
type Manager struct { mu sync.Mutex; current Transfer; next uint64; released bool }
func NewManager() *Manager { return &Manager{next:1} }
func (m *Manager) Begin(target string) Transfer { m.mu.Lock(); defer m.mu.Unlock(); t:=Transfer{ID:uuid.New(),Generation:m.next,Target:target,Ack:m.current.Ack}; m.next++; m.current=t; m.released=false; return t }
func (m *Manager) Acknowledge(id uuid.UUID, generation uint64) bool { m.mu.Lock(); defer m.mu.Unlock(); if id!=m.current.ID || generation!=m.current.Generation { return false }; m.current.Ack=true; return true }
func (m *Manager) Complete(id uuid.UUID, generation uint64) bool { m.mu.Lock(); defer m.mu.Unlock(); if id!=m.current.ID || generation!=m.current.Generation || !m.current.Ack { return false }; m.current.Completed=true; m.released=true; return true }
func (m *Manager) Released() bool { m.mu.Lock(); defer m.mu.Unlock(); return m.released }
func (m *Manager) Current() Transfer { m.mu.Lock(); defer m.mu.Unlock(); return m.current }
