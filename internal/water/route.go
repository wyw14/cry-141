package water

import "sync"

type Router struct { mu sync.Mutex; active string; history []string }
func NewRouter(active string) *Router { return &Router{active:active, history:[]string{"active:"+active}} }
func (r *Router) Switch(failed, standby string) error { r.mu.Lock(); defer r.mu.Unlock(); if r.active != failed { return nil }; r.history = append(r.history, "isolate:"+failed, "open:"+standby, "stable:"+standby); r.active = standby; return nil }
func (r *Router) Active() string { r.mu.Lock(); defer r.mu.Unlock(); return r.active }
func (r *Router) History() []string { r.mu.Lock(); defer r.mu.Unlock(); return append([]string(nil),r.history...) }
