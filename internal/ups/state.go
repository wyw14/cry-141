package ups

import (
    "sync"
    "github.com/google/uuid"
)

type Controller struct { mu sync.Mutex; active uuid.UUID; generation uint64; bypass bool }
func NewController() *Controller { return &Controller{} }
func (u *Controller) Begin(id uuid.UUID, generation uint64) { u.mu.Lock(); defer u.mu.Unlock(); u.active=id; u.generation=generation; u.bypass=true }
func (u *Controller) Complete(id uuid.UUID, generation uint64) bool { u.mu.Lock(); defer u.mu.Unlock(); if id!=u.active || generation!=u.generation { return false }; u.bypass=false; return true }
func (u *Controller) Bypass() bool { u.mu.Lock(); defer u.mu.Unlock(); return u.bypass }
func (u *Controller) Generation() uint64 { u.mu.Lock(); defer u.mu.Unlock(); return u.generation }
