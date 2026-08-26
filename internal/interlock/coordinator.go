package interlock

import (
    "sync"
    "github.com/google/uuid"
)

type Epochs struct { mu sync.Mutex; holders map[string]uint64 }
func NewEpochs() *Epochs { return &Epochs{holders:make(map[string]uint64)} }
func (e *Epochs) Hold(name string, generation uint64) bool { e.mu.Lock(); defer e.mu.Unlock(); if current:=e.holders[name]; current>generation { return false }; e.holders[name]=generation; return true }
func (e *Epochs) Release(name string, generation uint64) bool { e.mu.Lock(); defer e.mu.Unlock(); if e.holders[name]!=generation { return false }; delete(e.holders,name); return true }
func (e *Epochs) Token(name string, generation uint64) uuid.UUID { if e.Hold(name,generation) { return uuid.New() }; return uuid.Nil }
