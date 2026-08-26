package chiller

import "sync"

type Coordinator struct { mu sync.Mutex; pool *Pool; dispatches map[string]string }
func NewCoordinator(pool *Pool) *Coordinator { return &Coordinator{pool:pool, dispatches:make(map[string]string)} }
func (c *Coordinator) Dispatch(owner string, amount int) bool { ok:=c.pool.Acquire(owner,amount); if ok { c.mu.Lock(); c.dispatches[owner]="running"; c.mu.Unlock() }; return ok }
func (c *Coordinator) Stop(owner string) { c.pool.Release(owner); c.mu.Lock(); delete(c.dispatches,owner); c.mu.Unlock() }
func (c *Coordinator) Status(owner string) string { c.mu.Lock(); defer c.mu.Unlock(); return c.dispatches[owner] }
